package p173

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p172"
	"unsafe"
)

func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bZ, b, b0, b1, b2, b3, b4, c, n, b5, b6, b7, b8, aj, ak, al int32
	var b9, am, an, ao, ap, k, ca, o, K, cb, aq, ar, as, at, cc, au int32
	var p, cd, q, L, ce, av, aw, ax, cf, cg, ay, r, ch, s, N, ci int32
	var az, aA, aB, cj, ck, cl, aC, aD, aE, aF, t, cm, u, O, cn, aG int32
	var aH, aI, co, cp, cq, cr, aJ, aK, aL, aM, v, cs, w, P, ct, aN int32
	var aO, aP, cu, cv, aQ, x, cw, y, Q, cx, aR, aS, aT, cy, cz, aU int32
	var z, cA, A, R, cB, aV, aW, aX, cC, cD, aY, B, cE, C, S, cF int32
	var aZ, a0, a1, cG, cH, cI, cJ, a2, T, cK, cL, a3, D, cM, E, U int32
	var cN, a4, a5, a6, cO, cP, a7, F, cQ, G, V, cR, a8, a9, ba, cS int32
	var cT, bb, H, cU, I, W, cV, bc, bd, be, cW, cX, cY int32
	var d, bf, bg, cZ, c0, bh, c1, c2, c3, bi, bj, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, J, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var X, Y, do, dp, dq, dr, ds, dt, du, dv, dw, dx, l, bk, bl, bm int64
	var bn, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, bo, bp, dI, dJ, bq int64
	var dK, dL, br, dM, dN, dO, dP, dQ, dR, dS, dT, Z, aa, dU, dV, dW int64
	var dX, dY, dZ, e, d0, d1, d2, d3, bs, bt, d4, d5, bu, d6, d7, d8 int64
	var d9, bv, bw, ea, eb, bx, ec, ed, ee, ef, by, bz, eg, eh, ei, ej int64
	var bA, ek, bB, bC, ab, el, bD, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, bE, bF, ey, ez, eA, eB, eC, eD, eE, eF, bG, bH, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, bI int64
	var eP, eQ, f, bJ, ac, bK, g, bL, ad, bM, ae, eR, eS, eT, eU, eV float64
	var eW, h, bN, af, bO, bP, ag, bQ, eX, eY, eZ, i, bR, ah, bS, bT float64
	var ai, bU, e0, e1, j, e2, e3, bV, e4, e5, bW, e6, e7, e8, bX, bY float64
	var e9, fa, fb, fc, fd float64
	bZ = m.G0
	b = bZ - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b0-(b+1056)) < 131073 {
		goto h
	}
	Fn8678(m, b+1056)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	b2 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b2 != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
y:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 0 {
		goto z
	}
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bf
	bg = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bg
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bf
	Fn9303(m, b+1024, b+848, b+832, 1230706525)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	n = c + l1
	eP = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(l1)
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bh
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c1
	Fn10157(m, b+960, b+816, 442360, 6226368)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c3
	Fn10157(m, b+944, b+800, 449784, 6226440)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if base.I32_wrap_i64(bi) == 4 {
		goto A
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bj&4294967295 != 4 {
		goto B
	}
A:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c7
	Fn9070(m, b+3136, 6, b+752, b+736)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	J = c8
	ae = eQ
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ae
	ap = 0
	eR = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto D
	}
	k = ap
E:
	if k == 0 {
		o = ap
		goto F
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	o = ca
F:
	if o == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[2])))
	if int32(uint32(K)>>16) != o {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aq = c + cb
	ar = K & 65535
	as = 3
	at = ar << (uint(as) % 32)
	*(*float64)(unsafe.Add(a, uint32(aq+at+K&65528)+8)) = ae
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+at&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(as) {
		goto j
	}
	Fn10056(m, k)
	a = m.M
j:
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dj
	au = 0
	eS = *(*float64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dk == 7 {
		goto G
	}
	p = au
H:
	if p == 0 {
		q = au
		goto I
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cd
I:
	if q == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[3])))
	if int32(uint32(L)>>16) != q {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	av = c + ce
	aw = L & 65535
	ax = aw << 3
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dl
	eT = *(*float64)(unsafe.Add(a, uint32(av+ax+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = eT
J:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dt
	Fn9876(m, b+3136, b+672, b+656, b+640, b+624)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ay = 0
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if du == 7 {
		goto K
	}
	r = ay
L:
	if r == 0 {
		s = ay
		goto M
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ch
M:
	if s == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[4])))
	if int32(uint32(N)>>16) != s {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	az = c + ci
	aA = N & 65535
	aB = aA << 3
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dv
	eV = *(*float64)(unsafe.Add(a, uint32(az+aB+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = eV
N:
	l = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	bl = l & 4294967295
	if bl != 4 {
		goto O
	}
	bm = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bn
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	Fn9070(m, b+3136, 6, b+576, b+560)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dB
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ag = eW
P:
	bQ = float64(0)
	if base.F64_gt(ag, bQ)|base.F64_lt(ag, bQ) != 1 {
		goto Q
	}
	aF = 0
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto R
	}
	t = aF
S:
	if t == 0 {
		u = aF
		goto T
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cm
T:
	if u == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[5])))
	if int32(uint32(O)>>16) != u {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aG = c + cn
	aH = O & 65535
	aI = aH << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dF
	eY = *(*float64)(unsafe.Add(a, uint32(aG+aI+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = eY
U:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dJ
	Fn9881(m, b+3136, b+528, b+512)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
Q:
	if bl != 4 {
		goto V
	}
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bq
	dK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dL
	br = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	Fn9070(m, b+1040, 6, b+480, b+464)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ai = eZ
W:
	bU = float64(0)
	if base.F64_gt(ai, bU)|base.F64_lt(ai, bU) != 1 {
		goto X
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dP
	aM = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto Y
	}
	v = aM
Z:
	if v == 0 {
		w = aM
		goto aa
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cs
aa:
	if w == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[6])))
	if int32(uint32(P)>>16) != w {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aN = c + ct
	aO = P & 65535
	aP = aO << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dR
	e1 = *(*float64)(unsafe.Add(a, uint32(aN+aP+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = e1
ab:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dZ
	Fn9876(m, b+3136, b+432, b+416, b+400, b+384)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
X:
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e != 1 {
		goto ac
	}
	if base.F64_eq(j, float64(43)) != 0 {
		goto o
	}
ad:
	if base.F64_eq(j, float64(45)) != 0 {
		goto p
	}
ae:
	if base.F64_eq(j, float64(46)) != 0 {
		goto q
	}
b:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eB
	a7 = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eC == 7 {
		goto af
	}
	F = a7
ag:
	if F == 0 {
		G = a7
		goto ah
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = cQ
ah:
	if G == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[7])))
	if int32(uint32(V)>>16) != G {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	a8 = c + cR
	a9 = V & 65535
	ba = a9 << 3
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eD
	fc = *(*float64)(unsafe.Add(a, uint32(a8+ba+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = fc
ai:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eJ
	Fn9870(m, b+3136, b+64, b+48, b+32)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 0
	bb = 0
	fd = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto aj
	}
	H = bb
ak:
	if H == 0 {
		I = bb
		goto al
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = cU
al:
	if I == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[8])))
	if int32(uint32(W)>>16) != I {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bc = c + cV
	bd = W & 65535
	be = bd << 3
	*(*int64)(unsafe.Add(a, uint32(bc+be+W&65528)+8)) = 0
	cW = 2
	*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))) = uint8(cW)
t:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	m.G0 = b + 3152
	return
a:
	return
z:
	Fn10017(m, 42, 96824)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if bi == 1 {
		aj = b + 1024
		goto am
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = da
	Fn9067(m, b+3136, b+784)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aj = b + 3136
am:
	f = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
ao:
	if bj == 1 {
		am = b + 944
		goto ap
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dc
	Fn9067(m, b+3104, b+768)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	am = b + 3104
ap:
	g = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ar:
	J = 1
	ae = base.F64_convert_i32_s(ao & al)
	goto C
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ak = 0
		goto as
	}
	bJ = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bJ)), f)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto at
	}
	bK = ac
au:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bK))
as:
	al = ak
	goto ao
at:
	bK = base.F64_add(ac, bJ)
	goto au
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		an = 0
		goto av
	}
	bL = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bL)), g)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aw
	}
	bM = ad
ax:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bM))
av:
	ao = an
	goto ar
aw:
	bM = base.F64_add(ad, bL)
	goto ax
D:
	k = base.I32_trunc_sat_f64_u(eR)
	goto E
i:
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dh
	Fn9166(m, b+3136, b+720, 444232, b+704, 4002720, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto j
G:
	p = base.I32_trunc_sat_f64_u(eS)
	goto H
k:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dn
	Fn9162(m, b+3136, b+688, 451144, 4002792)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto J
K:
	r = base.I32_trunc_sat_f64_u(eU)
	goto L
l:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dx
	Fn9162(m, b+3136, b+608, 450824, 4002864)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto N
O:
	if l == 1 {
		aC = b + 992
		goto ay
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dD
	Fn9067(m, b+3136, b+592)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aC = b + 3136
ay:
	h = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto az
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	bP = base.F64_convert_i32_u(aE & 32)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bP
	ag = bP
	goto P
az:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aD = 0
		goto aB
	}
	bN = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bN)), h)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aC
	}
	bO = af
aD:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bO))
aB:
	aE = aD
	goto aA
aC:
	bO = base.F64_add(af, bN)
	goto aD
R:
	t = base.I32_trunc_sat_f64_u(eX)
	goto S
m:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dH
	Fn9162(m, b+3136, b+544, 451088, 4002936)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto U
V:
	if l == 1 {
		aJ = b + 992
		goto aE
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dN
	Fn9067(m, b+3136, b+496)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aJ = b + 3136
aE:
	i = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	bT = base.F64_convert_i32_u(aL & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bT
	ai = bT
	goto W
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aK = 0
		goto aH
	}
	bR = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bR)), i)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto aI
	}
	bS = ah
aJ:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bS))
aH:
	aL = aK
	goto aG
aI:
	bS = base.F64_add(ah, bR)
	goto aJ
Y:
	v = base.I32_trunc_sat_f64_u(e0)
	goto Z
n:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dT
	Fn9162(m, b+3136, b+448, 451176, 4003008)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ab
c:
	a3 = 0
	e9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eu == 7 {
		goto aK
	}
	D = a3
aL:
	if D == 0 {
		E = a3
		goto aM
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cM
aM:
	if E == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[9])))
	if int32(uint32(U)>>16) != E {
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	a4 = c + cN
	a5 = U & 65535
	a6 = a5 << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ev
	fa = *(*float64)(unsafe.Add(a, uint32(a4+a6+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = fa
aN:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ez
	Fn9881(m, b+3136, b+112, b+96)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
q:
	aY = 0
	e6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ec == 7 {
		goto aO
	}
	B = aY
aP:
	if B == 0 {
		C = aY
		goto aQ
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cE
aQ:
	if C == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[10])))
	if int32(uint32(S)>>16) != C {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aZ = c + cF
	a0 = S & 65535
	a1 = a0 << 3
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ed
	e7 = *(*float64)(unsafe.Add(a, uint32(aZ+a1+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = e7
aR:
	by = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eh
	Fn9881(m, b+3136, b+256, b+240)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ej
	e8 = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e8
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	ek = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ek
	Fn10157(m, b+3136, b+224, 441296, 4003296)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	Fn10157(m, b+3136, b+208, 441352, 4003368)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	el = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = el
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if bD != 1 {
		goto aS
	}
	if ab != 1 {
		goto b
	}
	if base.F64_eq(bX, bY) != 0 {
		goto c
	}
	goto b
d:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(j) != 46 {
		goto b
	}
	goto q
p:
	aU = 0
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d6 == 7 {
		goto aT
	}
	z = aU
aU:
	if z == 0 {
		A = aU
		goto aV
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cA
aV:
	if A == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[11])))
	if int32(uint32(R)>>16) != A {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aV = c + cB
	aW = R & 65535
	aX = aW << 3
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d7
	e5 = *(*float64)(unsafe.Add(a, uint32(aV+aX+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = e5
aW:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eb
	Fn9881(m, b+864, b+304, b+288)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bx != 1 {
		goto aX
	}
	if base.F64_ne(bW, float64(45)) != 0 {
		goto e
	}
	goto c
f:
	if base.I32_wrap_i64(e) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) != 45 {
		goto d
	}
	goto p
o:
	aQ = 0
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d0 == 7 {
		goto aY
	}
	x = aQ
aZ:
	if x == 0 {
		y = aQ
		goto a0
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cw
a0:
	if y == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[12])))
	if int32(uint32(Q)>>16) != y {
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aR = c + cx
	aS = Q & 65535
	aT = aS << 3
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d1
	e3 = *(*float64)(unsafe.Add(a, uint32(aR+aT+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = e3
a1:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d5
	Fn9881(m, b+880, b+352, b+336)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bu != 1 {
		goto a2
	}
	if base.F64_ne(bV, float64(43)) != 0 {
		goto g
	}
	goto c
ac:
	if base.I32_wrap_i64(e) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(j) != 43 {
		goto f
	}
	goto o
aY:
	x = base.I32_trunc_sat_f64_u(e2)
	goto aZ
x:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	Fn9162(m, b+3136, b+368, 442024, 4003080)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto a1
g:
	if e != 1 {
		goto f
	}
	goto ad
a2:
	if base.I32_wrap_i64(bu) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(bV) == 43 {
		goto c
	}
	goto g
aT:
	z = base.I32_trunc_sat_f64_u(e4)
	goto aU
w:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d9
	Fn9162(m, b+3136, b+320, 442024, 4003152)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto aW
e:
	if e != 1 {
		goto d
	}
	goto ae
aX:
	if base.I32_wrap_i64(bx) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bW) == 45 {
		goto c
	}
	goto e
aO:
	B = base.I32_trunc_sat_f64_u(e6)
	goto aP
v:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ef
	Fn9162(m, b+3136, b+272, 442024, 4003224)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aR
aS:
	a2 = base.I32_wrap_i64(ab)
	T = base.I32_wrap_i64(bD)
	if T&-129 != 67 {
		goto a3
	}
	if a2&-129 == 67 {
		goto a4
	}
a3:
	if T != a2 {
		goto b
	}
	if T != 4 {
		goto a5
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ep
	cK = Fn10146(m, b+192, b+176)
	a = m.M
	if cK == 0 {
		goto c
	}
	goto b
a4:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = et
	cL = Fn10130(m, b+160, b+144)
	a = m.M
	if cL == 0 {
		goto b
	}
	goto c
a5:
	if base.I32_trunc_sat_f64_u(bX) == base.I32_trunc_sat_f64_u(bY) {
		goto c
	}
	goto b
aK:
	D = base.I32_trunc_sat_f64_u(e9)
	goto aL
u:
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	Fn9162(m, b+3136, b+128, 451128, 4003440)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto aN
af:
	F = base.I32_trunc_sat_f64_u(fb)
	goto ag
r:
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eF
	Fn9162(m, b+3136, b+80, 441968, 4003512)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto ai
aj:
	H = base.I32_trunc_sat_f64_u(fd)
	goto ak
s:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eO
	Fn9166(m, b+3136, b+16, 444976, b, 4003584, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aO, a, aP, aQ, aR, e, aS, aT, aU, aV, aW, d, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, t, bj, f, bk, bl, g, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, u, bz, h, bA, bB, i, bC, bD int32
	var c, bE, bF, v, bG, bH, bI, bJ, j, bK, bL, bM, bN, bO, bP, bQ int64
	var k, bR, bS, bT, bU, bV, w, bW, x, y, bX, bY, bZ, b0, z, b1 int64
	var b2, A, b3, l, n, b4, b5, b6, b7, B, b8, b9, C, ca, cb, D int64
	var E, cc, cd, ce, cf, cg, ch, ci, F, cj, ck, G, cl, H, I, cm int64
	var cn, co, cp, J, cq, cr, K, cs, L, N, ct, cu, cv, cw, O, cx int64
	var cy, cz, cA, cB, cC, o, cD, cE, cF, cG, cH, cI, cJ, cK, cL, p int64
	var cM, cN, cO, cP, P, Q, R, cQ, cR, cS, cT, cU, cV, S, T, cW int64
	var cX, U, V, cY, cZ, c0, c1, c2, c3, W, X, c4, c5, c6, c7, c8 int64
	var c9, Y, da, Z, aa, db, dc, dd, de, ab, df, dg, dh, di, q, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, r, ds, dt, du, dv, dw, ac, ad int64
	var dx, dy, s, dz, dA, dB, dC, ae, af, dD, dE, ag, dF, dG, ah, ai int64
	var dH, dI, aj, dJ, ak, al, dK, dL, dM, dN, dO, dP, am, an, dQ, dR int64
	var dS, dT, dU, dV int64
	var dW, ao, ap, aq, ar, dX, as, at, dY, au, av, dZ, aw, ax, d0, ay float64
	var az, d1, aA, aB, aC, aD, aE, aF, d2, d3, d4, aG, aH, aI, aJ, aK float64
	var aL, aM, aN, d5, d6 float64
	aO = m.G0
	a = aO - 3552
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto o
	}
	aP = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aP-(a+1504)) < 131073 {
		goto o
	}
	Fn8678(m, a+1504)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
o:
	c = 0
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
	bE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bF
	Fn10157(m, a+1344, a+1088, 97528, 4526520)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = v
	dW = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = dW
	e = base.I32_wrap_i64(v)
	if e&-129 != 67 {
		goto G
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bH
b:
	m.G0 = a + 3552
	return
a:
	return
G:
	if e != 6 {
		goto H
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bJ
	Fn10157(m, a+1472, a+48, 589560, 4526592)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = j
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bK
	if 1 < uint64(j+-1) {
		goto I
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto d
	}
p:
	k = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = k
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bR
	if 1 < uint64(k+-1) {
		goto J
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto e
	}
q:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bV
	goto b
H:
	aW = *(*int32)(unsafe.Add(b, _consts[1]))
	d = aW + l1
	w = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	dX = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = w
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bW
	Fn10157(m, a+1456, a+1072, 589160, 4526736)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = y
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b0
	Fn9870(m, a+1328, a+1056, a+1040, a+1024)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if 1 < uint64(z+-1) {
		goto K
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto r
	}
s:
	A = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	dY = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = A
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b3
	Fn10157(m, a+1344, a+992, 589256, 4526808)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = n
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = l
	b6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b7
	Fn9870(m, a+1312, a+976, a+960, a+944)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if 1 < uint64(B+-1) {
		goto L
	}
	au = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto t
	}
u:
	if uint32(e&-5) < 3 {
		goto c
	}
	C = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = C
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cb
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	a3 = Fn10154(m, a+912, a+896)
	b = m.M
	if a3 != 0 {
		goto c
	}
	E = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	dZ = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = E
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cc
	Fn10157(m, a+1440, a+880, 589104, 4526880)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ci
	Fn9870(m, a+1280, a+864, a+848, a+832)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if 1 < uint64(F+-1) {
		goto M
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(l1)
	G = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	d0 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = G
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cl
	Fn10157(m, a+1344, a+800, 589080, 4526952)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = H
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cp
	Fn9870(m, a+1264, a+784, a+768, a+752)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(J+-1) {
		goto N
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto x
	}
y:
	K = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	d1 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = K
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cs
	Fn10157(m, a+1344, a+720, 589144, 4527024)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = L
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cw
	Fn9870(m, a+1248, a+704, a+688, a+672)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(O+-1) {
		goto O
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto z
	}
A:
	Y = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	d4 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Y
	da = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = da
	Fn10157(m, a+1344, a+400, 589192, 4527384)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = Z
	db = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = de
	Fn9870(m, a+1168, a+384, a+368, a+352)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if 1 < uint64(ab+-1) {
		goto P
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto c
	}
Q:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = di
	Fn10157(m, a+1424, a+320, 589560, 4527456)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = q
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dj
	if 1 < uint64(q+-1) {
		goto R
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto f
	}
B:
	r = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = r
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ds
	if 1 < uint64(r+-1) {
		goto S
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		goto g
	}
C:
	s = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = s
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dz
	if 1 < uint64(s+-1) {
		goto T
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto h
	}
D:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dC
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	u = 0
	bz = Fn10129(m, a+192, u, u)
	b = m.M
	if bz != 0 {
		goto U
	}
	h = base.I32_wrap_i64(ae)
	if h < 6 {
		goto i
	}
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d5) == 0) != 0 {
		goto i
	}
	if h|128 == 195 {
		goto i
	}
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = af
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dE
	ag = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = af
	Fn9293(m, a+1408, a+176, a+160)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
V:
	ah = 4693312868320280576
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ai
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dI
	Fn9233(m, a+1344, a+144, a+128)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aj
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dJ
	i = base.I32_wrap_i64(aj)
	if i < 6 {
		goto j
	}
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d6) == 0) != 0 {
		goto j
	}
	if i|128 == 195 {
		goto j
	}
	ak = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = al
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = al
	Fn9293(m, a+1344, a+112, a+96)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dN
W:
	am = 4662254757212061696
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = an
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = an
	Fn9233(m, a+1344, a+80, a+64)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dT
X:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dV
	goto b
d:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bO
	Fn10157(m, a+1440, a+16, 368, 4526664)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bQ
	goto p
I:
	if j == 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bM
	aT = Fn10003(m, a+32)
	b = m.M
	if aT != 0 {
		goto p
	}
	goto d
e:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = 4693311631369699328
	goto q
J:
	if k == 0 {
		goto e
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a))) = bT
	aV = Fn10003(m, a)
	b = m.M
	if aV != 0 {
		goto q
	}
	goto e
r:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4693311768808652800
	goto b
K:
	if z == 0 {
		goto s
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b2
	aZ = Fn10003(m, a+1008)
	b = m.M
	if aZ == 0 {
		goto s
	}
	goto r
t:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4693311974967083008
	goto b
L:
	if B == 0 {
		goto u
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = b9
	a2 = Fn10003(m, a+928)
	b = m.M
	if a2 == 0 {
		goto u
	}
	goto t
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4693313005759234048
	goto b
v:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4693312181125513216
	goto b
M:
	if F == 0 {
		goto w
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ck
	a6 = Fn10003(m, a+816)
	b = m.M
	if a6 == 0 {
		goto w
	}
	goto v
x:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4693312387283943424
	goto b
N:
	if J == 0 {
		goto y
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cr
	a9 = Fn10003(m, a+736)
	b = m.M
	if a9 == 0 {
		goto y
	}
	goto x
z:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cA
	Fn10157(m, a+1424, a+640, 589688, 4527096)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cC
	Fn10157(m, a+1408, a+624, 589560, 4527168)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = o
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cD
	if 1 < uint64(o+-1) {
		goto Y
	}
	aC = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto k
	}
E:
	p = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = p
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cM
	if 1 < uint64(p+-1) {
		goto Z
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto l
	}
F:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cP
	P = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = P
	d2 = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	t = 0
	bj = Fn10129(m, a+544, t, t)
	b = m.M
	if bj != 0 {
		goto aa
	}
	f = base.I32_wrap_i64(P)
	if f < 6 {
		goto m
	}
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d2) == 0) != 0 {
		goto m
	}
	if f|128 == 195 {
		goto m
	}
	Q = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = R
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = R
	Fn9293(m, a+1344, a+528, a+512)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cT
ab:
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = S
	T = 4693312730881327104
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = S
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cX
	Fn9233(m, a+1392, a+496, a+480)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+1400))
	if g < 6 {
		goto n
	}
	d3 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d3) == 0) != 0 {
		goto n
	}
	if g|128 == 195 {
		goto n
	}
	U = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = V
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = V
	Fn9293(m, a+1344, a+464, a+448)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c1
ac:
	W = 4662254757212061696
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = X
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = X
	Fn9233(m, a+1344, a+432, a+416)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c7
ad:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(l0))) = c9
	goto b
