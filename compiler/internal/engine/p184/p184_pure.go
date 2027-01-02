package p184

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p183"
	"math"
	"unsafe"
)

func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a2, b, a3, a4, O, c, e, a5, f, t, a6, P, Q, R, a7, a8 int32
	var a9, S, ba, bb, bc, bd, T, g, be, h, u, bf, U, V, W, bg int32
	var bh, bi, bj, bk, v, X, bl, bm, bn, bo, Y, i, bp, j, w, bq int32
	var Z, aa, ab, br, bs, bt, bu, ac, k, bv, l, x, bw, ad, ae, af int32
	var bx, by, bz, bA, bB, ag, n, bC, o, y, bD, ah, ai, aj, bE, bF int32
	var ak, p, bG, q, z, bH, al, am, an, bI, bJ, bK, bL, A, B, r int32
	var bM, s, C, bN, ao, ap, aq, bO, bP, ar, bQ, bR, as, bS, bT, bU int32
	var bV, bW, bX int32
	var d, bY, bZ, b0, b1, b2, b3, D, E, at, au, b4, b5, av, b6, b7 int64
	var aw, b8, b9, ca, ax, ay, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, F, G, az, aA, cv, cw int64
	var aB, cx, cy, aC, aD, cz, cA, aE, cB, cC, cD, cE, cF, cG, cH, cI int64
	var aF, aG, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aH, aI, aJ, aK int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, H, I int64
	var aL, aM, c7, c8, c9, da, db, dc, dd, de, df, dg, J, K, aN, aO int64
	var dh, di, dj, dk, dl, dm, aP, aQ, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, L, N, aR, aS, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, aT, dL, dM, dN, aU, aV, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ int64
	var d0, d1, aW, aX, d2, d3, d4, aY, aZ, a0, a1, d5, d6, d7, d8, d9 float64
	var ea, eb, ec, ed, ee, ef float64
	a2 = m.G0
	b = a2 - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a3-(b+1440)) < 131073 {
		goto e
	}
	Fn8678(m, b+1440)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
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
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bZ
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto p
	}
	e = O