O:
	if O == 0 {
		goto A
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cy
	bc = Fn10003(m, a+656)
	b = m.M
	if bc == 0 {
		goto A
	}
	goto z
k:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cH
	Fn10157(m, a+1376, a+592, 589688, 4527240)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cJ
	Fn10157(m, a+1360, a+576, 368, 4527312)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cL
	goto E
Y:
	if o == 0 {
		goto k
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cF
	bf = Fn10003(m, a+608)
	b = m.M
	if bf != 0 {
		goto E
	}
	goto k
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = 0
	goto F
Z:
	if p == 0 {
		goto l
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cO
	bi = Fn10003(m, a+560)
	b = m.M
	if bi != 0 {
		goto F
	}
	goto l
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = 4693306202531037184
	goto ad
m:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cV
	goto ab
n:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c3
	goto ac
P:
	if ab == 0 {
		goto c
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dg
	bq = Fn10003(m, a+336)
	b = m.M
	if bq == 0 {
		goto c
	}
	goto Q
f:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dn
	Fn10157(m, a+1392, a+288, 97528, 4527528)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dp
	Fn10157(m, a+1376, a+272, 589560, 4527600)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dr
	goto B
R:
	if q == 0 {
		goto f
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dl
	bs = Fn10003(m, a+304)
	b = m.M
	if bs != 0 {
		goto B
	}
	goto f
g:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dw
	Fn10157(m, a+1344, a+240, 97528, 4527672)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ac
	Fn10157(m, a+1360, a+224, 368, 4527744)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dy
	goto C
S:
	if r == 0 {
		goto g
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = du
	bv = Fn10003(m, a+256)
	b = m.M
	if bv != 0 {
		goto C
	}
	goto g
h:
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = 0
	goto D
T:
	if s == 0 {
		goto h
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dB
	by = Fn10003(m, a+208)
	b = m.M
	if by != 0 {
		goto D
	}
	goto h
U:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = 4693306408689467392
	goto X
i:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dG
	goto V
j:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dP
	goto W
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a6, b, a7, a8, a9, ba, e, f, bb, bc, bd, be, bf, bg, A, bh int32
	var Q, h, B, C, bi, bj, bk, R, bl, bm, bn, bo, S, bp, T, bq int32
	var br, bs, bt, bu, bv, U, bw, V, bx, W, X, s, t, Y, Z, by int32
	var aa, u, bz, v, w, ab, o, ac, ad, p, D, bA, E, F, bB, ae int32
	var af, bC, bD, bE, bF, bG, ag, bH, ah, bI, bJ, bK, ai, x, aj, G int32
	var bL, bM, q, ak, al, bN, bO, bP, am, an, ao, ap, aq, bQ, ar, as int32
	var bR, bS, bT, bU, bV, bW, at, bX, au, bY, bZ, b0, b1, b2, b3, b4 int32
	var av, b5, aw, b6, r, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var c, ax, ch, ci, cj, ck, l, ay, cl, cm, cn, az, co, cp, cq, cr int64
	var aA, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, aB, i, aC, j, aD, cJ, cK, aE, cL, cM, aF, cN, H, aG int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aH, aI int64
	var c2, c3, c4, c5, aJ, c6, c7, c8, I, aK, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, aL int64
	var du, dv, aM, dw, dx, aN, dy, J, aO, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, aP, dY, dZ, d0, K, aQ, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, aR, el, em, en int64
	var L, aS, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, aT, eE, eF, eG, eH, eI, aU, aV, eJ, eK, aW, eL, eM, eN int64
	var aX, aY, N, O, eO, eP, eQ, eR, aZ int64
	var a0, a1, n, eS, a2, a3, eT, d, eU, eV, eW, eX, eY, eZ, y, e0 float64
	var z, g, e1, e2, e3, e4, k, e5, a4, P, a5, e6, e7, e8, e9, fa float64
	var fb, fc, fd float64
	a6 = m.G0
	b = a6 - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a7-(b+1408)) < 131073 {
		goto h
	}
	Fn8678(m, b+1408)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
h:
	c = 0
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
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ax+-1) {
		goto u
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto i
	}
e:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	m.G0 = b + 3456
	return
a:
	return
v:
	Fn10017(m, 42, 440040)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 440040)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 440040)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ck
	Fn10157(m, b+1168, b+1104, 3152, 4370496)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = l
	n = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = n
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ay
	eS = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = eS
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cn
	Fn9878(m, b+1152, b+1088, b+1072)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(az+-1) {
		goto x
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto l
	}
f:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(f)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aB
	d = *(*float64)(unsafe.Add(a, uint32(f)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = d
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB != 1 {
		goto y
	}
	A = base.I32_wrap_i64(i)
	if A == 72 {
		goto z
	}
	if A == 81 {
		goto A
	}
	if A != 0 {
		goto B
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if ax == 0 {
		goto e
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ci
	a9 = Fn10003(m, b+1120)
	a = m.M
	if a9 == 0 {
		goto e
	}
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(l1)
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cr
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aA
	eT = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eT
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cs
	Fn9878(m, b+1312, b+1040, b+1024)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cw
	Fn10157(m, b+1296, b+1008, 130592, 4370568)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cA
	Fn10157(m, b+1264, b+992, 3152, 4370640)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cD
	Fn9876(m, b+1168, b+976, b+960, b+944, b+928)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto f
x:
	if az == 0 {
		goto f
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cp
	bc = Fn10003(m, b+1056)
	a = m.M
	if bc == 0 {
		goto f
	}
	goto l
b:
	eC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eD
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(f)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aT
	fc = *(*float64)(unsafe.Add(a, uint32(f)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = fc
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eE
	Fn9878(m, b+1360, b+160, b+144)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eI
	Fn10157(m, b+1168, b+128, 130592, 4370712)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn9905(m, b+1168, b+112, b+96)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fd = *(*float64)(unsafe.Add(a, uint32(f)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = fd
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(f)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aW
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	Fn9878(m, b+1168, b+80, b+64)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	Fn10157(m, b+1168, b+48, 487976, 4370784)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = N
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	Fn9870(m, b+1168, b+32, b+16, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto e
y:
	if base.I32_wrap_i64(i) == 0 {
		goto w
	}
	if i != 7 {
		goto C
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(e9) == 0 {
		goto v
	}
C:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eg
	Fn9074(m, b+1232, b+912)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ek
	Fn9290(m, b+1216, b+896, b+880)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if base.I32_wrap_i64(l) != 72 {
		goto D
	}
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aR
	b1 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n))))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(b1)
	L = aR
E:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if base.I32_wrap_i64(aS) == 4 {
		goto F
	}
	if L&4294967295 != 4 {
		goto G
	}
F:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = er
	Fn9070(m, b+1184, 1, b+816, b+800)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
H:
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eB
	Fn9292(m, b+1248, b+784, b+768, b+752)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	r = b + 1248
	goto b
B:
	if i == 0 {
		goto j
	}
	if i != 7 {
		goto I
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(e6) == 0 {
		goto j
	}
I:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dT
	Fn9074(m, b+1248, b+336)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dX
	Fn9290(m, b+1232, b+320, b+304)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if base.I32_wrap_i64(l) != 72 {
		goto J
	}
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aP
	bT = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n))))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(bT)
	K = aP
K:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_wrap_i64(aQ) == 4 {
		goto L
	}
	if K&4294967295 != 4 {
		goto M
	}
L:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d4
	Fn9070(m, b+1200, 1, b+240, b+224)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
N:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	Fn9292(m, b+1344, b+208, b+192, b+176)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	r = b + 1344
	goto b
A:
	W = base.F64_gt(d, float64(-1)) & base.F64_lt(d, float64(4.294967296e+09))
	if W != 1 {
		goto O
	}
	s = base.I32_trunc_sat_f64_u(d)
P:
	eZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = e + base.I32_trunc_sat_f64_u(eZ)
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if Y != -1 {
		af = Y
		goto Q
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ds
	Z = b + 736
	y = float64(0)
	by = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = *(*float64)(unsafe.Add(a, uint32(Z)))
	u = aa + base.I32_trunc_sat_f64_u(e0)
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aa+(bz-v)+-4)))
	if w < by {
		g = y
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if -1 < ab {
		F = ab
		goto n
	}
	dt = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	o = base.I32_wrap_i64(dt)
	if 83 <= o {
		goto R
	}
	p = 1
g:
	D = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if -1 < D {
		goto S
	}
	if w < v {
		g = y
		goto c
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(w-v), base.F64_convert_i32_u(p)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto o
	}
	E = base.I32_trunc_sat_f64_s(z)
T:
	if E < 0 {
		g = y
		goto c
	}
	F = E
n:
	g = base.F64_convert_i32_u(F)
c:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto p
	}
	ae = base.I32_trunc_sat_f64_s(g)
U:
	af = ae
Q:
	if uint32(af) <= uint32(s) {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+bC+s)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bD)
V:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dv
	if base.I32_wrap_i64(l) != 72 {
		goto W
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aM
	bE = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n))))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bE)
	J = aM
X:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if base.I32_wrap_i64(aO) == 4 {
		goto q
	}
	if J&4294967295 == 4 {
		goto q
	}
	if aO == 1 {
		ag = b + 1312
		goto Y
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dA
	Fn9067(m, b+1168, b+704)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ag = b + 1168
Y:
	e1 = *(*float64)(unsafe.Add(a, uint32(ag)))
	if J == 1 {
		ah = b + 1296
		goto Z
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dC
	Fn9067(m, b+1136, b+688)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ah = b + 1136
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	e2 = *(*float64)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_sub(e1, e2)
aa:
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	k = e3
ab:
	if W == 0 {
		goto ac
	}
	x = base.I32_trunc_sat_f64_u(d)
ad:
	if base.F64_ne(d, base.F64_convert_i32_u(x)) != 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if aj != -1 {
		aq = aj
		goto ae
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dN
	G = b + 624
	bL = 0
	bM = m.G0
	q = bM - 16
	m.G0 = q
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	e5 = *(*float64)(unsafe.Add(a, uint32(G)))
	al = ak + base.I32_trunc_sat_f64_u(e5)
	bN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(bN-bO+ak)))
	if bP&2147483647 == 2147483646 {
		ap = bL
		goto af
	}
	dO = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dP
	am = Fn9061(m, q)
	a = m.M
	an = 0
	if an < am {
		goto ag
	}
	ao = an
ah:
	ap = ao
af:
	m.G0 = q + 16
	aq = ap
ae:
	if uint32(aq) <= uint32(x) {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aj:
	*(*uint8)(unsafe.Add(a, uint32(e+bQ+x)+4)) = uint8(as)
r:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dR
	r = b + 1344
	goto b
z:
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	h = base.I32_trunc_sat_f64_u(d)
ak:
	B = base.I32_trunc_sat_f64_u(eU)
	if 2147483646 < uint32(h) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto t
	}
	C = e + B
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bi) <= uint32(h) {
		goto al
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(h) < uint32(bj) {
		goto am
	}
al:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aC
d:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cK
	if base.I32_wrap_i64(l) != 72 {
		goto an
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	bl = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n))))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bl)
	H = aE
ao:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if base.I32_wrap_i64(aG) == 4 {
		goto ap
	}
	if H&4294967295 != 4 {
		goto aq
	}
ap:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cR
	Fn9070(m, b+1280, 1, b+384, b+368)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
ar:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	Fn10112(m, B, h, b+352)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cZ
as:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dq
	r = b + 1344
	goto b
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto at
	}
	Q = 0
au:
	h = Q
	goto ak
at:
	Q = -1
	goto au
t:
	if i == 0 {
		goto k
	}
	if i != 7 {
		goto av
	}
	if B == 0 {
		goto k
	}
av:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c1
	Fn9074(m, b+1168, b+608)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aI
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	Fn9290(m, b+1168, b+592, b+576)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c5
	if base.I32_wrap_i64(l) != 72 {
		goto aw
	}
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aJ
	bs = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n))))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bs)
	I = aJ
ax:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if base.I32_wrap_i64(aK) == 4 {
		goto ay
	}
	if I&4294967295 != 4 {
		goto az
	}
ay:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dc
	Fn9070(m, b+1168, 1, b+512, b+496)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = de
aA:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	Fn9292(m, b+1328, b+480, b+464, b+448)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto as
am:
	bk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bk+h<<3)))
	if j == 0 {
		aD = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aD
		*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		R = b + 1168
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
an:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cM
	Fn9872(m, b+1168, b+432)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aF
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cN
	H = aF
	goto ao
aq:
	if aG == 1 {
		S = b + 1312
		goto aB
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	Fn9067(m, b+1168, b+416)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	S = b + 1168
aB:
	eV = *(*float64)(unsafe.Add(a, uint32(S)))
	if H == 1 {
		T = b + 1296
		goto aC
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cV
	Fn9067(m, b+1136, b+400)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	T = b + 1136
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	eW = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_sub(eV, eW)
	goto ar
aw:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c7
	Fn9872(m, b+1280, b+560)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	I = c8
	goto ax
az:
	if aK == 1 {
		U = b + 1296
		goto aD
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dg
	Fn9067(m, b+1168, b+544)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	U = b + 1168
aD:
	eX = *(*float64)(unsafe.Add(a, uint32(U)))
	if I == 1 {
		V = b + 1280
		goto aE
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = di
	Fn9067(m, b+1136, b+528)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	V = b + 1136
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	eY = *(*float64)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_sub(eX, eY)
	goto aA
O:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aF
	}
	X = 0
aG:
	s = X
	goto P
aF:
	X = -1
	goto aG
m:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aL
	goto V
R:
	if !(85 <= uint32(o)) {
		p = 2
		goto g
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto g
	}
	if o == 90 {
		goto aH
	}
	ac = 8
aI:
	if o == 89 {
		goto aJ
	}
	ad = ac
aK:
	p = ad
	goto g
aH:
	ac = 4
	goto aI
aJ:
	ad = 2
	goto aK
o:
	bA = Fn10005(m, z)
	a = m.M
	E = bA
	goto T
S:
	if D*p+v <= w {
		F = D
		goto n
	}
	g = y
	goto c
p:
	bB = Fn10005(m, g)
	a = m.M
	ae = bB
	goto U
W:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dx
	Fn9872(m, b+1168, b+720)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aN
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dy
	J = aN
	goto X
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bJ != 1 {
		goto aM
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dJ
aN:
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	k = e4
	goto ab
q:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dG
	Fn9070(m, b+1280, 1, b+672, b+656)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if dH != 1 {
		goto aL
	}
	goto aa
aM:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dL
	Fn9062(m, b+1168, b+640)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto aN
ac:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aO
	}
	ai = 0
aP:
	x = ai
	goto ad
aO:
	ai = -1
	goto aP
ag:
	ao = am
	goto ah
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ar = 0
		goto aQ
	}
	a4 = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a4)), k)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aR
	}
	a5 = P
aS:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
aQ:
	as = ar
	goto aj
aR:
	a5 = base.F64_add(P, a4)
	goto aS
J:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dZ
	Fn9872(m, b+1216, b+288)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	K = d0
	goto K
M:
	if aQ == 1 {
		at = b + 1232
		goto aT
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d6
	Fn9067(m, b+1168, b+272)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = b + 1168
aT:
	e7 = *(*float64)(unsafe.Add(a, uint32(at)))
	if K == 1 {
		au = b + 1216
		goto aU
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d8
	Fn9067(m, b+1136, b+256)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	au = b + 1136
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	e8 = *(*float64)(unsafe.Add(a, uint32(au)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_sub(e7, e8)
	goto N
D:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = em
	Fn9872(m, b+1200, b+864)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	L = en
	goto E
G:
	if aS == 1 {
		av = b + 1216
		goto aV
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = et
	Fn9067(m, b+1168, b+848)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	av = b + 1168
aV:
	fa = *(*float64)(unsafe.Add(a, uint32(av)))
	if L == 1 {
		aw = b + 1200
		goto aW
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ev
	Fn9067(m, b+1136, b+832)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aw = b + 1136
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	fb = *(*float64)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_sub(fa, fb)
	goto H
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, bB, b, ap, l, X, Y, Z, aq, bC, bD, ar, e, f, F, bE int32
	var G, n, aa, bF, as, at, au, bG, bH, bI, av, H, bJ, I, ab, bK int32
	var aw, ax, ay, bL, az, y, aA, bM, bN, z, q, aB, bO, bP, r, bQ int32
	var bR, aC, aD, bS, bT, aE, ac, ad, A, aF, bU, bV, aG, bW, aH, bX int32
	var aI, aJ, j, k, i, h, aK, aL, J, bY, K, ae, bZ, aM, aN, aO int32
	var b0, B, L, b1, p, aP, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, u, t, s, g, aQ, N, cf, O, af, cg, aR, aS, aT int32
	var ch, aU, P, ci, Q, ag, cj, aV, aW, aX, ck, aY, R, cl, S, ah int32
	var cm, aZ, a0, a1, cn, co, cp, cq, a2, a3, ai, a4, a5, cr, aj, cs int32
	var ct, cu, cv, cw int32
	var a6, d, c, o, cx, cy, cz, cA, cB, cC, cD, a7, a8, T, a9, ba int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, U, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, bb, cX, cY, cZ, c0, c1, c2, c3, c4, bc, bd, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, be, dn, do, bf, bg, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var bh, bi, bj, bk, bl, C, ak, bm, bn, bo, bp, bq, V, al, br, bs int64
	var dz, dA, dB, dC, v, w, dD, dE, dF, dG, dH, dI, dJ, bt, bu, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, bv, bw, W, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, am, bx, an, ao, by, ef, eg, eh, ei, bz, bA, D float64
	var E, ej, ek, el, em, en, eo, ep float64
	_, _, _, _ = bR, bT, bU, cd
	x = 0
	a6 = 0
	bB = m.G0
	b = bB - 3168
	m.G0 = b
	ap = -1
	d = a6
	c = a6
	l = x
	X = x
	Y = x
	Z = x
	aq = x
w:
	if ap == 1 {
		j = l
		k = X
		i = Y
		h = Z
		aK = aq
		goto i
	}
	if 33030144 <= uint32(b+1040) {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bC-(b+1040)) < 131073 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = Z
	Fn8678(m, b+1040)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = o
	ar = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	eb = *(*float64)(unsafe.Add(a, uint32(f)+120))
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = eb
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cz
	ec = *(*float64)(unsafe.Add(a, uint32(l3)))
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cA == 7 {
		goto x
	}
	F = ar
y:
	if F == 0 {
		G = ar
		goto z
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e+F)+6)))
	G = bE
z:
	n = b + 1032
	if G == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+G<<2&28)+uint32(_consts[13])))
	if int32(uint32(aa)>>16) != G {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e+F)+12))
	as = e + bF
	at = aa & 65535
	au = at << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cB
	ed = *(*float64)(unsafe.Add(a, uint32(as+au+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ed
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	Fn10157(m, b+976, b+616, 466240, 4220808)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a9
	ba = 4691793961725984768
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cJ
	Fn9933(m, b+864, b+600, b+584, b+568, b+552, b+536)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	av = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l3)))
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cK == 7 {
		goto B
	}
	H = av
C:
	if H == 0 {
		I = av
		goto D
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+H)+6)))
	I = bJ
D:
	if I == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+I<<2&28)+uint32(_consts[14])))
	if int32(uint32(ab)>>16) != I {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+H)+12))
	aw = e + bK
	ax = ab & 65535
	ay = ax << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	az = aw + ay + ab&65528 + 8
	U = cL
E:
	am = *(*float64)(unsafe.Add(a, uint32(az)))
	bx = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	an = *(*float64)(unsafe.Add(a, uint32(f)+328))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+336)))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = base.I64_extend_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = U
	if U != 1 {
		goto F
	}
	if y != 1 {
		goto c
	}
	if base.F64_ne(am, an) != 0 {
		goto c
	}
	r = l
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 0 {
		goto G
	}
	bc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bc
	bd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c6
	Fn10004(m, l0, b+376, b+360)
	a = m.M
e:
	m.G0 = b + 3168
	return
H:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	goto e
a:
	cq = int32(m.ExcTag)
	d6 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cq == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
m:
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(s)+352)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dD
	ej = *(*float64)(unsafe.Add(a, uint32(s)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ej
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dF
	aQ = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l3)))
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dG == 7 {
		goto K
	}
	N = aQ
L:
	if N == 0 {
		O = aQ
		goto M
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(g+N)+6)))
	O = cf
M:
	if O == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+O<<2&28)+uint32(_consts[15])))
	if int32(uint32(af)>>16) != O {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g+N)+12))
	aR = g + cg
	aS = af & 65535
	aT = aS << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dH
	el = *(*float64)(unsafe.Add(a, uint32(aR+aT+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = el
N:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bt
	aU = 0
	em = *(*float64)(unsafe.Add(a, uint32(l3)))
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dK == 7 {
		goto O
	}
	P = aU
P:
	if P == 0 {
		Q = aU
		goto Q
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(g+P)+6)))
	Q = ci
Q:
	if Q == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g+Q<<2&28)+uint32(_consts[16])))
	if int32(uint32(ag)>>16) != Q {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g+P)+12))
	aV = g + cj
	aW = ag & 65535
	aX = aW << 3
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dL
	en = *(*float64)(unsafe.Add(a, uint32(aV+aX+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = en
R:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dP
	aY = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l3)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dQ == 7 {
		goto S
	}
	R = aY
T:
	if R == 0 {
		S = aY
		goto U
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(g+R)+6)))
	S = cl
U:
	if S == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g+S<<2&28)+uint32(_consts[17])))
	if int32(uint32(ah)>>16) != S {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g+R)+12))
	aZ = g + cm
	a0 = ah & 65535
	a1 = a0 << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dR
	ep = *(*float64)(unsafe.Add(a, uint32(aZ+a1+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ep
V:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bw
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = g
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	Fn9924(m, b+928, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cp == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = g
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d5
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto e
i:
	if aK != 0 {
		goto W
	}
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*int64)(unsafe.Add(a, uint32(k))) = c8
	ef = *(*float64)(unsafe.Add(a, uint32(i)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ef
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = da
	aL = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l3)))
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if db == 7 {
		goto X
	}
	J = aL
Y:
	if J == 0 {
		K = aL
		goto Z
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(h+J)+6)))
	K = bY
Z:
	if K == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+K<<2&28)+uint32(_consts[18])))
	if int32(uint32(ae)>>16) != K {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h+J)+12))
	aM = h + bZ
	aN = ae & 65535
	aO = aN << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dc
	eh = *(*float64)(unsafe.Add(a, uint32(aM+aO+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = eh
aa:
	df = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = di
	B = b + 800
	L = b + 296
	b1 = m.G0
	p = b1 - 48
	m.G0 = p
	aP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aP == 6 {
		goto ab
	}
	if aP != 33 {
		goto ac
	}
	dj = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dk
	Fn8721(m, p+32, p+16)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p))) = dm
	Fn8779(m, B, p)
	a = m.M
r:
	m.G0 = p + 48
	be = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(be+-1) {
		goto ad
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto f
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	Fn9120(m, b+784, 8)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = du
	Fn10157(m, b+960, b+264, 376, 4221024)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	dv = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dy
	Fn9306(m, b+768, b+248, b+232)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bh = *(*int64)(unsafe.Add(a, uint32(j)))
	bi = bh + -1
	if 3 < uint64(bi) {
		goto g
	}
	switch base.I32_wrap_i64(bi) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto af
	}
	bj = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(bj) {
		goto ag
	}
	bk = bj
ah:
	C = d
	ak = bk
s:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	E = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	bn = bm + -1
	if 3 < uint64(bn) {
		goto h
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ai
	}
	bo = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(bo) {
		goto aj
	}
	bp = bo
ak:
	V = c
	al = bp
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	br = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	dz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	Fn9895(m, b+752, b+216, b+200, b+184, 2, b+736)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dC
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ce + -1
	v = C
	w = V
	u = j
	t = k
	s = i
	g = h
	goto m
x:
	F = base.I32_trunc_sat_f64_u(ec)
	goto y
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cD
	Fn9162(m, b+912, b+632, 149184, 4220736)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto A
B:
	H = base.I32_trunc_sat_f64_u(ee)
	goto C
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cN
	Fn9162(m, b+848, b+520, 468544, 4220880)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	az = b + 848
	U = cO
	goto E