q:
	if e == 0 {
		f = O
		goto r
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a5
r:
	if f == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(t)>>16) != f {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	P = c + a6
	Q = t & 65535
	R = Q << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b1
	d1 = *(*float64)(unsafe.Add(a, uint32(P+R+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = d1
s:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = D
	at = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = D
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b4
	Fn9870(m, b+1424, b+992, b+976, b+960)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(av+-1) {
		goto t
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		goto b
	}
u:
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cq
	T = 0
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto v
	}
	g = T
w:
	if g == 0 {
		h = T
		goto x
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = be
x:
	if h == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(u)>>16) != h {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	U = c + bf
	V = u & 65535
	W = V << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cs
	d4 = *(*float64)(unsafe.Add(a, uint32(U+W+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = d4
y:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = F
	az = 4636666922610458624
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cv
	Fn9870(m, b+1200, b+912, b+896, b+880)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aB+-1) {
		goto z
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto c
	}
d:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dc
	ag = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto A
	}
	n = ag
B:
	if n == 0 {
		o = ag
		goto C
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bC
C:
	if o == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[4])))
	if int32(uint32(y)>>16) != o {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ah = c + bD
	ai = y & 65535
	aj = ai << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = de
	ea = *(*float64)(unsafe.Add(a, uint32(ah+aj+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ea
D:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = J
	aN = 4688823493624594432
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = K
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aN
	Fn9870(m, b+1264, b+784, b+768, b+752)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ak = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto E
	}
	p = ak
F:
	if p == 0 {
		q = ak
		goto G
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bG
G:
	if q == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[5])))
	if int32(uint32(z)>>16) != q {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	al = c + bH
	am = z & 65535
	an = am << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dk
	ec = *(*float64)(unsafe.Add(a, uint32(al+an+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ec
H:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = do
	Fn9881(m, b+1280, b+720, b+704)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bK == 0 {
		goto I
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ds
	Fn9166(m, b+1408, b+688, 136600, b+672, 3641928, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = du
	A = 0
	B = Fn10106(m, A, 2)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dw
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto J
	}
	r = A
K:
	if r == 0 {
		s = A
		goto L
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bM
L:
	if s == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[6])))
	if int32(uint32(C)>>16) != s {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ao = c + bN
	ap = C & 65535
	aq = ap << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dy
	ee = *(*float64)(unsafe.Add(a, uint32(ao+aq+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ee
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = N
	aR = 4681715013512069120
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aS
	Fn9876(m, b+1072, b+640, b+624, b+608, b+592)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dG
	ar = 0
	Fn10112(m, B, ar, b+576)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+B))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(B)
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if bQ == ar {
		goto M
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dK
	Fn9166(m, b+1312, b+560, 146936, b+544, 3642072, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	as = c + l1
	ef = *(*float64)(unsafe.Add(a, uint32(as)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ef
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dL
	Fn10157(m, b+1376, b+528, 376, 3642144)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dN
	Fn8763(m, b+1040, b+512)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aU
	aV = 4687676015802056704
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dR
	Fn9218(m, b+1360, b+496, b+480, b+464)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dZ
	Fn9876(m, l0, b+448, b+432, b+416, b+400)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
l:
	m.G0 = b + 3488
	return
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(d0)
	goto q
f:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b3
	Fn9162(m, b+1264, b+1008, 310312, 3641208)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto s
M:
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = c + l1
	d2 = *(*float64)(unsafe.Add(a, uint32(S)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = d2
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	Fn10157(m, b+1376, b+128, 376, 3641280)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn8763(m, b+1232, b+112)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ax
	ay = 4687676015802056704
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	Fn9218(m, b+1360, b+96, b+80, b+64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto l
t:
	if av == 0 {
		goto b
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b7
	a9 = Fn10003(m, b+944)
	a = m.M
	if a9 != 0 {
		goto u
	}
	goto b
v:
	g = base.I32_trunc_sat_f64_u(d3)
	goto w
g:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cu
	Fn9162(m, b+1264, b+928, 267832, 3641352)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto y
c:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aC
	aD = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aD
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aC
	Fn9906(m, b+1168, b+848, b+832)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(aE+-1) {
		goto N
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto d
	}
m:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cE
	v = 0
	X = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+X))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(X)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if bl == v {
		goto O
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cI
	Fn9166(m, b+1312, b+384, 146936, b+368, 3641424, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bn == 0 {
		goto P
	}
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aG
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	Fn9166(m, b+1360, b+352, 46288, b+336, 3641496, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cO
	Y = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cP == 7 {
		goto Q
	}
	i = Y
R:
	if i == 0 {
		j = Y
		goto S
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bp
S:
	if j == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(w)>>16) != j {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Z = c + bq
	aa = w & 65535
	ab = aa << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cQ
	d6 = *(*float64)(unsafe.Add(a, uint32(Z+ab+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = d6
T:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aJ
	aK = 4681629801360916480
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	Fn9876(m, b+1296, b+304, b+288, b+272, b+256)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if bt == 0 {
		goto U
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	Fn9166(m, b+1264, b+240, 146776, b+224, 3641640, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c2
	ac = 0
	d7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c3 == 7 {
		goto V
	}
	k = ac
W:
	if k == 0 {
		l = ac
		goto X
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bv
X:
	if l == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[8])))
	if int32(uint32(x)>>16) != l {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ad = c + bw
	ae = x & 65535
	af = ae << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c4
	d8 = *(*float64)(unsafe.Add(a, uint32(ad+af+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = d8
Y:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = I
	aL = 4681602313570222080
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	Fn9876(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto l
z:
	if aB == 0 {
		goto c
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	bi = Fn10003(m, b+864)
	a = m.M
	if bi != 0 {
		goto d
	}
	goto c
N:
	if aE == 0 {
		goto m
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cC
	bk = Fn10003(m, b+816)
	a = m.M
	if bk != 0 {
		goto d
	}
	goto m
U:
	Fn10017(m, 42, 96824)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	i = base.I32_trunc_sat_f64_u(d5)
	goto R
n:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cS
	Fn9162(m, b+1264, b+320, 310360, 3641568)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto T
V:
	k = base.I32_trunc_sat_f64_u(d7)
	goto W
o:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	Fn9162(m, b+1264, b+208, 245008, 3641712)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto Y
A:
	n = base.I32_trunc_sat_f64_u(d9)
	goto B
h:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dg
	Fn9162(m, b+1264, b+800, 265360, 3641784)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto D
E:
	p = base.I32_trunc_sat_f64_u(eb)
	goto F
i:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dm
	Fn9162(m, b+1264, b+736, 244960, 3641856)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto H
J:
	r = base.I32_trunc_sat_f64_u(ed)
	goto K
j:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dA
	Fn9162(m, b+1264, b+656, 245008, 3642000)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, b, aq, ar, E, c, g, as, h, t, at, F, G, H, au, av int32
	var I, i, aw, j, u, ax, J, K, L, ay, N, az, v, O, f, w int32
	var P, aA, aB, aC, aD, aE, aF, k, l, Q, aG, aH, n, x, aI, R int32
	var S, T, aJ, U, aK, aL, aM, aN, aO, aP, aQ, V, aR, aS, aT, W int32
	var o, aU, p, y, aV, X, Y, Z, aW, aa, aX, aY int32
	var d, aZ, a0, a1, a2, ab, ac, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var z, bc, bd, be, bf, bg, bh, ad, ae, q, bi, bj, bk, bl, bm, bn int64
	var bo, bp, r, bq, br, bs, bt, af, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, A, bD, bE, bF, bG, bH, ag, bI, bJ, ah, bK, bL, e, bM, B int64
	var ai, bN, bO, s, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var C, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, aj, cc, cd, ak, al, am, an, ce, ao, cf, D, cg float64
	var ch float64
	ap = m.G0
	b = ap - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+736)) < 131073 {
		goto d
	}
	Fn8678(m, b+736)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto n
	}
	g = E
o:
	if g == 0 {
		h = E
		goto p
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = as
p:
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(t)>>16) != h {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + at
	G = t & 65535
	H = G << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	b9 = *(*float64)(unsafe.Add(a, uint32(F+H+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = b9
q:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	Fn9881(m, b+720, b+480, b+464)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	I = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 7 {
		goto r
	}
	i = I
s:
	if i == 0 {
		j = I
		goto t
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aw
t:
	if j == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(u)>>16) != j {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + ax
	K = u & 65535
	L = K << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	N = J + L + u&65528 + 8
	z = a8
u:
	cb = *(*float64)(unsafe.Add(a, uint32(N)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	Fn9870(m, b+688, b+432, b+416, b+400)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = 0
	O = Fn10106(m, v, 2)
	a = m.M
	f = c + O
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	aj = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aj
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto v
	}
	w = v
w:
	P = c + w
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
g:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aB == 0 {
		goto x
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	Fn10157(m, b+624, b+384, 111680, 3523344)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	Fn9881(m, b+608, b+368, b+352)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	Fn9870(m, b+592, b+336, b+320, b+304)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
y:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = by
	if w != 0 {
		goto z
	}
	n = 0
A:
	if n == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+3523272+n<<2&28)))
	if int32(uint32(x)>>16) != n {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = c + aI
	S = x & 65535
	T = S << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	U = R + T + x&65528 + 8
	A = bz
B:
	cd = *(*float64)(unsafe.Add(a, uint32(U)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	Fn9870(m, b+528, b+192, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ag+-1) {
		goto C
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+528))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto g
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM != 1 {
		goto j
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ah+-1) {
		goto D
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+688))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto k
	}
j:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aS == 0 {
		goto E
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn9166(m, b+704, b+112, 128816, b+96, 3523416, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bV
	W = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bW == 7 {
		goto F
	}
	o = W
G:
	if o == 0 {
		p = W
		goto H
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aU
H:
	if p == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[12])))
	if int32(uint32(y)>>16) != p {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	X = c + aV
	Y = y & 65535
	Z = Y << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	aa = X + Z + y&65528 + 8
	C = bX
I:
	ch = *(*float64)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	Fn9876(m, l0, b+64, b+48, b+32, b+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
J:
	m.G0 = b + 2784
	return
a:
	return
n:
	g = base.I32_trunc_sat_f64_u(b8)
	goto o
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	Fn9162(m, b+592, b+496, 244960, 3523128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(ca)
	goto s
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	Fn9162(m, b+592, b+448, 264544, 3523200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	N = b + 592
	z = bb
	goto u
v:
	w = base.I32_trunc_sat_f64_u(cc)
	goto w
x:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	Fn9881(m, b+640, b+288, b+272)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = Fn10049(m, aA, 72)
	a = m.M
	l = c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	Fn10109(m, k, Q, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(k)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	Fn9301(m, b+592, b+240, b+224)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto y
z:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	n = aH
	goto A
h:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	Fn9162(m, b+592, b+208, 264544, 3523272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	U = b + 592
	A = bC
	goto B
C:
	if ag == 0 {
		goto i
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	aL = Fn10003(m, b+144)
	a = m.M
	if aL != 0 {
		goto g
	}
	goto i
E:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = D
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	goto J
b:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aj
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	bN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn9424(m, b+592, b, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = bO
	D = cf
	goto c
m:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aP == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(c+aQ)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto K
	}
	s = 1
	D = base.F64_reinterpret_i64(e)
	goto c
k:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		goto b
	}
	goto m
D:
	if ah == 0 {
		goto m
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	aN = Fn10003(m, b+128)
	a = m.M
	if aN != 0 {
		goto j
	}
	goto k
K:
	if e&4398046511104 == 0 {
		goto L
	}
	V = b + 592
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+592))
	B = bM
	ao = ce
M:
	if base.I32_wrap_i64(B) != 0 {
		s = B
		D = ao
		goto c
	}
	goto b
L:
	B = int64(uint64(e)>>43) & 255
	ao = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto M
F:
	o = base.I32_trunc_sat_f64_u(cg)
	goto G
l:
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	Fn9162(m, b+592, b+80, 245008, 3523488)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	aa = b + 592
	C = b0
	goto I
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, bq, br, bs, X, c, e, bt, f, B, bu, Y, Z, aa, bv int32
	var bw, bx, by, ab, g, bz, h, C, bA, ac, ad, ae, bB, bC, bD, af int32
	var i, bE, j, D, bF, ag, ah, ai, bG, bH, bI, aj, k, bJ, l, E int32
	var bK, ak, al, am, bL, bM, an, n, bN, o, F, bO, ao, ap, aq, bP int32
	var bQ, bR, bS, bT, bU, ar, p, bV, q, G, bW, as, at, au, bX, bY int32
	var bZ, av, r, b0, s, H, b1, aw, ax, ay, b2, b3, b4, az, t, b5 int32
	var u, I, b6, aA, aB, aC, b7, b8, b9, ca, aD, v, cb, w, J, cc int32
	var aE, aF, aG, cd, ce, cf, aH, x, cg, y, K, ch, aI, aJ, aK, ci int32
	var cj, ck, aL, z, cl, A, L, cm, aM, aN, aO, cn, co, cp int32
	var d, cq, cr, cs, ct, cu, aP, aQ, cv, cw, cx, cy, cz, cA, aR, cB int64
	var cC, cD, cE, cF, cG, aS, aT, cH, cI, aU, aV, aW, aX, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, N, O, aY, aZ, cR, cS, a0, cT, cU, cV, cW int64
	var cX, cY, a1, a2, cZ, c0, c1, c2, c3, c4, c5, c6, P, Q, a3, a4 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, R, S int64
	var a5, a6, dl, dm, dn, do, dp, dq, dr, ds, a7, a8, T, U, a9, ba int64
	var dt, du, dv, dw, dx, dy, dz, dA, bb, bc, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, bd, be, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var bf, bg, bh, bi, dV, dW, dX, dY, dZ, d0, V, W, bj, bk, d1, d2 int64
	var d3, d4 int64
	var d5, d6, bl, bm, d7, d8, d9, ea, bn, bo, eb, ec, ed, ee, ef, eg float64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq float64
	bp = m.G0
	b = bp - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bq-(b+1120)) < 131073 {
		goto c
	}
	Fn8678(m, b+1120)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
s:
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cq == 7 {
		goto t
	}
	e = X
u:
	if e == 0 {
		f = X
		goto v
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bt
v:
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if f == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[13])))
	if int32(uint32(B)>>16) != f {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	Y = c + bu
	Z = B & 65535
	aa = Z << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cs
	d6 = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d6
w:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cw
	Fn9881(m, b+1088, b+848, b+832)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if cr == 0 {
		goto x
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	Fn9166(m, b+1072, b+816, 111736, b+800, 3541776, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aR+-1) {
		goto y
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto b
	}
e:
	af = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cN == 7 {
		goto z
	}
	i = af
A:
	if i == 0 {
		j = af
		goto B
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bE
B:
	if j == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[14])))
	if int32(uint32(D)>>16) != j {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ag = c + bF
	ah = D & 65535
	ai = ah << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cO
	ea = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ea
C:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	aY = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cR
	Fn9870(m, b+960, b+656, b+640, b+624)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(a0+-1) {
		goto D
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto g
	}
h:
	ar = 0
	ef = *(*float64)(unsafe.Add(a, uint32(l1)))
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dh == 7 {
		goto E
	}
	p = ar
F:
	if p == 0 {
		q = ar
		goto G
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bV
G:
	if q == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[15])))
	if int32(uint32(G)>>16) != q {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	as = c + bW
	at = G & 65535
	au = at << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = di
	eg = *(*float64)(unsafe.Add(a, uint32(as+au+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eg
H:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	Fn10157(m, b+1024, b+416, 214544, 3542352)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a5
	a6 = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = do
	Fn9870(m, b+992, b+400, b+384, b+368)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	av = 0
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dp == 7 {
		goto I
	}
	r = av
J:
	if r == 0 {
		s = av
		goto K
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b0
K:
	if s == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[16])))
	if int32(uint32(H)>>16) != s {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aw = c + b1
	ax = H & 65535
	ay = ax << 3
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dq
	ei = *(*float64)(unsafe.Add(a, uint32(aw+ay+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ei
L:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	Fn10157(m, b+992, b+336, 214544, 3542496)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = du
	Fn9870(m, b+992, b+320, b+304, b+288)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dw
	az = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dx == 7 {
		goto M
	}
	t = az
N:
	if t == 0 {
		u = az
		goto O
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b5
O:
	if u == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[17])))
	if int32(uint32(I)>>16) != u {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aA = c + b6
	aB = I & 65535
	aC = aB << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dy
	ek = *(*float64)(unsafe.Add(a, uint32(aA+aC+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ek
P:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dC
	Fn9881(m, b+992, b+256, b+240)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dE
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if b9 == 0 {
		goto Q
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dI
	Fn9166(m, b+1008, b+224, 127048, b+208, 3542640, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aD = 0
	el = *(*float64)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dJ == 7 {
		goto R
	}
	v = aD
S:
	if v == 0 {
		w = aD
		goto T
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cb
T:
	if w == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[18])))
	if int32(uint32(J)>>16) != w {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aE = c + cc
	aF = J & 65535
	aG = aF << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dK
	em = *(*float64)(unsafe.Add(a, uint32(aE+aG+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = em
U:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn10157(m, b+1040, b+176, 214584, 3542784)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dQ
	Fn9881(m, b+992, b+160, b+144)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aH = 0
	en = *(*float64)(unsafe.Add(a, uint32(l1)))
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dR == 7 {
		goto V
	}
	x = aH
W:
	if x == 0 {
		y = aH
		goto X
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cg
X:
	if y == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[19])))
	if int32(uint32(K)>>16) != y {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aI = c + ch
	aJ = K & 65535
	aK = aJ << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dS
	eo = *(*float64)(unsafe.Add(a, uint32(aI+aK+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eo
Y:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	Fn10157(m, b+992, b+112, 214584, 3542928)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	Fn9881(m, b+992, b+96, b+80)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
Z:
	aL = 0
	ep = *(*float64)(unsafe.Add(a, uint32(l1)))
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dX == 7 {
		goto aa
	}
	z = aL
ab:
	if z == 0 {
		A = aL
		goto ac
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cl
ac:
	if A == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[20])))
	if int32(uint32(L)>>16) != A {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aM = c + cm
	aN = L & 65535
	aO = aN << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dY
	eq = *(*float64)(unsafe.Add(a, uint32(aM+aO+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eq
o:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = W
	bj = 4681588019919060992
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d4
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	co = m.ExcPending
	if co == 0 {
		m.G0 = b + 3168
		return
	}
a:
	return
t:
	e = base.I32_trunc_sat_f64_u(d5)
	goto u
d:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cu
	Fn9162(m, b+992, b+864, 269720, 3541704)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto w
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = 0
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cD == 7 {
		goto ae
	}
	g = ab
af:
	if g == 0 {
		h = ab
		goto ag
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bz
ag:
	if h == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[21])))
	if int32(uint32(C)>>16) != h {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ac = c + bA
	ad = C & 65535
	ae = ad << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	d8 = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d8
ah:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aS
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cI
	Fn10157(m, b+992, b+752, 111736, 3541920)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aV
	aW = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aW
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cL
	Fn9876(m, b+992, b+736, b+720, b+704, b+688)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto e
y:
	if aR == 0 {
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cC
	by = Fn10003(m, b+784)
	a = m.M
	if by != 0 {
		goto e
	}
	goto b
ae:
	g = base.I32_trunc_sat_f64_u(d7)
	goto af
p:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	Fn9162(m, b+992, b+768, 270080, 3541848)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto ah
z:
	i = base.I32_trunc_sat_f64_u(d9)
	goto A
f:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cQ
	Fn9162(m, b+992, b+672, 264544, 3541992)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto C
g:
	aj = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l1)))
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cV == 7 {
		goto ai
	}
	k = aj
aj:
	if k == 0 {
		l = aj
		goto ak
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bJ
ak:
	if l == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[22])))
	if int32(uint32(E)>>16) != l {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ak = c + bK
	al = E & 65535
	am = al << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cW
	ec = *(*float64)(unsafe.Add(a, uint32(ak+am+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ec
al:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c0
	Fn9881(m, b+1056, b+576, b+560)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c2
	an = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c3 == 7 {
		goto am
	}
	n = an
an:
	if n == 0 {
		o = an
		goto ao
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bN
ao:
	if o == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[23])))
	if int32(uint32(F)>>16) != o {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ao = c + bO
	ap = F & 65535
	aq = ap << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c4
	ee = *(*float64)(unsafe.Add(a, uint32(ao+aq+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ee
ap:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = P
	a3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a3
	a4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = da
	Fn9876(m, b+992, b+528, b+512, b+496, b+480)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bR == 0 {
		goto ad
	}
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = de
	Fn9166(m, b+992, b+464, 127048, b+448, 3542208, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dg
	goto Z
D:
	if a0 == 0 {
		goto h
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cU
	bI = Fn10003(m, b+608)
	a = m.M
	if bI == 0 {
		goto h
	}
	goto g
ai:
	k = base.I32_trunc_sat_f64_u(eb)
	goto aj
q:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cY
	Fn9162(m, b+992, b+592, 244960, 3542064)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto al
am:
	n = base.I32_trunc_sat_f64_u(ed)
	goto an
r:
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	Fn9162(m, b+992, b+544, 308016, 3542136)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ap
E:
	p = base.I32_trunc_sat_f64_u(ef)
	goto F
i:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dk
	Fn9162(m, b+992, b+432, 268120, 3542280)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto H
I:
	r = base.I32_trunc_sat_f64_u(eh)
	goto J
j:
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ds
	Fn9162(m, b+992, b+352, 268136, 3542424)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto L
M:
	t = base.I32_trunc_sat_f64_u(ej)
	goto N
k:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dA
	Fn9162(m, b+992, b+272, 307992, 3542568)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto P
R:
	v = base.I32_trunc_sat_f64_u(el)
	goto S
l:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dM
	Fn9162(m, b+992, b+192, 268136, 3542712)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto U
V:
	x = base.I32_trunc_sat_f64_u(en)
	goto W
m:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	Fn9162(m, b+992, b+128, 268120, 3542856)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto Y
aa:
	z = base.I32_trunc_sat_f64_u(ep)
	goto ab
n:
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	Fn9162(m, b+992, b+64, 245008, 3543000)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bo, b, bp, bq, L, c, o, br, p, B, bs, N, O, P, bt, bu int32
	var bv, q, bw, bx, r, by, bz, bA, bB, C, bC, bD, bE, bF, bG, bH int32
	var bI, Q, g, bJ, s, D, bK, R, S, T, U, bL, V, t, bM, u int32
	var E, bN, W, X, Y, bO, bP, bQ, Z, h, bR, v, F, bS, aa, ab int32
	var ac, bT, bU, bV, bW, ad, bX, ae, i, bY, w, G, bZ, af, ag, ah int32
	var ai, b0, b1, b2, b3, aj, b4, ak, x, b5, y, H, b6, al, am, an int32
	var b7, b8, j, z, b9, e, ao, ca, cb, cc, cd, ce, cf, cg, ch, ap int32
	var k, ci, A, I, cj, aq, ar, as, at, ck, cl, cm, cn int32
	var d, co, cp, cq, cr, au, av, aw, cs, ct, ax, cu, cv, cw, cx, cy int64
	var cz, ay, cA, cB, az, aA, cC, cD, cE, cF, cG, cH, cI, cJ, aB, cK int64
	var cL, aC, aD, cM, cN, cO, cP, aE, aF, cQ, cR, aG, aH, aI, aJ, f int64
	var aK, cS, cT, cU, cV, aL, aM, cW, cX, aN, cY, aO, aP, cZ, c0, c1 int64
	var c2, c3, aQ, c4, c5, c6, c7, c8, c9, da, db, aR, aS, dc, dd, de int64
	var df, dg, dh, di, aT, dj, dk, aU, aV, dl, dm, dn, do, aW, dp, dq int64
	var dr, ds, dt, du, dv, aX, aY, dw, dx, dy, aZ, dz, dA, dB, a0, a1 int64
	var dC, dD, a2, dE, dF, dG, dH, a3, dI, dJ, dK, dL, a4, a5, dM, dN int64
	var a6, a7, a8, dO, J, a9, ba, bb, dP, K, bc, bd, dQ, dR, dS, be int64
	var dT, dU, dV, dW, dX, dY, bf int64
	var dZ, d0, bg, bh, d1, d2, d3, d4, bi, bj, d5, d6, d7, d8, d9, ea float64
	var eb, bk, bl, ec, ed, ee, ef, eg, l, eh, n, ei, bm, bn, ej, ek float64
	bo = m.G0
	b = bo - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+1136)) < 131073 {
		goto h
	}
	Fn8678(m, b+1136)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if co == 7 {
		goto x
	}
	o = L
y:
	if o == 0 {
		p = L
		goto z
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = br
z:
	if p == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[24])))
	if int32(uint32(B)>>16) != p {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	N = c + bs
	O = B & 65535
	P = O << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cp
	d0 = *(*float64)(unsafe.Add(a, uint32(N+P+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = d0
A:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	Fn10157(m, b+1104, b+768, 466240, 4219584)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aw+-1) {
		goto B
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto j
	}
k:
	r = c + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	d3 = *(*float64)(unsafe.Add(a, uint32(r)+88))
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(r)+96)))
	d4 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ay
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cB
	Fn10157(m, b+3200, b+688, 467848, 4219728)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aA
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	Fn9878(m, b+3200, b+672, b+656)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cF
C:
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cJ
	Fn9906(m, b+1024, b+640, b+624)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aB+-1) {
		goto D
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto c
	}
E:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cV
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	Fn9878(m, b+3200, b+592, b+576)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aN
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cY
	if base.I32_wrap_i64(aN) != 0 {
		goto F
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(d6) == 0 {
		goto G
	}
F:
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aP
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	Fn9878(m, b+3200, b+560, b+544)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c2
H:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if bI == 0 {
		goto I
	}
	Q = 0
	d7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c3 == 7 {
		goto J
	}
	g = Q
K:
	if g == 0 {
		s = Q
		goto L
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	s = bJ
L:
	if s == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[25])))
	if int32(uint32(D)>>16) != s {
		goto l
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	bK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	R = c + bK
	S = D & 65535
	T = 3
	U = S << (uint(T) % 32)
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(R+U+D&65528)+8)) = d8
	*(*uint8)(unsafe.Add(a, uint32(R+S+U&524224))) = uint8(aQ)
	if uint32(base.I32_wrap_i64(aQ)) < uint32(T) {
		goto m
	}
	Fn10056(m, g)
	a = m.M
m:
	V = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c8 == 7 {
		goto M
	}
	t = V
N:
	if t == 0 {
		u = V
		goto O
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bM
O:
	if u == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[26])))
	if int32(uint32(E)>>16) != u {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	W = c + bN
	X = E & 65535
	Y = X << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c9
	ea = *(*float64)(unsafe.Add(a, uint32(W+Y+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = ea
P:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	bP = Fn10129(m, b+480, 127784, 1)
	a = m.M
	if bP == 0 {
		goto Q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	Z = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l3)))
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dc == 7 {
		goto S
	}
	h = Z
T:
	if h == 0 {
		v = Z
		goto U
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	v = bR
U:
	if v == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[27])))
	if int32(uint32(F)>>16) != v {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aa = c + bS
	ab = F & 65535
	ac = ab << 3
	*(*int64)(unsafe.Add(a, uint32(aa+ac+F&65528)+8)) = 0
	bT = 195
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))) = uint8(bT)
	Fn10056(m, h)
	a = m.M
V:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = di
Q:
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dk
	aU = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	Fn9878(m, b+864, b+432, b+416)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aV+-1) {
		goto W
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) != 1 {
		goto d
	}
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	aj = c + l1
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+64)))
	ef = *(*float64)(unsafe.Add(a, uint32(aj)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dv
	aX = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	Fn9878(m, b+3200, b+384, b+368)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ak = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l3)))
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dy == 7 {
		goto Y
	}
	x = ak
Z:
	if x == 0 {
		y = ak
		goto aa
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = b5
aa:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	l = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if y == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[28])))
	if int32(uint32(H)>>16) != y {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	al = c + b6
	am = H & 65535
	an = am << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dz
	eh = *(*float64)(unsafe.Add(a, uint32(al+an+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = eh
ab:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	Fn10157(m, b+3200, b+336, 466240, 4220160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dD
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	n = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	j = b + 816
	z = b + 320
	b9 = m.G0
	e = b9 - 48
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ao == 6 {
		goto ac
	}
	if ao != 33 {
		goto ad
	}
	dE = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dF
	Fn8721(m, e+32, e+16)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = dH
	Fn8779(m, j, e)
	a = m.M
q:
	m.G0 = e + 48
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(a3+-1) {
		goto ae
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto r
	}
s:
	Fn10017(m, 42, 243456)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	o = base.I32_trunc_sat_f64_u(dZ)
	goto y
i:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
	Fn9162(m, b+3200, b+784, 149184, 4219512)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto A
j:
	q = c + l1
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	d1 = *(*float64)(unsafe.Add(a, uint32(q)+88))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(q)+96)))
	d2 = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cu
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ax
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cv
	Fn10157(m, b+1040, b+736, 467800, 4219656)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cz
	Fn9878(m, b+1088, b+720, b+704)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto C
B:
	if aw == 0 {
		goto k
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ct
	bv = Fn10003(m, b+752)
	a = m.M
	if bv == 0 {
		goto k
	}
	goto j
c:
	C = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if C < 6 {
		goto e
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d5) == 0) != 0 {
		goto e
	}
	if C|128 == 195 {
		goto e
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	aD = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aD
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	Fn9293(m, b+1120, b+128, b+112)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
af:
	aE = 4691793549409124352
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	Fn9233(m, b+3200, b+96, b+80)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aH
	aI = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aI
	aJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aJ
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	Fn9125(m, b+960, b+64, b+48, b+32, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	Fn10015(m, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if aB == 0 {
		goto c
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cL
	bB = Fn10003(m, b+608)
	a = m.M
	if bB != 0 {
		goto E
	}
	goto c
e:
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cP
	goto af
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	goto H
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cl == 0 {
		goto ah
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
ai:
	m.G0 = b + 3216
	return
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn10017(m, 42, 96824)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	g = base.I32_trunc_sat_f64_u(d7)
	goto K
l:
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c7
	Fn9166(m, b+3200, b+528, 131160, b+512, 4219800, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto m
M:
	t = base.I32_trunc_sat_f64_u(d9)
	goto N
n:
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = db
	Fn9162(m, b+3200, b+496, 131160, 4219872)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto P
S:
	h = base.I32_trunc_sat_f64_u(eb)
	goto T
o:
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dg
	Fn9166(m, b+3200, b+464, 131160, b+448, 4219944, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto V
d:
	ad = c + l1
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dn
	ec = *(*float64)(unsafe.Add(a, uint32(ad)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ec
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX == 0 {
		goto aj
	}
	ae = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l3)))
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if do == 7 {
		goto ak
	}
	i = ae
al:
	if i == 0 {
		w = ae
		goto am
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	w = bY
am:
	if w == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[29])))
	if int32(uint32(G)>>16) != w {
		goto t
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	af = c + bZ
	ag = G & 65535
	ah = 3
	ai = ag << (uint(ah) % 32)
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(af+ai+G&65528)+8)) = ee
	*(*uint8)(unsafe.Add(a, uint32(af+ag+ai&524224))) = uint8(aW)
	if uint32(base.I32_wrap_i64(aW)) < uint32(ah) {
		goto b
	}
	Fn10056(m, i)
	a = m.M
	goto b
W:
	if aV == 0 {
		goto d
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dm
	bW = Fn10003(m, b+400)
	a = m.M
	if bW != 0 {
		goto X
	}
	goto d
ak:
	i = base.I32_trunc_sat_f64_u(ed)
	goto al
t:
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ds
	Fn9166(m, b+3200, b+160, 468544, b+144, 4220016, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
Y:
	x = base.I32_trunc_sat_f64_u(eg)
	goto Z
p:
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	Fn9162(m, b+3200, b+352, 149184, 4220088)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = *(*float64)(unsafe.Add(a, uint32(z)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+base.I32_trunc_sat_f64_u(ei))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(cc)>>4) & 1)
	goto q
ad:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto q
r:
	Fn9120(m, b+1056, 8)
	a = m.M
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dL
	Fn10157(m, b+3200, b+288, 376, 4220232)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	Fn9306(m, b+3200, b+272, b+256)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a6 = aZ + -1
	if 3 < uint64(a6) {
		goto f
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto an
	}
	a7 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(a7) {
		goto ao
	}
	a8 = a7
ap:
	J = a8
u:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = J
	a9 = a2 + -1
	if 3 < uint64(a9) {
		goto g
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aq
	}
	ba = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ba) {
		goto ar
	}
	bb = ba
as:
	K = bb
v:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	Fn9895(m, b+1008, b+240, b+224, b+208, 2, b+800)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if ch == 0 {
		goto ag
	}
	ap = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l3)))
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dS == 7 {
		goto at
	}
	k = ap
au:
	if k == 0 {
		A = ap
		goto av
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	A = ci
av:
	if A == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[31])))
	if int32(uint32(I)>>16) != A {
		goto w
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	cj = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aq = c + cj
	ar = I & 65535
	as = 3
	at = ar << (uint(as) % 32)
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(aq+at+I&65528)+8)) = ek
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+at&524224))) = uint8(be)
	if uint32(base.I32_wrap_i64(be)) < uint32(as) {
		goto b
	}
	Fn10056(m, k)
	a = m.M
	goto b
ae:
	if a3 == 0 {
		goto s
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	cd = Fn10003(m, b+304)
	a = m.M
	if cd == 0 {
		goto s
	}
	goto r
f:
	J = aZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
an:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
aw:
	dO = Fn9997(m, l)
	a = m.M
	J = dO
	goto u
ao:
	a8 = 9221120237041090560
	goto ap
g:
	K = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto v
aq:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
ax:
	dP = Fn9997(m, n)
	a = m.M
	K = dP
	goto v
ar:
	bb = 9221120237041090560
	goto as
at:
	k = base.I32_trunc_sat_f64_u(ej)
	goto au
w:
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	Fn9166(m, b+3200, b+192, 468544, b+176, 4220304, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ah:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto ai
}
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, b, bi, bj, bk, S, T, bl, bm, U, bn, bo, V, bp, e, W int32
	var g, bq, h, y, br, X, Y, Z, bs, bt, bu, bv, bw, bx, aa, i int32
	var by, j, z, bz, ab, ac, ad, bA, bB, c, bC, bD, bE, bF, bG, ae int32
	var af, k, bH, l, A, bI, ag, ah, ai, bJ, bK, bL, bM, bN, n, o int32
	var aj, bO, bP, bQ, bR, bS, ak, p, bT, q, B, bU, al, am, an, bV int32
	var bW, bX, bY, ao, r, bZ, s, C, b0, ap, aq, ar, b1, b2, as, b3 int32
	var at, t, b4, u, D, b5, au, av, aw, b6, b7, b8, v, ax, f, ay int32
	var b9, ca int32
	var d, az, aA, cb, cc, aB, cd, ce, cf, cg, ch, ci, cj, ck, E, F int64
	var aC, aD, cl, cm, aE, cn, co, aF, aG, aH, cp, cq, aI, cr, cs, ct int64
	var cu, cv, cw, cx, cy, G, H, aJ, aK, cz, cA, aL, aM, cB, cC, aN int64
	var cD, cE, aO, aP, cF, cG, aQ, cH, cI, w, cJ, cK, cL, cM, cN, cO int64
	var cP, I, J, aR, aS, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, aT, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, aU, aV, dh, di, aW, dj, dk, dl, dm, dn, do, dp, dq, K, L int64
	var aX, aY, dr, ds, dt, du, dv, dw, dx, dy, N, O, aZ, a0, dz, dA int64
	var a1, dB, dC, dD, dE, dF, dG, dH, dI, P, Q, a2, a3, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, a4, dR, dS, dT int64
	var a5, a6, dU, dV, a7, a8, dW, dX, a9, ba, bb, bc, dY, dZ, d0, bd float64
	var be, d1, d2, d3, d4, R, bf, bg, d5, d6, d7, x, d8, d9, ea float64
	bh = m.G0
	b = bh - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bi-(b+1360)) < 131073 {
		goto h
	}
	Fn8678(m, b+1360)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bk != 0 {
		goto t
	}
	S = 0
	T = Fn10106(m, S, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(T)
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T+bl))) = S
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 0
	az = 4635189178982727680
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aA
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	Fn9906(m, b+1200, b+864, b+848)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aB+-1) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		e = U
		goto i
	}
	c = U
b:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
c:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aL
	aM = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aM
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	Fn9906(m, b+1072, b+608, b+592)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aN+-1) {
		goto v
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto d
	}
e:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = du
	ao = 0
	d3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dv == 7 {
		goto w
	}
	r = ao
x:
	if r == 0 {
		s = ao
		goto y
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bZ
y:
	if s == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[32])))
	if int32(uint32(C)>>16) != s {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ap = c + b0
	aq = C & 65535
	ar = aq << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dw
	d4 = *(*float64)(unsafe.Add(a, uint32(ap+ar+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d4
z:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = N
	aZ = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	Fn9870(m, b+928, b+496, b+480, b+464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(a1+-1) {
		goto A
	}
	R = float64(0)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_gt(bf, R)|base.F64_lt(bf, R) == 1 {
		goto k
	}
	v = 7
	x = R
f:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dO
	ax = 3
	Fn9120(m, l0, ax)
	a = m.M
	d8 = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = c + base.I32_trunc_sat_f64_u(d8)
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = d9
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = x
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(v)
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ea
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(dQ)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if ay != 0 {
		goto B
	}
	b9 = Fn10115(m, 279104)
	a = m.M
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(b9)
	dR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	Fn9394(m, b+1168, b+368, 2215968, b+352)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
C:
	m.G0 = b + 3408
	return
a:
	return
l:
	Fn10017(m, 42, 97192)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cg
	W = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l1)))
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ch == 7 {
		goto E
	}
	g = W
F:
	if g == 0 {
		h = W
		goto G
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = bq
G:
	if h == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(y)>>16) != h {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	X = e + br
	Y = y & 65535
	Z = Y << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ci
	dV = *(*float64)(unsafe.Add(a, uint32(X+Z+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dV
H:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = E
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aC
	aD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cl
	Fn9870(m, b+1344, b+800, b+784, b+768)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bu == 0 {
		goto D
	}
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aE
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = co
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	Fn9166(m, b+1328, b+752, 368, b+736, 3165648, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aG
	aH = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aH
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	Fn9906(m, b+1120, b+720, b+704)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(aI+-1) {
		goto I
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto g
	}
	c = e
	goto b
u:
	if aB == 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		c = bn
		goto b
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ce
	bo = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = Fn10003(m, b+832)
	a = m.M
	if bp == bo {
		c = V
		goto b
	}
	e = V
	goto i
E:
	g = base.I32_trunc_sat_f64_u(dU)
	goto F
m:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	Fn9162(m, b+1168, b+816, 278800, 3165576)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto H
g:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cu
	aa = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cv == 7 {
		goto J
	}
	i = aa
K:
	if i == 0 {
		j = aa
		goto L
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e+i)+6)))
	j = by
L:
	if j == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+j<<2&28)+uint32(_consts[35])))
	if int32(uint32(z)>>16) != j {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e+i)+12))
	ab = e + bz
	ac = z & 65535
	ad = ac << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cw
	dX = *(*float64)(unsafe.Add(a, uint32(ab+ad+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dX
M:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = G
	aJ = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	Fn9870(m, b+1168, b+656, b+640, b+624)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = e
	goto b
I:
	if aI == 0 {
		goto g
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cs
	bx = Fn10003(m, b+688)
	a = m.M
	if bx != 0 {
		c = e
		goto b
	}
	goto g
J:
	i = base.I32_trunc_sat_f64_u(dW)
	goto K
n:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cy
	Fn9162(m, b+1168, b+672, 268080, 3165720)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto M
d:
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aO
	aP = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aP
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aO
	Fn9906(m, b+1040, b+560, b+544)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aQ+-1) {
		goto N
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto e
	}
o:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = w
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cJ
	if w == 0 {
		goto l
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ae = base.I32_trunc_sat_f64_u(dY)
	if w != 7 {
		goto O
	}
	if ae == 0 {
		goto l
	}
O:
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cL
	af = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cM == 7 {
		goto P
	}
	k = af
Q:
	if k == 0 {
		l = af
		goto R
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bH
R:
	if l == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+3165792+l<<2&28)))
	if int32(uint32(A)>>16) != l {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ag = c + bI
	ah = A & 65535
	ai = ah << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cN
	d0 = *(*float64)(unsafe.Add(a, uint32(ag+ai+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d0
S:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aR
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cQ
	Fn9870(m, b+1280, b+320, b+304, b+288)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if base.I32_wrap_i64(w) != 72 {
		goto T
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	if bL == 0 {
		goto U
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	Fn10157(m, b+1232, b+208, 111680, 3165864)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cW
	Fn9870(m, b+1248, b+192, b+176, b+160)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
V:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c8
W:
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aU
	aV = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aV
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn9906(m, b+976, b+96, b+80)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aW+-1) {
		goto X
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+976))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto c
	}
q:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dm
	ak = 0
	d1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dn == 7 {
		goto Y
	}
	p = ak
Z:
	if p == 0 {
		q = ak
		goto aa
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bT
aa:
	if q == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+3165936+q<<2&28)))
	if int32(uint32(B)>>16) != q {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	al = c + bU
	am = B & 65535
	an = am << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = do
	d2 = *(*float64)(unsafe.Add(a, uint32(al+an+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d2
ab:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = K
	aX = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn9870(m, b+1168, b+32, b+16, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
v:
	if aN == 0 {
		goto d
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cE
	bE = Fn10003(m, b+576)
	a = m.M
	if bE != 0 {
		goto e
	}
	goto d
N:
	if aQ == 0 {
		goto o
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cI
	bG = Fn10003(m, b+528)
	a = m.M
	if bG != 0 {
		goto e
	}
	goto o
P:
	k = base.I32_trunc_sat_f64_u(dZ)
	goto Q
p:
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cP
	Fn9162(m, b+1168, b+336, 278800, 3165792)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto S
T:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = da
	Fn10157(m, b+1216, b+272, 111680, 6201744)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	df = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dd
	Fn9870(m, b+1264, b+256, b+240, b+224)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto W
U:
	n = Fn10049(m, bC, 72)
	a = m.M
	o = c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	Fn10109(m, n, aj, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(n)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	Fn9301(m, b+1168, b+128, b+112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c6
	goto V
X:
	if aW == 0 {
		goto q
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	bS = Fn10003(m, b+64)
	a = m.M
	if bS != 0 {
		goto c
	}
	goto q
Y:
	p = base.I32_trunc_sat_f64_u(d1)
	goto Z
r:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dq
	Fn9162(m, b+1168, b+48, 268080, 3165936)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ab
w:
	r = base.I32_trunc_sat_f64_u(d3)
	goto x
j:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	Fn9162(m, b+1168, b+512, 264544, 3166008)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto z
k:
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	at = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dF == 7 {
		goto ac
	}
	t = at
ad:
	if t == 0 {
		u = at
		goto ae
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b4
ae:
	if u == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[36])))
	if int32(uint32(D)>>16) != u {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	au = c + b5
	av = D & 65535
	aw = av << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dG
	d6 = *(*float64)(unsafe.Add(a, uint32(au+aw+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d6
af:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = P
	a2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	Fn9870(m, b+1168, b+416, b+400, b+384)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1176)))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	v = b8
	x = d7
	goto f
A:
	bg = float64(0)
	as = 7
	if a1 == 0 {
		v = as
		x = bg
		goto f
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	b3 = Fn10003(m, b+448)
	a = m.M
	if b3 == 0 {
		v = as
		x = bg
		goto f
	}
	goto k
ac:
	t = base.I32_trunc_sat_f64_u(d5)
	goto ad
s:
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dI
	Fn9162(m, b+1168, b+432, 278800, 3166080)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto af
B:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ay)
	goto C
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, b, aD, aE, f, d, aF, B, G, H, aG, aH, C, aI, aJ, aK int32
	var aL, D, aM, aN, aO, aP, g, h, I, aQ, aR, E, aS, aT, aU, J int32
	var K, aV, aW, aX, F, aY, aZ, a0, L, e, a1, N, a2, a3, a4, a5 int32
	var a6 int32
	var c, O, a7, P, Q, a8, a9, R, ba, bb, bc, bd, i, S, T, U int64
	var be, j, bf, bg, bh, bi, bj, bk, bl, bm, k, V, W, X, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, l, Y, Z, aa, bA int64
	var n, bB, bC, bD, bE, bF, bG, bH, bI, o, ab, ac, ad, bJ, bK, bL int64
	var bM, bN, ae, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, p, af int64
	var ag, ah, bZ, b0, ai, b1, q, aj, ak, al, b2, r, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, s, am, cc, cd, ce, t, an, ao, cf, cg, ch int64
	var ci, cj, ck, cl, ap, u, aq, ar, cm, cn, co, v, as, at, au, cp int64
	var cq, cr, w, av, cs, ct, cu, cv, aw, x, ax, ay, cw, cx, cy, az int64
	var cz, cA, cB, y, cC, cD, cE, cF, cG, cH, z, aA, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ int64
	var cR, aB, A, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 float64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de float64
	aC = m.G0
	b = aC - 4272
	m.G0 = b
	if 33030144 <= uint32(b+2224) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aD-(b+2224)) < 131073 {
		goto b
	}
	Fn8678(m, b+2224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	cR = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = O
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a7
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = P
	Q = 4692012077345144832
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	Fn9870(m, b+2208, b+1248, b+1232, b+1216)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	B = 0
	G = Fn10106(m, B, 2)
	a = m.M
	H = f + G
	*(*int32)(unsafe.Add(a, uint32(H))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 72
	aB = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = aB
	A = base.F64_convert_i32_u(l1)
	aG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aG == B {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a9
	Fn10157(m, b+2160, b+1200, 111680, 4331184)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = A
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	cS = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ba
	C = Fn10106(m, 0, 2)
	a = m.M
	cT = *(*float64)(unsafe.Add(a, uint32(d)+248))
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cT
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	cU = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = T
	U = 4685274407529086976
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = U
	be = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i
	Fn9870(m, b+2048, b+1184, b+1168, b+1152)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	Fn9876(m, b+1760, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bm
	Fn10112(m, C, 0, b+1072)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+C))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	V = 4683242235163049984
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(C)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = W
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bp
	Fn9876(m, b+2016, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bv
	Fn9870(m, b+2192, b+992, b+976, b+960)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	Fn2607(m, b+1584, l1, b+704, b+688, b+672)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bX
	cY = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = cY
	E = Fn10106(m, 0, 2)
	a = m.M
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	cZ = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bY
	c0 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = c0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = p
	af = 4685274407529086976
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ag
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	Fn9870(m, b+2128, b+656, b+640, b+624)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	ai = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ai
	c1 = *(*float64)(unsafe.Add(a, uint32(d)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = A
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ai
	c2 = *(*float64)(unsafe.Add(a, uint32(d)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = A
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = c2
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	c3 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ak
	al = 4692012352223051776
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = al
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	Fn9870(m, b+2032, b+608, b+592, b+576)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	Fn9876(m, b+1584, b+560, b+544, b+528, b+512)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ca
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cb
	c4 = *(*float64)(unsafe.Add(a, uint32(d)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = c4
	J = 0
	K = Fn10106(m, J, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+K))) = J
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(K)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	Fn9870(m, b+1968, b+496, b+480, b+464)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = t
	an = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	Fn9933(m, b+1584, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	c6 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = c6
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ap
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = u
	aq = 4681368117593505792
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cm
	Fn9870(m, b+1584, b+368, b+352, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(d)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = co
	c8 = *(*float64)(unsafe.Add(a, uint32(d)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = c8
	F = Fn10106(m, 0, 2)
	a = m.M
	c9 = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = c9
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = v
	as = 4681368117593505792
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = at
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	Fn9870(m, b+1408, b+320, b+304, b+288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cr
	Fn10112(m, F, 0, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+F))) = 1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(F)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cu
	Fn9870(m, b+1584, b+256, b+240, b+224)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	db = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = db
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aw
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = x
	ax = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	Fn9870(m, b+1584, b+208, b+192, b+176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	L = 6
	Fn9120(m, b+1872, L)
	a = m.M
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	e = f + base.I32_trunc_sat_f64_u(dd)
	de = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = de
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	a1 = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(cx)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = c5
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = c7
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = da
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = aB
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = dc
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if N != 0 {
		goto e
	}
	a2 = Fn10115(m, 481440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(a2)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	Fn9394(m, b+1584, b+160, 2293944, b+144)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = y
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	Fn9870(m, b+1296, b+128, b+112, b+96)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	Fn10112(m, E, 0, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+E))) = 1
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(E)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	Fn9870(m, b+1840, b+64, b+48, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto g
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 4272
	return
a:
	return
c:
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bw
	cV = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = cV
	D = Fn10106(m, 0, 2)
	a = m.M
	cW = *(*float64)(unsafe.Add(a, uint32(d)+248))
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bz
	cX = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cX
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = l
	Y = 4685274407529086976
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = cW
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aa
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	Fn9870(m, b+2096, b+944, b+928, b+912)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bG
	Fn9876(m, b+1664, b+896, b+880, b+864, b+848)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	Fn10112(m, D, 0, b+832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+D))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = o
	ab = 4683242235163049984
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(D)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ac
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	Fn9876(m, b+2064, b+816, b+800, b+784, b+768)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	g = Fn10049(m, aP, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bN
	Fn10109(m, g, I, b+752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(g)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bQ
	Fn9301(m, b+2192, b+736, b+720)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(N)
	goto f
g:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
	goto h
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aE, b, aF, aG, aH, u, d, i, I, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, e, aS, aT, aU, J, k, K, o, aV, aW, aX, aY, aZ int32
	var a0, p, a1, a2, a3, a4, a5, a6, a7, L, N, v, w, a8, a9, ba int32
	var q, l, x, y, bb, bc, bd, O, P, be, bf, bg, bh, bi, bj, bk int32
	var bl, Q, R, f, S, z, bm, bn, bo, T, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, A, B, bz, r, bA, U, bB, bC, bD, V, bE, bF int32
	var bG, bH, bI, bJ, bK, bL int32
	var c, bM, bN, bO, bP, C, bQ, bR, bS, bT, bU, W, bV, bW, bX, X int64
	var Y, bY, bZ, b0, b1, b2, b3, b4, b5, D, b6, b7, b8, Z, aa, j int64
	var ab, b9, ca, cb, cc, cd, ce, cf, cg, ac, ad, ae, af, ag, ch, ah int64
	var s, ci, cj, ck, cl, cm, ai, cn, aj, co, ak, cp, cq, cr, cs, ct int64
	var cu, g, al, am, cv, cw, cx, cy, cz, cA, an, cB, cC, E, cD, cE int64
	var cF, cG, cH, cI, cJ, ao, cK, h, cL, F, ap, cM, cN, G, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var aq, c6, c7, ar, as, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, at, dm, dn, do, dp, dq, dr, au, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, av, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, aw, dN, dO, dP, dQ, dR, dS, dT, ax int64
	var ay, dU, dV, dW, t, dX, dY, dZ, d0, d1, d2, az, aA, n, d3, d4 float64
	var d5, d6, aB, d7, H, aC, aD, d8, d9, ea float64
	_, _ = aX, a4
	aE = m.G0
	b = aE - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+1392)) < 131073 {
		goto j
	}
	Fn8678(m, b+1392)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bP
	Fn10157(m, b+1360, b+960, 721928, 5502912)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if C == 0 {
		goto k
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if C != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		goto k
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ay
t:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bT
	u = 2
	Fn9120(m, b+1312, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	i = d + base.I32_trunc_sat_f64_u(dU)
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = dV
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(u)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if I != 0 {
		goto u
	}
	aI = Fn10115(m, 731616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aI)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = W
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bX
	Fn9394(m, b+1136, b+944, 2485608, b+928)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
v:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	Y = 4694448526392819712
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Y
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b1
	Fn9304(m, b+1136, b+912, b+896, b+880)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b3
	Fn10157(m, b+1376, b+864, 721928, 5502984)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b5
	Fn10157(m, b+1136, b+848, 731648, 5503056)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = D
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b6
	if D == 0 {
		goto w
	}
	if D != 7 {
		goto l
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(dW) != 0 {
		goto l
	}
w:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b8
	Z = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Z
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	Fn8869(m, b+1136, b+832, b+816, b+800)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ca
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if aO == 0 {
		goto x
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ce
	Fn9166(m, b+1296, b+784, 731648, b+768, 5503128, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
l:
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cg
	Fn10157(m, b+1136, b+752, 721928, 5503200)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ac
	Fn10157(m, b+1136, b+736, 731648, 5503272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = t
	e = d + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ch
	Fn9887(m, b+1136, b+720, b+704)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = t
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dY = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dY
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cm
	Fn9876(m, b+1136, b+688, b+672, b+656, b+640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = t
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	dZ = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cn
	Fn10157(m, b+1344, b+624, 376, 5503344)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aj
	co = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = co
	J = 0
	ak = aj & 4294967295
	if ak != 7 {
		p = J
		goto e
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	k = base.I32_trunc_sat_f64_u(d0)
	K = d + k
	o = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if o == 0 {
		p = k
		goto e
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	aV = Fn9094(m, b+608)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		p = k
		goto e
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, _consts[39]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+o*24)+22)))
	if a0 == 0 {
		goto y
	}
	p = k
e:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cs
	Fn8826(m, b+1136, b+592)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cu
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a2 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(d1))))
	L = J
	N = p
	v = 65536
	w = a2
z:
	a8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if w == 0 {
		goto A
	}
	a9 = 4
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	q = 0
	l = L + d + a9
	x = d
B:
	if v != 65536 {
		goto C
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	y = d + base.I32_trunc_sat_f64_u(d2)
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bb) <= uint32(q) {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bc) <= uint32(q) {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = *(*int64)(unsafe.Add(a, uint32(x+bd)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g
g:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cw
E:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d+N)+6)))
	if v == bg {
		goto c
	}
	if ak != 7 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, _consts[40]))
	if bh == a8 {
		goto c
	}
F:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cA
	Fn9434(m, b+1040, b+576, b+560)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(an+-1) {
		goto G
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto c
	}
b:
	V = q + 1
	if w != V {
		q = V
		l = l + 12
		x = x + 8
		goto B
	}
A:
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	Fn10157(m, b+1136, b+80, 721928, 5503560)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = av
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = t
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dE
	ea = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ea
	if base.I32_wrap_i64(av) == 0 {
		goto H
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	Fn9166(m, b+1136, b+64, 722064, b+48, 5503632, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	Fn10157(m, b+1136, b+32, 721928, 5503704)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aw
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dN
	if base.I32_wrap_i64(aw) == 0 {
		goto I
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	Fn9166(m, b+1136, b+16, 722080, b, 5503776, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bI == 0 {
		goto J
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dT
K:
	m.G0 = b + 3440
	return
a:
	return
k:
	Fn9120(m, b+1328, 2)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bR
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(I)
	goto v
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, _consts[39]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+a6+o*24)+8))
	L = a7 + 8
	N = k
	v = o
	w = a3
	goto z
f:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = am
	goto g
C:
	P = 4
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l+P))))
	if be&P == 0 {
		goto b
	}
	al = int64(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if al == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = al
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bf)
	goto E
D:
	if g&4398046511104 != 0 {
		O = b + 1136
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
c:
	n = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	E = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	Fn8774(m, b+1136, b+528, b+512)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_ne(d3, float64(0)) != 0 {
		goto b
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = d4
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cJ
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ao
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cK
	Fn10157(m, b+1232, b+496, 376, 5503416)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if Q != 72 {
		goto L
	}
	if E != 1 {
		goto h
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(n)
M:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(n, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	S = base.I32_trunc_sat_f64_u(d5)
	z = d + S
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bm) <= uint32(f) {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bn) <= uint32(f) {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+bo+f<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	G = 1
	H = base.F64_reinterpret_i64(h)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = H
i:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if bt != 6 {
		goto O
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c5
	Fn8778(m, b+1008, b+304)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aq+-1) {
		goto P
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto p
	}
q:
	A = Fn10049(m, ba, 72)
	a = m.M
	B = d + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(A)
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	Fn9302(m, b+1136, b+208, b+192, b+176)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
r:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	Fn9120(m, b+1200, 2)
	a = m.M
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	r = d + base.I32_trunc_sat_f64_u(d9)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(dr)
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = d8
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bA)
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if U != 0 {
		goto Q
	}
	bB = Fn10115(m, 731664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bB)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = du
	Fn9394(m, b+1136, b+160, 2485680, b+144)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
R:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	Fn9304(m, b+1136, b+128, b+112, b+96)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
G:
	if an == 0 {
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cC
	bj = Fn10003(m, b+544)
	a = m.M
	if bj == 0 {
		goto b
	}
	goto c
h:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c1
	Fn9878(m, b+1136, b+448, b+432)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c3
	goto i
L:
	if Q&-129 != 67 {
		goto h
	}
	if E != 1 {
		goto h
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cV
	Fn9060(m, b+1136, b+480, b+464)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cX
	goto i
m:
	if base.F64_gt(n, float64(0)) != 0 {
		goto S
	}
	R = 0
T:
	f = R
	goto M
S:
	R = -1
	goto T
n:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cR
	Fn9878(m, b+1216, b+416, b+400)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(S)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cM
	Fn9424(m, b+1136, b+384, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	G = cN
	H = d7
	goto o
N:
	if h&4398046511104 == 0 {
		goto U
	}
	T = b + 1136
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	F = cL
	aB = d6
V:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		H = aB
		goto o
	}
	goto d
U:
	F = int64(uint64(h)>>43) & 255
	aB = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto V
O:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
	Fn10157(m, b+1168, b+368, 207472, 6292104)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dl
	Fn9870(m, b+1136, b+352, b+336, b+320)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto r
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn10157(m, b+1184, b+272, 207472, 5503488)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dd
	Fn9870(m, b+1136, b+256, b+240, b+224)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto r
P:
	if aq == 0 {
		goto q
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c7
	bu = Fn10003(m, b+288)
	a = m.M
	if bu == 0 {
		goto q
	}
	goto p
Q:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(U)
	goto R
I:
	Fn10017(m, 42, 96824)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto K
}
func Fn4908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aP, b, aQ, aR, C, p, e, q, aS, L, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, j, a1, N, a2, a3, a4, a5, a6, a7, O, k, a8, P, a9 int32
	var ba, bb, bc, r, Q, s, R, S, T, l, D, U, bd, be, V, bf int32
	var bg, W, X, f, Y, E, bh, bi, bj, Z, bk, bl, bm, bn, t, aa int32
	var bo, bp, bq, br, ab, u, bs, bt, bu, ac, v, ad, F, bv, bw, n int32
	var ae, af, bx, by, bz, ag, ah, ai, aj, ak, bA, al, am, bB, bC, an int32
	var ao, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT int32
	var c, ap, bU, bV, bW, aq, ar, bX, bY, bZ, b0, G, w, x, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, as, y, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, at, cm, cn, au, co, cp, cq, cr, cs, ct, cu int64
	var o, av, cv, cw, g, aw, ax, cx, ay, cy, cz, cA, z, cB, cC, cD int64
	var az, cE, h, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, aA, aB, cX, aC, cY, cZ, c0, c1, c2, A, c3 int64
	var c4, c5, c6, aD, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, H, dV, dW, dX, aE, aF, I, J, dY, dZ int64
	var d0, d1, B, d2, d3, d4, d5, aG int64
	var d6, d7, aH, aI, d8, aJ, d9, d, ea, aK, aL, aM, eb, i, ec, aN float64
	var K, aO, ed, ee float64
	aP = m.G0
	b = aP - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aQ-(b+1136)) < 131073 {
		goto j
	}
	Fn8678(m, b+1136)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
j:
	c = 0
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
	C = 2
	p = Fn10114(m, l1, C)
	a = m.M
	Fn9120(m, b+1104, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	q = e + base.I32_trunc_sat_f64_u(d6)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4607182418800017408
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aS)
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if L != 0 {
		goto r
	}
	aT = Fn10115(m, 166808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aT)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	Fn9394(m, b+1120, b+816, 2149728, b+800)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
s:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aq
	ar = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ar
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b0
	Fn9304(m, b+1120, b+784, b+768, b+752)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = G
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = G
	if base.I32_wrap_i64(w) == 0 {
		goto t
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = x
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	Fn9166(m, b+1072, b+736, 166864, b+720, 2746464, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if aX == 0 {
		goto u
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b6
	Fn9166(m, b+1056, b+704, 112408, b+688, 2746536, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if aZ == 0 {
		goto v
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ca
	Fn9166(m, b+1040, b+672, 166832, b+656, 2746608, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	j = e + p
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	N = e + a1
	as = int64(*(*uint8)(unsafe.Add(a, uint32(N)+384)))
	d7 = *(*float64)(unsafe.Add(a, uint32(N)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d7
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cb
	Fn9881(m, b+1024, b+640, b+624)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cd
	a3 = Fn10115(m, 166880)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if a4 == 0 {
		goto w
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ch
	Fn9166(m, b+1088, b+608, 166864, b+592, 2746680, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cl
	a6 = Fn10115(m, 166960)
	a = m.M
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = at
	aH = base.F64_convert_i32_u(a6)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aH
	a7 = Fn10115(m, 166984)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = at
	aI = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aI
	O = 2
	Fn9120(m, b+896, O)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cn
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	k = e + base.I32_trunc_sat_f64_u(d8)
	a8 = 18504
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(a8)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = aI
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aH
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if P != 0 {
		goto x
	}
	a9 = Fn10115(m, 167016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(a9)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	co = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cq
	Fn9394(m, b+896, b+576, 2149800, b+560)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if bb == 0 {
		goto z
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cu
	Fn9166(m, b+896, b+544, 112408, b+528, 2746752, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	av = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = av
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = o
	r = base.I32_wrap_i64(o)
	if uint32(r) < 3 {
		goto A
	}
	Fn10056(m, p)
	a = m.M
A:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cw
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	Q = base.I32_trunc_sat_f64_u(d9)
	s = e + Q
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R < 1 {
		goto B
	}
	S = base.I32_trunc_sat_f64_u(aJ)
	T = e + S
	l = 0
	D = e
	U = R
C:
	if uint32(U) <= uint32(l) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(bd) <= uint32(l) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(D+be)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
e:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ax
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cx
	if base.I32_wrap_i64(ax) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(Q)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cy
	Fn9424(m, b+896, b+512, l)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cA
E:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = z
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cD
	d = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	Fn10157(m, b+896, b+496, 112264, 2746824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	cE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cE
	W = base.I32_wrap_i64(az)
	if W != 72 {
		goto F
	}
	if z != 1 {
		goto f
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(d)
G:
	if 2147483646 < uint32(f) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto l
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Y = base.I32_trunc_sat_f64_u(ea)
	E = e + Y
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bh) <= uint32(f) {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bi) <= uint32(f) {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+bj+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	cX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cX
	if base.I32_wrap_i64(aB) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(Y)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	cY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cY
	Fn9424(m, b+896, b+384, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c0
I:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c2
	t = 1
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if A == 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aa = base.I32_trunc_sat_f64_u(aK)
	if A != 7 {
		goto J
	}
	if aa == 0 {
		goto b
	}
J:
	if base.I32_wrap_i64(A) != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	bo = *(*int32)(unsafe.Add(a, uint32(e+aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bo)
L:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aD+-1) {
		goto M
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto m
	}
b:
	an = l + 1
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if an < ao {
		l = an
		D = D + 8
		U = ao
		goto C
	}
B:
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dO
	Fn9120(m, b+896, 2)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dQ
	bD = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if bD == 0 {
		goto N
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dU
	Fn9166(m, b+896, b+144, 166832, b+128, 2746896, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = H
	dV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dV
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ed
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto O
	}
	Fn10056(m, p)
	a = m.M
O:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dX
	Fn9551(m, b+1120, b+112)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[44]))
	bI = Fn10113(m, bH+458, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bI)
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bJ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ee))+12))
	if bJ == bG {
		goto P
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn10157(m, b+896, b+96, 167048, 2747112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d1
	Fn9870(m, b+896, b+80, b+64, b+48)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
n:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 3184
	return
a:
	return
r:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(L)
	goto s
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(P)
	goto y
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aw
	goto e
D:
	if g&4398046511104 != 0 {
		V = b + 896
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aA
	goto h
f:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cU
	Fn9878(m, b+896, b+448, b+432)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cW
	t = base.B2i32(base.I32_wrap_i64(z) == 1)
	goto i
F:
	if W&-129 != 67 {
		goto f
	}
	if z != 1 {
		goto f
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cO
	Fn9060(m, b+896, b+480, b+464)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cQ
	t = 1
	goto i
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	X = 0
S:
	f = X
	goto G
R:
	X = -1
	goto S
l:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	Fn9878(m, b+896, b+416, b+400)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cK
	t = 1
	goto i
H:
	if h&4398046511104 != 0 {
		Z = b + 896
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
K:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	Fn9872(m, b+896, b+368)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c6
	goto L
m:
	if t == 0 {
		goto T
	}
	if r == 72 {
		goto U
	}
	if r == 81 {
		goto V
	}
	if r != 0 {
		goto W
	}
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if aD == 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c8
	bq = Fn10003(m, b+352)
	a = m.M
	if bq == 0 {
		goto b
	}
	goto m
T:
	if o&4294967295 == 0 {
		goto Q
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dK
	Fn9292(m, b+976, b+336, b+320, b+304)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dM
	goto b
c:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dE
	goto b
W:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	Fn9292(m, b+896, b+192, b+176, b+160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dC
	goto c
V:
	if A == 1 {
		i = aK
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if bt != 1 {
		goto Y
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = do
Z:
	eb = *(*float64)(unsafe.Add(a, uint32(b)+896))
	i = eb
X:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	v = base.I32_trunc_sat_f64_u(d)
aa:
	if base.F64_ne(d, base.F64_convert_i32_u(v)) != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if ad != -1 {
		ak = ad
		goto ab
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	F = b + 272
	bv = 0
	bw = m.G0
	n = bw - 16
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = *(*float64)(unsafe.Add(a, uint32(F)))
	af = ae + base.I32_trunc_sat_f64_u(ec)
	bx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	by = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(bx-by+ae)))
	if bz&2147483647 == 2147483646 {
		aj = bv
		goto ac
	}
	dt = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(n))) = du
	ag = Fn9061(m, n)
	a = m.M
	ah = 0
	if ah < ag {
		goto ad
	}
	ai = ah
ae:
	aj = ai
ac:
	m.G0 = n + 16
	ak = aj
ab:
	if uint32(ak) <= uint32(v) {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ag:
	*(*uint8)(unsafe.Add(a, uint32(e+bA+v)+4)) = uint8(am)
	goto c
U:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	u = base.I32_trunc_sat_f64_u(d)
ah:
	if 2147483646 < uint32(u) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(u)) != 0 {
		goto q
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = da
	Fn10112(m, S, u, b+208)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
ai:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dm
	goto c
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aj
	}
	ab = 0
ak:
	u = ab
	goto ah
aj:
	ab = -1
	goto ak
q:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = di
	Fn9292(m, b+896, b+256, b+240, b+224)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dk
	goto ai
Y:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dq
	Fn9062(m, b+896, b+288)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto Z
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto al
	}
	ac = 0
am:
	v = ac
	goto aa
al:
	ac = -1
	goto am
ad:
	ai = ag
	goto ae
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		al = 0
		goto an
	}
	aN = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aN)), i)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ao
	}
	aO = K
ap:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
an:
	am = al
	goto ag
ao:
	aO = base.F64_add(K, aN)
	goto ap
P:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9190(m, b+896, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn5425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bq, b, br, bs, V, c, g, bt, h, G, bu, W, X, Y, bv, bw int32
	var Z, i, bx, j, H, by, aa, ab, ac, bz, bA, ad, ae, k, bB, l int32
	var I, bC, af, ag, ah, bD, ai, n, bE, o, J, bF, aj, ak, al, bG int32
	var am, K, bH, an, ao, p, bI, q, L, bJ, ap, aq, ar, bK, as, r int32
	var bL, s, N, bM, at, au, av, bN, bO, aw, t, bP, u, O, bQ, ax int32
	var ay, az, bR, bS, bT, bU, aA, bV, bW, bX, aB, v, bY, w, P, bZ int32
	var aC, aD, aE, b0, b1, b2, aF, f, b3, x, Q, b4, aG, aH, aI, aJ int32
	var b5, aK, y, b6, z, R, b7, aL, aM, aN, b8, aO, A, b9, B, S int32
	var ca, aP, aQ, aR, cb, cc, cd, ce, cf, cg int32
	var d, ch, ci, cj, ck, T, cl, cm, cn, co, cp, cq, cr, U, cs, ct int64
	var cu, cv, cw, cx, cy, cz, aS, aT, cA, cB, cC, cD, aU, aV, cE, cF int64
	var C, aW, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aX, aY int64
	var cS, cT, cU, cV, aZ, a0, D, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, a1, a2, a3, a4, c8, c9, da, db, dc, dd, de, df, dg int64
	var a5, a6, a7, dh, di, dj, dk, dl, dm, a8, dn, E, do, dp, dq, dr int64
	var a9, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, ba, bb, dE int64
	var dF, dG, bc, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, bd, be, dV, dW, dX, dY, dZ, d0, bf, bg, e, bh, bi, bj, bk int64
	var d1, d2 int64
	var d3, d4, bl, bm, d5, d6, bn, bo, d7, d8, d9, ea, eb, ec, ed, ee float64
	var ef, eg, eh, ei, ej, ek, el, F, bp, em, en, eo, ep, eq, er, es float64
	var et float64
	bq = m.G0
	b = bq - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(br-(b+1072)) < 131073 {
		goto b
	}
	Fn8678(m, b+1072)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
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
	V = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ch == 7 {
		goto t
	}
	g = V
u:
	if g == 0 {
		h = V
		goto v
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bt
v:
	if h == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[45])))
	if int32(uint32(G)>>16) != h {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	W = c + bu
	X = G & 65535
	Y = X << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ci
	d4 = *(*float64)(unsafe.Add(a, uint32(W+Y+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = d4
w:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cl
	if 1 < uint64(T+-1) {
		goto x
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto d
	}
e:
	bg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	bh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bh
	bi = 4691587803295776768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	bk = 4680773831558692864
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9123(m, b+912, b+64, b+48, b+32, b+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = d2
	Fn10015(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	g = base.I32_trunc_sat_f64_u(d3)
	goto u
c:
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ck
	Fn9162(m, b+3120, b+736, 430904, 4081344)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto w
d:
	Z = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if co == 7 {
		goto y
	}
	i = Z
z:
	if i == 0 {
		j = Z
		goto A
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bx
A:
	if j == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[46])))
	if int32(uint32(H)>>16) != j {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aa = c + by
	ab = H & 65535
	ac = ab << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cp
	d6 = *(*float64)(unsafe.Add(a, uint32(aa+ac+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = d6
B:
	U = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cs
	if 1 < uint64(U+-1) {
		goto C
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	an = c + l1
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(an)+272)))
	ec = *(*float64)(unsafe.Add(a, uint32(an)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cN
	ao = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cO == 7 {
		goto D
	}
	p = ao
E:
	if p == 0 {
		q = ao
		goto F
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bI
F:
	if q == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[47])))
	if int32(uint32(L)>>16) != q {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ap = c + bJ
	aq = L & 65535
	ar = aq << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cP
	ee = *(*float64)(unsafe.Add(a, uint32(ap+ar+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ee
G:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	as = 0
	ef = *(*float64)(unsafe.Add(a, uint32(l3)))
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cS == 7 {
		goto H
	}
	r = as
I:
	if r == 0 {
		s = as
		goto J
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bL
J:
	if s == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[48])))
	if int32(uint32(N)>>16) != s {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	at = c + bM
	au = N & 65535
	av = au << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cT
	eg = *(*float64)(unsafe.Add(a, uint32(at+av+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = eg
K:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	cY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c1
	Fn9933(m, b+3120, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
L:
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c3
	aw = 0
	eh = *(*float64)(unsafe.Add(a, uint32(l3)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c4 == 7 {
		goto M
	}
	t = aw
N:
	if t == 0 {
		u = aw
		goto O
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bP
O:
	if u == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[49])))
	if int32(uint32(O)>>16) != u {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ax = c + bQ
	ay = O & 65535
	az = ay << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c5
	ei = *(*float64)(unsafe.Add(a, uint32(ax+az+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ei
P:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a1
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a3 == 0 {
		goto Q
	}
	if a3 != 7 {
		goto l
	}
	ej = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ej) != 0 {
		goto l
	}
Q:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a4
R:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dc&4294967167 != 67 {
		goto S
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = de
T:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4691588490490544128
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	Fn10143(m, b+960, 3, b+768)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dj
	Fn9870(m, b+3120, b+384, b+368, b+352)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = c + l1
	ek = *(*float64)(unsafe.Add(a, uint32(aA)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(l1)
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a8
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dn
	Fn10157(m, b+1008, b+336, 431584, 4081920)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	do = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dr
	Fn9870(m, b+1056, b+320, b+304, b+288)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if base.B2i32(a9 == 0) == 0 {
		goto U
	}
	F = float64(1)
V:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = F
	bp = float64(0)
	if base.F64_gt(F, bp)|base.F64_lt(F, bp) != 0 {
		goto W
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dx
	Fn9901(m, b+3120, b+272, b+256, b+240)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dz
	aB = 0
	em = *(*float64)(unsafe.Add(a, uint32(l3)))
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dA == 7 {
		goto X
	}
	v = aB
Y:
	if v == 0 {
		w = aB
		goto Z
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bY
Z:
	if w == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[50])))
	if int32(uint32(P)>>16) != w {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aC = c + bZ
	aD = P & 65535
	aE = aD << 3
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dB
	en = *(*float64)(unsafe.Add(a, uint32(aC+aE+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = en
aa:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bb
	dE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	Fn9905(m, b+3120, b+208, b+192)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 == 0 {
		goto ab
	}
	aF = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l3)))
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dG == 7 {
		goto ac
	}
	f = aF
ad:
	if f == 0 {
		x = aF
		goto ae
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	x = b3
ae:
	if x == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[51])))
	if int32(uint32(Q)>>16) != x {
		goto n
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aG = c + b4
	aH = Q & 65535
	aI = 3
	aJ = aH << (uint(aI) % 32)
	ep = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(aG+aJ+Q&65528)+8)) = ep
	*(*uint8)(unsafe.Add(a, uint32(aG+aH+aJ&524224))) = uint8(bc)
	if uint32(base.I32_wrap_i64(bc)) < uint32(aI) {
		goto o
	}
	Fn10056(m, f)
	a = m.M
o:
	aK = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l3)))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dL == 7 {
		goto af
	}
	y = aK
ag:
	if y == 0 {
		z = aK
		goto ah
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = b6
ah:
	if z == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[52])))
	if int32(uint32(R)>>16) != z {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aL = c + b7
	aM = R & 65535
	aN = aM << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dM
	er = *(*float64)(unsafe.Add(a, uint32(aL+aN+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = er
ai:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dQ
	aO = 0
	es = *(*float64)(unsafe.Add(a, uint32(l3)))
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dR == 7 {
		goto aj
	}
	A = aO
ak:
	if A == 0 {
		B = aO
		goto al
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = b9
al:
	if B == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[53])))
	if int32(uint32(S)>>16) != B {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aP = c + ca
	aQ = S & 65535
	aR = aQ << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dS
	et = *(*float64)(unsafe.Add(a, uint32(aP+aR+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = et
am:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = be
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	Fn9873(m, b+3120, b+112, b+96, b+80)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cd == 0 {
		goto an
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d0
ao:
	m.G0 = b + 3136
	return
x:
	if T == 0 {
		goto e
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	bw = Fn10003(m, b+720)
	a = m.M
	if bw == 0 {
		goto e
	}
	goto d
y:
	i = base.I32_trunc_sat_f64_u(d5)
	goto z
f:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cr
	Fn9162(m, b+3120, b+704, 456616, 4081416)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	ad = c + l1
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+272)))
	d7 = *(*float64)(unsafe.Add(a, uint32(ad)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cv
	ae = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cw == 7 {
		goto ap
	}
	k = ae
aq:
	if k == 0 {
		l = ae
		goto ar
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bB
ar:
	if l == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[54])))
	if int32(uint32(I)>>16) != l {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	af = c + bC
	ag = I & 65535
	ah = ag << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cx
	d9 = *(*float64)(unsafe.Add(a, uint32(af+ah+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = d9
as:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aS
	ai = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l3)))
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cA == 7 {
		goto at
	}
	n = ai
au:
	if n == 0 {
		o = ai
		goto av
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bE
av:
	if o == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[55])))
	if int32(uint32(J)>>16) != o {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aj = c + bF
	ak = J & 65535
	al = ak << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cB
	eb = *(*float64)(unsafe.Add(a, uint32(aj+al+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = eb
aw:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aU
	am = 0
	K = Fn10106(m, am, 2)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cF
	Fn10109(m, K, am, b+640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+K))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(K)
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	cI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	cM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cM
	Fn9933(m, b+3120, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto L
C:
	if U == 0 {
		goto h
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cu
	bA = Fn10003(m, b+688)
	a = m.M
	if bA == 0 {
		goto h
	}
	goto g
ap:
	k = base.I32_trunc_sat_f64_u(d8)
	goto aq
r:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cz
	Fn9162(m, b+3120, b+672, 317016, 4081488)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto as
at:
	n = base.I32_trunc_sat_f64_u(ea)
	goto au
s:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cD
	Fn9162(m, b+3120, b+656, 130592, 4081560)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto aw
D:
	p = base.I32_trunc_sat_f64_u(ed)
	goto E
i:
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cR
	Fn9162(m, b+3120, b+544, 317016, 4081632)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto G
H:
	r = base.I32_trunc_sat_f64_u(ef)
	goto I
j:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cV
	Fn9162(m, b+3120, b+528, 130592, 4081704)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto K
M:
	t = base.I32_trunc_sat_f64_u(eh)
	goto N
k:
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c7
	Fn9162(m, b+3120, b+432, 455776, 4081776)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto P
l:
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c9
	Fn10157(m, b+976, b+416, 97528, 4081848)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = db
	goto R
S:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dg
	Fn9072(m, b+3120, b+400)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto T
U:
	el = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	F = base.F64_convert_i32_u(base.B2i32(a9 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(el) == 0))
	goto V
X:
	v = base.I32_trunc_sat_f64_u(em)
	goto Y
m:
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dD
	Fn9162(m, b+3120, b+224, 214592, 4081992)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto aa
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	f = base.I32_trunc_sat_f64_u(eo)
	goto ad
n:
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dK
	Fn9166(m, b+3120, b+176, 214592, b+160, 4082064, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto o
af:
	y = base.I32_trunc_sat_f64_u(eq)
	goto ag
p:
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dO
	Fn9162(m, b+3120, b+144, 430904, 4082136)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto ai
aj:
	A = base.I32_trunc_sat_f64_u(es)
	goto ak
q:
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	Fn9162(m, b+3120, b+128, 130592, 4082208)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto am
an:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto ao
}
func Fn5740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aR, a, aS, aT, aU, aV, aW, g, u, n, d, v, aX, aY, w, aZ int32
	var o, a0, a1, a2, x, a3, a4, a5, f, k, a6, y, a7, a8, z, p int32
	var a9, ba, bb, A, bc, bd, be, B, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, C, e, D, E int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var c, bP, bQ, F, G, bR, bS, bT, bU, h, bV, bW, bX, bY, i, H int64
	var I, bZ, b0, b1, b2, b3, J, K, L, b4, N, b5, b6, q, O, P int64
	var b7, b8, Q, R, r, S, b9, ca, cb, cc, cd, l, j, s, T, ce int64
	var cf, U, V, W, cg, ch, ci, cj, X, Y, ck, Z, cl, cm, cn, t int64
	var co, aa, ab, cp, cq, cr, cs, ac, ad, ae, af, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, ag, cD, cE, cF, cG, ah, ai, aj, ak, cH, cI int64
	var al, am, an, ao, cJ, cK, ap, aq, cL, cM, ar, as, at, au, av, cN int64
	var aw, ax, cO, cP, cQ, cR, cS, cT, ay, cU, cV, cW, cX, cY, cZ, c0 int64
	var az, c1, c2, aA, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, aB, dg, dh, aC, aD, di, dj, aE, dk, dl, dm, dn, aF, aG, do int64
	var dp, dq, dr, aH, aI, ds, dt int64
	var du, dv, aJ, aK, dw, dx, dy, dz, dA, aL, aM, aN, dB, dC, dD, dE float64
	var dF, aO, aP, aQ float64
	aR = m.G0
	a = aR - 3344
	m.G0 = a
	if 33030144 <= uint32(a+1296) {
		goto n
	}
	aS = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aS-(a+1296)) < 131073 {
		goto n
	}
	Fn8678(m, a+1296)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	bP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bQ
	Fn10157(m, a+1280, a+880, 622128, 4650072)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = F
	du = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	G = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1288)))
	if G == 72 {
		goto t
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bS
	Fn9115(m, a+1264, a+864)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bU
	Fn10116(m, a+848)
	b = m.M
t:
	aW = 0
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	u = base.I32_trunc_sat_f64_u(du)
	n = g + u
	d = aW
b:
	if G != 72 {
		goto u
	}
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	if v <= d {
		goto e
	}
	if uint32(v) <= uint32(d) {
		goto f
	}
	aX = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(aX) <= uint32(d) {
		goto f
	}
	aY = *(*int32)(unsafe.Add(b, uint32(n)+4))
	h = *(*int64)(unsafe.Add(b, uint32(g+aY+d<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = h
g:
	L = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = L
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b4
	if base.I32_wrap_i64(L) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(u)
	N = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = b5
	Fn9424(m, a+1232, a+784, d)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
w:
	f = d + 1
h:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = b6
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = q
	O = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = O
	k = base.I32_wrap_i64(O)
	if uint32(k+-80) < 12 {
		s = q
		goto o
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	P = 0
	if k == 72 {
		l = P
		goto i
	}
	if k == 195 {
		l = P
		goto i
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = b8
	Fn9115(m, a+1040, a+768)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Q
	Fn10116(m, a+752)
	b = m.M
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	y = base.I32_trunc_sat_f64_u(dy)
	r = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	S = r & 4294967295
	if S != 0 {
		goto x
	}
	if y == 0 {
		l = r
		goto i
	}
x:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ca
	Fn8912(m, a+1040, a+720)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cc
	Fn9207(m, a+1040, a+704)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	aL = dz
	B = base.B2i32(S == 0) | base.B2i32(y != 0)
	aa = cd
	ab = r
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = aL
	if ab != 0 {
		goto z
	}
	if B == 0 {
		goto A
	}
z:
	Fn10117(m)
	b = m.M
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cq
	Fn9116(m, a+1040, a+624)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
A:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cs
	Fn10157(m, a+1040, a+608, 622144, 4650144)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ac
	Fn10157(m, a+1040, a+592, 139696, 4650216)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ae
	bi = Fn10129(m, a+576, 123768, 3)
	b = m.M
	if bi == 0 {
		d = f
		goto b
	}
	ct = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cu
	Fn10157(m, a+1168, a+560, 622128, 4650288)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cw
	Fn10157(m, a+1152, a+544, 622144, 4650360)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cy
	Fn10157(m, a+1136, a+528, 142504, 4650432)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cC
	Fn9886(m, a+944, a+512, a+496)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(ag+-1) {
		goto B
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		d = f
		goto b
	}
p:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cG
	Fn10157(m, a+1040, a+464, 622144, 4650504)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ah
	Fn10157(m, a+1040, a+448, 142504, 4650576)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aj
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cI
	Fn10157(m, a+1040, a+432, 622144, 4650648)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = al
	Fn10157(m, a+1040, a+416, 598376, 4650720)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = an
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cK
	Fn10157(m, a+1040, a+400, 622128, 4650792)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ap
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cM
	Fn9900(m, a+1088, a+384, a+368)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ar
	Fn10157(m, a+1040, a+352, 622144, 4650864)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = at
	Fn10157(m, a+1040, a+336, 142488, 4650936)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = av
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cN
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aw
	ax = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ax
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	Fn3499(m, a+1040, l1, a+320)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cP
	dC = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	Fn10157(m, a+1072, a+304, 622144, 4651008)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cS
	Fn10157(m, a+1040, a+288, 128032, 4651080)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	C = 5
	Fn9120(m, a+1056, C)
	b = m.M
	dE = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	e = g + base.I32_trunc_sat_f64_u(dE)
	*(*uint8)(unsafe.Add(b, uint32(e)+19)) = uint8(cT)
	D = 195
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(b, uint32(e)+17)) = uint8(av)
	*(*uint8)(unsafe.Add(b, uint32(e)+18)) = uint8(cQ)
	*(*uint8)(unsafe.Add(b, uint32(e)+20)) = uint8(D)
	*(*float64)(unsafe.Add(b, uint32(e)+32)) = dB
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(b, uint32(e)+40)) = dC
	*(*float64)(unsafe.Add(b, uint32(e)+48)) = dD
	*(*int64)(unsafe.Add(b, uint32(e)+56)) = 4693384474015039488
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(C)
	E = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[56])))
	if E != 0 {
		goto C
	}
	bz = Fn10115(m, 622704)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(bz)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ay
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cW
	Fn9394(m, a+1040, a+272, 2378904, a+256)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
D:
	bB = *(*int32)(unsafe.Add(b, uint32(a)+1176))
	if bB == 0 {
		goto E
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c0
	Fn9166(m, a+1040, a+240, 622144, a+224, 4651152, 1)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if az == 0 {
		d = f
		goto b
	}
	if az != 7 {
		goto F
	}
	dF = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if base.I32_trunc_sat_f64_u(dF) == 0 {
		d = f
		goto b
	}
F:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c2
	Fn10157(m, a+1040, a+208, 622760, 4651224)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aA
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c3
	switch base.I32_wrap_i64(aA) + -11 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dd
	Fn10157(m, a+1040, a+160, 293344, 4651296)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = df
q:
	aO = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if aB != 1 {
		goto I
	}
	if base.F64_eq(aO, float64(1)) != 0 {
		goto r
	}
c:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dr
	Fn10157(m, a+1040, a+32, 622760, 4651512)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aH
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a))) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dt
	Fn9905(m, a+1040, a+16, a)
	b = m.M
	bO = m.ExcPending
	if bO == 0 {
		d = f
		goto b
	}
a:
	return
f:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = K
	goto g
e:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if b1 != 0 {
		goto J
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.I32_trunc_sat_f64_u(dw) == 0 {
		goto K
	}
J:
	Fn10117(m)
	b = m.M
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = b3
	Fn9116(m, a+1040, a+800)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
K:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(b, uint32(l0))) = J
	m.G0 = a + 3344
	return
u:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bW
	Fn9207(m, a+1040, a+832)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bY
	dv = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	o = g + base.I32_trunc_sat_f64_u(dv)
	a0 = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(a0) < 3 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(a1) <= 2 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(o)+4))
	i = *(*int64)(unsafe.Add(b, uint32(g+a2)+16))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = i
k:
	I = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if 1 < uint64(I+-1) {
		goto M
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		f = d
		goto h
	}
	goto e
v:
	if h&4398046511104 != 0 {
		w = a + 1040
		*(*int64)(unsafe.Add(b, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
j:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = H
	goto k
L:
	if i&4398046511104 != 0 {
		x = a + 1008
		*(*int64)(unsafe.Add(b, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
M:
	if I == 0 {
		f = d
		goto h
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = b0
	a3 = Fn10003(m, a+816)
	b = m.M
	if a3 == 0 {
		f = d
		goto h
	}
	goto e
l:
	co = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	aL = dA
	B = 0
	aa = co
	ab = t
	goto y
d:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = Y
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ck
	if base.I32_wrap_i64(Y) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(z)
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Z
	cl = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cl
	Fn9424(m, a+1184, a+736, 1)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
N:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cn
	t = l
	goto l
m:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = X
	goto d
o:
	if k&-129 != 67 {
		goto O
	}
	T = 1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = T
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cf
	U = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = T
	Fn9060(m, a+1200, a+656, a+640)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	t = s
	goto l
i:
	if k != 72 {
		s = l
		goto o
	}
	z = base.I32_trunc_sat_f64_u(dx)
	p = g + z
	a9 = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(a9) < 2 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(ba) <= 1 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(b, uint32(p)+4))
	j = *(*int64)(unsafe.Add(b, uint32(g+bb)+8))
	if j == 0 {
		goto m
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+1040)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		A = a + 1040
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
O:
	V = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = W
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = W
	Fn9878(m, a+1040, a+688, a+672)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cj
	t = s
	goto l
B:
	if ag == 0 {
		goto p
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cE
	bn = Fn10003(m, a+480)
	b = m.M
	if bn != 0 {
		d = f
		goto b
	}
	goto p
C:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(E)
	goto D
E:
	Fn10017(m, 42, 96824)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c9
	Fn8796(m, a+1040, a+192)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = db
	goto q
H:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c5
	Fn8760(m, a+1040, a+176)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c7
	goto q
r:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dh
	Fn10157(m, a+1040, a+144, 622760, 4651368)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aC
	di = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dj
	Fn9886(m, a+896, a+128, a+112)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if 1 < uint64(aE+-1) {
		goto P
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+896))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto c
	}
s:
	dm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dn
	Fn10157(m, a+1040, a+80, 622128, 4651440)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aF
	do = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dp
	Fn9905(m, a+1040, a+64, a+48)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	d = f
	goto b
I:
	if base.I32_wrap_i64(aB) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aO) != 1 {
		goto c
	}
	goto r
P:
	if aE == 0 {
		goto c
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dl
	bJ = Fn10003(m, a+96)
	b = m.M
	if bJ == 0 {
		goto c
	}
	goto s
	goto s
}
func Fn6171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, b, aW, aX, aY, aZ, a0, G, a1, a2, a3, H, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, j, I, t, J, o, p, bs, d, K, bt, bu, L int32
	var bv, bw, u, bx, by, bz, N, bA, k, bB, bC, bD, bE, O, f, bF int32
	var bG, bH, P, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var c, v, bT, bU, Q, q, bV, bW, bX, bY, bZ, R, S, b0, b1, b2 int64
	var b3, r, b4, b5, b6, b7, b8, b9, T, ca, cb, cc, cd, ce, cf, w int64
	var x, cg, ch, ci, cj, ck, cl, cm, cn, U, co, cp, cq, cr, cs, s int64
	var ct, cu, cv, cw, y, cx, cy, V, l, W, X, cz, cA, Y, Z, aa int64
	var cB, cC, ab, ac, ad, ae, cD, cE, af, n, ag, ah, ai, aj, cF, cG int64
	var ak, al, cH, am, cI, cJ, an, ao, g, cK, z, ap, cL, cM, A, cN int64
	var cO, h, aq, ar, cP, cQ, cR, as, cS, cT, at, cU, cV, cW, cX, cY int64
	var i, cZ, B, au, c0, c1, C, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, av, do, dp int64
	var dq, dr, aw, ds, dt, ax, ay, az, aA, aB, aC, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, aD, aE, aF, dI, aG, aH, dJ, D, aI, dK, aJ, aK, aL, dL, dM float64
	var dN, aM, dO, E, dP, aN, aO, dQ, aP, e, dR, dS, aQ, dT, F, aR float64
	var aS, aT, aU, dU float64
	_ = bs
	aV = m.G0
	b = aV - 3536
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aW-(b+1472)) < 131073 {
		goto p
	}
	Fn8678(m, b+1472)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	c = 0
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
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if v != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(dH))))
	aD = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aD
	aF = aD
C:
	if base.F64_ne(aF, float64(0)) != 0 {
		goto f
	}
g:
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = V
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	X = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn8869(m, l0, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
q:
	m.G0 = b + 3536
	return
a:
	return
h:
	if v != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(dK))))
	aJ = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = aJ
	aL = aJ
E:
	if base.F64_eq(aL, float64(1)) != 0 {
		goto r
	}
s:
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = af
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = n
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = n
	ah = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	Fn8869(m, b+1360, b+640, b+624, b+608)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aj
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	Fn9878(m, b+1344, b+592, b+576)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = al
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cH
	am = al & 4294967295
	if am == 72 {
		goto F
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cJ
	Fn9115(m, b+3520, b+560)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	Fn10116(m, b+544)
	a = m.M
F:
	br = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	I = base.I32_trunc_sat_f64_u(dL)
	t = j + I
	dM = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(dM)
	o = j + J
	p = base.I32_wrap_i64(v)
	bs = base.B2i32(p != 72)
	d = br
b:
	if am != 72 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K <= d {
		goto i
	}
	if uint32(K) <= uint32(d) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(bt) <= uint32(d) {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+bu+d<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto H
	}
	E = base.F64_reinterpret_i64(g)
	A = 1
t:
	aP = E
	as = A
	k = d + 1
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = aP
	e = float64(1)
J:
	if p != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bB)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = e
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = at
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if cU != at {
		goto M
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_lt(e, dR) != 0 {
		goto u
	}
N:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dr
	Fn8778(m, b+1040, b+416)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aw+-1) {
		goto O
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto j
	}
v:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dB
	Fn8871(m, b+3520, b+304, b+288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d = k
	goto b
f:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = q
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bV
	if q == 0 {
		goto w
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	G = base.I32_trunc_sat_f64_u(dI)
	if q != 7 {
		goto P
	}
	if G == 0 {
		goto w
	}
P:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[44]))
	a3 = Fn10113(m, a2+5246, a1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(a3)
	H = base.I32_wrap_i64(q)
	if H == 81 {
		goto Q
	}
	if H != 72 {
		goto R
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+G)+12))
	if a6 == a4 {
		goto S
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bZ
	Fn10157(m, b+1392, b+848, 266656, 5199864)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = R
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b0
	Fn9870(m, b+3520, b+832, b+816, b+800)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	D = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = y
	if 1 < uint64(y+-1) {
		goto T
	}
	aI = float64(0)
	if base.F64_gt(D, aI)|base.F64_lt(D, aI) == 1 {
		goto g
	}
	goto h
U:
	if base.I32_wrap_i64(Q) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto g
	}
	goto f
B:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bU
	Fn9872(m, b+1456, b+1008)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if Q != 1 {
		goto U
	}
	aF = aE
	goto C
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = s
	Fn9629(m, b+3520, b+896, b+880, b+864)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
w:
	Fn10017(m, 42, 97192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cn
	Fn10157(m, b+3520, b+736, 266656, 6281304)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dJ
	U = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	co = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	Fn9870(m, b+3520, b+720, b+704, b+688)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
Q:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b9
	Fn8778(m, b+1296, b+992)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(T+-1) {
		goto V
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto x
	}
	goto k
S:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = r
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	Fn9195(m, b+3520, b+784, b+768, b+752)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto d
x:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cf
	Fn10157(m, b+3520, b+960, 266656, 5199936)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = w
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cj
	Fn9870(m, b+3520, b+944, b+928, b+912)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
V:
	if T == 0 {
		goto k
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cb
	ba = Fn10003(m, b+976)
	a = m.M
	if ba == 0 {
		goto k
	}
	goto x
T:
	if y == 0 {
		goto h
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cy
	bh = Fn10003(m, b+672)
	a = m.M
	if bh == 0 {
		goto h
	}
	goto g
r:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aa
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn9878(m, b+1424, b+112, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ad
	ae = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cE
	Fn8869(m, l0, b+80, b+64, b+48)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto q
W:
	if base.I32_wrap_i64(Y) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aK) != 1 {
		goto s
	}
	goto r
D:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cA
	Fn9872(m, b+1440, b+656)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if Y != 1 {
		goto W
	}
	aL = aK
	goto E
i:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if dC != 0 {
		goto X
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(dU) == 0 {
		goto Y
	}
X:
	Fn10117(m)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dE
	Fn9116(m, b+3520, b+496)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
Y:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	goto q
G:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cO
	Fn9207(m, b+1376, b+528)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	u = j + base.I32_trunc_sat_f64_u(dP)
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bx) < 3 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(by) <= 2 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bz)+16))
	if h == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(h) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
m:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(ar+-1) {
		goto aa
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto n
	}
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(I)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	Fn9424(m, b+3520, b+480, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	E = dO
	A = cM
	goto t
H:
	if g&4398046511104 == 0 {
		goto ab
	}
	L = b + 3520
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	aM = dN
	z = cK
ac:
	if base.I32_wrap_i64(z) != 0 {
		E = aM
		A = z
		goto t
	}
	goto c
ab:
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	z = int64(uint64(g)>>43) & 255
	goto ac
l:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aq
	goto m
Z:
	if h&4398046511104 != 0 {
		N = b + 1088
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto m
n:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aP = dQ
	as = cR
	k = d
	goto I
aa:
	if ar == 0 {
		goto n
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	bA = Fn10003(m, b+512)
	a = m.M
	if bA != 0 {
		goto i
	}
	goto n
K:
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	Fn9872(m, b+1408, b+464)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto L
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	if p != 72 {
		goto ad
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto y
	}
	f = base.I32_trunc_sat_f64_u(e)
ae:
	if 2147483646 < uint32(f) {
		goto z
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bF) <= uint32(f) {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bG) <= uint32(f) {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+bH+f<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto af
	}
	C = 1
	F = base.F64_reinterpret_i64(i)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = F
o:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dn
	Fn9886(m, b+1056, b+160, b+144)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(av+-1) {
		goto ag
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		d = k
		goto b
	}
ah:
	e = base.F64_add(e, float64(1))
	goto J
M:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	bD = Fn10149(m, b+448, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != -1 {
		goto N
	}
	goto u
ad:
	if p&-129 != 67 {
		goto ai
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = db
	Fn9060(m, b+3520, b+240, b+224)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dd
	goto o
y:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	O = 0
ak:
	f = O
	goto ae
aj:
	O = -1
	goto ak
z:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c5
	Fn9878(m, b+3520, b+208, b+192)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c7
	goto o
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(J)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c0
	Fn9424(m, b+3520, b+176, f)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	C = c1
	F = dT
	goto A
af:
	if i&4398046511104 == 0 {
		goto al
	}
	P = b + 3520
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	B = cZ
	aQ = dS
am:
	if base.I32_wrap_i64(B) != 0 {
		C = B
		F = aQ
		goto A
	}
	goto e
al:
	B = int64(uint64(i)>>43) & 255
	aQ = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto am
ai:
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dh
	Fn9878(m, b+3520, b+272, b+256)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dj
	goto o
ag:
	if av == 0 {
		d = k
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dp
	bN = Fn10003(m, b+128)
	a = m.M
	if bN == 0 {
		d = k
		goto b
	}
	goto ah
j:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ay
	az = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	Fn9303(m, b+3520, b+384, b+368, -130334799)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	du = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dx
	Fn9870(m, b+3520, b+352, b+336, b+320)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d = k
	goto b
O:
	if aw == 0 {
		goto v
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dt
	bO = Fn10003(m, b+400)
	a = m.M
	if bO == 0 {
		goto v
	}
	goto j
	goto j
}
func Fn7976(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a6, a, a7, a8, l, a9, ba, bb, n, f, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, H, bQ, bR, I, j, bS, J, bT, bU, bV, bW, K, L, bX int32
	var bY int32
	var c, N, bZ, b0, b1, b2, x, b3, b4, O, b5, o, b6, b7, b8, y int64
	var b9, ca, cb, z, P, p, Q, R, S, cc, cd, T, q, U, V, W int64
	var ce, cf, X, r, Y, s, cg, ch, Z, t, aa, ab, ac, ci, cj, ad int64
	var u, ae, af, ag, ck, cl, ah, cm, cn, ai, co, cp, aj, A, cq, cr int64
	var cs, ct, ak, B, cu, cv, cw, cx, al, am, cy, cz, an, cA, g, ao int64
	var cB, cC, cD, cE, C, cF, cG, cH, cI, cJ, ap, aq, cK, cL, cM, cN int64
	var ar, v, as, at, au, cO, cP, cQ, cR, cS, d, av, cT, cU, cV, cW int64
	var D, cX, cY, cZ, c0, c1, aw, ax, c2, c3, c4, c5, ay, w, az, aA int64
	var aB, aC, aD, c6, c7, c8, i, aE, aF, c9, da, db, dc, dd, aG, de int64
	var df, aH, dg, dh, di, dj, dk, aI, aJ, aK, dl, dm, dn int64
	var do, aL, dp, aM, dq, dr, aN, aO, aP, aQ, E, aR, aS, F, aT, aU float64
	var ds, G, h, aV, aW, aX, aY, dt, e, aZ, a0, a1, a2, du, k, a3 float64
	var a4, dv, a5, dw, dx, dy, dz float64
	_ = bN
	a6 = m.G0
	a = a6 - 3616
	m.G0 = a
	if 33030144 <= uint32(a+1568) {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(a7-(a+1568)) < 131073 {
		goto f
	}
	Fn8678(m, a+1568)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	c = 0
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
	l = Fn10114(m, l1, 3)
	b = m.M
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if N == c {
		goto g
	}
	if N != 7 {
		goto p
	}
	do = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(do) == 0 {
		goto g
	}
p:
	bZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b0
	Fn10157(m, a+1552, a+976, 368, 4334280)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b2
	x = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	aL = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	Fn10157(m, a+1536, a+960, 483104, 4334352)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b4
	O = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	dp = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	Fn10157(m, a+1504, a+944, 483120, 4334424)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	f = n + l
	o = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(o)
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = b5
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = o
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto q
	}
	Fn10056(m, l)
	b = m.M
q:
	b6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = b7
	Fn10157(m, a+1472, a+928, 135208, 4334496)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	y = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*uint8)(unsafe.Add(b, uint32(f)+32)) = uint8(y)
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = b8
	dq = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = y
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto r
	}
	Fn10056(m, l)
	b = m.M
r:
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ca
	Fn10157(m, a+1440, a+912, 483128, 4334568)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	z = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*uint8)(unsafe.Add(b, uint32(f)+48)) = uint8(z)
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cb
	dr = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = z
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto s
	}
	Fn10056(m, l)
	b = m.M
s:
	P = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = P
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = p
	Q = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = p
	R = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = R
	S = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = S
	be = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = p
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = R
	Fn7979(m, a+1328, be, a+896, a+880, a+864, a+848)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	T = 4641803840935428096
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = T
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = q
	U = 4692043275987582976
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = q
	V = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = V
	W = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = W
	bg = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = q
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = V
	Fn7979(m, a+1328, bg, a+832, a+816, a+800, a+784)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	X = 4681374714663272448
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = X
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = r
	Y = 4692043550865489920
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = r
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = s
	bi = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = r
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = s
	Fn7979(m, a+1328, bi, a+768, a+752, a+736, a+720)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Z = 4681374714663272448
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = Z
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = t
	aa = 4683885724343205888
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = t
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ab
	ac = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ac
	bk = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = t
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	Fn7979(m, a+1328, bk, a+704, a+688, a+672, a+656)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ad = 4681374714663272448
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ad
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = u
	ae = 4692043688304443392
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = u
	af = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = af
	ag = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ag
	bm = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = u
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = af
	Fn7979(m, a+1328, bm, a+640, a+624, a+608, a+592)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if 1 < uint64(ah+-1) {
		goto t
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto h
	}
d:
	if x&4294967167 == 67 {
		aF = x
		a4 = aL
		goto u
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if 1 < uint64(aj+-1) {
		goto v
	}
	E = float64(0)
	aR = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.F64_gt(aR, E)|base.F64_lt(aR, E) == 1 {
		goto i
	}
	G = E
j:
	g = 0
	h = G
e:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(ao+-1) {
		goto w
	}
	aV = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto k
	}
	d = g
	e = h
b:
	av = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if 1 < uint64(av+-1) {
		goto x
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto l
	}
	i = d
	k = e
c:
	bN = base.B2i32(i&4294967167 == 67)
	if i&4294967167 == 67 {
		goto y
	}
	aE = x
z:
	if i&4294967167 == 67 {
		goto A
	}
	a3 = aL
B:
	aF = aE
	a4 = a3
u:
	if base.I32_wrap_i64(O) == 1 {
		aG = O
		a5 = dp
		goto C
	}
	if o&4294967295 != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	bO = *(*int32)(unsafe.Add(b, uint32(n+base.I32_trunc_sat_f64_u(aM))))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(bO)
E:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	dv = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	aG = dd
	a5 = dv
C:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aF
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aG
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = a5
	H = *(*int32)(unsafe.Add(b, _consts[44]))
	bQ = Fn10113(m, H+4087, l)
	b = m.M
	bR = Fn10113(m, H+4088, l)
	b = m.M
	I = 4
	Fn9120(m, a+1392, I)
	b = m.M
	dw = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	j = n + base.I32_trunc_sat_f64_u(dw)
	dx = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = dx
	de = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(de)
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = dy
	df = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(df)
	bS = 1542
	*(*uint16)(unsafe.Add(b, uint32(j)+18)) = uint16(bS)
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = base.F64_convert_i32_u(bQ)
	*(*float64)(unsafe.Add(b, uint32(j)+48)) = base.F64_convert_i32_u(bR)
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(I)
	J = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[57])))
	if J != 0 {
		goto F
	}
	bT = Fn10115(m, 483504)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(bT)
	aH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aH
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = di
	Fn9394(m, a+1328, a+32, 2295024, a+16)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
G:
	bV = *(*int32)(unsafe.Add(b, uint32(f)))
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a))) = dk
	Fn7973(m, l0, bV, a)
	b = m.M
	bW = m.ExcPending
	if bW == 0 {
		m.G0 = a + 3616
		return
	}
a:
	return
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 37
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(K)
	L = n + K
	aI = int64(*(*uint8)(unsafe.Add(b, uint32(L)+48)))
	dz = *(*float64)(unsafe.Add(b, uint32(L)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = dz
	aJ = 4692045887327698944
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aI
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dl
	Fn7980(m, a+1120, a+544, a+528)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dn
	Fn10015(m, a+512)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96968)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if 1 < uint64(ai+-1) {
		goto H
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto d
	}
	goto m
t:
	if ah == 0 {
		goto d
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cn
	bo = Fn10003(m, a+576)
	b = m.M
	if bo == 0 {
		goto d
	}
	goto h
H:
	if ai == 0 {
		goto d
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cp
	bp = Fn10003(m, a+560)
	b = m.M
	if bp != 0 {
		goto m
	}
	goto d
i:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ct
	Fn10157(m, a+1424, a+480, 368, 4334640)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if 1 < uint64(ak+-1) {
		goto I
	}
	F = float64(0)
	aT = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.F64_gt(aT, F)|base.F64_lt(aT, F) != 1 {
		G = F
		goto j
	}
J:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cx
	Fn10157(m, a+1328, a+448, 368, 4334712)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = al
	bu = Fn10129(m, a+432, 483128, 7)
	b = m.M
	if bu == 0 {
		goto K
	}
	G = float64(0)
	goto j
v:
	aS = float64(0)
	A = 0
	if aj == A {
		g = A
		h = aS
		goto e
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cr
	bq = Fn10003(m, a+496)
	b = m.M
	if bq == 0 {
		g = A
		h = aS
		goto e
	}
	goto i
I:
	aU = float64(0)
	B = 0
	if ak == B {
		g = B
		h = aU
		goto e
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cv
	bs = Fn10003(m, a+464)
	b = m.M
	if bs == 0 {
		g = B
		h = aU
		goto e
	}
	goto J
K:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cz
	Fn10157(m, a+1328, a+416, 368, 4334784)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = an
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cA
	ds = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	g = an
	h = ds
	goto e
k:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cE
	Fn10157(m, a+1328, a+384, 368, 4334856)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = C
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cF
	if 1 < uint64(C+-1) {
		goto L
	}
	aX = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto n
	}
	d = g
	e = h
	goto b
w:
	if ao == 0 {
		d = g
		e = h
		goto b
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cC
	bx = Fn10003(m, a+400)
	b = m.M
	if bx == 0 {
		d = g
		e = h
		goto b
	}
	goto k
n:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cJ
	Fn10157(m, a+1328, a+352, 368, 4334928)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ap
	bB = Fn10129(m, a+336, 135208, 5)
	b = m.M
	if bB != 0 {
		d = g
		e = h
		goto b
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cL
	Fn10157(m, a+1328, a+320, 368, 4335000)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cN
	ar = 4692047124278280192
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ar
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = v
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = v
	Fn9329(m, a+1408, a+304, a+288)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = au
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cR
	Fn9898(m, a+1328, a+272, a+256, a+240)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	dt = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	d = cS
	e = dt
	goto b
L:
	if C == 0 {
		d = g
		e = h
		goto b
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cH
	bz = Fn10003(m, a+368)
	b = m.M
	if bz == 0 {
		d = g
		e = h
		goto b
	}
	goto n
l:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cW
	Fn10157(m, a+1328, a+208, 368, 4335072)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = D
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cX
	if 1 < uint64(D+-1) {
		goto M
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto o
	}
	i = d
	k = e
	goto c
x:
	if av == 0 {
		i = d
		k = e
		goto c
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cU
	bF = Fn10003(m, a+224)
	b = m.M
	if bF == 0 {
		i = d
		k = e
		goto c
	}
	goto l
o:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c1
	Fn10157(m, a+1328, a+176, 368, 4335144)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aw
	bJ = Fn10129(m, a+160, 483120, 4)
	b = m.M
	if bJ != 0 {
		i = d
		k = e
		goto c
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c3
	Fn10157(m, a+1328, a+144, 368, 4335216)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c5
	ay = 4692047399156187136
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ay
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = w
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	Fn9329(m, a+1328, a+128, a+112)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aB
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aD
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aA
	Fn9898(m, a+1328, a+96, a+80, a+64)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	du = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	i = c8
	k = du
	goto c
M:
	if D == 0 {
		i = d
		k = e
		goto c
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cZ
	bH = Fn10003(m, a+192)
	b = m.M
	if bH == 0 {
		i = d
		k = e
		goto c
	}
	goto o
y:
	aE = i
	goto z
A:
	a3 = k
	goto B
D:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = da
	Fn9872(m, a+1328, a+48)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dc
	goto E
F:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(J)
	goto G
}
func Fn9091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, et, b7, b8, b9, ca, eu, ev, ew, as, bc, al, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, bd, be, bf, bg, cm, cn, bh, bi, aE int64
	var bj, co, bk, cp, at, bl, am, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, bm, bn, bo, bp, cB, cC, bq, br, aF, bs, cD, bt, cE, an int64
	var ex, ey, ez, aa, eA, eB, bu, eC, eD, bv, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP int64
	var eQ, b, bw, cF, aG, eR, ab, eS, cG, cH, K, cI, cJ, cK, cL, S int32
	var i, d, j, bx, af, aH, by, cM, L, cN, cO, V, eT, cP, cQ, eU int32
	var cR, aI, au, cS, cT, aJ, bz, av, cU, cV, U, aK, cW, cX, bA, aL int32
	var X, ao, eV, cY, cZ, ac, eW, c0, c1, aM, aw, bB, eX, eY, eZ, c2 int32
	var e0, e1, c3, c4, bC, e2, c5, c6, bD, e3, ap, aN, bE, c7, c8, c9 int32
	var aq, da, e4, db, aO, bF, dc, dd, de, aP, df, dg, dh, di, bG, aQ int32
	var aR, dj, dk, bH, dl, dm, aS, ax, ay, e5, dn, do, aT, bI, dp, s int32
	var k, A, t, bJ, e6, dq, aU, bK, dr, ds, dt, aV, du, dv, dw, dx int32
	var bL, aW, aX, dy, dz, bM, dA, dB, aY, e7, e8, dC, e9, fa, dD, fb int32
	var fc, dE, fd, fe, dF, ff, dG, dH, fg, fh int32
	var fi, ar, W, aZ, N, B, H, F, I, G, u, O, J, v, C, l float64
	var n, o, dI, bN, dJ, T, Y, dK, dL, dM, dN, ad, ag, ah, fj, bO float64
	var bP, dO, dP, bQ, dQ, dR, bR, bS, bT, ai, ae, a0, dS, dT, a1, bU float64
	var dU, dV, fk, a2, dW, dX, dY, bV, bW, bX, bY, bZ, a3, dZ, d0, d1 float64
	var d2, b0, Q, a4, d3, d4, a5, d5, d6, az, D, E, w, x, y, z float64
	var p, g, h, c, q, r, f, e, d7, d8, aA, aB, aj, b1, a6, d9 float64
	var ea, aC, eb, a7, a8, a9, fl, fm, ec, ed, ee, fn, fo, ef, eg, eh float64
	var ei, b2, ej, R, ek, fp, fq, fr, b3, b4, b5, el, fs, Z, ak, em float64
	var en, eo, ep, eq, b6, ba, aD, er, bb, es float64
	_, _, _ = eT, eU, ff
	P = 0
	eQ = m.G0
	b = eQ - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	fi = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = base.I32_trunc_sat_f64_u(fi)
	cF = 2147483647
	if uint32(bw) < uint32(cF) {
		goto X
	}
	aG = cF
Y:
	eR = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	eS = *(*int32)(unsafe.Add(a, uint32(ab+bw)))
	ar = base.F64_add(base.F64_convert_i32_u(aG), base.F64_convert_i32_s(eS))
	if base.F64_gt(ar, float64(-2.147483649e+09)) == eR {
		goto p
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto p
	}
	K = base.I32_trunc_sat_f64_s(ar)
Z:
	if K <= aG {
		goto q
	}
	cI = ab + 4
	cJ = -1
	cK = ab + 5
	W = float64(0)
	aZ = float64(1)
	cL = 0
	S = aG
	N = W
	B = W
	H = W
	F = W
	I = aZ
	G = W
	i = cJ
	d = cL
	u = W
	O = W
	J = W
	v = W
	C = W
	j = cL
	l = aZ
	n = aZ
	o = aZ
aa:
	bx = ab + S
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	if 9 < uint32((af+-48)&255) {
		goto ab
	}
	dI = float64(32)
	if K <= S {
		L = S
		T = float64(0)
		Y = dI
		goto r
	}
	aH = S
	bN = float64(0)
ac:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cI+aH))))
	if uint32((by+-58)&255) < 246 {
		goto ad
	}
	dJ = base.F64_add(base.F64_mul(bN, float64(10)), base.F64_convert_i32_u(by+-48))
	cM = aH + 1
	if K != cM {
		aH = cM
		bN = dJ
		goto ac
	}
	L = K
	T = dJ
	Y = dI
r:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Y
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto s
	}
	V = base.I32_trunc_sat_f64_s(Y)
ae:
	if V != 58 {
		goto af
	}
	if uint32(d) < 3 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
a:
	m.G0 = b + 368
	return
p:
	if base.F64_lt(ar, float64(0)) != 0 {
		goto ah
	}
	cG = 2147483647
ai:
	if base.F64_ne(ar, ar) != 0 {
		goto aj
	}
	cH = cG
ak:
	K = cH
	goto Z
X:
	aG = bw
	goto Y
ah:
	cG = -2147483648
	goto ai
aj:
	cH = 0
	goto ak
al:
	bJ = base.F64_lt(e, float64(1)) | base.F64_gt(e, float64(31))
	if base.F64_gt(q, float64(0)) == 0 {
		goto am
	}
	if bJ != 0 {
		goto an
	}
	d7 = f
ao:
	if bJ != 0 {
		goto ap
	}
	d8 = e
aq:
	aA = d8
	aB = q
	aj = d7
t:
	if base.F64_lt(aj, float64(50)) == 0 {
		goto ar
	}
	b1 = base.F64_add(aj, float64(2000))
u:
	if base.F64_gt(aA, float64(31)) != 0 {
		goto g
	}
	if base.F64_lt(aB, float64(1)) != 0 {
		goto g
	}
	if base.F64_gt(aB, float64(12)) != 0 {
		goto g
	}
	if base.F64_lt(aA, float64(1)) == 0 {
		goto as
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
at:
	if t != 0 {
		goto al
	}
	goto q
b:
	if s < K {
		S = s
		N = D
		B = E
		H = w
		F = x
		I = y
		G = z
		i = k
		d = A
		u = p
		O = g
		J = h
		v = c
		C = q
		j = t
		l = r
		n = f
		o = e
		goto aa
	}
	goto at
v:
	s = dp
	D = ad
	E = B
	w = H
	x = F
	y = I
	z = G
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j + 1
	r = bR
	f = bS
	e = bT
	goto b
ab:
	U = af | 32
	if 25 < uint32((U+-97)&255) {
		goto au
	}
	if K <= S {
		aL = 0
		X = S
		goto w
	}
	aK = S
av:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cI+aK))))
	cX = base.B2i32(uint32((cW|32+-123)&255) < 230)
	if uint32((cW|32+-123)&255) < 230 {
		aL = cX
		X = aK
		goto w
	}
	bA = aK + 1
	if bA < K {
		aK = bA
		goto av
	}
	aL = cX
	X = bA
w:
	ao = X - S
	if ao < 2 {
		ai = float64(0)
		goto aw
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+5)))
	ai = base.F64_convert_i32_u(eV | 32)
aw:
	if base.F64_gt(ai, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(ai, float64(2.147483648e+09)) == 0 {
		goto x
	}
	ac = base.I32_trunc_sat_f64_s(ai)
ax:
	if ao < 3 {
		ae = float64(0)
		goto ay
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+6)))
	ae = base.F64_convert_i32_u(eW | 32)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto y
	}
	aM = base.I32_trunc_sat_f64_s(ae)
az:
	aw = ab + 59102
	bB = 1
	a0 = float64(0)
aA:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if aM == eX {
		goto aB
	}
	dS = a0
aC:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aw+-1))))
	if ac == eY {
		goto aD
	}
	dT = a0
aE:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+-2))))
	if eZ == U {
		goto aF
	}
	a1 = a0
aG:
	c2 = bB + 1
	if c2 != 13 {
		aw = aw + 3
		bB = c2
		a0 = a1
		goto aA
	}
	if base.F64_gt(a1, float64(0)) == 0 {
		goto aH
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+X)+4)))
	s = X + aL&base.B2i32(e0 == 45)
	D = N
	E = B
	w = H
	x = F
	y = I
	z = G
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = a1
	t = j
	r = l
	f = n
	e = o
	goto b
ad:
	L = aH
	T = bN
	Y = base.F64_convert_i32_u(by)
	goto r
s:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aI
	}
	cN = 2147483647
aJ:
	if base.F64_ne(Y, Y) != 0 {
		goto aK
	}
	cO = cN
aL:
	V = cO
	goto ae
aI:
	cN = -2147483648
	goto aJ
aK:
	cO = 0
	goto aL
af:
	ad = float64(1)
	if base.F64_eq(B, float64(0)) != 0 {
		goto aM
	}
	s = L
	D = ad
	E = float64(0)
	w = T
	x = F
	y = I
	z = G
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
ag:
	if d != 0 {
		goto aN
	}
	dK = T
aO:
	if d != 0 {
		goto aP
	}
	dL = J
aQ:
	eT = base.B2i32(d == 2)
	if d == 2 {
		goto aR
	}
	dM = dL
aS:
	cP = L + 1
	if cP < L {
		goto aT
	}
	cQ = cP
aU:
	if d == 2 {
		goto aV
	}
	dN = O
aW:
	s = cQ
	D = float64(1)
	E = B
	w = H
	x = F
	y = I
	z = G
	k = i
	A = d + 1
	p = u
	g = dN
	h = dM
	c = dK
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
aN:
	dK = v
	goto aO
aP:
	dL = T
	goto aQ
aR:
	dM = J
	goto aS
aT:
	cQ = 2147483647
	goto aU
aV:
	dN = T
	goto aW
aM:
	if base.B2i32(uint32(d+-1) < 2)&base.F64_lt(T, float64(60)) == 0 {
		goto aX
	}
	eU = base.B2i32(d == 1)
	if d == 1 {
		goto aY
	}
	ag = T
aZ:
	if d == 1 {
		goto a0
	}
	ah = J
a1:
	if d != 2 {
		goto z
	}
	if V != 46 {
		goto z
	}
	cR = L + 1
	if cR < L {
		goto a2
	}
	aI = cR
a3:
	if K <= aI {
		goto A
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+312))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	au = aI
	bO = float64(100)
	bP = u
	b7 = et
	dO = fj
a4:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+au)+4)))
	if uint32((cS+-58)&255) < 246 {
		bz = au
		dQ = bP
		b9 = b7
		dR = dO
		goto a5
	}
	dP = base.F64_add(base.F64_mul(base.F64_convert_i32_u(cS+-48), bO), bP)
	bQ = base.F64_div(bO, float64(10))
	b8 = 1
	cT = au + 1
	if cT < au {
		goto a6
	}
	aJ = cT
a7:
	if aJ < K {
		au = aJ
		bO = base.F64_floor(bQ)
		bP = dP
		b7 = b8
		dO = bQ
		goto a4
	}
	bz = aJ
	dQ = dP
	b9 = b8
	dR = bQ
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dR
	if bz == aI {
		goto A
	}
	s = bz
	D = ad
	E = B
	w = H
	x = F
	y = I
	z = G
	k = i
	A = 4
	p = dQ
	g = ag
	h = ah
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
aX:
	switch j {
	case 0:
		bR = l
		bS = n
		bT = T
		goto h
	case 1:
		goto a8
	case 2:
		goto a9
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
aY:
	ag = O
	goto aZ
a0:
	ah = T
	goto a1
z:
	av = 4
	if V < 33 {
		s = L
		D = ad
		E = B
		w = H
		x = F
		y = I
		z = G
		k = i
		A = av
		p = u
		g = ag
		h = ah
		c = v
		q = C
		t = j
		r = l
		f = n
		e = o
		goto b
	}
	if 121 < V {
		goto ba
	}
	switch V + -43 {
	case 0, 2:
		s = L
		D = ad
		E = B
		w = H
		x = F
		y = I
		z = G
		k = i
		A = av
		p = u
		g = ag
		h = ah
		c = v
		q = C
		t = j
		r = l
		f = n
		e = o
		goto b
	case 1:
		goto i
	default:
	}
	if V != 90 {
		goto i
	}
	s = L
	D = ad
	E = B
	w = H
	x = F
	y = I
	z = G
	k = i
	A = av
	p = u
	g = ag
	h = ah
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
a2:
	aI = 2147483647
	goto a3
a6:
	aJ = 2147483647
	goto a7
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
ba:
	if V == 122 {
		s = L
		D = ad
		E = B
		w = H
		x = F
		y = I
		z = G
		k = i
		A = av
		p = u
		g = ag
		h = ah
		c = v
		q = C
		t = j
		r = l
		f = n
		e = o
		goto b
	}
	if V == 160 {
		s = L
		D = ad
		E = B
		w = H
		x = F
		y = I
		z = G
		k = i
		A = av
		p = u
		g = ag
		h = ah
		c = v
		q = C
		t = j
		r = l
		f = n
		e = o
		goto b
	}
	goto i
h:
	if V != 45 {
		dp = L
		goto v
	}
	cU = L + 1
	if cU < L {
		goto bb
	}
	cV = cU
bc:
	dp = cV
	goto v
a8:
	bR = l
	bS = T
	bT = o
	goto h
a9:
	bR = T
	bS = n
	bT = o
	goto h
bb:
	cV = 2147483647
	goto bc
au:
	ap = S + 1
	switch af + -43 {
	case 0, 2:
		goto bd
	default:
	}
	if base.F64_eq(N, float64(0)) != 0 {
		goto B
	}
	if af != 41 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
x:
	if base.F64_lt(ai, float64(0)) != 0 {
		goto be
	}
	cY = 2147483647
bf:
	if base.F64_ne(ai, ai) != 0 {
		goto bg
	}
	cZ = cY
bh:
	ac = cZ
	goto ax
be:
	cY = -2147483648
	goto bf
bg:
	cZ = 0
	goto bh
y:
	if base.F64_lt(ae, float64(0)) != 0 {
		goto bi
	}
	c0 = 2147483647
bj:
	if base.F64_ne(ae, ae) != 0 {
		goto bk
	}
	c1 = c0
bl:
	aM = c1
	goto az
bi:
	c0 = -2147483648
	goto bj
bk:
	c1 = 0
	goto bl
aB:
	dS = base.F64_convert_i32_u(bB)
	goto aC
aD:
	dT = dS
	goto aE
aF:
	a1 = dT
	goto aG
aH:
	e1 = base.B2i32(U == 112)
	if d < 1 {
		goto d
	}
	if base.B2i32(U == 97)|e1 == 0 {
		goto d
	}
	if ao != 2 {
		goto d
	}
	if ac != 109 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	if U == 112 {
		goto bm
	}
	bU = float64(0)
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bU
	bW = H
	bX = F
	bY = I
	bZ = G
	bD = base.I32_trunc_sat_f64_s(bU)
C:
	s = X
	D = N
	E = B
	w = bW
	x = bX
	y = bY
	z = bZ
	k = bD
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
bo:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+X)+4)))
	if 9 < uint32((e3+-48)&255) {
		s = X
		D = N
		E = B
		w = H
		x = F
		y = I
		z = G
		k = i
		A = d
		p = u
		g = O
		h = J
		c = v
		q = C
		t = j
		r = l
		f = n
		e = o
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
d:
	switch U + -99 {
	case 0:
		goto bp
	case 1:
		goto bq
	case 2:
		goto br
	default:
	}
	if U == 109 {
		dV = float64(7)
		goto bs
	}
bq:
	if U == 112 {
		goto bt
	}
	dU = float64(0)
bu:
	dV = dU
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = dV
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	eu = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eu
bv:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ew
	fk = *(*float64)(unsafe.Add(a, uint32(b)+304))
	a2 = fk
bw:
	c3 = 116
	c4 = base.B2i32(aM == c3)
	bC = base.B2i32(ao == 3)
	e2 = base.B2i32(ac == 100)
	c5 = c4 & (bC & ((base.B2i32(ac == 115) | e2) & base.F64_ne(a2, float64(0))))
	c6 = 1
	if c5|(base.B2i32(U == 103)&bC&base.B2i32(ac == 109)&c4|(base.B2i32(U == 122)&base.B2i32(ao == c6)|base.B2i32(U == 117)&base.B2i32(ac == c3)&(base.B2i32(ao == 2)|bC&base.B2i32(aM == 99)))) != c6 {
		goto D
	}
	if base.I32_trunc_sat_f64_s(N)&1 == 0 {
		goto D
	}
	if c5 != 0 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4607182418800017408
	dW = float64(0)
	dX = float64(1)
	s = X
	D = N
	E = B
	w = dW
	x = dW
	y = dX
	z = dX
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
bm:
	bU = float64(1)
	goto bn
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4618441417868443648
	goto bv
br:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4617315517961601024
	a2 = float64(5)
	goto bw
bt:
	dU = float64(8)
	goto bu
D:
	if base.F64_eq(N, float64(0)) != 0 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	dY = float64(-1)
	if ac == 100 {
		goto bz
	}
	bV = a2
bA:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = float64(0)
	bX = bV
	bY = dY
	bZ = float64(1)
	bD = i
	goto C
bz:
	bV = base.F64_add(a2, dY)
	goto bA
by:
	if aL != 0 {
		goto bo
	}
	bW = H
	bX = F
	bY = I
	bZ = G
	bD = i
	goto C
E:
	s = ax + 2
	D = N
	E = B
	w = H
	x = F
	y = I
	z = G
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
j:
	s = ap
	D = N
	E = B
	w = H
	x = F
	y = I
	z = G
	k = i
	A = bI
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
bB:
	s = c9
	D = N
	E = float64(1)
	w = float64(0)
	x = a3
	y = b0
	z = d2
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
bd:
	if d != 0 {
		goto F
	}
	if base.F64_eq(G, float64(0)) != 0 {
		goto G
	}
	if base.F64_ne(F, float64(0)) != 0 {
		goto G
	}
	if base.F64_eq(H, float64(0)) != 0 {
		goto F
	}
G:
	if base.F64_ne(N, float64(0)) != 0 {
		goto bC
	}
	bI = 0
	goto j
F:
	if K <= ap {
		c8 = ap
		d0 = float64(0)
		goto bD
	}
	aN = S
	a3 = float64(0)
bE:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cK+aN))))
	if uint32((bE+-58)&255) < 246 {
		goto bF
	}
	dZ = base.F64_add(base.F64_mul(a3, float64(10)), base.F64_convert_i32_u(bE+-48))
	c7 = aN + 1
	if K+cJ != c7 {
		aN = c7
		a3 = dZ
		goto bE
	}
	c8 = K
	d0 = dZ
bD:
	if af == 45 {
		goto bG
	}
	d1 = float64(1)
bH:
	aq = c8
	Q = d0
	a4 = d1
bI:
	da = aq - ap
	if 1 < uint32(da+-3) {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	d3 = base.F64_div(Q, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d3
	d4 = base.F64_floor(d3)
	if base.F64_gt(Q, float64(0)) == 0 {
		goto k
	}
	if base.F64_le(Q, float64(2.147483647e+09)) == 0 {
		goto k
	}
	if base.F64_ne(Q, base.F64_trunc(Q)) != 0 {
		goto k
	}
	e4 = base.I32_rem_s(base.I32_trunc_sat_f64_s(Q), int32(100))
	s = aq
	D = N
	E = B
	w = base.F64_convert_i32_s(e4)
	x = d4
	y = a4
	z = float64(1)
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
bC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
bF:
	d2 = float64(1)
	if af == 45 {
		goto bK
	}
	b0 = d2
bL:
	c9 = aN + 1
	if bE == 58 {
		goto bB
	}
	aq = c9
	Q = a3
	a4 = b0
	goto bI
bG:
	d1 = float64(-1)
	goto bH
bK:
	b0 = float64(-1)
	goto bL
bJ:
	if aq == ap {
		goto H
	}
	if 5 <= da {
		goto H
	}
	s = aq
	D = N
	E = B
	w = float64(0)
	x = Q
	y = a4
	z = float64(1)
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
k:
	a5 = float64(100)
	as = base.I64_reinterpret_f64(a5)
	bc = as << 1
	if bc == 0 {
		goto I
	}
	if base.F64_ne(a5, a5) != 0 {
		goto I
	}
	al = base.I64_reinterpret_f64(Q)
	db = 2047
	aO = base.I32_wrap_i64(int64(uint64(al)>>52)) & db
	if aO != db {
		goto bM
	}
I:
	d5 = base.F64_mul(Q, a5)
	az = base.F64_div(d5, d5)
e:
	s = aq
	D = N
	E = B
	w = az
	x = d4
	y = a4
	z = float64(1)
	k = i
	A = d
	p = u
	g = O
	h = J
	c = v
	q = C
	t = j
	r = l
	f = n
	e = o
	goto b
bM:
	cb = al << 1
	if uint64(bc) < uint64(cb) {
		goto bN
	}
	if cb == bc {
		goto bO
	}
	d6 = Q
bP:
	az = d6
	goto e
bN:
	bF = base.I32_wrap_i64(int64(uint64(as)>>52)) & 2047
	if aO != 0 {
		goto bQ
	}
	dc = 0
	cc = al << 12
	if cc < 0 {
		aP = dc
		goto bR
	}
	cd = cc
	dd = dc
bS:
	de = dd + -1
	ce = cd << 1
	if -1 < ce {
		cd = ce
		dd = de
		goto bS
	}
	aP = de
bR:
	cf = al << (uint(base.I64_extend_i32_u(1-aP)) % 64)
	if bF != 0 {
		ch = cf
		df = aP
		goto J
	}
	ci = cf
	dg = aP
bT:
	cj = as << 12
	if 0 <= cj {
		goto bU
	}
	bG = 0
bV:
	bd = as << (uint(base.I64_extend_i32_u(1-bG)) % 64)
	be = ci
	aQ = dg
	aR = bG
bW:
	if aQ <= aR {
		bh = be
		bH = aQ
		goto K
	}
	bf = be
	dj = aQ
bX:
	bg = bf - bd
	if bg <= -1 {
		cm = bf
		goto L
	}
	if bg != 0 {
		cm = bg
		goto L
	}
	az = base.F64_mul(Q, float64(0))
	goto e
bO:
	d6 = base.F64_mul(Q, float64(0))
	goto bP
J:
	bd = as&4503599627370495 | 4503599627370496
	be = ch
	aQ = df
	aR = bF
	goto bW
bQ:
	cg = al&4503599627370495 | 4503599627370496
	if bF == 0 {
		ci = cg
		dg = aO
		goto bT
	}
	ch = cg
	df = aO
	goto J
bU:
	ck = cj
	dh = 0
bY:
	di = dh + -1
	cl = ck << 1
	if -1 < cl {
		ck = cl
		dh = di
		goto bY
	}
	bG = di
	goto bV
K:
	bi = bh - bd
	if bi <= -1 {
		aE = bh
		goto M
	}
	if bi != 0 {
		aE = bi
		goto M
	}
	az = base.F64_mul(Q, float64(0))
	goto e
bZ:
	bh = cn
	bH = aR
	goto K
L:
	cn = cm << 1
	dk = dj + -1
	if aR < dk {
		bf = cn
		dj = dk
		goto bX
	}
	goto bZ
M:
	if 4503599627370495 < uint64(aE) {
		bk = aE
		aS = bH
		goto b0
	}
	bj = aE
	dl = bH
b1:
	dm = dl + -1
	co = bj << 1
	if uint64(bj) < 2251799813685248 {
		bj = co
		dl = dm
		goto b1
	}
	bk = co
	aS = dm
b0:
	if aS <= 0 {
		goto b2
	}
	cp = bk + -4503599627370496 | base.I64_extend_i32_u(aS)<<52
b3:
	az = base.F64_reinterpret_i64(cp | al&int64(-9223372036854775807-1))
	goto e
b2:
	cp = int64(uint64(bk) >> (uint(base.I64_extend_i32_u(1-aS)) % 64))
	goto b3
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
B:
	if af != 40 {
		bI = d
		goto j
	}
	if K <= ap {
		bI = d
		goto j
	}
	ax = S
	ay = 1
b4:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cK+ax))))
	switch e5 + -40 {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
		aT = ay
	}
N:
	if K <= ax+2 {
		goto E
	}
	if aT <= 0 {
		goto E
	}
	ax = ax + 1
	ay = aT
	goto b4
b6:
	aT = ay + -1
	goto N
b5:
	dn = ay + 1
	if dn < ay {
		goto b7
	}
	do = dn
b8:
	aT = do
	goto N
b7:
	do = 2147483647
	goto b8
am:
	if bJ == 0 {
		goto b9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	aA = r
	aB = f
	aj = e
	goto t
an:
	d7 = e
	goto ao
ap:
	d8 = f
	goto aq
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	aA = f
	aB = e
	aj = r
	goto t
ar:
	if base.F64_lt(aj, float64(100)) == 0 {
		b1 = aj
		goto u
	}
	b1 = base.F64_add(aj, float64(1900))
	goto u
as:
	if k < 0 {
		a7 = c
		goto O
	}
	if base.F64_gt(c, float64(12)) == 0 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
O:
	if base.F64_gt(base.F64_add(base.F64_add(h, g), p), float64(0))&base.F64_eq(a7, float64(24)) != 0 {
		goto l
	}
	if base.F64_gt(g, float64(59)) != 0 {
		goto l
	}
	if base.F64_gt(h, float64(59)) != 0 {
		goto l
	}
	if base.F64_gt(a7, float64(24)) == 0 {
		goto cb
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
ca:
	if base.F64_gt(c, float64(0)) == 0 {
		goto m
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto m
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto m
	}
	e6 = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(12))
	eb = base.F64_convert_i32_s(e6)
cc:
	a7 = base.F64_add(eb, base.F64_convert_i32_s(k*12))
	goto O
m:
	a6 = float64(12)
	at = base.I64_reinterpret_f64(a6)
	bl = at << 1
	if bl == 0 {
		goto P
	}
	if base.F64_ne(a6, a6) != 0 {
		goto P
	}
	am = base.I64_reinterpret_f64(c)
	dq = 2047
	aU = base.I32_wrap_i64(int64(uint64(am)>>52)) & dq
	if aU != dq {
		goto cd
	}
P:
	d9 = base.F64_mul(c, a6)
	aC = base.F64_div(d9, d9)
f:
	eb = aC
	goto cc
cd:
	cq = am << 1
	if uint64(bl) < uint64(cq) {
		goto ce
	}
	if cq == bl {
		goto cf
	}
	ea = c
cg:
	aC = ea
	goto f
ce:
	bK = base.I32_wrap_i64(int64(uint64(at)>>52)) & 2047
	if aU != 0 {
		goto ch
	}
	dr = 0
	cr = am << 12
	if cr < 0 {
		aV = dr
		goto ci
	}
	cs = cr
	ds = dr
cj:
	dt = ds + -1
	ct = cs << 1
	if -1 < ct {
		cs = ct
		ds = dt
		goto cj
	}
	aV = dt
ci:
	cu = am << (uint(base.I64_extend_i32_u(1-aV)) % 64)
	if bK != 0 {
		cw = cu
		du = aV
		goto Q
	}
	cx = cu
	dv = aV
ck:
	cy = at << 12
	if 0 <= cy {
		goto cl
	}
	bL = 0
cm:
	bm = at << (uint(base.I64_extend_i32_u(1-bL)) % 64)
	bn = cx
	aW = dv
	aX = bL
cn:
	if aW <= aX {
		bq = bn
		bM = aW
		goto R
	}
	bo = bn
	dy = aW
co:
	bp = bo - bm
	if bp <= -1 {
		cB = bo
		goto S
	}
	if bp != 0 {
		cB = bp
		goto S
	}
	aC = base.F64_mul(c, float64(0))
	goto f
cf:
	ea = base.F64_mul(c, float64(0))
	goto cg
Q:
	bm = at&4503599627370495 | 4503599627370496
	bn = cw
	aW = du
	aX = bK
	goto cn
ch:
	cv = am&4503599627370495 | 4503599627370496
	if bK == 0 {
		cx = cv
		dv = aU
		goto ck
	}
	cw = cv
	du = aU
	goto Q
cl:
	cz = cy
	dw = 0
cp:
	dx = dw + -1
	cA = cz << 1
	if -1 < cA {
		cz = cA
		dw = dx
		goto cp
	}
	bL = dx
	goto cm
R:
	br = bq - bm
	if br <= -1 {
		aF = bq
		goto T
	}
	if br != 0 {
		aF = br
		goto T
	}
	aC = base.F64_mul(c, float64(0))
	goto f
cq:
	bq = cC
	bM = aX
	goto R
S:
	cC = cB << 1
	dz = dy + -1
	if aX < dz {
		bo = cC
		dy = dz
		goto co
	}
	goto cq
T:
	if 4503599627370495 < uint64(aF) {
		bt = aF
		aY = bM
		goto cr
	}
	bs = aF
	dA = bM
cs:
	dB = dA + -1
	cD = bs << 1
	if uint64(bs) < 2251799813685248 {
		bs = cD
		dA = dB
		goto cs
	}
	bt = cD
	aY = dB
cr:
	if aY <= 0 {
		goto ct
	}
	cE = bt + -4503599627370496 | base.I64_extend_i32_u(aY)<<52
cu:
	aC = base.F64_reinterpret_i64(cE | am&int64(-9223372036854775807-1))
	goto f
ct:
	cE = int64(uint64(bt) >> (uint(base.I64_extend_i32_u(1-aY)) % 64))
	goto cu
cb:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_add(aB, float64(-1))
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ex = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ez
	Fn9092(m, b+352, b+192, b+176, b+160)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	eA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eB
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	eC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	eD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eD
	Fn8711(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	dC = 1
	if base.I32_wrap_i64(bu) != dC {
		dD = dC
		goto cv
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	if bu != 1 {
		goto cw
	}
	ec = a8
	ed = a8
cx:
	ee = base.F64_sub(ed, ec)
	dD = base.F64_ne(ee, ee)
cv:
	if base.I32_wrap_i64(bv) != 1 {
		dE = 1
		goto cy
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	if bv != 1 {
		goto cz
	}
	ef = a9
	eg = a9
cA:
	eh = base.F64_sub(eg, ef)
	dE = base.F64_ne(eh, eh)
cy:
	ei = math.Float64frombits(uint64(0x7ff8000000000000))
	if dE|dD != 0 {
		R = ei
		goto U
	}
	b2 = base.F64_add(base.F64_mul(a8, float64(8.64e+07)), a9)
	ej = base.F64_sub(b2, b2)
	if base.F64_ne(ej, ej) != 0 {
		R = ei
		goto U
	}
	R = b2
U:
	if base.F64_ne(z, float64(0)) != 0 {
		goto cB
	}
	ek = base.F64_sub(R, R)
	if base.F64_eq(ek, ek) != 0 {
		goto cC
	}
	aD = math.Float64frombits(uint64(0x7ff8000000000000))
cD:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aD
	er = base.F64_sub(aD, aD)
	if base.F64_eq(er, er) != 0 {
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
c:
	return
cw:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eF
	Fn9067(m, b+352, b+80)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto c
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	fl = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn9067(m, b+336, b+64)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto c
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ec = fm
	ed = fl
	goto cx
cz:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	Fn9067(m, b+352, b+48)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto c
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eL
	fn = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn9067(m, b+336, b+32)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto c
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ef = fo
	eg = fn
	goto cA
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	bb = base.F64_add(R, base.F64_mul(base.F64_mul(y, base.F64_add(base.F64_mul(x, float64(60)), w)), float64(-60000)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bb
	es = base.F64_sub(bb, bb)
	if base.F64_eq(es, es) != 0 {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
cC:
	if 9218868437227405311 < base.I64_reinterpret_f64(R)&9223372036854775807 {
		b6 = float64(0)
		goto n
	}
	fd = 0
	fp = *(*float64)(unsafe.Add(a, _consts[58]))
	if base.F64_ge(R, fp) == fd {
		goto V
	}
	fe = 0
	fq = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_lt(R, fq) == fe {
		goto V
	}
	fr = *(*float64)(unsafe.Add(a, _consts[60]))
	ba = fr
o:
	aD = base.F64_sub(R, ba)
	goto cD
n:
	ba = b6
	goto o
V:
	b3 = float64(3.6e+06)
	b4 = base.F64_mul(base.F64_floor(base.F64_div(R, b3)), b3)
	dF = 0
	b5 = Fn10010(m, base.F64_add(b4, float64(-5.76e+07)), dF)
	a = m.M
	el = base.F64_add(b4, b3)
	fs = Fn10010(m, base.F64_add(el, float64(5.76e+07)), dF)
	a = m.M
	if base.F64_ne(b5, fs) == 0 {
		ff = 0
		*(*float64)(unsafe.Add(a, _consts[59])) = el
		*(*float64)(unsafe.Add(a, _consts[58])) = b4
		*(*float64)(unsafe.Add(a, _consts[60])) = b5
		ba = b5
		goto o
	}
	dG = 0
	Z = Fn10010(m, base.F64_add(R, float64(-5.76e+07)), dG)
	a = m.M
	ak = Fn10010(m, base.F64_add(R, float64(5.76e+07)), dG)
	a = m.M
	if base.F64_eq(Z, ak) != 0 {
		b6 = Z
		goto n
	}
	dH = 0
	em = Fn10010(m, base.F64_sub(R, Z), dH)
	a = m.M
	en = Fn10010(m, base.F64_sub(R, ak), dH)
	a = m.M
	if base.F64_ne(em, Z) != 0 {
		goto W
	}
	if base.F64_ne(en, ak) != 0 {
		goto W
	}
	if base.F64_gt(Z, ak) != 0 {
		goto cG
	}
	eo = ak
cH:
	ba = eo
	goto o
W:
	if base.F64_eq(em, Z) != 0 {
		goto cI
	}
	ep = ak
cJ:
	if base.F64_eq(en, ak) != 0 {
		goto cK
	}
	eq = Z
cL:
	b6 = eq
	goto n
cG:
	eo = Z
	goto cH
cI:
	ep = Z
	goto cJ
cK:
	eq = ep
	goto cL
cE:
	if base.F64_gt(base.F64_abs(aD), float64(8.64e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eN
	Fn9071(m, l0, b+16)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto c
	}
	goto a
cF:
	if base.F64_gt(base.F64_abs(bb), float64(8.64e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = eP
	Fn9071(m, l0, b)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn9212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, aK, H, b7, b8, b9, ca, cb, cc, cd, ce, aL, aM, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, aN, cp, cq, cr, cs, ct, cu, cv, I int64
	var cw, cx, aO, cy, cz, cA, o, aP, cB, cC, cD, aQ, cE, p, aR, cF int64
	var cG, cH, cI, cJ, aS, cK, cL, cM, cN, cO, cP, cQ, cR, q, aT, cS int64
	var cT, cU, cV, cW, aU, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, aV int64
	var c7, c8, c9, da, db, aW, dc, dd, de, df, dg, dh, aX, di, dj, dk int64
	var dl, dm, dn, do, aY, aZ, a0, a1, dp, dq, dr, ds, a2, a3, a4, a5 int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, r, a6, dG int64
	var dH, dI, dJ, dK, dL, dM, a7, dN, dO, dP, J, dQ, a8, dR, dS, dT int64
	var dU, dV, a9, dW, dX, dY, dZ, d0, d1, d2, d3, ba, d4, d5, d6, d7 int64
	var d8, d9, ea int64
	var eb, b, c, K, s, f, ec, ed, t, ee, ef, eg, eh, ai, bb, L int32
	var ei, bc, aj, ej, ek, bd, be, bf, bg, j, bh, ak, el, bi, h, g int32
	var bj, u, em, en, eo, bk, ep, eq, er, bl, v, es, et, eu, bm, ev int32
	var bn, w, ew, ex, ey, bo, ez, bp, N, eA, bq, O, eB, br, bs, eC int32
	var al, am, bt, an, bu, eD, eE, eF, eG, eH, eI, x, bv, bw, eJ, bx int32
	var P, eK, Q, R, by, A, bz, bA, B, ao, eL, ap, aq, eM, bB, S int32
	var ar, bC, y, T, as, at, au, bD, bE, eN, eO, av, bF, eP, e, bG int32
	var z, eQ, eR, bH, bI, eS, bJ, U, eT, V, W, bK, C, bL, bM, D int32
	var aw, eU, ax, ay, eV, bN, bO, eW, eX, bP, eY, eZ, bQ, bR, e0, bS int32
	var X, bT, bU, e1, bV, Y, e2, Z, aa, bW, E, bX, bY, F, az, e3 int32
	var aA, aB, e4, bZ, b0, e5, e6, e7, aC, b1, ab, e8, b2, aD int32
	var e9, aE, fa, fb, i, fc, fd, aF, aG, fe, b3, ff, ac, fg, ad, k float64
	var fh, fi, b4, aH, G, ae, fj, af, l, b5, b6, ag, fk, ah, n, aI float64
	var aJ float64
	_ = er
	d = 0
	eb = m.G0
	b = eb - 1104
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = base.I32_trunc_sat_f64_u(e9)
	s = *(*int32)(unsafe.Add(a, uint32(c+K)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = base.I32_wrap_i64(aK)
	if 66 < f {
		goto Q
	}
	if uint32(f+-11) < 2 {
		goto R
	}
	if f != 38 {
		goto t
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = H
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	ec = Fn9956(m, b+704, b+688, 0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != 0 {
		bd = s
		goto S
	}
	t = s
T:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ca
	Fn9957(m, b+976, b+672)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	ef = Fn9958(m, b+656)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != 0 {
		goto U
	}
	ai = b + 976
V:
	cj = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ck
	aE = base.F64_convert_i32_s(t)
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if -1 < t {
		L = t
		goto W
	}
	if base.F64_gt(aE, float64(0)) != 0 {
		goto X
	}
	bb = 0
Y:
	L = bb
W:
	if 2147483646 < uint32(L) {
		goto u
	}
	if base.F64_ne(aE, base.F64_convert_i32_u(L)) != 0 {
		goto u
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cm
	Fn10112(m, base.I32_trunc_sat_f64_u(fa), L, b+560)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = co
Z:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	bc = t + 1
	if bc < t {
		goto aa
	}
	aj = bc
ab:
	ej = Fn9956(m, b+544, b+528, 0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		t = aj
		goto T
	}
	bd = aj
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(bd)
b:
	m.G0 = b + 1104
	return
f:
	ff = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = c + base.I32_trunc_sat_f64_u(ff)
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if bv != -1 {
		S = bv
		goto ac
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dw
	bw = b + 256
	ac = float64(0)
	eJ = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	fg = *(*float64)(unsafe.Add(a, uint32(bw)))
	P = bx + base.I32_trunc_sat_f64_u(fg)
	eK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bx+(eK-Q)+-4)))
	if R < eJ {
		k = ac
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if -1 < by {
		aq = by
		goto v
	}
	dx = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	A = base.I32_wrap_i64(dx)
	if 83 <= A {
		goto ad
	}
	B = 1
g:
	ao = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if -1 < ao {
		goto ae
	}
	if R < Q {
		k = ac
		goto c
	}
	ad = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(B)))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ap = base.I32_trunc_sat_f64_s(ad)
af:
	if ap < 0 {
		k = ac
		goto c
	}
	aq = ap
v:
	k = base.F64_convert_i32_u(aq)
c:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bB = base.I32_trunc_sat_f64_s(k)
ag:
	S = bB
ac:
	ar = S + s
	bC = 0
	if bC < ar {
		goto ah
	}
	y = bC
ai:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	as = T + K
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(at) <= uint32(y) {
		av = T
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(au) <= uint32(y) {
		av = T
		goto y
	}
	if uint32(at) < uint32(au) {
		goto aj
	}
	bD = au
ak:
	bE = (bD - y) << 3
	if bE == 0 {
		goto al
	}
	eN = *(*int32)(unsafe.Add(a, uint32(as)+4))
	base.MemoryFill(m, T+eN+y<<3, int32(0), bE)
al:
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	av = eO
y:
	*(*int32)(unsafe.Add(a, uint32(av+K))) = y
	if S < 1 {
		goto am
	}
	fh = *(*float64)(unsafe.Add(a, uint32(l2)))
	bF = base.I32_trunc_sat_f64_u(fh)
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	fi = *(*float64)(unsafe.Add(a, uint32(l1)))
	b4 = base.F64_convert_i32_u(bF)
	e = 0
an:
	if 80 < f {
		goto ao
	}
	if f == 67 {
		goto z
	}
	if base.B2i32(f == 72) == 0 {
		goto A
	}
	aH = base.F64_convert_i32_s(e)
	if -1 < e {
		z = e
		goto ap
	}
	if base.F64_gt(aH, float64(0)) != 0 {
		goto aq
	}
	bG = 0
ar:
	z = bG
ap:
	if 2147483646 < uint32(z) {
		goto B
	}
	if base.F64_ne(aH, base.F64_convert_i32_u(z)) != 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(eQ) <= uint32(z) {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(z) < uint32(eR) {
		goto as
	}
C:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a9
h:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dX
at:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dZ
i:
	aC = e + s
	aJ = base.F64_convert_i32_s(aC)
	if -1 < aC {
		ab = aC
		goto au
	}
	if base.F64_gt(aJ, float64(0)) != 0 {
		goto av
	}
	b1 = 0
aw:
	ab = b1
au:
	if 2147483646 < uint32(ab) {
		goto D
	}
	if base.F64_ne(aJ, base.F64_convert_i32_u(ab)) != 0 {
		goto D
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	Fn10112(m, base.I32_trunc_sat_f64_u(fi), ab, b+64)
	a = m.M
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d3
ax:
	b2 = e + 1
	if b2 < e {
		goto ay
	}
	aD = b2
az:
	if aD < S {
		e = aD
		goto an
	}
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(ar)
	goto b
aA:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ds
	Fn9115(m, b+1088, b+768)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a2
	Fn8824(m, b+1088, b+752)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a5
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	Fn9212(m, l0, b+736, b+720)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto b
t:
	if 4294967283 < uint32(f+-92) {
		goto f
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	Fn9115(m, b+1088, b+48)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn8824(m, b+1088, b+32)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a1
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dq
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn9212(m, l0, b+16, b)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto b
Q:
	if f == 67 {
		goto aA
	}
	if f == 72 {
		goto f
	}
	if f == 195 {
		goto f
	}
	goto t
R:
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aO
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = c + base.I32_trunc_sat_f64_u(fb)
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_s(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(bg)
	j = c + bf
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if bh == 0 {
		bu = s
		goto aB
	}
	ak = c + bg
	el = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bi = bh
	h = s
	g = 0
	i = float64(0)
aC:
	cy = *(*int64)(unsafe.Add(a, uint32(c+el+g<<3)))
	if cy == -1 {
		al = bi
		am = h
		goto aD
	}
	if aK&4294967295 != 11 {
		goto aE
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cA
	if -1 < g {
		u = g
		goto aF
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto aG
	}
	bj = 0
aH:
	u = bj
aF:
	if 2147483646 < uint32(u) {
		goto E
	}
	if base.F64_ne(i, base.F64_convert_i32_u(u)) != 0 {
		goto E
	}
	em = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(em) <= uint32(u) {
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(en) <= uint32(u) {
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+eo+u<<3)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = o
k:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dd
aJ:
	aG = base.F64_convert_i32_s(h)
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if -1 < h {
		O = h
		goto aK
	}
	if base.F64_gt(aG, float64(0)) != 0 {
		goto aL
	}
	bq = 0
aM:
	O = bq
aK:
	if 2147483646 < uint32(O) {
		goto F
	}
	if base.F64_ne(aG, base.F64_convert_i32_u(O)) != 0 {
		goto F
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = df
	Fn10112(m, base.I32_trunc_sat_f64_u(fe), O, b+272)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dh
l:
	br = h + 1
	if br < h {
		goto aN
	}
	bs = br
aO:
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	al = eC
	am = bs
aD:
	bt = g + 1
	if bt < g {
		goto aP
	}
	an = bt
aQ:
	b3 = base.F64_convert_i32_s(an)
	if base.F64_lt(b3, base.F64_convert_i32_u(al)) != 0 {
		bi = al
		h = am
		g = an
		i = b3
		goto aC
	}
	bu = am
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(bu)
	goto b
a:
	return
U:
	aL = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aM
	cf = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	Fn9303(m, b+1088, b+640, b+624, 344506837)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ci
	ai = b + 1008
	goto V
X:
	bb = -1
	goto Y
u:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aE
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	Fn9292(m, b+1088, b+608, b+592, b+576)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cv
	goto Z
aa:
	aj = 2147483647
	goto ab
j:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aW
	goto k
aE:
	eq = Fn10106(m, 0, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(eq)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aQ
	cE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cE
	er = base.B2i32(-1 < g)
	if -1 < g {
		v = g
		goto aR
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto aS
	}
	bl = 0
aT:
	v = bl
aR:
	if 2147483646 < uint32(v) {
		goto G
	}
	if base.F64_ne(i, base.F64_convert_i32_u(v)) != 0 {
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(es) <= uint32(v) {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(et) <= uint32(v) {
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+eu+v<<3)))
	if p == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(p) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = p
n:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cL
aV:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cN
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	Fn10112(m, base.I32_trunc_sat_f64_u(fc), 0, b+480)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cR
	if -1 < g {
		w = g
		goto aW
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto aX
	}
	bn = 0
aY:
	w = bn
aW:
	if 2147483646 < uint32(w) {
		goto H
	}
	if base.F64_ne(i, base.F64_convert_i32_u(w)) != 0 {
		goto H
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(ew) <= uint32(w) {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(ex) <= uint32(w) {
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+ey+w<<3)))
	if q == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(q) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = q
p:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cY
a0:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c0
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	Fn10112(m, base.I32_trunc_sat_f64_u(fd), 1, b+432)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c2
	aF = base.F64_convert_i32_s(h)
	if -1 < h {
		N = h
		goto a1
	}
	if base.F64_gt(aF, float64(0)) != 0 {
		goto a2
	}
	bp = 0
a3:
	N = bp
a1:
	if 2147483646 < uint32(N) {
		goto I
	}
	if base.F64_ne(aF, base.F64_convert_i32_u(N)) != 0 {
		goto I
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c4
	Fn10112(m, K, N, b+368)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c6
	goto l
aG:
	bj = -1
	goto aH
E:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = i
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	Fn9290(m, b+1024, b+352, b+336)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto aJ
aI:
	if o&4398046511104 != 0 {
		bk = b + 1088
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
aS:
	bl = -1
	goto aT
m:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
	goto n
G:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = i
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	cH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cH
	Fn9290(m, b+1088, b+512, b+496)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cJ
	goto aV
aU:
	if p&4398046511104 != 0 {
		bm = b + 1088
		*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto n
aX:
	bn = -1
	goto aY
o:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aU
	goto p
H:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = i
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aT
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	Fn9290(m, b+1088, b+464, b+448)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cW
	goto a0
aZ:
	if q&4398046511104 != 0 {
		bo = b + 1088
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto p
a2:
	bp = -1
	goto a3
I:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aF
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = db
	Fn9292(m, b+1040, b+416, b+400, b+384)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto l
aL:
	bq = -1
	goto aM
F:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aG
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dm
	Fn9292(m, b+1008, b+320, b+304, b+288)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto l
aN:
	bs = 2147483647
	goto aO
aP:
	an = 2147483647
	goto aQ
ad:
	if !(85 <= uint32(A)) {
		B = 2
		goto g
	}
	if !(87 <= uint32(A)) {
		B = 4
		goto g
	}
	if A == 90 {
		goto a4
	}
	bz = 8
a5:
	if A == 89 {
		goto a6
	}
	bA = bz
a7:
	B = bA
	goto g
a4:
	bz = 4
	goto a5
a6:
	bA = 2
	goto a7
w:
	eL = Fn10005(m, ad)
	a = m.M
	ap = eL
	goto af
ae:
	if ao*B+Q <= R {
		aq = ao
		goto v
	}
	k = ac
	goto c
x:
	eM = Fn10005(m, k)
	a = m.M
	bB = eM
	goto ag
ah:
	y = ar
	goto ai
aj:
	bD = at
	goto ak
A:
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(e)
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	dT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dR
	Fn9290(m, b+1088, b+144, b+128)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dV
	goto i
a8:
	b5 = base.F64_convert_i32_s(e)
	if -1 < e {
		X = e
		goto a9
	}
	if base.F64_gt(b5, float64(0)) != 0 {
		goto ba
	}
	bS = 0
bb:
	X = bS
a9:
	a7 = 0
	b6 = float64(0)
	if base.F64_ne(b5, base.F64_convert_i32_u(X)) != 0 {
		J = a7
		aI = b6
		goto J
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if bT != -1 {
		b0 = bT
		goto bc
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dO
	bU = b + 240
	ag = float64(0)
	e1 = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = *(*float64)(unsafe.Add(a, uint32(bU)))
	Y = bV + base.I32_trunc_sat_f64_u(fk)
	e2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(bV+(e2-Z)+-4)))
	if aa < e1 {
		n = ag
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if -1 < bW {
		aB = bW
		goto K
	}
	dP = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	E = base.I32_wrap_i64(dP)
	if 83 <= E {
		goto bd
	}
	F = 1
q:
	az = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if -1 < az {
		goto be
	}
	if aa < Z {
		n = ag
		goto d
	}
	ah = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aa-Z), base.F64_convert_i32_u(F)))
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aA = base.I32_trunc_sat_f64_s(ah)
bf:
	if aA < 0 {
		n = ag
		goto d
	}
	aB = aA
K:
	n = base.F64_convert_i32_u(aB)
d:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto M
	}
	bZ = base.I32_trunc_sat_f64_s(n)
bg:
	b0 = bZ
bc:
	if uint32(b0) <= uint32(X) {
		J = a7
		aI = b6
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+e5+X)+4)))
	J = 1
	aI = base.F64_convert_i32_u(e6)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = J
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dQ
	goto i
r:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dM
	goto i
bh:
	if dy != 195 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 195
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(G, b4)))+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(eZ<<3 + 704)
	goto r
B:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aH
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dG
	Fn9290(m, b+1088, b+176, b+160)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dK
	goto at
as:
	eX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+eX+z<<3)))
	if r == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(r) {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r
	goto h
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	G = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = G
	bH = *(*int32)(unsafe.Add(a, uint32(c+bF)))
	if bH != -1 {
		bO = bH
		goto bk
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dA
	bI = b + 224
	ae = float64(0)
	eS = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	fj = *(*float64)(unsafe.Add(a, uint32(bI)))
	U = bJ + base.I32_trunc_sat_f64_u(fj)
	eT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(bJ+(eT-V)+-4)))
	if W < eS {
		l = ae
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if -1 < bK {
		ay = bK
		goto N
	}
	dB = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	C = base.I32_wrap_i64(dB)
	if 83 <= C {
		goto bl
	}
	D = 1
s:
	aw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if -1 < aw {
		goto bm
	}
	if W < V {
		l = ae
		goto e
	}
	af = base.F64_floor(base.F64_div(base.F64_convert_i32_s(W-V), base.F64_convert_i32_u(D)))
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto O
	}
	ax = base.I32_trunc_sat_f64_s(af)
bn:
	if ax < 0 {
		l = ae
		goto e
	}
	ay = ax
N:
	l = base.F64_convert_i32_u(ay)
e:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto P
	}
	bN = base.I32_trunc_sat_f64_s(l)
bo:
	bO = bN
bk:
	if e < 0 {
		goto bp
	}
	if base.F64_ge(G, base.F64_convert_i32_s(bO)) == 0 {
		goto bh
	}
bp:
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dF
	Fn9290(m, b+816, b+208, b+192)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto r
ao:
	if f == 81 {
		goto a8
	}
	if base.B2i32(f == 195) == 0 {
		goto A
	}
	goto z
aq:
	bG = -1
	goto ar
bl:
	if !(85 <= uint32(C)) {
		D = 2
		goto s
	}
	if !(87 <= uint32(C)) {
		D = 4
		goto s
	}
	if C == 90 {
		goto bq
	}
	bL = 8
br:
	if C == 89 {
		goto bs
	}
	bM = bL
bt:
	D = bM
	goto s
bq:
	bL = 4
	goto br
bs:
	bM = 2
	goto bt
O:
	eU = Fn10005(m, af)
	a = m.M
	ax = eU
	goto bn
bm:
	if aw*D+V <= W {
		ay = aw
		goto N
	}
	l = ae
	goto e
P:
	eV = Fn10005(m, l)
	a = m.M
	bN = eV
	goto bo
bj:
	if r&4398046511104 != 0 {
		bP = b + 1088
		*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
bi:
	bQ = Fn10049(m, eP, 67)
	a = m.M
	bR = c + bQ
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(G, G), b4)))+4)))
	*(*uint16)(unsafe.Add(a, uint32(bR)+4)) = uint16(e0)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bQ)
	goto r
ba:
	bS = -1
	goto bb
bd:
	if !(85 <= uint32(E)) {
		F = 2
		goto q
	}
	if !(87 <= uint32(E)) {
		F = 4
		goto q
	}
	if E == 90 {
		goto bu
	}
	bX = 8
bv:
	if E == 89 {
		goto bw
	}
	bY = bX
bx:
	F = bY
	goto q
bu:
	bX = 4
	goto bv
bw:
	bY = 2
	goto bx
L:
	e3 = Fn10005(m, ah)
	a = m.M
	aA = e3
	goto bf
be:
	if az*F+Z <= aa {
		aB = az
		goto K
	}
	n = ag
	goto d
M:
	e4 = Fn10005(m, n)
	a = m.M
	bZ = e4
	goto bg
av:
	b1 = -1
	goto aw
D:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aJ
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d4
	Fn9292(m, b+1088, b+112, b+96, b+80)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ea
	goto ax
ay:
	aD = 2147483647
	goto az
}