d:
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if c7&4294967167 != 67 {
		v = d
		w = c
		u = q
		t = n
		s = f
		g = e
		goto m
	}
	bR = 0
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	aD = aC + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aD
	bS = *(*int32)(unsafe.Add(a, _consts[20]))
	if aC < bS {
		aH = aD
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	bT = 0
	aE = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	if aE <= ac {
		aF = ac
		goto al
	}
	ad = ac
am:
	if ad != 0 {
		goto an
	}
	A = 8
ao:
	if A < aE {
		ad = A
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = A
	aF = A
al:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[21]))
	aG = Fn8674(m, bV, aF*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = aG
	if aG != 0 {
		goto ap
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	ao = *(*float64)(unsafe.Add(a, uint32(f)+328))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ao
	q = b + 1016
	by = *(*float64)(unsafe.Add(a, uint32(l4)))
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bb != 1 {
		goto aq
	}
	if z != 1 {
		goto d
	}
	if base.F64_ne(by, ao) != 0 {
		goto d
	}
	r = q
	goto b
F:
	aA = base.I32_wrap_i64(U)
	if aA&-129 != 67 {
		goto ar
	}
	if y&127 == 67 {
		goto as
	}
ar:
	if aA != y {
		goto c
	}
	if y != 4 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cS
	bM = Fn10146(m, b+504, b+488)
	a = m.M
	if bM != 0 {
		goto c
	}
	r = l
	goto b
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cW
	bN = Fn10130(m, b+472, b+456)
	a = m.M
	if bN != 0 {
		r = l
		goto b
	}
	goto c
at:
	if base.I32_trunc_sat_f64_u(am) != base.I32_trunc_sat_f64_u(an) {
		goto c
	}
	r = l
	goto b
aq:
	aB = base.I32_wrap_i64(bb)
	if aB&-129 != 67 {
		goto au
	}
	if z&127 == 67 {
		goto av
	}
au:
	if aB != z {
		goto d
	}
	if z != 4 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c0
	bO = Fn10146(m, b+440, b+424)
	a = m.M
	if bO != 0 {
		goto d
	}
	r = q
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = e
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	bP = Fn10130(m, b+408, b+392)
	a = m.M
	if bP == 0 {
		goto d
	}
	r = q
	goto b
aw:
	if base.I32_trunc_sat_f64_u(by) == base.I32_trunc_sat_f64_u(ao) {
		r = q
		goto b
	}
	goto d
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
u:
	bX = *(*int32)(unsafe.Add(a, _consts[21]))
	aI = bX + aH*164 + -164
	aJ = b + 652
	if aJ == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	j = q
	k = n
	i = f
	h = e
	aK = 0
	goto i
ap:
	bW = *(*int32)(unsafe.Add(a, _consts[19]))
	aH = bW
	goto u
an:
	A = ad << 1
	goto ao
ax:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = b8 + -1
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 == b7 {
		goto ay
	}
	bf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dq
	Fn10004(m, l0, b+344, b+328)
	a = m.M
	goto e
X:
	J = base.I32_trunc_sat_f64_u(eg)
	goto Y
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = de
	Fn9162(m, b+816, b+312, 149184, 4220952)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	ei = *(*float64)(unsafe.Add(a, uint32(L)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+base.I32_trunc_sat_f64_u(ei))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(int32(uint32(b4)>>4) & 1)
	goto r
ac:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	goto r
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	Fn10017(m, 42, 243456)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if be == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	dn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = do
	b5 = Fn10003(m, b+280)
	a = m.M
	if b5 != 0 {
		goto ae
	}
	goto f
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
g:
	C = d
	ak = bh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto s
af:
	if base.F64_ge(D, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto g
	}
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	bl = Fn9997(m, D)
	a = m.M
	C = bl
	ak = bl
	goto s
ag:
	bk = 9221120237041090560
	goto ah
h:
	V = c
	al = bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto t
ai:
	if base.F64_ge(E, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto h
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = h
	bq = Fn9997(m, E)
	a = m.M
	V = bq
	al = bq
	goto t
aj:
	bp = 9221120237041090560
	goto ak
K:
	N = base.I32_trunc_sat_f64_u(ek)
	goto L
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = g
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dJ
	Fn9162(m, b+704, b+168, 131160, 4221096)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto N
O:
	P = base.I32_trunc_sat_f64_u(em)
	goto P
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = g
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dN
	Fn9162(m, b+688, b+152, 468544, 4221168)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto R
S:
	R = base.I32_trunc_sat_f64_u(eo)
	goto T
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = g
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	Fn9162(m, b+672, b+136, 149184, 4221240)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto V
I:
	a2 = int32(d6)
	m.G0 = b
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = b + 652
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if a5 == 0 {
		goto v
	}
	if a4 == 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cr == a4 {
		goto aB
	}
	aj = 0
aC:
	if aj != 0 {
		cs = *(*int32)(unsafe.Add(a, uint32(b)+3164))
		ct = *(*int32)(unsafe.Add(a, uint32(b)+3160))
		cu = *(*int32)(unsafe.Add(a, uint32(b)+3156))
		cv = *(*int32)(unsafe.Add(a, uint32(b)+3152))
		d7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
		d8 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
		ap = aj
		d = d7
		c = d8
		l = cv
		X = cu
		Y = ct
		Z = cs
		aq = a3
		goto w
	}
	Fn66(m, ai, a3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aj = a5
	goto aC
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bi, b, bj, bk, e, az, bl, bm, aA, h, aB, bn, bo, i, bp, aC int32
	var j, aD, bq, br, k, bs, aE, l, aF, bt, bu, n, bv, aG, o, aH int32
	var bw, bx, p, by, aI, q, aJ, bz, bA, r, bB, aK, s, aL, bC, bD int32
	var t, aM, bE, bF, c, u, aN, bG, bH, v, bI, w, aO, bJ, bK, x int32
	var bL, y, aP, bM, bN, z, bO, A, aQ, bP, bQ, B, bR, C, aR, bS int32
	var bT, D, bU, E, aS, bV, bW, F, bX, G, aT, bY, bZ, H, b0, I int32
	var aU, b1, b2, d, J, b3, K, aV, b4, b5, L, b6 int32
	var N, aW, aX, b7, b8, b9, ca, cb, cc, cd, ce, aY, cf, cg, ch, ci int64
	var cj, ck, cl, cm, aZ, cn, co, cp, cq, cr, cs, ct, cu, a0, cv, cw int64
	var cx, cy, cz, cA, cB, cC, a1, cD, cE, cF, cG, cH, cI, cJ, cK, a2 int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, a3, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, T, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var U, df, dg, dh, di, dj, dk, dl, dm, dn, do, V, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, W, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, X, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Y, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, Z, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, aa, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq int64
	var ab, ac, a4, f, a5, ad, a6, O, a7, ae, a8, P, a9, af, ba, Q float64
	var bb, ag, bc, R, bd, ah, be, S, bf, bg, er, ai, bh, aj, ak, al float64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, g float64
	bi = m.G0
	b = bi - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+1168)) < 131073 {
		goto t
	}
	Fn8678(m, b+1168)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
t:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	e = base.I32_wrap_i64(aW)
	az = e & -129
	bl = base.B2i32(e == 6)
	ab = base.F64_convert_i32_u(base.B2i32(az == 67) | bl)
	if e == 6 {
		f = ab
		goto k
	}
	if e == 67 {
		f = ab
		goto k
	}
	if e == 195 {
		f = ab
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = bm + l1
	ac = *(*float64)(unsafe.Add(a, uint32(aA)+40))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ac
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aX != 1 {
		goto u
	}
	i = base.B2i32(h == 1) & base.F64_eq(a4, ac)
d:
	f = base.F64_convert_i32_s(i)
k:
	a5 = float64(0)
	if base.F64_gt(f, a5)|base.F64_lt(f, a5) != 0 {
		O = f
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = bp + l1
	ad = *(*float64)(unsafe.Add(a, uint32(aC)+24))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ad
	a6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aY != 1 {
		goto w
	}
	k = base.B2i32(j == 1) & base.F64_eq(a6, ad)
e:
	O = base.F64_convert_i32_s(k)
v:
	a7 = float64(0)
	if base.F64_gt(O, a7)|base.F64_lt(O, a7) != 0 {
		P = O
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = bs + l1
	ae = *(*float64)(unsafe.Add(a, uint32(aE)+56))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ae
	a8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aZ != 1 {
		goto y
	}
	n = base.B2i32(l == 1) & base.F64_eq(a8, ae)
f:
	P = base.F64_convert_i32_s(n)
x:
	a9 = float64(0)
	if base.F64_gt(P, a9)|base.F64_lt(P, a9) != 0 {
		Q = P
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = bv + l1
	af = *(*float64)(unsafe.Add(a, uint32(aG)+72))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = af
	ba = *(*float64)(unsafe.Add(a, uint32(l4)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a0 != 1 {
		goto A
	}
	p = base.B2i32(o == 1) & base.F64_eq(ba, af)
g:
	Q = base.F64_convert_i32_s(p)
z:
	bb = float64(0)
	if base.F64_gt(Q, bb)|base.F64_lt(Q, bb) != 0 {
		R = Q
		goto B
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = by + l1
	ag = *(*float64)(unsafe.Add(a, uint32(aI)+88))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ag
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a1 != 1 {
		goto C
	}
	r = base.B2i32(q == 1) & base.F64_eq(bc, ag)
h:
	R = base.F64_convert_i32_s(r)
B:
	bd = float64(0)
	if base.F64_gt(R, bd)|base.F64_lt(R, bd) != 0 {
		S = R
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = bB + l1
	ah = *(*float64)(unsafe.Add(a, uint32(aK)+248))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ah
	be = *(*float64)(unsafe.Add(a, uint32(l4)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a2 != 1 {
		goto E
	}
	t = base.B2i32(s == 1) & base.F64_eq(be, ah)
i:
	S = base.F64_convert_i32_s(t)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = S
	bf = float64(0)
	if base.F64_gt(S, bf)|base.F64_lt(S, bf) != 0 {
		goto F
	}
	bg = float64(0)
	if uint32(e&-5) < 3 {
		g = bg
		goto c
	}
	if az == 67 {
		g = bg
		goto c
	}
	er = *(*float64)(unsafe.Add(a, uint32(l4)))
	aM = base.B2i32(aW&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(er) != 0)
	if aM == 1 {
		goto G
	}
	g = base.F64_convert_i32_u(aM)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = g
F:
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 0 {
		goto H
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	Fn10004(m, l0, b+16, b)
	a = m.M
I:
	m.G0 = b + 3248
	return
a:
	return
u:
	aB = base.I32_wrap_i64(aX)
	if aB&-129 != 67 {
		goto J
	}
	if h&127 == 67 {
		b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b9
		ca = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ca
		bn = Fn10130(m, b+1088, b+1072)
		a = m.M
		i = bn
		goto d
	}
J:
	if aB != h {
		i = 0
		goto d
	}
	if h == 4 {
		cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cb
		cc = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cc
		cd = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ce
		bo = Fn10146(m, b+1120, b+1104)
		a = m.M
		i = base.B2i32(bo == 0)
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(a4) == base.I32_trunc_sat_f64_u(ac))
	goto d
w:
	aD = base.I32_wrap_i64(aY)
	if aD&-129 != 67 {
		goto K
	}
	if j&127 == 67 {
		cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ci
		bq = Fn10130(m, b+1024, b+1008)
		a = m.M
		k = bq
		goto e
	}
K:
	if aD != j {
		k = 0
		goto e
	}
	if j == 4 {
		cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
		ck = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
		cl = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cl
		cm = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cm
		br = Fn10146(m, b+1056, b+1040)
		a = m.M
		k = base.B2i32(br == 0)
		goto e
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(a6) == base.I32_trunc_sat_f64_u(ad))
	goto e
y:
	aF = base.I32_wrap_i64(aZ)
	if aF&-129 != 67 {
		goto L
	}
	if l&127 == 67 {
		cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = cn
		co = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = co
		cp = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+944)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+952)) = cq
		bt = Fn10130(m, b+960, b+944)
		a = m.M
		n = bt
		goto f
	}
L:
	if aF != l {
		n = 0
		goto f
	}
	if l == 4 {
		cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+992)) = cs
		ct = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+976)) = ct
		cu = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+984)) = cu
		bu = Fn10146(m, b+992, b+976)
		a = m.M
		n = base.B2i32(bu == 0)
		goto f
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(a8) == base.I32_trunc_sat_f64_u(ae))
	goto f
A:
	aH = base.I32_wrap_i64(a0)
	if aH&-129 != 67 {
		goto M
	}
	if o&127 == 67 {
		cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = cv
		cw = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
		cx = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = cx
		cy = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = cy
		bw = Fn10130(m, b+896, b+880)
		a = m.M
		p = bw
		goto g
	}
M:
	if aH != o {
		p = 0
		goto g
	}
	if o == 4 {
		cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = cz
		cA = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+928)) = cA
		cB = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = cB
		cC = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = cC
		bx = Fn10146(m, b+928, b+912)
		a = m.M
		p = base.B2i32(bx == 0)
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(ba) == base.I32_trunc_sat_f64_u(af))
	goto g
C:
	aJ = base.I32_wrap_i64(a1)
	if aJ&-129 != 67 {
		goto N
	}
	if q&127 == 67 {
		cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
		cE = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = cF
		cG = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = cG
		bz = Fn10130(m, b+832, b+816)
		a = m.M
		r = bz
		goto h
	}
N:
	if aJ != q {
		r = 0
		goto h
	}
	if q == 4 {
		cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+872)) = cH
		cI = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+864)) = cI
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = cJ
		cK = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = cK
		bA = Fn10146(m, b+864, b+848)
		a = m.M
		r = base.B2i32(bA == 0)
		goto h
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(bc) == base.I32_trunc_sat_f64_u(ag))
	goto h
E:
	aL = base.I32_wrap_i64(a2)
	if aL&-129 != 67 {
		goto O
	}
	if s&127 == 67 {
		cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = cL
		cM = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = cM
		cN = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+752)) = cN
		cO = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+760)) = cO
		bC = Fn10130(m, b+768, b+752)
		a = m.M
		t = bC
		goto i
	}
O:
	if aL != s {
		t = 0
		goto i
	}
	if s == 4 {
		cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = cS
		bD = Fn10146(m, b+800, b+784)
		a = m.M
		t = base.B2i32(bD == 0)
		goto i
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(be) == base.I32_trunc_sat_f64_u(ah))
	goto i
G:
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cU
	Fn10157(m, b+1136, b+736, 585904, 4525080)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	c = bF + l1
	ai = *(*float64)(unsafe.Add(a, uint32(c)+136))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ai
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if a3 != 1 {
		goto P
	}
	v = base.B2i32(u == 1) & base.F64_eq(bh, ai)
l:
	if v != 0 {
		d = v
		goto b
	}
Q:
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c4
	Fn10157(m, b+3232, b+656, 585904, 4525152)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	ak = *(*float64)(unsafe.Add(a, uint32(c)+152))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ak
	if T != 1 {
		goto R
	}
	x = base.B2i32(w == 1) & base.F64_eq(aj, ak)
m:
	if x != 0 {
		d = x
		goto b
	}
S:
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = de
	Fn10157(m, b+3232, b+576, 585904, 4525224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	am = *(*float64)(unsafe.Add(a, uint32(c)+168))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = am
	if U != 1 {
		goto T
	}
	z = base.B2i32(y == 1) & base.F64_eq(al, am)
n:
	if z != 0 {
		d = z
		goto b
	}
U:
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = do
	Fn10157(m, b+3232, b+496, 585904, 4525296)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	ao = *(*float64)(unsafe.Add(a, uint32(c)+104))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ao
	if V != 1 {
		goto V
	}
	B = base.B2i32(A == 1) & base.F64_eq(an, ao)
o:
	if B != 0 {
		d = B
		goto b
	}
W:
	dx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dy
	Fn10157(m, b+3232, b+416, 585904, 4525368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	aq = *(*float64)(unsafe.Add(a, uint32(c)+120))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = aq
	if W != 1 {
		goto X
	}
	D = base.B2i32(C == 1) & base.F64_eq(ap, aq)
p:
	if D != 0 {
		d = D
		goto b
	}
Y:
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dI
	Fn10157(m, b+3232, b+336, 585904, 4525440)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	as = *(*float64)(unsafe.Add(a, uint32(c)+264))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = as
	if X != 1 {
		goto Z
	}
	F = base.B2i32(E == 1) & base.F64_eq(ar, as)
q:
	if F != 0 {
		d = F
		goto b
	}
aa:
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dS
	Fn10157(m, b+3232, b+256, 585904, 4525512)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	au = *(*float64)(unsafe.Add(a, uint32(c)+280))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = au
	if Y != 1 {
		goto ab
	}
	H = base.B2i32(G == 1) & base.F64_eq(at, au)
r:
	if H != 0 {
		d = H
		goto b
	}
ac:
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d2
	Fn10157(m, b+3232, b+176, 585904, 4525584)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	aw = *(*float64)(unsafe.Add(a, uint32(c)+296))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = aw
	if Z != 1 {
		goto ad
	}
	J = base.B2i32(I == 1) & base.F64_eq(av, aw)
s:
	if J != 0 {
		g = base.F64_convert_i32_s(J)
		goto c
	}
ae:
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ec
	Fn10157(m, b+3232, b+96, 585904, 4525656)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	ay = *(*float64)(unsafe.Add(a, uint32(c)+312))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ay
	if aa != 1 {
		goto af
	}
	L = base.B2i32(K == 1) & base.F64_eq(ax, ay)
j:
	g = base.F64_convert_i32_s(L)
	goto c
ag:
	J = base.B2i32(base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(aw))
	goto s
b:
	g = base.F64_convert_i32_s(d)
	goto c
P:
	aN = base.I32_wrap_i64(a3)
	if aN&-129 != 67 {
		goto ah
	}
	if u&127 == 67 {
		cV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = cV
		cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = cW
		cX = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = cX
		cY = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = cY
		bG = Fn10130(m, b+688, b+672)
		a = m.M
		v = bG
		goto l
	}
ah:
	if aN != u {
		goto Q
	}
	if u == 4 {
		cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = cZ
		c0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = c0
		c1 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+704)) = c1
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+712)) = c2
		bH = Fn10146(m, b+720, b+704)
		a = m.M
		v = base.B2i32(bH == 0)
		goto l
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(bh) == base.I32_trunc_sat_f64_u(ai))
	goto l
R:
	aO = base.I32_wrap_i64(T)
	if aO&-129 != 67 {
		goto ai
	}
	if w&127 == 67 {
		c5 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = c5
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = c7
		c8 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = c8
		bJ = Fn10130(m, b+608, b+592)
		a = m.M
		x = bJ
		goto m
	}
ai:
	if aO != w {
		goto S
	}
	if w == 4 {
		c9 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = c9
		da = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = da
		db = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = db
		dc = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
		bK = Fn10146(m, b+640, b+624)
		a = m.M
		x = base.B2i32(bK == 0)
		goto m
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(ak))
	goto m
T:
	aP = base.I32_wrap_i64(U)
	if aP&-129 != 67 {
		goto aj
	}
	if y&127 == 67 {
		df = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+536)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+528)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = dh
		di = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = di
		bM = Fn10130(m, b+528, b+512)
		a = m.M
		z = bM
		goto n
	}
aj:
	if aP != y {
		goto U
	}
	if y == 4 {
		dj = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = dj
		dk = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = dl
		dm = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = dm
		bN = Fn10146(m, b+560, b+544)
		a = m.M
		z = base.B2i32(bN == 0)
		goto n
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(al) == base.I32_trunc_sat_f64_u(am))
	goto n
V:
	aQ = base.I32_wrap_i64(V)
	if aQ&-129 != 67 {
		goto ak
	}
	if A&127 == 67 {
		dp = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = dp
		dq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = ds
		bP = Fn10130(m, b+448, b+432)
		a = m.M
		B = bP
		goto o
	}
ak:
	if aQ != A {
		goto W
	}
	if A == 4 {
		dt = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = dw
		bQ = Fn10146(m, b+480, b+464)
		a = m.M
		B = base.B2i32(bQ == 0)
		goto o
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(an) == base.I32_trunc_sat_f64_u(ao))
	goto o
X:
	aR = base.I32_wrap_i64(W)
	if aR&-129 != 67 {
		goto al
	}
	if C&127 == 67 {
		dz = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = dC
		bS = Fn10130(m, b+368, b+352)
		a = m.M
		D = bS
		goto p
	}
al:
	if aR != C {
		goto Y
	}
	if C == 4 {
		dD = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = dD
		dE = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = dE
		dF = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = dF
		dG = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = dG
		bT = Fn10146(m, b+400, b+384)
		a = m.M
		D = base.B2i32(bT == 0)
		goto p
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(ap) == base.I32_trunc_sat_f64_u(aq))
	goto p
Z:
	aS = base.I32_wrap_i64(X)
	if aS&-129 != 67 {
		goto am
	}
	if E&127 == 67 {
		dJ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = dJ
		dK = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
		dL = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = dL
		dM = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = dM
		bV = Fn10130(m, b+288, b+272)
		a = m.M
		F = bV
		goto q
	}
am:
	if aS != E {
		goto aa
	}
	if E == 4 {
		dN = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = dN
		dO = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = dO
		dP = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = dQ
		bW = Fn10146(m, b+320, b+304)
		a = m.M
		F = base.B2i32(bW == 0)
		goto q
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(as))
	goto q
ab:
	aT = base.I32_wrap_i64(Y)
	if aT&-129 != 67 {
		goto an
	}
	if G&127 == 67 {
		dT = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
		bY = Fn10130(m, b+208, b+192)
		a = m.M
		H = bY
		goto r
	}
an:
	if aT != G {
		goto ac
	}
	if G == 4 {
		dX = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = dX
		dY = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
		d0 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = d0
		bZ = Fn10146(m, b+240, b+224)
		a = m.M
		H = base.B2i32(bZ == 0)
		goto r
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(at) == base.I32_trunc_sat_f64_u(au))
	goto r
ad:
	aU = base.I32_wrap_i64(Z)
	if aU&-129 != 67 {
		goto ao
	}
	if I&127 == 67 {
		d3 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = d4
		d5 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
		d6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = d6
		b1 = Fn10130(m, b+128, b+112)
		a = m.M
		J = b1
		goto s
	}
ao:
	if aU != I {
		goto ae
	}
	if I != 4 {
		goto ag
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ea
	b2 = Fn10146(m, b+160, b+144)
	a = m.M
	J = base.B2i32(b2 == 0)
	goto s
af:
	aV = base.I32_wrap_i64(aa)
	if aV&-129 != 67 {
		goto ap
	}
	if K&127 == 67 {
		ed = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ed
		ee = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ee
		ef = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
		eg = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = eg
		b4 = Fn10130(m, b+48, b+32)
		a = m.M
		L = b4
		goto j
	}
ap:
	if aV != K {
		L = 0
		goto j
	}
	if K == 4 {
		eh = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = eh
		ei = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = ei
		ej = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
		ek = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
		b5 = Fn10146(m, b+80, b+64)
		a = m.M
		L = base.B2i32(b5 == 0)
		goto j
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(ax) == base.I32_trunc_sat_f64_u(ay))
	goto j
H:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	goto I
}
func Fn3970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, e, ai, d, aj, g, f, ak, n, h, al, o, am int32
	var an, ao, p, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, q, r int32
	var bm, s, t, bn, bo, bp, bq, br, bs, bt int32
	var c, u, bu, bv, bw, v, w, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, x, bN, bO, bP, y, bQ, bR, bS, bT int64
	var bU, z, bV, bW, bX, bY, bZ, A, b0, b1, b2, b3, b4, B, b5, b6 int64
	var b7, b8, b9, C, ca, cb, cc, cd, ce, D, cf, cg, ch, ci, cj, E int64
	var ck, cl, cm, cn, co, F, cp, cq, cr, cs, ct, G, cu, cv, cw, cx int64
	var cy, H, cz, cA, cB, cC, cD, I, cE, cF, cG, cH, cI, J, cJ, cK int64
	var cL, cM, cN, K, cO, cP, cQ, cR, cS, L, cT, cU, cV, cW, cX, N int64
	var cY, cZ, c0, c1, c2, O, c3, c4, c5, c6, c7, P, c8, c9, da, db int64
	var dc, Q, dd, de, df, dg, dh, R, di, dj, dk, dl, dm, S, dn, do int64
	var dp, dq, dr, T, ds, dt, du, dv, dw, U, dx, dy, dz, dA, dB, V int64
	var dC, dD, dE, dF, dG, W, dH, dI, dJ, dK, dL, X, dM, dN, dO, dP int64
	var dQ, Y, dR, dS, dT, Z, i, dU, aa, j, dV, ab, ac, dW, dX, k int64
	var dY, dZ, d0, l, d1, d2, d3, ad, ae int64
	var d4, d5, d6, d7, d8, d9, ea, eb float64
	af = m.G0
	b = af - 3744
	m.G0 = b
	if 33030144 <= uint32(b+1696) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+1696)) < 131073 {
		goto b
	}
	Fn8678(m, b+1696)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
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
	e = Fn10114(m, l1, 5)
	a = m.M
	ai = 0
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	aj = Fn10113(m, d+2994, ai)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + g
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(aj)
	Fn10056(m, e)
	a = m.M
	n = 2
	Fn9120(m, b+1664, n)
	a = m.M
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	h = g + base.I32_trunc_sat_f64_u(d4)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(al)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if o != 0 {
		goto d
	}
	am = Fn10115(m, 444016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(am)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bw
	Fn9394(m, b+1680, b+1104, 2261688, b+1088)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = w
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = v
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bA
	Fn9304(m, b+1680, b+1072, b+1056, b+1040)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bC
	p = 0
	ap = Fn10113(m, d+3010, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq == p {
		goto f
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bG
	Fn9166(m, b+1152, b+1024, 97912, b+1008, 3798816, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bI
	as = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if as == 0 {
		goto g
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bM
	Fn9166(m, b+1152, b+992, 98120, b+976, 3798888, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn10113(m, d+3009, e)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(au)
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = x
	Fn9166(m, b+1680, b+960, 97960, b+944, 3800112, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn10113(m, d+3005, 0)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aw)
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = y
	Fn9166(m, b+1152, b+928, 98008, b+912, 3800544, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bU
	ay = Fn10113(m, d+3011, 0)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(ay)
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	Fn9166(m, b+1152, b+896, 98096, b+880, 3801336, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bZ
	aA = Fn10113(m, d+3012, 0)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(aA)
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = A
	Fn9166(m, b+1152, b+864, 98192, b+848, 3801768, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b4
	aC = Fn10113(m, d+3003, e)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(aC)
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	Fn9166(m, b+1152, b+832, 98904, b+816, 3802848, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b9
	aE = Fn10113(m, d+2993, 0)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(aE)
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	Fn9166(m, b+1152, b+800, 99456, b+784, 3803784, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ce
	aG = Fn10113(m, d+3000, 0)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aG)
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	Fn9166(m, b+1152, b+768, 100664, b+752, 3804144, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cj
	aI = Fn10113(m, d+2990, 0)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(aI)
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	Fn9166(m, b+1152, b+736, 100784, b+720, 3804720, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = co
	aK = Fn10113(m, d+3007, 0)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(aK)
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	Fn9166(m, b+1152, b+704, 100848, b+688, 3804864, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ct
	aM = Fn10113(m, d+3008, e)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(aM)
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	Fn9166(m, b+1152, b+672, 102696, b+656, 3805224, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cy
	aO = Fn10113(m, d+3004, 0)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(aO)
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	Fn9166(m, b+1152, b+640, 102504, b+624, 3805368, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cD
	aQ = Fn10113(m, d+3013, e)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(aQ)
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	Fn9166(m, b+1152, b+608, 101888, b+592, 3806664, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cI
	aS = Fn10113(m, d+3014, 0)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aS)
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	Fn9166(m, b+1152, b+576, 102408, b+560, 3807096, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cN
	aU = Fn10113(m, d+3017, 0)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(aU)
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	Fn9166(m, b+1152, b+544, 102008, b+528, 3807960, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cS
	aW = Fn10113(m, d+2995, e)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(aW)
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	Fn9166(m, b+1152, b+512, 102288, b+496, 3810264, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cX
	aY = Fn10113(m, d+3002, e)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aY)
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	Fn9166(m, b+1152, b+480, 102520, b+464, 3810984, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c2
	a0 = Fn10113(m, d+3001, e)
	a = m.M
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(a0)
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	Fn9166(m, b+1152, b+448, 102472, b+432, 3811920, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c7
	a2 = Fn10113(m, d+2991, 0)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(a2)
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Fn9166(m, b+1152, b+416, 102344, b+400, 3812424, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dc
	a4 = Fn10113(m, d+3015, 0)
	a = m.M
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(a4)
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	Fn9166(m, b+1152, b+384, 106768, b+368, 3812712, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dh
	a6 = Fn10113(m, d+2996, 0)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(a6)
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	Fn9166(m, b+1152, b+352, 102160, b+336, 3812928, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dm
	a8 = Fn10113(m, d+2998, 0)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(a8)
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	Fn9166(m, b+1152, b+320, 102424, b+304, 3813072, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dr
	ba = Fn10113(m, d+2997, 0)
	a = m.M
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(ba)
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn9166(m, b+1152, b+288, 102056, b+272, 3813216, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dw
	bc = Fn10113(m, d+2989, 0)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bc)
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	Fn9166(m, b+1152, b+256, 101744, b+240, 3813720, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dB
	be = Fn10113(m, d+2992, 0)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(be)
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	Fn9166(m, b+1152, b+224, 101936, b+208, 3814440, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dG
	bg = Fn10113(m, d+3016, 0)
	a = m.M
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bg)
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	Fn9166(m, b+1152, b+192, 105712, b+176, 3814728, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dL
	bi = Fn10113(m, d+3006, 0)
	a = m.M
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bi)
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9166(m, b+1152, b+160, 101792, b+144, 3815736, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dQ
	bk = Fn10113(m, d+2999, 0)
	a = m.M
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(bk)
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn9166(m, b+1152, b+128, 444400, b+112, 3816384, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(q)
	r = g + q
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+576)))
	d5 = *(*float64)(unsafe.Add(a, uint32(r)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d5
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dU
	Fn9881(m, b+1200, b+96, b+80)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(s)
	t = g + s
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(t)+2000)))
	d6 = *(*float64)(unsafe.Add(a, uint32(t)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aa
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	Fn9881(m, b+1152, b+64, b+48)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = d7
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if ac == 0 {
		goto c
	}
	if ac != 7 {
		goto i
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.I32_trunc_sat_f64_u(d8) == 0 {
		goto c
	}
i:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	Fn10157(m, b+1152, b+32, 105560, 3816456)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = k
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dY
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = d9
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	Fn10157(m, b+1152, b+16, 105616, 3816528)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d1
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ea
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	Fn10157(m, b+1152, b, 106584, 3816600)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = eb
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 3744
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bj, b, bk, bl, d, z, bm, bn, bo, bp, bq, br, bs, bt, U, n int32
	var bu, o, A, bv, V, W, X, bw, bx, by, bz, e, bA, bB, bC, Y int32
	var p, bD, q, B, bE, Z, aa, ab, bF, bG, ac, bH, bI, bJ, bK, bL int32
	var bM, bN, ad, r, bO, s, C, bP, ae, af, ag, bQ, ah, ai, t, bR int32
	var u, D, bS, aj, ak, al, bT, bU, bV, am, v, bW, w, E, bX, an int32
	var ao, ap, bY, bZ, b0, b1, b2, x, b3, aq, b4, b5, b6, b7 int32
	var c, ar, b8, b9, ca, as, at, cb, cc, cd, ce, au, av, aw, ax, ay int64
	var cf, F, az, aA, aB, aC, cg, G, aD, aE, aF, aG, ch, H, aH, aI int64
	var aJ, aK, ci, I, aL, aM, aN, aO, cj, J, aP, aQ, aR, aS, ck, K int64
	var aT, aU, aV, aW, cl, L, cm, cn, co, cp, cq, cr, cs, ct, N, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, O, P, aX, aY, cG int64
	var cH, aZ, cI, cJ, cK, cL, cM, cN, a0, a1, Q, cO, cP, cQ, a2, cR int64
	var cS, a3, a4, cT, cU, cV, cW, cX, cY, a5, a6, a7, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, R, da, db, dc, dd, de, df, dg, dh int64
	var di, y, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, a8, a9, ba, dW, bb, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, f, g, h, i, j, k, l, S, bc, eb, ec, bd, be, bf, bg float64
	var ed, ee, ef, eg, T, bh, eh, bi, ei, ej, ek, el, em, en float64
	bj = m.G0
	b = bj - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bk-(b+1312)) < 131073 {
		goto m
	}
	Fn8678(m, b+1312)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	z = d + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	ea = *(*float64)(unsafe.Add(a, uint32(z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ar
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b8
	Fn10157(m, b+1280, b+792, 376, 3621120)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ca
	Fn8763(m, b+976, b+776)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = as
	at = 4687656224592756736
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = as
	cb = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ce
	Fn9218(m, b+1264, b+760, b+744, b+728)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = au
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto c
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto F
	}
	ax = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ax) {
		goto G
	}
	ay = ax
H:
	F = ay
n:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto d
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	aB = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aB) {
		goto J
	}
	aC = aB
K:
	G = aC
o:
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = G
	h = *(*float64)(unsafe.Add(a, uint32(l5)))
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto e
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	aF = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aF) {
		goto M
	}
	aG = aF
N:
	H = aG
p:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	aH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aI = aH + -1
	if 3 < uint64(aI) {
		goto f
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	aJ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aJ) {
		goto P
	}
	aK = aJ
Q:
	I = aK
q:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = I
	j = *(*float64)(unsafe.Add(a, uint32(l7)))
	aL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aM = aL + -1
	if 3 < uint64(aM) {
		goto g
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto R
	}
	aN = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aN) {
		goto S
	}
	aO = aN
T:
	J = aO
r:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	k = *(*float64)(unsafe.Add(a, uint32(l8)))
	aP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aQ = aP + -1
	if 3 < uint64(aQ) {
		goto h
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto U
	}
	aR = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aR) {
		goto V
	}
	aS = aR
W:
	K = aS
s:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = K
	l = *(*float64)(unsafe.Add(a, uint32(l9)))
	aT = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	aU = aT + -1
	if 3 < uint64(aU) {
		goto i
	}
	switch base.I32_wrap_i64(aU) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	aV = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aV) {
		goto Y
	}
	aW = aV
Z:
	L = aW
t:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = L
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	Fn9895(m, l0, b+712, b+696, b+680, 7, b+888)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ct
	Fn10157(m, b+3360, b+664, 146256, 3621192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	N = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = S
	if 1 < uint64(N+-1) {
		goto aa
	}
	bc = float64(0)
	if base.F64_gt(S, bc)|base.F64_lt(S, bc) != 1 {
		goto j
	}
u:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cB
	U = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto ab
	}
	n = U
ac:
	if n == 0 {
		o = U
		goto ad
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bu
ad:
	if o == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[25])))
	if int32(uint32(A)>>16) != o {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	V = d + bv
	W = A & 65535
	X = W << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cD
	ec = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ec
ae:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = O
	aX = 4687650727034617856
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cG
	Fn9870(m, b+1248, b+584, b+568, b+552)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(aZ+-1) {
		goto af
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto w
	}
	e = l0
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	Fn10157(m, b+3360, b+504, 127048, 3621480)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Q
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cO
	if 1 < uint64(Q+-1) {
		goto ag
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto x
	}
b:
	m.G0 = b + 3376
	return
a:
	return
c:
	F = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
F:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
ah:
	cf = Fn9997(m, f)
	a = m.M
	F = cf
	goto n
G:
	ay = 9221120237041090560
	goto H
d:
	G = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto o
I:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
ai:
	cg = Fn9997(m, g)
	a = m.M
	G = cg
	goto o
J:
	aC = 9221120237041090560
	goto K
e:
	H = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto p
L:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
aj:
	ch = Fn9997(m, h)
	a = m.M
	H = ch
	goto p
M:
	aG = 9221120237041090560
	goto N
f:
	I = aH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto q
O:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
ak:
	ci = Fn9997(m, i)
	a = m.M
	I = ci
	goto q
P:
	aK = 9221120237041090560
	goto Q
g:
	J = aL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto r
R:
	if base.F64_ge(j, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
al:
	cj = Fn9997(m, j)
	a = m.M
	J = cj
	goto r
S:
	aO = 9221120237041090560
	goto T
h:
	K = aP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto s
U:
	if base.F64_ge(k, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto h
	}
am:
	ck = Fn9997(m, k)
	a = m.M
	K = ck
	goto s
V:
	aS = 9221120237041090560
	goto W
i:
	L = aT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto t
X:
	if base.F64_ge(l, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto i
	}
an:
	cl = Fn9997(m, l)
	a = m.M
	L = cl
	goto t
Y:
	aW = 9221120237041090560
	goto Z
y:
	Fn10017(m, 42, 97192)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cx
	Fn10157(m, b+1296, b+632, 97528, 3621264)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cz
	bt = Fn10129(m, b+616, 309720, 26)
	a = m.M
	if bt == 0 {
		goto b
	}
	goto u
aa:
	if N == 0 {
		goto j
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cv
	br = Fn10003(m, b+648)
	a = m.M
	if br != 0 {
		goto u
	}
	goto j
ab:
	n = base.I32_trunc_sat_f64_u(eb)
	goto ac
v:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cF
	Fn9162(m, b+3360, b+600, 245184, 3621336)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto ae
w:
	cK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	Fn10157(m, b+3360, b+520, 3152, 3621408)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cN
	e = b + 1280
	goto k
af:
	if aZ == 0 {
		e = l0
		goto k
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cJ
	by = Fn10003(m, b+536)
	a = m.M
	if by == 0 {
		e = l0
		goto k
	}
	goto w
x:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if a2 == 0 {
		goto z
	}
	if a2 != 7 {
		goto ao
	}
	ed = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ed) == 0 {
		goto z
	}
ao:
	cR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cS
	Fn10157(m, b+3360, b+472, 130592, 3621552)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a3
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cU
	Y = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cV == 7 {
		goto ap
	}
	p = Y
aq:
	if p == 0 {
		q = Y
		goto ar
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bD
ar:
	if q == 0 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[26])))
	if int32(uint32(B)>>16) != q {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	Z = d + bE
	aa = B & 65535
	ab = aa << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cW
	ef = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ef
as:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a6
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = d + bG
	eg = *(*float64)(unsafe.Add(a, uint32(ac)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a5
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a7
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cZ
	Fn10157(m, b+1184, b+440, 301264, 3621696)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c2
	Fn10157(m, b+1136, b+424, 97528, 3621768)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c7
	bJ = Fn10129(m, b+408, 102208, 10)
	a = m.M
	if bJ == 0 {
		goto B
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c9
	Fn10157(m, b+3360, b+392, 130528, 3621840)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	R = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = T
	if 1 < uint64(R+-1) {
		goto at
	}
	bh = float64(0)
	if base.F64_gt(T, bh)|base.F64_lt(T, bh) != 1 {
		goto l
	}
B:
	ad = 0
	eh = *(*float64)(unsafe.Add(a, uint32(l2)))
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if de == 7 {
		goto au
	}
	r = ad
av:
	if r == 0 {
		s = ad
		goto aw
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bO
aw:
	if s == 0 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[27])))
	if int32(uint32(C)>>16) != s {
		goto C
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	ae = d + bP
	af = C & 65535
	ag = af << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	ah = ae + ag + C&65528 + 8
	y = df
ax:
	bi = *(*float64)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	if y == 0 {
		goto y
	}
	if y != 7 {
		goto ay
	}
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto y
	}
ay:
	ai = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto az
	}
	t = ai
aA:
	if t == 0 {
		u = ai
		goto aB
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(d+t)+6)))
	u = bR
aB:
	if u == 0 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+u<<2&28)+uint32(_consts[28])))
	if int32(uint32(D)>>16) != u {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	aj = d + bS
	ak = D & 65535
	al = ak << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dk
	ej = *(*float64)(unsafe.Add(a, uint32(aj+al+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ej
aC:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	Fn10157(m, b+1088, b+312, 128016, 3622128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dt
	Fn9870(m, b+1072, b+296, b+280, b+264)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	am = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto aD
	}
	v = am
aE:
	if v == 0 {
		w = am
		goto aF
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = bW
aF:
	if w == 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[29])))
	if int32(uint32(E)>>16) != w {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	an = d + bX
	ao = E & 65535
	ap = ao << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dy
	el = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = el
aG:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dE
	Fn10157(m, b+1040, b+232, 128040, 3622272)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dH
	Fn9870(m, b+1024, b+216, b+200, b+184)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dQ
	Fn9874(m, b+1008, b+168, b+152, b+136)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if dR&4294967167 != 67 {
		goto aH
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dT
aI:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 4672774884466622464
	Fn10143(m, b+3360, 3, b+824)
	a = m.M
aJ:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	em = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	Fn9120(m, b+1120, 2)
	a = m.M
	en = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	x = d + base.I32_trunc_sat_f64_u(en)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(dW)
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = em
	b3 = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(b3)
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if aq != 0 {
		goto aK
	}
	b4 = Fn10115(m, 309752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+808)) = base.F64_convert_i32_u(b4)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dZ
	Fn9394(m, b+3360, b+104, 2225040, b+88)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
aL:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	Fn9933(m, b+3360, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
ag:
	if Q == 0 {
		goto b
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cQ
	bB = Fn10003(m, b+488)
	a = m.M
	if bB == 0 {
		goto b
	}
	goto x
z:
	Fn10017(m, 42, 96968)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	p = base.I32_trunc_sat_f64_u(ee)
	goto aq
A:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	Fn9162(m, b+3360, b+456, 245448, 3621624)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto as
l:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dd
	Fn10157(m, b+3360, b+360, 368, 3621912)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aJ
at:
	if R == 0 {
		goto l
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = db
	bL = Fn10003(m, b+376)
	a = m.M
	if bL != 0 {
		goto B
	}
	goto l
au:
	r = base.I32_trunc_sat_f64_u(eh)
	goto av
C:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dh
	Fn9162(m, b+3360, b+344, 45304, 3621984)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	ah = b + 3360
	y = di
	goto ax
az:
	t = base.I32_trunc_sat_f64_u(ei)
	goto aA
D:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dm
	Fn9162(m, b+3360, b+328, 262328, 3622056)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto aC
aD:
	v = base.I32_trunc_sat_f64_u(ek)
	goto aE
E:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dA
	Fn9162(m, b+3360, b+248, 262328, 3622200)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto aG
aH:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	Fn9072(m, b+3360, b+120)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto aI
aK:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(aq)
	goto aL
}
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bb, b, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, O, e int32
	var v, bo, w, F, bp, P, Q, R, bq, br, bs, S, bt, T, i, bu int32
	var bv, U, bw, bx, by, bz, V, x, bA, y, G, bB, W, X, Y, bC int32
	var bD, Z, k, aa, bE, bF, z, bG, bH, bI, ab, ac, H, A, bJ, bK int32
	var bL, bM, o, ad, bN, B, bO, bP, ae, d, f, af, bQ, ag, bR, bS int32
	var I, ah, p, bT, ai, bU, bV, bW, bX, aj, g, bY, bZ, ak, b0, b1 int32
	var al, j, b2, am, b3, b4, an, q, b5, ao, b6, b7, b8, b9, ap, h int32
	var aq, ar, ca, cb, as, n, cc, at, cd, ce, au, t, cf, av, cg, ch int32
	var ci, aw, r, C, cj, D, J, ck, ax, ay, az, cl, cm, E, cn, co int32
	var aA, cp, cq, u int32
	var c, cr, cs, aB, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aC, aD int64
	var aE, aF, s, cD, cE, aG, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aH int64
	var aI, cO, cP, cQ, cR, cS, aJ, cT, cU, cV, aK, aL, K, cW, cX, cY int64
	var cZ, c0, aM, aN, aO, c1, aP, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, aQ, aR, dd, de, df, dg, dh, di, dj, aS, dk, dl, dm, dn int64
	var aT, do, dp, dq, dr, ds, dt, du, dv, dw, aU, dx, dy, dz, dA, dB int64
	var aV, dC, dD, dE, dF, aW, dG, dH, dI, dJ, dK, aX, aY, dL, dM, dN int64
	var dO, aZ, dP, dQ, dR, dS, a0, dT, dU, dV, dW, dX, a1, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, L, N, d7, d8, d9, ea, eb, ec, ed, ee int64
	var a2, ef, eg, eh, ei, ej int64
	var a3, a4, l, ek, el, em, en, eo, ep, a5, eq, er, es, et, eu, a6 float64
	var a7, ev, a8, a9, ew, ex, ey, ez, ba, eA, eB, eC, eD, eE float64
	bb = m.G0
	b = bb - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bc-(b+1328)) < 131073 {
		goto d
	}
	Fn8678(m, b+1328)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cs
	Fn10157(m, b+1312, b+864, 693728, 6044208)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aB+-1) {
		goto j
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto e
	}
b:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d2
	aw = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d3 == 7 {
		goto k
	}
	C = aw
l:
	if C == 0 {
		D = aw
		goto m
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(r+C)+6)))
	D = cj
m:
	if D == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(r+D<<2&28)+uint32(_consts[31])))
	if int32(uint32(J)>>16) != D {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r+C)+12))
	ax = r + ck
	ay = J & 65535
	az = ay << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = d4
	eD = *(*float64)(unsafe.Add(a, uint32(ax+az+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = eD
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ec
	Fn9876(m, b+3424, b+80, b+64, b+48, b+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn9120(m, b+3424, 2)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ee
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	E = r + base.I32_trunc_sat_f64_u(eE)
	cn = 195
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(cn)
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 4695741345908654080
	co = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(co)
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	if aA != 0 {
		goto o
	}
	cp = Fn10115(m, 886888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(cp)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = eh
	Fn9394(m, b+3424, b+16, 2601096, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	u = b + 1312
c:
	ei = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ej
	m.G0 = b + 3440
	return
a:
	return
e:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cw
	Fn10157(m, b+1296, b+832, 622144, 6044280)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cy
	Fn10157(m, b+1280, b+816, 139696, 6044352)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cA
	bi = Fn10129(m, b+800, 5712, 6)
	a = m.M
	if bi == 0 {
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cC
	Fn10157(m, b+3424, b+784, 622144, 6044424)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	Fn10157(m, b+3424, b+768, 3152, 6044496)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	Fn10157(m, b+1264, b+752, 128032, 6044568)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	l = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cE
	Fn10157(m, b+3424, b+736, 625488, 6044640)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cF
	if base.I32_wrap_i64(aG) != 7 {
		goto p
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(ek) == 0 {
		goto q
	}
p:
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cH
	Fn10157(m, b+3424, b+720, 625488, 6044712)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cJ
	z = b + 1280
g:
	c5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c6
	bG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bG == 0 {
		goto r
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = da
	Fn9166(m, b+3424, b+512, 625488, b+496, 6045072, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dc
	bI = 2
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[34]))))
	H = ab * 12
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	if uint32(bJ) <= uint32(A) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35]))) = A + ac
	bK = *(*int32)(unsafe.Add(a, _consts[37]))
	bL = 72
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(A)>>4)))) = uint8(bL)
	o = A
t:
	ad = 0
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	B = bN + o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	Fn3499(m, b+3424, l1, b+480)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = l
	df = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dg
	Fn10157(m, b+3424, b+464, 3152, 6045144)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	ae = 5
	Fn9120(m, b+3424, ae)
	a = m.M
	di = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dj
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	f = d + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(s)
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(af)
	bQ = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bQ)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eu
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4693811153246093312
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ae)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if ag != 0 {
		goto u
	}
	bR = Fn10115(m, 886536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bR)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dm
	Fn9394(m, b+3424, b+448, 2600520, b+432)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
v:
	I = base.I32_wrap_i64(s)
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	ah = 2
	Fn9120(m, b+1200, ah)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	p = d + base.I32_trunc_sat_f64_u(a7)
	bT = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(dn)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4693349152203997184
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if ai != 0 {
		goto w
	}
	bU = Fn10115(m, 886592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bU)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	do = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dq
	Fn9394(m, b+3424, b+416, 2600592, b+400)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
x:
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	Fn10157(m, b+1184, b+384, 622144, 6045216)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dv
	Fn10157(m, b+3424, b+368, 3152, 6045288)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	aj = 5
	Fn9120(m, b+1168, aj)
	a = m.M
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	g = d + base.I32_trunc_sat_f64_u(a8)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(dt)
	bY = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(I)
	bZ = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(dw)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = a7
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = ev
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if ak != 0 {
		goto y
	}
	b0 = Fn10115(m, 886624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(b0)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	Fn9394(m, b+3424, b+352, 2600664, b+336)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
z:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	al = 4
	Fn9120(m, b+1152, al)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	j = d + base.I32_trunc_sat_f64_u(a9)
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ew
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dB)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(dA)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = a8
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if am != 0 {
		goto A
	}
	b3 = Fn10115(m, 886680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(b3)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dE
	Fn9394(m, b+3424, b+320, 2600736, b+304)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
B:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	an = 2
	Fn9120(m, b+1136, an)
	a = m.M
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	q = d + base.I32_trunc_sat_f64_u(ex)
	b5 = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(dF)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if ao != 0 {
		goto C
	}
	b6 = Fn10115(m, 886728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(b6)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dI
	Fn9394(m, b+3424, b+288, 2600808, b+272)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
D:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dK
	Fn10112(m, o, 0, b+256)
	a = m.M
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	Fn3499(m, b+3424, l1, b+240)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dM
	ey = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	Fn10157(m, b+3424, b+224, 132312, 6045360)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	ap = 5
	Fn9120(m, b+1120, ap)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	h = d + base.I32_trunc_sat_f64_u(ba)
	aq = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dN)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(dO)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ey
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683231240046772224
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4694266763376852992
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = ez
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if ar != 0 {
		goto E
	}
	ca = Fn10115(m, 886760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ca)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	Fn9394(m, b+3424, b+208, 2600880, b+192)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
F:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	as = 3
	Fn9120(m, b+1104, as)
	a = m.M
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	n = d + base.I32_trunc_sat_f64_u(eA)
	cc = 1987
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(cc)
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(dS)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4693591388359491584
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = ba
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if at != 0 {
		goto G
	}
	cd = Fn10115(m, 886816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cd)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dV
	Fn9394(m, b+3424, b+176, 2600952, b+160)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
H:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dX
	Fn10112(m, o, 1, b+144)
	a = m.M
	au = 2
	Fn9120(m, b+1088, au)
	a = m.M
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	t = d + base.I32_trunc_sat_f64_u(eB)
	cf = 18627
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(cf)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4695741552067084288
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if av != 0 {
		goto I
	}
	cg = Fn10115(m, 886856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(cg)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d0
	Fn9394(m, b+3424, b+128, 2601024, b+112)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	u = b + 1088
	goto c
j:
	if aB == 0 {
		goto b
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	bf = Fn10003(m, b+848)
	a = m.M
	if bf == 0 {
		goto b
	}
	goto e
q:
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto J
	}
	v = O
K:
	if v == 0 {
		w = O
		goto L
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e+v)+6)))
	w = bo
L:
	if w == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+w<<2&28)+uint32(_consts[46])))
	if int32(uint32(F)>>16) != w {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+v)+12))
	P = e + bp
	Q = F & 65535
	R = Q << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cL
	em = *(*float64)(unsafe.Add(a, uint32(P+R+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = em
M:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	Fn10157(m, b+3424, b+688, 621792, 4642224)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cR
	Fn2992(m, b+3408, l1, b+672, b+656)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	S = e + l1
	eo = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[47])))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[48]))))
	T = 5
	Fn9120(m, b+1072, T)
	a = m.M
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	i = e + base.I32_trunc_sat_f64_u(ep)
	bu = 49922
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(bu)
	bv = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = en
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = eo
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if U != 0 {
		goto N
	}
	bw = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(bw)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cV
	Fn9394(m, b+3392, b+640, 2378112, b+624)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
O:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	Fn10157(m, b+3424, b+608, 183536, 6044856)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = a5
	K = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cW
	Fn5675(m, b+3424, l1, b+592)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	V = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cX == 7 {
		goto P
	}
	x = V
Q:
	if x == 0 {
		y = V
		goto R
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(e+x)+6)))
	y = bA
R:
	if y == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+y<<2&28)+uint32(_consts[50])))
	if int32(uint32(G)>>16) != y {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+x)+12))
	W = e + bB
	X = G & 65535
	Y = X << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cY
	er = *(*float64)(unsafe.Add(a, uint32(W+Y+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = er
S:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	Fn10157(m, b+3424, b+560, 633880, 6045000)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aO
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c1
	es = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	Z = 3
	Fn9120(m, b+1216, Z)
	a = m.M
	et = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	k = e + base.I32_trunc_sat_f64_u(et)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = es
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = a5
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if aa != 0 {
		goto T
	}
	bE = Fn10115(m, 886496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(bE)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c4
	Fn9394(m, b+3424, b+544, 2600448, b+528)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	z = b + 1216
	goto g
J:
	v = base.I32_trunc_sat_f64_u(el)
	goto K
h:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cN
	Fn9162(m, b+3424, b+704, 316048, 6044784)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(U)
	goto O
P:
	x = base.I32_trunc_sat_f64_u(eq)
	goto Q
i:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c0
	Fn9162(m, b+3424, b+576, 316048, 6044928)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aa)
	z = b + 1216
	goto g
r:
	Fn10017(m, 42, 96824)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bM = Fn10019(m, ac, 72)
	a = m.M
	o = bM
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ag)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ai)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ak)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(am)
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(ao)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ar)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(at)
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(av)
	u = b + 1088
	goto c
k:
	C = base.I32_trunc_sat_f64_u(eC)
	goto l
f:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	Fn9162(m, b+3424, b+96, 872136, 6045432)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(aA)
	u = b + 1312
	goto c
}
func Fn7203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, b, bu, bv, U, c, e, bw, f, z, bx, V, W, X, by, bz int32
	var bA, bB, bC, Y, g, bD, h, A, bE, Z, aa, ab, bF, ac, ad, bG int32
	var bH, ae, i, bI, j, B, bJ, af, ag, ah, bK, bL, bM, ai, k, bN int32
	var l, C, bO, aj, ak, al, bP, am, an, ao, bQ, bR, bS, bT, bU, bV int32
	var ap, n, bW, o, D, bX, aq, ar, as, bY, bZ, b0, b1, b2, at, p int32
	var b3, q, E, b4, au, av, aw, b5, b6, b7, ax, r, b8, s, F, b9 int32
	var ay, az, aA, ca, cb, aB, cc, cd, ce, cf, aC, t, cg, u, G, ch int32
	var aD, aE, aF, ci, cj, ck, aG, v, cl, w, H, cm, aH, aI, aJ, cn int32
	var co, aK, cp, cq, aL, x, cr, y, I, cs, aM, aN, aO, ct, cu int32
	var d, cv, cw, cx, cy, J, K, aP, aQ, cz, cA, aR, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, aS, aT, aU, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, L, N, c2, c3, c4, c5 int64
	var aV, c6, c7, c8, c9, da, db, dc, dd, de, aW, aX, aY, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, aZ, a0, do, dp, dq, dr, a1, a2, ds, dt int64
	var a3, du, dv, dw, dx, dy, dz, dA, a4, a5, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, O, P, dN, dO, dP, dQ, a6, dR, dS, dT int64
	var dU, dV, dW, dX, dY, a7, a8, a9, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, ba, bb, d8, d9, bc, ea, eb, ec, ed, ee, ef, Q, R, eg, eh int64
	var ei, ej, bd, ek, el, em, en, eo, ep, be, bf, bg, eq, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, S, T, eD, eE, eF, eG, eH int64
	var eI int64
	var eJ, eK, bh, bi, eL, eM, eN, eO, eP, bj, bk, eQ, eR, eS, bl, bm float64
	var eT, eU, eV, eW, bn, bo, eX, eY, eZ, bp, bq, e0, e1, br, bs, e2 float64
	var e3, e4, e5, e6 float64
	bt = m.G0
	b = bt - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bu-(b+1360)) < 131073 {
		goto f
	}
	Fn8678(m, b+1360)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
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
	U = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto y
	}
	e = U
z:
	if e == 0 {
		f = U
		goto A
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bw
A:
	if f == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[52])))
	if int32(uint32(z)>>16) != f {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	V = c + bx
	W = z & 65535
	X = W << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cw
	eK = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eK
B:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = J
	aP = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cz
	Fn9870(m, b+1152, b+976, b+960, b+944)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(aR+-1) {
		goto C
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto h
	}
d:
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a1
	a2 = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a2
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	Fn9906(m, b+1088, b+576, b+560)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(a3+-1) {
		goto D
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto i
	}
j:
	at = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dJ == 7 {
		goto E
	}
	p = at
F:
	if p == 0 {
		q = at
		goto G
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b3
G:
	if q == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[53])))
	if int32(uint32(E)>>16) != q {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	au = c + b4
	av = E & 65535
	aw = av << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dK
	eW = *(*float64)(unsafe.Add(a, uint32(au+aw+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eW
H:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dQ
	Fn9870(m, b+1056, b+432, b+416, b+400)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(a6+-1) {
		goto I
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto l
	}
c:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ba
	bb = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bb
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	Fn9906(m, b+1040, b+272, b+256)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(bc+-1) {
		goto J
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto m
	}
b:
	aL = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ez == 7 {
		goto K
	}
	x = aL
L:
	if x == 0 {
		y = aL
		goto M
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cr
M:
	if y == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[54])))
	if int32(uint32(I)>>16) != y {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aM = c + cs
	aN = I & 65535
	aO = aN << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eA
	e6 = *(*float64)(unsafe.Add(a, uint32(aM+aO+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = e6
o:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eG
	Fn9870(m, b+1168, b+32, b+16, b)
	a = m.M
	cu = m.ExcPending
	if cu == 0 {
		eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
		eI = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = eI
		m.G0 = b + 3408
		return
	}
a:
	return
y:
	e = base.I32_trunc_sat_f64_u(eJ)
	goto z
g:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cy
	Fn9162(m, b+1168, b+992, 264544, 3207480)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto B
N:
	Fn10017(m, 42, 96824)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cE
	Fn10157(m, b+1312, b+912, 97528, 3207552)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cG
	bC = Fn10129(m, b+896, 102208, 10)
	a = m.M
	if bC != 0 {
		goto P
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cI
	Y = 0
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto Q
	}
	g = Y
R:
	if g == 0 {
		h = Y
		goto S
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bD
S:
	if h == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(A)>>16) != h {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Z = c + bE
	aa = A & 65535
	ab = aa << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cK
	eM = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eM
T:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aS
	ac = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ad = c + ac
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+944)))
	eN = *(*float64)(unsafe.Add(a, uint32(ad)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aU
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cN
	Fn10157(m, b+1216, b+864, 275696, 3207696)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cQ
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cV
	Fn9876(m, b+1168, b+848, b+832, b+816, b+800)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
P:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cX
	ae = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto U
	}
	i = ae
V:
	if i == 0 {
		j = ae
		goto W
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bI
W:
	if j == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(B)>>16) != j {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	af = c + bJ
	ag = B & 65535
	ah = ag << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cZ
	eP = *(*float64)(unsafe.Add(a, uint32(af+ah+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eP
X:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = N
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c5
	Fn9870(m, b+1120, b+768, b+752, b+736)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(aV+-1) {
		goto Y
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto r
	}
e:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS == 0 {
		goto O
	}
	aZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a0
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = do
	Fn9166(m, b+1168, b+608, 128088, b+592, 3207984, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dr
	goto d
C:
	if aR == 0 {
		goto d
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cC
	bA = Fn10003(m, b+928)
	a = m.M
	if bA == 0 {
		goto d
	}
	goto h
Q:
	g = base.I32_trunc_sat_f64_u(eL)
	goto R
p:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cM
	Fn9162(m, b+1168, b+880, 245448, 3207624)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto T
U:
	i = base.I32_trunc_sat_f64_u(eO)
	goto V
q:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c1
	Fn9162(m, b+1168, b+784, 280464, 3207768)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto X
r:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c9
	ai = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if da == 7 {
		goto Z
	}
	k = ai
aa:
	if k == 0 {
		l = ai
		goto ab
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bN
ab:
	if l == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[57])))
	if int32(uint32(C)>>16) != l {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aj = c + bO
	ak = C & 65535
	al = ak << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	am = aj + al + C&65528 + 8
	aW = db
ac:
	eR = *(*float64)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	an = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(an)
	aX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aX
	ao = c + an
	eS = *(*float64)(unsafe.Add(a, uint32(ao)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eR
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aY
	df = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = df
	Fn10157(m, b+1184, b+688, 275840, 3207912)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = di
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dn
	Fn9876(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto e
Y:
	if aV == 0 {
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c7
	bM = Fn10003(m, b+720)
	a = m.M
	if bM == 0 {
		goto e
	}
	goto r
Z:
	k = base.I32_trunc_sat_f64_u(eQ)
	goto aa
s:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dd
	Fn9162(m, b+1168, b+704, 245448, 3207840)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	am = b + 1168
	aW = de
	goto ac
i:
	ap = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto ad
	}
	n = ap
ae:
	if n == 0 {
		o = ap
		goto af
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bW
af:
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if o == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[58])))
	if int32(uint32(D)>>16) != o {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aq = c + bX
	ar = D & 65535
	as = ar << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dy
	eU = *(*float64)(unsafe.Add(a, uint32(aq+as+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eU
ag:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dC
	Fn9881(m, b+1328, b+512, b+496)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if dx == 0 {
		goto N
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dG
	Fn9166(m, b+1168, b+480, 127912, b+464, 3208128, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dI
	goto c
D:
	if a3 == 0 {
		goto j
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dv
	bV = Fn10003(m, b+544)
	a = m.M
	if bV == 0 {
		goto j
	}
	goto i
ad:
	n = base.I32_trunc_sat_f64_u(eT)
	goto ae
t:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	Fn9162(m, b+1168, b+528, 277704, 3208056)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto ag
E:
	p = base.I32_trunc_sat_f64_u(eV)
	goto F
k:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dM
	Fn9162(m, b+1168, b+448, 280464, 3208200)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto H
l:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dU
	ax = 0
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV == 7 {
		goto ah
	}
	r = ax
ai:
	if r == 0 {
		s = ax
		goto aj
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b8
aj:
	if s == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[59])))
	if int32(uint32(F)>>16) != s {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ay = c + b9
	az = F & 65535
	aA = az << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dW
	eY = *(*float64)(unsafe.Add(a, uint32(ay+aA+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eY
ak:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	cb = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aB = c + cb
	eZ = *(*float64)(unsafe.Add(a, uint32(aB)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a7
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a9
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dZ
	Fn10157(m, b+1232, b+352, 275776, 3208344)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d2
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d7
	Fn9876(m, b+1168, b+336, b+320, b+304, b+288)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto c
I:
	if a6 == 0 {
		goto c
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	b7 = Fn10003(m, b+384)
	a = m.M
	if b7 == 0 {
		goto c
	}
	goto l
ah:
	r = base.I32_trunc_sat_f64_u(eX)
	goto ai
u:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dY
	Fn9162(m, b+1168, b+368, 245448, 3208272)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto ak
m:
	aC = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ec == 7 {
		goto al
	}
	t = aC
am:
	if t == 0 {
		u = aC
		goto an
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cg
an:
	if u == 0 {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[60])))
	if int32(uint32(G)>>16) != u {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aD = c + ch
	aE = G & 65535
	aF = aE << 3
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ed
	e1 = *(*float64)(unsafe.Add(a, uint32(aD+aF+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = e1
ao:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ej
	Fn9870(m, b+1008, b+208, b+192, b+176)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(bd+-1) {
		goto ap
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto w
	}
	goto b
J:
	if bc == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eb
	cf = Fn10003(m, b+240)
	a = m.M
	if cf == 0 {
		goto b
	}
	goto m
al:
	t = base.I32_trunc_sat_f64_u(e0)
	goto am
v:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ef
	Fn9162(m, b+1168, b+224, 280464, 3208416)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ao
w:
	aG = 0
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if em == 7 {
		goto aq
	}
	v = aG
ar:
	if v == 0 {
		w = aG
		goto as
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cl
as:
	if w == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[61])))
	if int32(uint32(H)>>16) != w {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aH = c + cm
	aI = H & 65535
	aJ = aI << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = en
	e3 = *(*float64)(unsafe.Add(a, uint32(aH+aJ+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = e3
at:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	co = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aK = c + co
	e4 = *(*float64)(unsafe.Add(a, uint32(aK)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = e4
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bg
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eq
	Fn10157(m, b+1264, b+128, 275896, 3208560)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = et
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ey
	Fn9876(m, b+1168, b+112, b+96, b+80, b+64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
ap:
	if bd == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = el
	ck = Fn10003(m, b+160)
	a = m.M
	if ck == 0 {
		goto b
	}
	goto w
aq:
	v = base.I32_trunc_sat_f64_u(e2)
	goto ar
x:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ep
	Fn9162(m, b+1168, b+144, 245448, 3208488)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto at
K:
	x = base.I32_trunc_sat_f64_u(e5)
	goto L
n:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	Fn9162(m, b+1168, b+48, 245744, 3208632)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ba, b, bb, bc, R, c, e, bd, f, u, be, S, T, U, bf, bg int32
	var bh, bi, bj, V, g, bk, h, v, bl, W, X, Y, bm, bn, bo, bp int32
	var Z, i, bq, j, w, br, aa, ab, ac, bs, bt, bu, bv, ad, k, bw int32
	var l, x, bx, ae, af, ag, by, bz, bA, bB, bC, ah, n, bD, o, y int32
	var bE, ai, aj, ak, bF, bG, bH, al, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var am, p, bQ, q, z, bR, an, ao, ap, bS, bT, bU, bV, bW, aq, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, ar, r, b7, s, A, b8, as int32
	var at, au, b9, ca, cb, cc, cd, ce int32
	var d, cf, cg, ch, ci, av, aw, ax, ay, cj, ck, az, cl, cm, aA, aB int64
	var cn, co, cp, cq, cr, cs, ct, cu, aC, aD, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, B, C, aE, aF, cH, cI, cJ, cK, cL, cM int64
	var D, cN, cO, cP, cQ, cR, aG, aH, cS, cT, cU, cV, aI, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, E, F, aJ, aK, c4, c5, t, aL, c6, c7, aM int64
	var aN, c8, c9, aO, da, db, dc, dd, aP, aQ, G, de, df, aR, aS, aT int64
	var aU, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, H, I, ds int64
	var dt, du, dv, dw, dx, dy, dz, J, K, dA, dB, dC, dD, dE, dF, dG int64
	var dH, aV, aW, aX, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, aY int64
	var aZ, dT, dU, a0, dV, dW, a1, dX, dY, dZ, d0, L, N, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, O, P, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, a2, a3, er, es, a4 int64
	var et, eu, a5, a6, ev, ew, ex, ey, ez, eA, eB, a7, a8, a9, eC, eD float64
	var Q, eE, eF, eG, eH, eI, eJ float64
	_ = bI
	ba = m.G0
	b = ba - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1424) {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bb-(b+1424)) < 131073 {
		goto g
	}
	Fn8678(m, b+1424)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	R = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	et = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto v
	}
	e = R
w:
	if e == 0 {
		f = R
		goto x
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bd
x:
	if f == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[62])))
	if int32(uint32(u)>>16) != f {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	S = c + be
	T = u & 65535
	U = T << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cg
	eu = *(*float64)(unsafe.Add(a, uint32(S+U+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = eu
y:
	av = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aw
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = av
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cj
	Fn9870(m, b+1264, b+1088, b+1072, b+1056)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(az+-1) {
		goto z
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto i
	}
j:
	ad = 0
	ez = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto A
	}
	k = ad
B:
	if k == 0 {
		l = ad
		goto C
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bw
C:
	if l == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[63])))
	if int32(uint32(x)>>16) != l {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ae = c + bx
	af = x & 65535
	ag = af << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cK
	eA = *(*float64)(unsafe.Add(a, uint32(ae+ag+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = eA
D:
	D = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = D
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cN
	if D == 0 {
		goto l
	}
	if D != 7 {
		goto E
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(eB) == 0 {
		goto l
	}
E:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	Fn10157(m, b+1376, b+832, 97528, 3348600)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cR
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	Fn10157(m, b+1360, b+816, 3152, 3348672)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aH
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cV
	Fn7716(m, b+3472, b+800)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if 1 < uint64(aI+-1) {
		goto F
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto m
	}
n:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	t = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if t != 1 {
		goto G
	}
	if base.F64_eq(Q, float64(136)) != 0 {
		goto o
	}
	if base.F64_ne(Q, float64(135)) != 0 {
		goto d
	}
H:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ec
	ar = 0
	eI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ed == 7 {
		goto I
	}
	r = ar
J:
	if r == 0 {
		s = ar
		goto K
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b7
K:
	if s == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[64])))
	if int32(uint32(A)>>16) != s {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	as = c + b8
	at = A & 65535
	au = at << 3
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ee
	eJ = *(*float64)(unsafe.Add(a, uint32(as+au+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = eJ
L:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ek
	Fn9870(m, b+1328, b+160, b+144, b+128)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb == 0 {
		goto M
	}
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eo
	Fn9166(m, b+3472, b+48, 130592, b+32, 3349680, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eq
	if aG != 1 {
		goto N
	}
	if base.F64_ne(a7, float64(140)) != 0 {
		goto c
	}
e:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = b + 3488
	return
a:
	return
v:
	e = base.I32_trunc_sat_f64_u(et)
	goto w
h:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ci
	Fn9162(m, b+3472, b+1104, 264544, 3348168)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto y
M:
	Fn10017(m, 42, 96824)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi == 0 {
		goto O
	}
	aA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aA
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aB
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aA
	Fn9166(m, b+1392, b+1024, 130528, b+1008, 3348240, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cq
	V = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto P
	}
	g = V
Q:
	if g == 0 {
		h = V
		goto R
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bk
R:
	if h == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[65])))
	if int32(uint32(v)>>16) != h {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	W = c + bl
	X = v & 65535
	Y = X << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cs
	ew = *(*float64)(unsafe.Add(a, uint32(W+Y+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ew
S:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aC
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cw
	Fn9881(m, b+1360, b+976, b+960)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if bo == 0 {
		goto T
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cA
	Fn9166(m, b+3472, b+944, 130592, b+928, 3348384, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cC
	Z = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto U
	}
	i = Z
V:
	if i == 0 {
		j = Z
		goto W
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bq
W:
	if j == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[66])))
	if int32(uint32(w)>>16) != j {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aa = c + br
	ab = w & 65535
	ac = ab << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cE
	ey = *(*float64)(unsafe.Add(a, uint32(aa+ac+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ey
X:
	B = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = B
	aE = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = C
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aE
	Fn9870(m, b+3472, b+896, b+880, b+864)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto e
z:
	if az == 0 {
		goto j
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cm
	bh = Fn10003(m, b+1040)
	a = m.M
	if bh == 0 {
		goto j
	}
	goto i
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	g = base.I32_trunc_sat_f64_u(ev)
	goto Q
q:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cu
	Fn9162(m, b+3472, b+992, 269568, 3348312)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto S
U:
	i = base.I32_trunc_sat_f64_u(ex)
	goto V
r:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	Fn9162(m, b+3472, b+912, 268080, 3348456)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto X
A:
	k = base.I32_trunc_sat_f64_u(ez)
	goto B
k:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cM
	Fn9162(m, b+3472, b+848, 245536, 3348528)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto D
l:
	Fn10017(m, 42, 96968)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cZ
	ah = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto Y
	}
	n = ah
Z:
	if n == 0 {
		o = ah
		goto aa
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bD
aa:
	if o == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[67])))
	if int32(uint32(y)>>16) != o {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ai = c + bE
	aj = y & 65535
	ak = aj << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c1
	eD = *(*float64)(unsafe.Add(a, uint32(ai+ak+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = eD
ab:
	E = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aJ
	aK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c4
	Fn9870(m, b+1328, b+752, b+736, b+720)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
F:
	if aI == 0 {
		goto n
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cX
	bC = Fn10003(m, b+784)
	a = m.M
	if bC == 0 {
		goto n
	}
	goto m
Y:
	n = base.I32_trunc_sat_f64_u(eC)
	goto Z
s:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
	Fn9162(m, b+3472, b+768, 269720, 3348744)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto ab
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a0
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dW
	a1 = 4639059459912499200
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	b1 = Fn10154(m, b+320, b+304)
	a = m.M
	if b1 == 0 {
		goto ae
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d0
	Fn10155(m, b+3472, b+288, 244192, 3349536, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d4
	Fn9870(m, b+1328, b+272, b+256, b+240)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
f:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dS
	Fn10155(m, b+3472, b+368, 244736, 3349464, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dU
	Fn9881(m, b+1328, b+352, b+336)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
t:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dH
	Fn10155(m, b+3472, b+464, 245448, 3349320, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aV
	aq = c + l1
	eH = *(*float64)(unsafe.Add(a, uint32(aq)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = eH
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aX
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dI
	Fn10157(m, b+1280, b+448, 237728, 3349392)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dL
	Fn9876(m, b+3472, b+432, b+416, b+400, b+384)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto f
af:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dz
	Fn10155(m, b+3472, b+672, 244168, 3348960, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dD
	Fn9870(m, b+1328, b+656, b+640, b+624)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
o:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dn
	am = 0
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if do == 7 {
		goto ag
	}
	p = am
ah:
	if p == 0 {
		q = am
		goto ai
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bQ
ai:
	if q == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[68])))
	if int32(uint32(z)>>16) != q {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	an = c + bR
	ao = z & 65535
	ap = ao << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dp
	eG = *(*float64)(unsafe.Add(a, uint32(an+ap+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = eG
aj:
	H = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	Fn9870(m, b+1328, b+96, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
d:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aL
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c7
	aM = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	bJ = Fn10154(m, b+704, b+688)
	a = m.M
	if bJ != 0 {
		goto af
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aN
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c9
	aO = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	bK = Fn10154(m, b+608, b+592)
	a = m.M
	if bK == 0 {
		goto ad
	}
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = db
	Fn10155(m, b+1392, b+576, 245536, 3349032, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dd
	Fn10157(m, b+3472, b+560, 262944, 3349104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aP
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if G == 0 {
		goto t
	}
	if G != 7 {
		goto ak
	}
	eE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(eE) == 0 {
		goto t
	}
ak:
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = df
	Fn10157(m, b+3472, b+544, 268744, 3349176)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aT
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	bO = Fn10154(m, b+528, b+512)
	a = m.M
	if bO == 0 {
		goto f
	}
	if base.I32_wrap_i64(G) == 0 {
		goto ac
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dj
	Fn9166(m, b+3472, b+496, 268744, b+480, 3349248, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dl
	goto f
G:
	al = base.I32_trunc_sat_f64_u(Q)
	bI = base.B2i32(base.I32_wrap_i64(t) != 1)
	if base.I32_wrap_i64(t) != 1 {
		goto al
	}
	if al == 136 {
		goto o
	}
al:
	if base.I32_wrap_i64(t) != 1 {
		goto d
	}
	if al == 135 {
		goto H
	}
	goto d
ag:
	p = base.I32_trunc_sat_f64_u(eF)
	goto ah
u:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	Fn9162(m, b+3472, b+112, 244272, 3348816)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aj
ae:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d6
	Fn10155(m, b+1392, b+224, 227976, 3349608, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ea
	Fn9881(m, b+3472, b+208, b+192)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
I:
	r = base.I32_trunc_sat_f64_u(eI)
	goto J
p:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	Fn9162(m, b+3472, b+176, 244248, 3348888)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto L
c:
	a2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a3
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = er
	Fn9166(m, b+3472, b+16, 130528, b, 3349752, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto e
N:
	if base.I32_wrap_i64(aG) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(a7) == 140 {
		goto e
	}
	goto c
	goto c
}
func Fn8378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bh, b, bi, bj, bk, U, bl, bm, bn, c, V, i, bo, j, B, bp int32
	var W, X, Y, bq, br, bs, Z, k, bt, l, C, bu, aa, ab, ac, bv int32
	var bw, bx, by, bz, bA, bB, bC, ad, n, bD, o, D, bE, ae, af, ag int32
	var bF, bG, p, bH, bI, bJ, bK, bL, ah, f, ai, E, bM, bN, bO, aj int32
	var bP, bQ, bR, bS, bT, ak, q, bU, r, F, bV, al, am, an, bW, bX int32
	var ao, s, bY, t, G, bZ, ap, aq, ar, b0, b1, b2, b3, as, at, u int32
	var b4, v, H, b5, au, av, aw, b6, b7, b8, ax, w, b9, x, I, ca int32
	var ay, az, aA, cb, cc, aB, y, cd, z, J, ce, aC, aD, aE, cf, cg int32
	var ch int32
	var d, ci, cj, aF, ck, aG, cl, cm, cn, co, cp, cq, A, cr, cs, ct int64
	var cu, aH, aI, cv, cw, cx, cy, cz, cA, aJ, aK, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, aL, aM, aN, g, aO, aP, aQ, cM, cN, cO int64
	var cP, aR, cQ, cR, cS, cT, cU, cV, K, L, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, h, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, aS, aT, ds, aU, dt int64
	var du, dv, N, dw, dx, dy, dz, dA, dB, dC, aV, aW, dD, dE, dF, dG int64
	var dH, dI, O, P, dJ, dK, dL, dM, aX, aY, aZ, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, Q, R, dZ, d0, d1, d2, a0, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, S, T, a1, a2, a3, a4, a5, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, a6, a7, ek, el, em, en, eo, ep, a8 int64
	var eq, er, es, et, eu, a9, ba, ev, ew, e, ex, ey, ez, eA, bb, bc float64
	var eB, eC, eD, eE, eF, eG, bd, be, eH, eI, bf, bg, eJ, eK, eL, eM float64
	_ = bH
	bh = m.G0
	b = bh - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+1312)) < 131073 {
		goto g
	}
	Fn8678(m, b+1312)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cj
	Fn10157(m, b+1280, b+880, 130952, 3981696)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aF
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ck
	aG = aF & 4294967295
	if aG != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bl = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(eq))))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bl)
	c = U
v:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cq
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = A
	V = 0
	er = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto w
	}
	i = V
x:
	if i == 0 {
		j = V
		goto y
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bo
y:
	if j == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[69])))
	if int32(uint32(B)>>16) != j {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	W = c + bp
	X = B & 65535
	Y = X << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cs
	es = *(*float64)(unsafe.Add(a, uint32(W+Y+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = es
z:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aH
	Fn10157(m, b+1216, b+832, 449312, 3981840)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cw
	bs = Fn10129(m, b+816, 265392, 3)
	a = m.M
	if bs == 0 {
		goto A
	}
	a9 = float64(246384)
	ba = float64(246344)
B:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = a9
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cR
	ad = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto C
	}
	n = ad
D:
	if n == 0 {
		o = ad
		goto E
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bD
E:
	if o == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[70])))
	if int32(uint32(D)>>16) != o {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ae = c + bE
	af = D & 65535
	ag = af << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cT
	ew = *(*float64)(unsafe.Add(a, uint32(ae+ag+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ew
F:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cZ
	Fn9870(m, b+1088, b+736, b+720, b+704)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	p = base.I32_wrap_i64(aG)
	bH = base.B2i32(p != 72)
	e = float64(0)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = e
	if p != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bI = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ex))))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(bI)
I:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if c4 != 1 {
		goto j
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if c5 != 1 {
		goto j
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.F64_lt(ey, ez) != 0 {
		goto k
	}
J:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ef
	aB = 0
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eg == 7 {
		goto K
	}
	y = aB
L:
	if y == 0 {
		z = aB
		goto M
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cd
M:
	if z == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[71])))
	if int32(uint32(J)>>16) != z {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aC = c + ce
	aD = J & 65535
	aE = aD << 3
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eh
	eM = *(*float64)(unsafe.Add(a, uint32(aC+aE+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eM
N:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ek
	Fn9870(m, b+1088, b+624, b+608, b+592)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ch == 0 {
		goto O
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
P:
	m.G0 = b + 3360
	return
a:
	return
u:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cm
	Fn9872(m, b+1088, b+864)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = co
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	c = bn
	goto v
w:
	i = base.I32_trunc_sat_f64_u(er)
	goto x
h:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	Fn9162(m, b+1088, b+848, 444352, 3981768)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto z
A:
	Z = 0
	et = *(*float64)(unsafe.Add(a, uint32(l2)))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cx == 7 {
		goto Q
	}
	k = Z
R:
	if k == 0 {
		l = Z
		goto S
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bt
S:
	if l == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[72])))
	if int32(uint32(C)>>16) != l {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aa = c + bu
	ab = C & 65535
	ac = ab << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cy
	eu = *(*float64)(unsafe.Add(a, uint32(aa+ac+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eu
T:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aJ
	Fn10157(m, b+1184, b+784, 449312, 3981984)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	bx = Fn10129(m, b+768, 250056, 4)
	a = m.M
	if bx == 0 {
		goto U
	}
	a9 = float64(25632)
	ba = float64(246304)
	goto B
Q:
	k = base.I32_trunc_sat_f64_u(et)
	goto R
m:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cA
	Fn9162(m, b+1088, b+800, 444352, 3981912)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto T
U:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	Fn10155(m, b+1168, b+112, 444352, 3982056, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	Fn10157(m, b+1152, b+96, 449312, 3982128)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if cH&4294967167 != 67 {
		goto V
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cJ
W:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aN
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4691464932871372800
	Fn10143(m, b+1120, 3, b+1040)
	a = m.M
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	aQ = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	Fn9118(m, b+1024, b+64, b+48, b+32, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	Fn10015(m, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	Fn9072(m, b+1088, b+80)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto W
C:
	n = base.I32_trunc_sat_f64_u(ev)
	goto D
i:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cV
	Fn9162(m, b+1088, b+752, 241168, 3982200)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto F
H:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	Fn9872(m, b+1088, b+688)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c3
	goto I
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = e
	if p != 72 {
		goto X
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(e)
Y:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	ai = base.I32_trunc_sat_f64_u(eA)
	E = c + ai
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bM) <= uint32(f) {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bN) <= uint32(f) {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bO+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
d:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aT
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ds
	if base.I32_wrap_i64(aT) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ai)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	dt = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dt
	Fn9424(m, b+1168, b+480, f)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
aa:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dv
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dw
	if 1 < uint64(N+-1) {
		goto ab
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto p
	}
b:
	e = base.F64_add(e, float64(1))
	goto G
j:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	bK = Fn10149(m, b+672, b+656)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != -1 {
		goto J
	}
	goto k
c:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
	goto d
X:
	if p&-129 != 67 {
		goto ac
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dj
	Fn9060(m, b+1088, b+544, b+528)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dl
	goto e
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ad
	}
	ah = 0
ae:
	f = ah
	goto Y
ad:
	ah = -1
	goto ae
o:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dd
	Fn9878(m, b+1088, b+512, b+496)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = df
	goto e
Z:
	if h&4398046511104 != 0 {
		aj = b + 1088
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
ac:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dp
	Fn9878(m, b+1088, b+576, b+560)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dr
	goto e
p:
	if base.F64_gt(e, float64(0)) == 0 {
		goto af
	}
	ak = 0
	eB = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dz == 7 {
		goto ag
	}
	q = ak
ah:
	if q == 0 {
		r = ak
		goto ai
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bU
ai:
	if r == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3982272+r<<2&28)))
	if int32(uint32(F)>>16) != r {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	al = c + bV
	am = F & 65535
	an = am << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dA
	eC = *(*float64)(unsafe.Add(a, uint32(al+an+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eC
aj:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dE
	Fn9881(m, b+1088, b+432, b+416)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
af:
	ao = 0
	eD = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto ak
	}
	s = ao
al:
	if s == 0 {
		t = ao
		goto am
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bY
am:
	if t == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3982344+t<<2&28)))
	if int32(uint32(G)>>16) != t {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ap = c + bZ
	aq = G & 65535
	ar = aq << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dG
	eE = *(*float64)(unsafe.Add(a, uint32(ap+ar+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eE
an:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dM
	Fn9870(m, b+1088, b+384, b+368, b+352)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = e
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if base.I32_wrap_i64(aX) != 4 {
		goto ao
	}
	aY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aZ
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	Fn9070(m, b+1088, 1, b+320, b+304)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dQ
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	be = eF
ap:
	if base.F64_lt(e, be) != 0 {
		goto f
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dU
	at = 0
	eH = *(*float64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV == 7 {
		goto aq
	}
	u = at
ar:
	if u == 0 {
		v = at
		goto as
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b4
as:
	if v == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3982416+v<<2&28)))
	if int32(uint32(H)>>16) != v {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	au = c + b5
	av = H & 65535
	aw = av << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dW
	eI = *(*float64)(unsafe.Add(a, uint32(au+aw+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eI
at:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d2
	Fn9870(m, b+928, b+272, b+256, b+240)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(a0+-1) {
		goto au
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto f
	}
	goto b
ab:
	if N == 0 {
		goto b
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dy
	bT = Fn10003(m, b+464)
	a = m.M
	if bT == 0 {
		goto b
	}
	goto p
ag:
	q = base.I32_trunc_sat_f64_u(eB)
	goto ah
q:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	Fn9162(m, b+1088, b+448, 444040, 3982272)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto aj
ak:
	s = base.I32_trunc_sat_f64_u(eD)
	goto al
r:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dI
	Fn9162(m, b+1088, b+400, 443768, 3982344)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto an
ao:
	if aX == 1 {
		as = b + 1264
		goto av
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dS
	Fn9067(m, b+1088, b+336)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	as = b + 1088
av:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	eG = *(*float64)(unsafe.Add(a, uint32(as)))
	bd = base.F64_add(eG, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = bd
	be = bd
	goto ap
f:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d6
	ax = 0
	eJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 7 {
		goto aw
	}
	w = ax
ax:
	if w == 0 {
		x = ax
		goto ay
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b9
ay:
	if x == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3982488+x<<2&28)))
	if int32(uint32(I)>>16) != x {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ay = c + ca
	az = I & 65535
	aA = az << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d8
	eK = *(*float64)(unsafe.Add(a, uint32(ay+aA+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eK
az:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = S
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e
	a2 = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a4
	a5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	Fn9933(m, b+1088, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
aq:
	u = base.I32_trunc_sat_f64_u(eH)
	goto ar
s:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dY
	Fn9162(m, b+1088, b+288, 444136, 3982416)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto at
au:
	if a0 == 0 {
		goto b
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d4
	b8 = Fn10003(m, b+224)
	a = m.M
	if b8 == 0 {
		goto b
	}
	goto f
aw:
	w = base.I32_trunc_sat_f64_u(eJ)
	goto ax
t:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	Fn9162(m, b+1088, b+208, 241168, 3982488)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto az
K:
	y = base.I32_trunc_sat_f64_u(eL)
	goto L
l:
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ej
	Fn9162(m, b+1088, b+640, 241168, 3982560)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto N
O:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto P
}
func Fn9760(m *base.Module) {
	b := m.M
	var aM, aN, a, o, aO, aP, aQ, aR, p, q, aS, i, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, k, a1, g, a2, a3, a4, a5, a6, a7 int32
	var d, r, a8, a9, ba, s, f, t, u, bb, bc, v, bd, be, w, bf int64
	var bg, x, y, bh, bi, bj, bk, bl, bm, l, z, bn, bo, bp, bq, br int64
	var A, B, j, C, bs, bt, D, bu, bv, bw, E, c, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, bx, by, U, bz, bA, V int64
	var bB, bC, W, bD, bE, X, bF, bG, Y, bH, bI, Z, bJ, bK, aa, bL int64
	var bM, ab, bN, bO, ac, bP, bQ, ad, bR, bS, ae, bT, bU, af, bV, bW int64
	var ag, bX, bY, ah, bZ, b0, ai, b1, b2, aj, b3, b4, ak, b5, b6, al int64
	var am, b7, b8, b9, ca, an, e, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, n, cb int64
	var cc, h, aL, cd, ce int64
	var cf float64
	_, _, _, _, _, _, _ = aR, aV, aW, a3, a4, a6, a7
	aM = 0
	d = 0
	aN = m.G0
	a = aN - 2560
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = d
	o = *(*int32)(unsafe.Add(b, _consts[73]))
	aO = Fn10113(m, o+112, aM)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(aO)
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = r
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a8
	Fn9733(m, a+2528, a+1376)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, _consts[74])) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, _consts[75])) = ba
	s = 4697862509997064192
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = s
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = f
	t = 4697863334630785024
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = f
	Fn9234(m, a+2544, a+1360, a+1344)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = f
	u = 4697864159264505856
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = f
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bc
	Fn9234(m, a+2528, a+1328, a+1312)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = f
	v = 4697865258776133632
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = f
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = be
	Fn9234(m, a+2512, a+1296, a+1280)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = f
	w = 4697865911611162624
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = f
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bg
	Fn9234(m, a+2496, a+1264, a+1248)
	b = m.M
	x = 4697488263726759936
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = f
	y = 4697488504244928512
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bi
	Fn9732(m, a+2096, a+1232, a+1216, a+1200)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[76])) = bj
	aR = 0
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[77])) = bk
	p = a + 2096
	q = 4
	Fn9120(m, p, q)
	b = m.M
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bm
	aS = *(*int32)(unsafe.Add(b, _consts[1]))
	cf = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	i = aS + base.I32_trunc_sat_f64_u(cf)
	l = 4697866804964360192
	*(*int64)(unsafe.Add(b, uint32(i)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = l
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = l
	*(*int64)(unsafe.Add(b, uint32(i)+48)) = 4697866839324098560
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = 1128481603
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(q)
	aT = Fn10115(m, 1191208)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(aT)
	z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = z
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bp
	Fn9394(m, p, a+1184, 6347328, a+1168)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, _consts[78])) = bq
	aW = 8
	br = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, _consts[79])) = br
	A = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = A
	B = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = B
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = j
	C = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = j
	Fn9870(m, a+2096, a+1152, a+1136, a+1120)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[82])) = bs
	aY = 0
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[83])) = bt
	aZ = Fn10113(m, o+113, aY)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(aZ)
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = D
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bu
	Fn9734(m, a+2096, a+1104)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[84])) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[85])) = bw
	E = 4697867354720174080
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = E
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	F = 4697867698317557760
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	k = a + 2096
	Fn9234(m, k, a+1088, a+1072)
	b = m.M
	G = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = H
	I = 4697868488591540224
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = G
	Fn9234(m, k, a+1056, a+1040)
	b = m.M
	J = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = K
	L = 4697868900908400640
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = J
	Fn9234(m, k, a+1024, a+1008)
	b = m.M
	N = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = O
	P = 4697869656822644736
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = N
	Fn9234(m, k, a+992, a+976)
	b = m.M
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = R
	S = 4697870412736888832
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Q
	Fn9234(m, a+2480, a+960, a+944)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	T = 4697871168651132928
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = by
	Fn9234(m, a+2464, a+928, a+912)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	U = 4697871855845900288
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bA
	Fn9234(m, a+2448, a+896, a+880)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	V = 4697872439961452544
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bC
	Fn9234(m, a+2432, a+864, a+848)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	W = 4697873161515958272
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bE
	Fn9234(m, a+2416, a+832, a+816)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	X = 4697873539473080320
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bG
	Fn9234(m, a+2400, a+800, a+784)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	Y = 4697873917430202368
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bI
	Fn9234(m, a+2384, a+768, a+752)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	Z = 4697874329747062784
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bK
	Fn9234(m, a+2368, a+736, a+720)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	aa = 4697874707704184832
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bM
	Fn9234(m, a+2352, a+704, a+688)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	ab = 4697875120021045248
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bO
	Fn9234(m, a+2336, a+672, a+656)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	ac = 4697875601057382400
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bQ
	Fn9234(m, a+2320, a+640, a+624)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	ad = 4697876047733981184
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bS
	Fn9234(m, a+2304, a+608, a+592)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	ae = 4697876838007963648
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bU
	Fn9234(m, a+2288, a+576, a+560)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	af = 4697877628281946112
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bW
	Fn9234(m, a+2272, a+544, a+528)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	ag = 4697878384196190208
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bY
	Fn9234(m, a+2256, a+512, a+496)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	ah = 4697878899592265728
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b0
	Fn9234(m, a+2240, a+480, a+464)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	ai = 4697879346268864512
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b2
	Fn9234(m, a+2224, a+448, a+432)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	aj = 4697879621146771456
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b4
	Fn9234(m, a+2208, a+416, a+400)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	ak = 4697880789377875968
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b6
	Fn9234(m, a+2192, a+384, a+368)
	b = m.M
	al = 4697488229367021568
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	am = 4697488504244928512
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b8
	Fn9732(m, k, a+352, a+336, a+320)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[86])) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[87])) = ca
	an = 4697881270414213120
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = an
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = e
	ao = 4697881751450550272
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	g = a + 2096
	Fn9234(m, g, a+304, a+288)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aq
	ar = 4697882473005056000
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ap
	Fn9234(m, g, a+272, a+256)
	b = m.M
	as = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = at
	au = 4697883160199823360
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = as
	Fn9234(m, g, a+240, a+224)
	b = m.M
	av = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aw
	ax = 4697883881754329088
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = av
	Fn9234(m, g, a+208, a+192)
	b = m.M
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = az
	aA = 4697884465869881344
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ay
	Fn9234(m, g, a+176, a+160)
	b = m.M
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aC
	aD = 4697885221784125440
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aB
	Fn9234(m, g, a+144, a+128)
	b = m.M
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aF
	aG = 4697885943338631168
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aE
	Fn9234(m, g, a+112, a+96)
	b = m.M
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aI
	aJ = 4697488229367021568
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e
	aK = 4697488504244928512
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aH
	Fn9732(m, g, a+80, a+64, a+48)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 8
	n = 195
	*(*int64)(unsafe.Add(b, _consts[88])) = n
	a4 = 0
	*(*int64)(unsafe.Add(b, _consts[89])) = 4697886767972352000
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[90])) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[91])) = cc
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = h
	aL = 4697886871051567104
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	Fn9732(m, a+2096, a+32, a+16, a)
	b = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		a6 = 8
		cd = *(*int64)(unsafe.Add(b, uint32(a)+2104))
		*(*int64)(unsafe.Add(b, _consts[92])) = cd
		a7 = 0
		ce = *(*int64)(unsafe.Add(b, uint32(a)+2096))
		*(*int64)(unsafe.Add(b, _consts[93])) = ce
		*(*int64)(unsafe.Add(b, _consts[94])) = 1
		*(*int64)(unsafe.Add(b, _consts[95])) = 0
		m.G0 = a + 2560
		return
	}
a:
	return
}
