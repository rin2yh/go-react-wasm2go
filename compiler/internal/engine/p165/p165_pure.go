package p165

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p164"
	"math"
	"unsafe"
)

func Fn305(m *base.Module, l0 int32, l1 float64, l2 float64) {
	b := m.M
	var bd, a, be, bf, bg, w, bh, bi, bj, bk, bl, bm, e, f, bn, bo int32
	var bp, bq, br, bs, bt, x, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, p, bG, y, h, bH, z, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, A, bW, B, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, C, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, D int32
	var g, E, ci, cj, i int32
	var c, F, G, H, ck, I, J, cl, cm, K, L, N, O, cn, co, q int64
	var P, Q, cp, cq, cr, R, S, d, T, U, V, cs, ct, W, X, Y int64
	var cu, cv, cw, Z, aa, ab, cx, cy, cz, cA, cB, cC, cD, ac, ad, cE int64
	var cF, cG, ae, j, cH, cI, cJ, af, k, ag, ah, ai, aj, cK, cL, ak int64
	var al, am, an, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, ao, c2, c3, ap, c4, c5, aq, ar, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, l, as, at, au, av, dh, di, dj, dk, dl int64
	var dm, n, dn, do, dp, dq, dr, ds, dt, du, dv, dw, aw, dx, dy, ax int64
	var ay, az, aA, dz, dA, dB, dC, aB, aC, aD, aE, dD, dE, dF, dG, dH int64
	var dI, o, dJ, dK, dL, dM, dN, dO, aF, aG, r, s, aH, aI, dP, dQ int64
	var dR, dS, aJ, aK, dT, dU, dV, dW, dX, dY, dZ, d0, aL, d1, d2, aM int64
	var aN, aO, aP, d3, d4, d5, d6, d7, d8, aQ, aR, t, u, aS, aT, d9 int64
	var ea, eb, ec, aU, aV, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var eo, aW, ep, eq, er, es, et int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, v, a6, eu, ev, a7, a8, ew float64
	var a9, ba, ex, bb, bc, ey, ez, eA float64
	bd = m.G0
	a = bd - 4176
	m.G0 = a
	if 33030144 <= uint32(a+2112) {
		goto f
	}
	be = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(be-(a+2112)) < 131073 {
		goto f
	}
	Fn8678(m, a+2112)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	bg = 0
	w = Fn10114(m, bg, 1)
	b = m.M
	aX = float64(87784)
	bh = *(*int32)(unsafe.Add(b, _consts[0]))
	if bh != 0 {
		aY = aX
		goto p
	}
	bi = Fn9337(m)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aY = base.F64_convert_i32_u(bi)
p:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = aY
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = F
	G = 4681403301965594624
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = H
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ck
	Fn9303(m, a+2080, a+1392, a+1376, -1177073701)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = I
	J = 4681404951233036288
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = I
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cm
	Fn9303(m, a+2064, a+1360, a+1344, 597382131)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 0
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	f = e + w
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(bm)
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 0
	bn = *(*int32)(unsafe.Add(b, _consts[0]))
	if bn != 0 {
		aZ = aX
		goto q
	}
	bo = Fn9337(m)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aZ = base.F64_convert_i32_u(bo)
q:
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = aZ
	a0 = base.F64_add(l1, float64(1))
	a1 = base.F64_add(a0, l2)
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = a1
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = K
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = L
	N = 4681403301965594624
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = L
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = co
	Fn9183(m, a+4160, a+1328, a+1312, a+1296, -1177073701)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a2 = float64(87784)
	br = *(*int32)(unsafe.Add(b, _consts[0]))
	if br != 0 {
		a3 = a2
		goto r
	}
	bs = Fn9337(m)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	a3 = base.F64_convert_i32_u(bs)
r:
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = a3
	x = *(*int32)(unsafe.Add(b, _consts[3]))
	bu = Fn10113(m, x+14, w)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(bu)
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = q
	P = 4681404951233036288
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = q
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cr
	Fn9183(m, a+4160, a+1280, a+1264, a+1248, 597382131)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	R = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = S
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = d
	T = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d
	Fn9118(m, a+2048, a+1232, a+1216, a+1200, a+1184)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = U
	V = 4681406600500477952
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = U
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ct
	Fn9303(m, a+4160, a+1168, a+1152, 1970251400)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(b, _consts[0]))
	if by != 0 {
		a4 = a2
		goto s
	}
	bz = Fn9337(m)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	a4 = base.F64_convert_i32_u(bz)
s:
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = a4
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = W
	X = 4681403301965594624
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = Y
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cw
	Fn9183(m, a+4160, a+1136, a+1120, a+1104, -1177073701)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(b, _consts[0]))
	if bC != 0 {
		a5 = float64(87784)
		goto t
	}
	bD = Fn9337(m)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	a5 = base.F64_convert_i32_u(bD)
t:
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = a5
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = Z
	aa = 4681404951233036288
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ab
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cz
	Fn9183(m, a+4160, a+1088, a+1072, a+1056, 597382131)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	v = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto u
	}
	a6 = float64(0)
	if base.F64_gt(v, a6)|base.F64_lt(v, a6) != 1 {
		goto b
	}
v:
	ae = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	ev = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = ev
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = a0
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ae
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = j
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cJ
	Fn9874(m, a+2016, a+1024, a+1008, a+992)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	af = 4681412098058616832
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = af
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = k
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = k
	Fn9329(m, a+4160, a+976, a+960)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ah
	Fn8778(m, a+1600, a+944)
	b = m.M
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(aj+-1) {
		goto w
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto g
	}
h:
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ao
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c3
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ao
	Fn9878(m, a+2000, a+768, a+752)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c5
	Fn10157(m, a+4160, a+736, 97176, 2622264)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aq
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c7
	Fn9881(m, a+1968, a+720, a+704)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = db
	Fn8800(m, a+4160, a+688, a+672)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dd
x:
	de = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dg
	l = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = l
	if l == 0 {
		goto i
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	A = base.I32_trunc_sat_f64_u(ew)
	if l != 7 {
		goto y
	}
	if A == 0 {
		goto i
	}
y:
	bW = Fn10113(m, x+15, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(bW)
	B = base.I32_wrap_i64(l)
	if B == 81 {
		goto z
	}
	if B != 72 {
		goto A
	}
	bX = *(*int32)(unsafe.Add(b, uint32(e+A)+12))
	if bX == 0 {
		goto B
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = as
	Fn10157(m, a+1904, a+512, 97256, 2622336)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = au
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dk
	Fn9870(m, a+4160, a+496, a+480, a+464)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dm
C:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = du
j:
	C = *(*int32)(unsafe.Add(b, uint32(a)+1960))
	if C == 81 {
		goto D
	}
	if C != 72 {
		goto E
	}
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	b8 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(ex))+12))
	if b8 == 0 {
		goto F
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aF
	Fn10157(m, a+4160, a+208, 97264, 2622408)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = r
	aH = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = r
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dQ
	Fn9870(m, a+4160, a+192, a+176, a+160)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dS
G:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dY
k:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ek
	D = 2
	Fn9120(m, a+4160, D)
	b = m.M
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = em
	ey = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	g = e + base.I32_trunc_sat_f64_u(ey)
	ez = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	*(*float64)(unsafe.Add(b, uint32(g)+24)) = ez
	en = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(en)
	eA = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = eA
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(eo)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(D)
	E = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	if E != 0 {
		goto H
	}
	ci = Fn10115(m, 97280)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(ci)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aW
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = er
	Fn9394(m, a+4160, a+48, 2099688, a+32)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = a + 1904
c:
	es = *(*int64)(unsafe.Add(b, uint32(i)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = et
	m.G0 = a + 4176
	return
a:
	return
b:
	y = 2
	Fn9120(m, a+4160, y)
	b = m.M
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cD
	eu = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	h = e + base.I32_trunc_sat_f64_u(eu)
	bH = 49922
	*(*uint16)(unsafe.Add(b, uint32(h)+16)) = uint16(bH)
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(h)+32)) = ac
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = ac
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(y)
	z = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	if z != 0 {
		goto I
	}
	bI = Fn10115(m, 97112)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(bI)
	ad = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a))) = cG
	Fn9394(m, a+4160, a+16, 2099616, a)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	i = a + 2048
	goto c
u:
	if p&255 == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cB
	bG = Fn10003(m, a+1040)
	b = m.M
	if bG != 0 {
		goto v
	}
	goto b
I:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(z)
	i = a + 2048
	goto c
g:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ak
	Fn10157(m, a+1984, a+912, 97168, 2622120)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	am = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = am
	an = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = an
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cP
	Fn9878(m, a+1952, a+896, a+880)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cR
	Fn10157(m, a+1936, a+864, 97176, 2622192)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cV
	Fn9881(m, a+1920, a+848, a+832)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c1
	Fn9870(m, a+2032, a+816, a+800, a+784)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto x
w:
	if aj == 0 {
		goto h
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cL
	bM = Fn10003(m, a+928)
	b = m.M
	if bM == 0 {
		goto h
	}
	goto g
l:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dO
	goto j
d:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = o
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = o
	Fn9106(m, a+1888, a+560, a+544, a+528)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto l
i:
	Fn10017(m, 42, 97192)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aB
	Fn10157(m, a+1872, a+400, 97256, 6191160)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aD
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dG
	Fn9870(m, a+4160, a+384, a+368, a+352)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dI
	goto j
z:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dw
	Fn8778(m, a+1536, a+656)
	b = m.M
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if 1 < uint64(aw+-1) {
		goto J
	}
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto m
	}
	goto d
B:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = n
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = n
	Fn8733(m, a+4160, a+448, a+432, a+416)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ds
	goto C
m:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ax
	Fn10157(m, a+1856, a+624, 97256, 6191088)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = az
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dC
	Fn9870(m, a+1888, a+608, a+592, a+576)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto l
J:
	if aw == 0 {
		goto d
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dy
	b1 = Fn10003(m, a+640)
	b = m.M
	if b1 == 0 {
		goto d
	}
	goto m
n:
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ei
	goto k
e:
	aU = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aV
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aV
	Fn9179(m, a+4160, a+240, a+224)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = eg
	goto n
E:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aQ
	Fn10157(m, a+4160, a+112, 97264, 6191304)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = t
	aS = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = t
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ea
	Fn9870(m, a+4160, a+96, a+80, a+64)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ec
	goto k
D:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d0
	Fn8778(m, a+1472, a+336)
	b = m.M
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if 1 < uint64(aL+-1) {
		goto K
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto o
	}
	goto e
F:
	aJ = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aK
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aK
	Fn9192(m, a+4160, a+144, a+128)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dW
	goto G
o:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aM
	Fn10157(m, a+1840, a+304, 97264, 6191232)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aO = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aP
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d6
	Fn9870(m, a+4160, a+288, a+272, a+256)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = d8
	goto n
K:
	if aL == 0 {
		goto e
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d2
	cc = Fn10003(m, a+320)
	b = m.M
	if cc == 0 {
		goto e
	}
	goto o
H:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(E)
	i = a + 1904
	goto c
}
func Fn1301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b1, b, b2, b3, b4, am, c, i, b5, j, I, b6, an, ao, ap, b7 int32
	var b8, b9, aq, ar, as, at, k, ca, l, J, cb, au, av, aw, cc, cd int32
	var ce, cf, ax, ay, az, aA, n, cg, o, K, ch, aB, aC, aD, ci, cj int32
	var ck, aE, p, cl, q, L, cm, aF, aG, aH, cn, co, cp, cq, aI, r int32
	var cr, s, N, cs, aJ, aK, aL, ct, cu, cv, cw, aM, g, cx, t, O int32
	var cy, aN, aO, aP, aQ, cz, cA, aR, u, cB, v, P, cC, aS, aT, aU int32
	var cD, cE, aV, w, cF, x, Q, cG, aW, aX, aY, cH, cI, aZ, y, cJ int32
	var z, R, cK, a0, a1, a2, cL, a3, A, cM, B, S, cN, a4, a5, a6 int32
	var cO, cP, cQ, cR, cS, cT, T, cU, cV, cW, cX, cY, cZ, a7, C, c0 int32
	var D, U, c1, a8, a9, ba, c2, c3, bb, E, c4, F, V, c5, bc, bd int32
	var be, c6, c7, c8, bf, G, c9, H, W, da, bg, bh, bi, db, dc, dd int32
	var d, de, df, dg, dh, h, bj, bk, bl, bm, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, bn, bo, ds, dt, bp, du, dv, bq, dw, dx, dy, dz int64
	var dA, dB, X, Y, Z, dC, dD, dE, br, dF, dG, dH, dI, aa, ab, bs int64
	var bt, bu, bv, dJ, dK, dL, dM, bw, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var bx, by, dV, dW, dX, dY, dZ, bz, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var ac, ad, bA, bB, d8, d9, ea, eb, bC, bD, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, bE, bF, em, en, eo, ep, eq, er, es, et, bG, bH int64
	var eu, ev, bI, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, bJ, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var ae, af, bK, bL, eY, eZ, e0, e1, e2, e3, e4, e5, ag, ah, bM, bN int64
	var e6, e7, e8, e9, fa, fb, fc, bO int64
	var fd, fe, ff, e, bP, ai, bQ, bR, aj, bS, fg, fh, fi, f, bT, ak float64
	var bU, bV, al, bW, fj, fk, fl, fm, fn, fo, bX, bY, fp, fq, fr, fs float64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, bZ, b0, fD, fE, fF, fG float64
	var fH float64
	b1 = m.G0
	b = b1 - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b2-(b+1280)) < 131073 {
		goto e
	}
	Fn8678(m, b+1280)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b4 != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
v:
	am = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	fd = *(*float64)(unsafe.Add(a, uint32(l1)))
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if de == 7 {
		goto w
	}
	i = am
x:
	if i == 0 {
		j = am
		goto y
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = b5
y:
	if j == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[8])))
	if int32(uint32(I)>>16) != j {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	an = c + b6
	ao = I & 65535
	ap = ao << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = df
	fe = *(*float64)(unsafe.Add(a, uint32(an+ap+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fe
z:
	h = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h
	bk = h & 4294967295
	if bk != 4 {
		goto A
	}
	bl = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bl
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	di = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bm
	Fn9070(m, b+3344, 6, b+880, b+864)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dl
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aj = ff
B:
	bS = float64(0)
	if base.F64_gt(aj, bS)|base.F64_lt(aj, bS) != 1 {
		goto C
	}
	at = 0
	fg = *(*float64)(unsafe.Add(a, uint32(l1)))
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if do == 7 {
		goto D
	}
	k = at
E:
	if k == 0 {
		l = at
		goto F
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ca
F:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(J)>>16) != l {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	au = c + cb
	av = J & 65535
	aw = av << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dp
	fh = *(*float64)(unsafe.Add(a, uint32(au+aw+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fh
G:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bn
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dt
	Fn9881(m, b+3344, b+832, b+816)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
C:
	if bk != 4 {
		goto H
	}
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bp
	du = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dv
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bp
	Fn9070(m, b+1248, 6, b+784, b+768)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	al = fi
I:
	bW = float64(0)
	if base.F64_gt(al, bW)|base.F64_lt(al, bW) != 1 {
		goto b
	}
	aA = 0
	fj = *(*float64)(unsafe.Add(a, uint32(l1)))
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dy == 7 {
		goto J
	}
	n = aA
K:
	if n == 0 {
		o = aA
		goto L
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cg
L:
	if o == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[10])))
	if int32(uint32(K)>>16) != o {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aB = c + ch
	aC = K & 65535
	aD = aC << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dz
	fk = *(*float64)(unsafe.Add(a, uint32(aB+aD+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fk
M:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	Fn10157(m, b+3344, b+736, 128016, 3997608)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Z
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dC
	if Z == 0 {
		goto b
	}
	if Z != 7 {
		goto N
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(fl) == 0 {
		goto b
	}
N:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dE
	Fn10157(m, b+1200, b+720, 128040, 3997680)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if br == 0 {
		goto b
	}
	if br != 7 {
		goto O
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.I32_trunc_sat_f64_u(fm) == 0 {
		goto b
	}
O:
	aE = 0
	fn = *(*float64)(unsafe.Add(a, uint32(l1)))
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dF == 7 {
		goto P
	}
	p = aE
Q:
	if p == 0 {
		q = aE
		goto R
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cl
R:
	if q == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[11])))
	if int32(uint32(L)>>16) != q {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aF = c + cm
	aG = L & 65535
	aH = aG << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dG
	fo = *(*float64)(unsafe.Add(a, uint32(aF+aH+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fo
S:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	Fn10157(m, b+1168, b+688, 444384, 3997824)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bs = 4687712299685773312
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bu
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
	Fn9876(m, b+992, b+672, b+656, b+640, b+624)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(bw+-1) {
		goto T
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto d
	}
U:
	aR = 0
	ft = *(*float64)(unsafe.Add(a, uint32(l1)))
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d4 == 7 {
		goto V
	}
	u = aR
W:
	if u == 0 {
		v = aR
		goto X
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cB
X:
	if v == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[12])))
	if int32(uint32(P)>>16) != v {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aS = c + cC
	aT = P & 65535
	aU = aT << 3
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d5
	fu = *(*float64)(unsafe.Add(a, uint32(aS+aU+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fu
Y:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	Fn10157(m, b+3344, b+576, 448288, 3998184)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bA
	aV = 0
	fv = *(*float64)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d8 == 7 {
		goto Z
	}
	w = aV
aa:
	if w == 0 {
		x = aV
		goto ab
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cF
ab:
	if x == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[13])))
	if int32(uint32(Q)>>16) != x {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aW = c + cG
	aX = Q & 65535
	aY = aX << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d9
	fw = *(*float64)(unsafe.Add(a, uint32(aW+aY+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fw
ac:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bD
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bC
	Fn9870(m, b+1056, b+544, b+528, b+512)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eh
	aZ = 0
	fx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ei == 7 {
		goto ad
	}
	y = aZ
ae:
	if y == 0 {
		z = aZ
		goto af
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cJ
af:
	if z == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[14])))
	if int32(uint32(R)>>16) != z {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a0 = c + cK
	a1 = R & 65535
	a2 = a1 << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ej
	fy = *(*float64)(unsafe.Add(a, uint32(a0+a2+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fy
ag:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bE
	a3 = 0
	fz = *(*float64)(unsafe.Add(a, uint32(l1)))
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if em == 7 {
		goto ah
	}
	A = a3
ai:
	if A == 0 {
		B = a3
		goto aj
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cM
aj:
	if B == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[15])))
	if int32(uint32(S)>>16) != B {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a4 = c + cN
	a5 = S & 65535
	a6 = a5 << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = en
	fA = *(*float64)(unsafe.Add(a, uint32(a4+a6+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fA
ak:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = er
	cP = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if cP != 72 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	cQ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fB))))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cQ)
	T = b + 1136
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	fC = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_add(fC, float64(-1))
am:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eB
	Fn9878(m, b+1104, b+400, b+384)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eF
	Fn9878(m, b+1088, b+368, b+352)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eH
	Fn10157(m, b+1072, b+336, 128032, 3998472)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eJ
	Fn10157(m, b+1040, b+320, 128016, 3998544)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eM
	Fn9870(m, b+3344, b+304, b+288, b+272)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bJ+-1) {
		goto an
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto o
	}
p:
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e1
	bb = 0
	fF = *(*float64)(unsafe.Add(a, uint32(l1)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e2 == 7 {
		goto ao
	}
	E = bb
ap:
	if E == 0 {
		F = bb
		goto aq
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = c4
aq:
	if F == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[16])))
	if int32(uint32(V)>>16) != F {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bc = c + c5
	bd = V & 65535
	be = bd << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = e3
	fG = *(*float64)(unsafe.Add(a, uint32(bc+be+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fG
ar:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	bM = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bM
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	Fn9870(m, b+3344, b+64, b+48, b+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
as:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c8 == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = 0
	bf = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l1)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e8 == 7 {
		goto au
	}
	G = bf
av:
	if G == 0 {
		H = bf
		goto aw
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = c9
aw:
	if H == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[17])))
	if int32(uint32(W)>>16) != H {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bg = c + da
	bh = W & 65535
	bi = bh << 3
	*(*int64)(unsafe.Add(a, uint32(bg+bi+W&65528)+8)) = 0
	db = 2
	*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))) = uint8(db)
c:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	m.G0 = b + 3360
	return
a:
	return
w:
	i = base.I32_trunc_sat_f64_u(fd)
	goto x
f:
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dh
	Fn9162(m, b+3344, b+912, 450824, 3997392)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto z
A:
	if h == 1 {
		aq = b + 1264
		goto ax
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dn
	Fn9067(m, b+3344, b+896)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aq = b + 3344
ax:
	e = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	bR = base.F64_convert_i32_u(as & 32)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bR
	aj = bR
	goto B
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ar = 0
		goto aA
	}
	bP = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bP)), e)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto aB
	}
	bQ = ai
aC:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
aA:
	as = ar
	goto az
aB:
	bQ = base.F64_add(ai, bP)
	goto aC
D:
	k = base.I32_trunc_sat_f64_u(fg)
	goto E
g:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dr
	Fn9162(m, b+3344, b+848, 451088, 3997464)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto G
H:
	if h == 1 {
		ax = b + 1264
		goto aD
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dx
	Fn9067(m, b+3344, b+800)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ax = b + 3344
aD:
	f = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	bV = base.F64_convert_i32_u(az & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bV
	al = bV
	goto I
aE:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ay = 0
		goto aG
	}
	bT = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bT)), f)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto aH
	}
	bU = ak
aI:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
aG:
	az = ay
	goto aF
aH:
	bU = base.F64_add(ak, bT)
	goto aI
at:
	Fn10017(m, 42, 96824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	n = base.I32_trunc_sat_f64_u(fj)
	goto K
h:
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dB
	Fn9162(m, b+3344, b+752, 450648, 3997536)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto M
P:
	p = base.I32_trunc_sat_f64_u(fn)
	goto Q
i:
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dI
	Fn9162(m, b+3344, b+704, 443848, 3997752)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto S
d:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dQ
	aI = 0
	fp = *(*float64)(unsafe.Add(a, uint32(l1)))
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dR == 7 {
		goto aJ
	}
	r = aI
aK:
	if r == 0 {
		s = aI
		goto aL
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cr
aL:
	if s == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[18])))
	if int32(uint32(N)>>16) != s {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aJ = c + cs
	aK = N & 65535
	aL = aK << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dS
	fq = *(*float64)(unsafe.Add(a, uint32(aJ+aL+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fq
aM:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	Fn10157(m, b+1104, b+240, 442192, 3997968)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dY
	Fn9881(m, b+1088, b+224, b+208)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if cw == 0 {
		goto aN
	}
	aM = 0
	fr = *(*float64)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dZ == 7 {
		goto aO
	}
	g = aM
aP:
	if g == 0 {
		t = aM
		goto aQ
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	t = cx
aQ:
	if t == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[19])))
	if int32(uint32(O)>>16) != t {
		goto t
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	cy = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aN = c + cy
	aO = O & 65535
	aP = 3
	aQ = aO << (uint(aP) % 32)
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(aN+aQ+O&65528)+8)) = fs
	*(*uint8)(unsafe.Add(a, uint32(aN+aO+aQ&524224))) = uint8(bz)
	if uint32(base.I32_wrap_i64(bz)) < uint32(aP) {
		goto c
	}
	Fn10056(m, g)
	a = m.M
	goto c
T:
	if bw == 0 {
		goto d
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dO
	cq = Fn10003(m, b+608)
	a = m.M
	if cq != 0 {
		goto U
	}
	goto d
aJ:
	r = base.I32_trunc_sat_f64_u(fp)
	goto aK
s:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dU
	Fn9162(m, b+3344, b+256, 441472, 3997896)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aM
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	g = base.I32_trunc_sat_f64_u(fr)
	goto aP
t:
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d3
	Fn9166(m, b+3344, b+192, 450872, b+176, 3998040, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
V:
	u = base.I32_trunc_sat_f64_u(ft)
	goto W
j:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d7
	Fn9162(m, b+3344, b+592, 443848, 3998112)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto Y
Z:
	w = base.I32_trunc_sat_f64_u(fv)
	goto aa
k:
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eb
	Fn9162(m, b+3344, b+560, 450648, 3998256)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto ac
ad:
	y = base.I32_trunc_sat_f64_u(fx)
	goto ae
l:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = el
	Fn9162(m, b+3344, b+496, 443880, 3998328)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto ag
ah:
	A = base.I32_trunc_sat_f64_u(fz)
	goto ai
m:
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ep
	Fn9162(m, b+3344, b+480, 448304, 3998400)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ak
al:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = et
	Fn9872(m, b+1136, b+464)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if base.I32_wrap_i64(bG) != 4 {
		goto aR
	}
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bH
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ev
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bH
	Fn9070(m, b+1120, 1, b+432, b+416)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto am
aR:
	if bG == 1 {
		T = b + 1136
		goto n
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ex
	Fn9067(m, b+3344, b+448)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	T = b + 3344
	goto n
o:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eT
	a7 = 0
	fD = *(*float64)(unsafe.Add(a, uint32(l1)))
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eU == 7 {
		goto aS
	}
	C = a7
aT:
	if C == 0 {
		D = a7
		goto aU
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = c0
aU:
	if D == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[20])))
	if int32(uint32(U)>>16) != D {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a8 = c + c1
	a9 = U & 65535
	ba = a9 << 3
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eV
	fE = *(*float64)(unsafe.Add(a, uint32(a8+ba+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fE
aV:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	bK = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bK
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn9870(m, b+3344, b+128, b+112, b+96)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto as
an:
	if bJ == 0 {
		goto p
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eR
	cZ = Fn10003(m, b+160)
	a = m.M
	if cZ == 0 {
		goto p
	}
	goto o
aS:
	C = base.I32_trunc_sat_f64_u(fD)
	goto aT
u:
	eW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eX
	Fn9162(m, b+3344, b+144, 441968, 3998616)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aV
ao:
	E = base.I32_trunc_sat_f64_u(fF)
	goto ap
q:
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e5
	Fn9162(m, b+3344, b+80, 451112, 3998688)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ar
au:
	G = base.I32_trunc_sat_f64_u(fH)
	goto av
r:
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fc
	Fn9166(m, b+3344, b+16, 444976, b, 3998760, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bB, b, bC, bD, R, d, s, bE, t, x, bF, S, T, U, bG, bH int32
	var bI, bJ, bK, V, y, e, W, bL, bM, X, bN, z, bO, bP, bQ, Y int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, Z, A, f, aa, b1, b2 int32
	var ab, b3, B, b4, b5, b6, ac, b7, b8, b9, ca, ad, cb, C, D, ae int32
	var E, g, af, cc, cd, ag, ce, cf, cg, ch, ah, ai, ci, cj, ck, q int32
	var u, cl, cm, cn, v, r, co, aj, cp, cq, ak, F, cr, cs, ct, al int32
	var cu, cv, cw, am, cx, cy, cz, cA, cB, p, cC, cD, cE, cF, cG, cH int32
	var cI int32
	var c, cJ, cK, cL, cM, cN, cO, an, ao, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, ap, aq, cZ, ar, c0, c1, c2, c3, h, c4, c5, c6, c7 int64
	var i, as, at, c8, c9, da, db, dc, dd, de, au, av, aw, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, ax, dq, dr, ay, az, aA, aB, ds int64
	var aC, dt, du, aD, aE, j, dv, dw, dx, dy, k, aF, aG, dz, dA, dB int64
	var dC, dD, dE, dF, aH, aI, G, aJ, aK, aL, dG, dH, aM, aN, l, dI int64
	var dJ, n, aO, aP, dK, dL, dM, dN, dO, aQ, aR, dP, aS, dQ, dR, dS int64
	var H, I, aT, aU, dT, dU, aV, aW, dV, aX, dW, aY, J, K, aZ, dX int64
	var dY, a0, a1, L, a2, dZ, d0, d1, d2, d3, w, o, N, a3, d4, d5 int64
	var a4, a5, a6, d6, d7, d8, d9, a7, a8, ea, a9, eb, ec, ed, O, ee int64
	var ba, bb, ef, eg, eh, ei, bc, bd, be, bf, ej, ek, bg, bh, bi, el int64
	var bj, em, P, Q, bk, bl, en, eo, ep, eq, bm, er, es, et, eu, bn int64
	var bo, bp, bq, ev, ew int64
	var ex, ey, ez, eA, br, bs, eB, bt, eC, eD, bu, bv, eE, eF, eG, bw float64
	var bx, eH, eI, eJ, eK, by, bz, bA float64
	bB = m.G0
	b = bB - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bC-(b+1360)) < 131073 {
		goto B
	}
	Fn8678(m, b+1360)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
B:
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
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cK
	R = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	ex = *(*float64)(unsafe.Add(a, uint32(l1)))
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cL == 7 {
		goto F
	}
	s = R
G:
	if s == 0 {
		t = R
		goto H
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = bE
H:
	if t == 0 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[21])))
	if int32(uint32(x)>>16) != t {
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	S = d + bF
	T = x & 65535
	U = T << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cM
	ey = *(*float64)(unsafe.Add(a, uint32(S+U+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ey
I:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ao
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cU
	Fn9876(m, b+1104, b+928, b+912, b+896, b+880)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cW
	Fn10157(m, b+1344, b+864, 268120, 6094464)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	Fn10157(m, b+1328, b+848, 319032, 6094536)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aq
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cZ
	ar = aq & 4294967295
	if ar == 72 {
		goto J
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c1
	Fn9115(m, b+1296, b+832)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c3
	Fn10116(m, b+816)
	a = m.M
J:
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	V = base.I32_trunc_sat_f64_u(ez)
	y = d + V
	e = 0
c:
	if ar != 72 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if W <= e {
		goto d
	}
	if uint32(W) <= uint32(e) {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bL) <= uint32(e) {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+bM+e<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
f:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bi
	el = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = el
	if base.I32_wrap_i64(bi) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(V)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	em = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = em
	Fn9424(m, b+1248, b+144, e)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
M:
	p = e + 1
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn10157(m, b+1104, b+128, 183536, 6094608)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	Fn10157(m, b+1216, b+112, 111736, 6094680)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eq
	Fn9886(m, b+1232, b+96, b+80)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(bm+-1) {
		goto N
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		e = p
		goto c
	}
h:
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eu
	Fn10157(m, b+1104, b+48, 268120, 6094752)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	Fn10157(m, b+1104, b+32, 319032, 6094824)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ew
	Fn9905(m, b+1104, b+16, b)
	a = m.M
	cI = m.ExcPending
	if cI == 0 {
		e = p
		goto c
	}
a:
	return
F:
	s = base.I32_trunc_sat_f64_u(ex)
	goto G
C:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cO
	Fn9162(m, b+1104, b+944, 872176, 6094392)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto I
e:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bh
	goto f
d:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if da != 0 {
		goto O
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(eB) == 0 {
		goto P
	}
O:
	Fn10117(m)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dc
	Fn9116(m, b+1104, b+768)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
P:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = de
	Fn10157(m, b+1104, b+752, 268120, 6094896)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = au
	Fn10157(m, b+1104, b+736, 319032, 6094968)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aw
	df = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = df
	switch base.I32_wrap_i64(aw) + -11 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dn
	Fn10157(m, b+1104, b+688, 293344, 6095040)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dp
D:
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if ax != 1 {
		goto S
	}
	if base.F64_ne(bt, float64(0)) != 0 {
		goto i
	}
j:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	m.G0 = b + 3408
	return
K:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c5
	Fn9207(m, b+1104, b+800)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c7
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	z = d + base.I32_trunc_sat_f64_u(eA)
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bO) < 3 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bP) <= 2 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bQ)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(at+-1) {
		goto U
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		p = e
		goto g
	}
	goto d
L:
	if h&4398046511104 != 0 {
		X = b + 1104
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
k:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = as
	goto l
T:
	if i&4398046511104 != 0 {
		Y = b + 1072
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
U:
	if at == 0 {
		p = e
		goto g
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c9
	bR = Fn10003(m, b+784)
	a = m.M
	if bR == 0 {
		p = e
		goto g
	}
	goto d
Q:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dj
	Fn8796(m, b+1104, b+720)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dl
	goto D
R:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dh
	Fn8760(m, b+1312, b+704)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto D
i:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dr
	Fn10157(m, b+1104, b+672, 268120, 6095112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ay
	Fn10157(m, b+1280, b+656, 143416, 6095184)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aB
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ds
	aC = aB & 4294967295
	if aC == 72 {
		goto V
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = du
	Fn9115(m, b+1104, b+640)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aD
	Fn10116(m, b+624)
	a = m.M
V:
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	Z = base.I32_trunc_sat_f64_u(eC)
	A = d + Z
	f = 0
W:
	if aC != 72 {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if aa <= f {
		goto m
	}
	if uint32(aa) <= uint32(f) {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(b1) <= uint32(f) {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+b2+f<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = j
o:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aW
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dV
	if base.I32_wrap_i64(aW) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(Z)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dW
	Fn9424(m, b+1184, b+384, f)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
Z:
	v = f + 1
p:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aY
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = K
	r = base.I32_wrap_i64(K)
	if uint32(r+-80) < 12 {
		N = J
		goto E
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aZ = 0
	if r == 72 {
		w = aZ
		goto q
	}
	if r == 195 {
		w = aZ
		goto q
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dY
	Fn9115(m, b+1104, b+368)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a0
	Fn10116(m, b+352)
	a = m.M
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aj = base.I32_trunc_sat_f64_u(eI)
	L = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	a2 = L & 4294967295
	if a2 != 0 {
		goto aa
	}
	if aj == 0 {
		w = L
		goto q
	}
aa:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d0
	Fn8912(m, b+1104, b+320)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d2
	Fn9207(m, b+1104, b+304)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	am = base.B2i32(a2 == 0) | base.B2i32(aj != 0)
	ba = d3
	bb = L
	by = eJ
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = by
	if bb != 0 {
		goto ac
	}
	if am == 0 {
		goto ad
	}
ac:
	Fn10117(m)
	a = m.M
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eg
	Fn9116(m, b+1104, b+224)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
ad:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ei
	Fn10157(m, b+1104, b+208, 183536, 6095256)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	Fn10157(m, b+1104, b+192, 111736, 6095328)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bf
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	Fn9887(m, b+1104, b+176, b+160)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	f = v
	goto W
S:
	if base.I32_wrap_i64(ax) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(bt) == 0 {
		goto j
	}
	goto i
n:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aV
	goto o
m:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if dB != 0 {
		goto ae
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(eE) == 0 {
		goto af
	}
ae:
	Fn10117(m)
	a = m.M
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dD
	Fn9116(m, b+1104, b+576)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
af:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dF
	Fn10157(m, b+1104, b+560, 268120, 6095400)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	Fn10157(m, b+1104, b+544, 625464, 6095472)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = G
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aJ
	ad = 0
	aL = G & 4294967295
	if aL == 72 {
		C = ad
		goto ag
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dH
	Fn9115(m, b+1104, b+528)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aM
	Fn10116(m, b+512)
	a = m.M
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	C = base.I32_trunc_sat_f64_u(eF)
ag:
	D = d + C
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ae = base.I32_trunc_sat_f64_u(eG)
	E = d + ae
	g = ad
ah:
	if aL != 72 {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af <= g {
		goto r
	}
	if uint32(af) <= uint32(g) {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(cc) <= uint32(g) {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+cd+g<<3)))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = l
t:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aR
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dP
	if base.I32_wrap_i64(aR) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ae)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dQ
	Fn9424(m, b+1104, b+448, g)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dS
ak:
	q = b + 1184
	u = g + 1
u:
	H = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	Fn10157(m, b+1104, b+432, 111736, 6095544)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aU
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	Fn9887(m, b+1104, b+416, b+400)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	g = u
	goto ah
X:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dw
	Fn9207(m, b+1104, b+608)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dy
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	B = d + base.I32_trunc_sat_f64_u(eD)
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(b4) < 3 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(b5) <= 2 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+b6)+16))
	if k == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(k) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
w:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aG+-1) {
		goto am
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) != 1 {
		v = f
		goto p
	}
	goto m
Y:
	if j&4398046511104 != 0 {
		ab = b + 1104
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
v:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aF
	goto w
al:
	if k&4398046511104 != 0 {
		ac = b + 1040
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto w
am:
	if aG == 0 {
		v = f
		goto p
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dA
	b7 = Fn10003(m, b+592)
	a = m.M
	if b7 == 0 {
		v = f
		goto p
	}
	goto m
s:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aQ
	goto t
r:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if dM != 0 {
		goto an
	}
	if C == 0 {
		goto j
	}
an:
	Fn10117(m)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dO
	Fn9116(m, b+1104, b+464)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto j
ai:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dJ
	Fn9207(m, b+1120, b+496)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(cf) < 3 {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(cg) <= 2 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+ch)+16))
	if n == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(n) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
y:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aP+-1) {
		goto ap
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		q = b + 1120
		u = g
		goto u
	}
	goto r
aj:
	if l&4398046511104 != 0 {
		ag = b + 1104
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto t
x:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aO
	goto y
ao:
	if n&4398046511104 != 0 {
		ah = b + 960
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto y
ap:
	ai = b + 1120
	if aP == 0 {
		q = ai
		u = g
		goto u
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dL
	ci = Fn10003(m, b+480)
	a = m.M
	if ci == 0 {
		q = ai
		u = g
		goto u
	}
	goto r
z:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	am = 0
	ba = ee
	bb = O
	by = eK
	goto ab
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a8
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ea
	if base.I32_wrap_i64(a8) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ak)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eb
	Fn9424(m, b+1136, b+336, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
aq:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ed
	O = w
	goto z
A:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a7
	goto b
E:
	if r&-129 != 67 {
		goto ar
	}
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	Fn9060(m, b+1152, b+256, b+240)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	O = N
	goto z
q:
	if r != 72 {
		N = w
		goto E
	}
	ak = base.I32_trunc_sat_f64_u(eH)
	F = d + ak
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cr) < 2 {
		goto A
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cs) <= 1 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+ct)+8))
	if o == 0 {
		goto A
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1104)) = o
		goto b
	}
	if o&4398046511104 != 0 {
		al = b + 1104
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto b
ar:
	a5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a6
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	Fn9878(m, b+1104, b+288, b+272)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d9
	O = N
	goto z
N:
	if bm == 0 {
		goto h
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = es
	cF = Fn10003(m, b+64)
	a = m.M
	if cF != 0 {
		e = p
		goto c
	}
	goto h
	goto h
}
func Fn3487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bl, b, bm, bn, d, u, bo, bp, K, y, e, L, bq, br, N, bs int32
	var z, bt, bu, bv, O, bw, bx, by, s, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, P, v, Q, R, p, bK, bL, S, bM, g, bN, T int32
	var U, A, bO, bP, bQ, V, bR, bS, bT, bU, bV, W, B, bW, bX, bY int32
	var X, bZ, b0, b1, Y, b2, b3, b4, b5, b6, b7, b8, b9, ca, Z, cb int32
	var C, aa, D, ab, E, f, ac, cc, cd, ad, ce, cf, cg, ch, ae, af int32
	var ci, cj, ag, ck, t, w, cl, cm, cn int32
	var c, co, ah, cp, ai, aj, cq, cr, cs, ct, h, cu, cv, cw, cx, i int64
	var ak, al, cy, cz, cA, cB, cC, am, an, cD, ao, cE, ap, aq, ar, as int64
	var at, cF, cG, cH, cI, cJ, cK, au, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, av, aw, ax, ay, q, az, aA, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, j, aB, aC, c3, aD, c4, c5, F, aE, aF, c6, c7, c8, c9, G int64
	var aG, x, k, H, aH, da, db, aI, aJ, aK, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, aL, aM, do, aN, dp, dq, dr, I, aO, aP int64
	var l, aQ, aR, ds, dt, du, dv, aS, aT, dw, dx, dy, dz, aU, aV, dA int64
	var aW, dB, dC, dD, dE, dF, aX, dG, dH, J, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, aY, dU, dV, aZ, a0, r, a1, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, a2, ec, a3 int64
	var a4, ed, ee, a5, a6, n, ef, eg, o, a7, a8, eh, ei, ej, ek, el int64
	var a9, ba, em, bb, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, bc, bd, eM, be, bf, eN, eO, eP, bg, eQ, bh, bi float64
	var eR, eS, bj, bk float64
	_ = b3
	bl = m.G0
	b = bl - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bm-(b+1616)) < 131073 {
		goto w
	}
	Fn8678(m, b+1616)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
w:
	c = 0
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
	Fn9120(m, b+1600, 2)
	a = m.M
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	co = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	*(*float64)(unsafe.Add(a, uint32(l0))) = eI
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	u = d + l1
	eJ = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eJ
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cp
	Fn10157(m, b+1584, b+992, 149184, 5600688)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ai
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1592)))
	if aj == 72 {
		goto E
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cr
	Fn9115(m, b+1568, b+976)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ct
	Fn10116(m, b+960)
	a = m.M
E:
	K = base.I32_trunc_sat_f64_u(eK)
	y = d + K
	e = 0
x:
	if aj != 72 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L <= e {
		goto b
	}
	if uint32(L) <= uint32(e) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bq) <= uint32(e) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+br+e<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
d:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = an
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cD
	if base.I32_wrap_i64(an) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(K)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ao
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cE
	Fn9424(m, b+1536, b+896, e)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
H:
	s = e + 1
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	Fn10157(m, b+1344, b+880, 721928, 5600760)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	Fn10157(m, b+1520, b+864, 753968, 5600832)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(at+-1) {
		goto I
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto y
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(l1)
	au = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	eO = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	Fn10157(m, b+1504, b+128, 149184, 5600904)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	Fn9879(m, b+1488, b+112, b+96)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if cQ&4294967167 != 67 {
		goto J
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cS
K:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4694734605574471680
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4683926956029247488
	Fn10143(m, b+1456, 3, b+1264)
	a = m.M
	ay = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ay
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = q
	aA = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn9118(m, b+1248, b+64, b+48, b+32, b+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	Fn10015(m, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = am
	goto d
b:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if cA != 0 {
		goto L
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(eM) == 0 {
		goto M
	}
L:
	Fn10117(m)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cC
	Fn9116(m, b+1344, b+912)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
M:
	m.G0 = b + 3664
	return
F:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cv
	Fn9207(m, b+1344, b+944)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cx
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	z = d + base.I32_trunc_sat_f64_u(eL)
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bt) < 3 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bu) <= 2 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bv)+16))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(al+-1) {
		goto O
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) != 1 {
		s = e
		goto e
	}
	goto b
G:
	if h&4398046511104 != 0 {
		N = b + 1344
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
g:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ak
	goto h
N:
	if i&4398046511104 != 0 {
		O = b + 1312
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
O:
	if al == 0 {
		s = e
		goto e
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cz
	bw = Fn10003(m, b+928)
	a = m.M
	if bw == 0 {
		s = e
		goto e
	}
	goto b
P:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c0
	Fn9550(m, b+1344, b+816)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c2
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	P = base.I32_trunc_sat_f64_u(eP)
	v = d + P
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if Q < 1 {
		e = s
		goto x
	}
	R = Q
	p = 0
Q:
	if uint32(R) <= uint32(p) {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bK) <= uint32(p) {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bL+p<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = j
j:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aC
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c3
	if base.I32_wrap_i64(aC) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(P)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c4
	Fn9424(m, b+1504, b+800, p)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
S:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c5
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = F
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aE
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	g = base.I32_wrap_i64(aE)
	if uint32(g+-80) < 12 {
		H = F
		goto z
	}
	aF = 0
	if g == 72 {
		x = aF
		goto A
	}
	if g == 195 {
		x = aF
		goto A
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c7
	Fn9115(m, b+1488, b+784)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c9
	Fn10116(m, b+768)
	a = m.M
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	T = base.I32_trunc_sat_f64_u(eQ)
	G = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	aG = G & 4294967295
	if aG != 0 {
		goto B
	}
	if T != 0 {
		goto B
	}
	x = G
A:
	if g != 72 {
		H = x
		goto z
	}
	U = base.I32_trunc_sat_f64_u(bg)
	A = d + U
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if bO == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bP == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bQ)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = k
l:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aM
	do = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = do
	if base.I32_wrap_i64(aM) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(U)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dp
	Fn9424(m, b+1424, b+752, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
U:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dr
	I = x
C:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aO
	if g != 72 {
		goto V
	}
	W = base.I32_trunc_sat_f64_u(bg)
	B = d + W
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bW) < 2 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bX) <= 1 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bY)+8))
	if l == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(l) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = l
n:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aV
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dA
	if base.I32_wrap_i64(aV) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(W)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	Fn9424(m, b+1408, b+576, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
X:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dD
D:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dF
	Y = 0
	aX = I
Y:
	if aX != 0 {
		goto Z
	}
	if Y == 0 {
		goto aa
	}
Z:
	Fn10117(m)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dH
	Fn9116(m, b+1344, b+560)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
aa:
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1448)))
	b3 = base.B2i32(J != 1)
	if J != 1 {
		goto ab
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dL
	Fn9290(m, b+1344, b+512, b+496)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dN
ac:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(aY+-1) {
		goto ad
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto o
	}
p:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a2
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ec
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a3
	Z = 0
	a4 = a2 & 4294967295
	if a4 == 72 {
		C = Z
		goto ae
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ee
	Fn9115(m, b+1344, b+320)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	Fn10116(m, b+304)
	a = m.M
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	C = base.I32_trunc_sat_f64_u(eR)
ae:
	aa = p + 1
	D = d + C
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	ab = base.I32_trunc_sat_f64_u(eS)
	E = d + ab
	f = Z
af:
	if a4 != 72 {
		goto ag
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if ac <= f {
		goto q
	}
	if uint32(ac) <= uint32(f) {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(cc) <= uint32(f) {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cd+f<<3)))
	if n == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(n) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = n
s:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ba
	em = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = em
	if base.I32_wrap_i64(ba) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ab)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	en = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = en
	Fn9424(m, b+1344, b+240, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ep
ai:
	t = b + 1376
	w = f + 1
t:
	eq = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = er
	if J != 1 {
		goto aj
	}
	es = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ev
	Fn9290(m, b+1344, b+192, b+176)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ex
ak:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eH
	Fn9887(m, b+1344, b+160, b+144)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = w
	goto af
y:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cI
	Fn9551(m, b+1344, b+832)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cK
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bD = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(eN))))
	if bD != 0 {
		goto P
	}
	goto f
I:
	if at == 0 {
		goto f
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cG
	bB = Fn10003(m, b+848)
	a = m.M
	if bB == 0 {
		goto f
	}
	goto y
J:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	Fn9072(m, b+1344, b+80)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto K
i:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aB
	goto j
R:
	if j&4398046511104 != 0 {
		S = b + 1344
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
k:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aL
	goto l
B:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dh
	Fn9207(m, b+1472, b+736)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dl
	Fn9207(m, b+1344, b+720)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dn
	Y = base.B2i32(aG == 0) | base.B2i32(T != 0)
	aX = G
	goto Y
z:
	if g&-129 != 67 {
		goto al
	}
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aH
	da = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = db
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aH
	Fn9060(m, b+1456, b+672, b+656)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	I = H
	goto C
T:
	if k&4398046511104 != 0 {
		V = b + 1344
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
al:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aK
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	Fn9878(m, b+1344, b+704, b+688)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = df
	I = H
	goto C
m:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aU
	goto n
V:
	if g&-129 != 67 {
		goto am
	}
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aR
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	Fn9060(m, b+1344, b+608, b+592)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dv
	goto D
W:
	if l&4398046511104 != 0 {
		X = b + 1344
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto n
am:
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aT
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	Fn9878(m, b+1344, b+640, b+624)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dz
	goto D
ab:
	dO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dR
	Fn9290(m, b+1344, b+544, b+528)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dT
	goto ac
o:
	aZ = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	dW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	Fn8869(m, b+1392, b+464, b+448, b+432)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 1 {
		goto an
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d3
	Fn9292(m, b+1376, b+368, b+352, b+336)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto p
ad:
	if aY == 0 {
		goto o
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dV
	b6 = Fn10003(m, b+480)
	a = m.M
	if b6 != 0 {
		goto p
	}
	goto o
an:
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d9
	Fn9292(m, b+1344, b+416, b+400, b+384)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eb
	goto p
r:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a9
	goto s
q:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if ej != 0 {
		goto ao
	}
	if C == 0 {
		goto ap
	}
ao:
	Fn10117(m)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = el
	Fn9116(m, b+1344, b+256)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag <= aa {
		e = s
		goto x
	}
	R = ag
	p = aa
	goto Q
ag:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eg
	Fn9207(m, b+1360, b+288)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(cf) < 3 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(cg) <= 2 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+ch)+16))
	if o == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(o) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = o
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(a8+-1) {
		goto ar
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		t = b + 1360
		w = f
		goto t
	}
	goto q
ah:
	if n&4398046511104 != 0 {
		ad = b + 1344
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto s
u:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a7
	goto v
aq:
	if o&4398046511104 != 0 {
		ae = b + 1008
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto v
ar:
	af = b + 1360
	if a8 == 0 {
		t = af
		w = f
		goto t
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ei
	ci = Fn10003(m, b+272)
	a = m.M
	if ci == 0 {
		t = af
		w = f
		goto t
	}
	goto q
aj:
	ey = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eB
	Fn9290(m, b+1344, b+224, b+208)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eD
	goto ak
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, bJ, b, at, d, e, h, i, f, o, p, U, au, bK, bL, V int32
	var c, J, bM, K, W, bN, av, aw, ax, bO, bP, bQ, bR, bS, ay, X int32
	var az, aA, g, aB, Y, aC, j, bT, Z, aD, aE, bU, bV, bW, bX, L int32
	var aa, ab, aF, aG, k, l, aH, ac, q, aI, aJ, N, bY, O, ad, bZ int32
	var aK, aL, aM, b0, b1, b2, b3, ae, aN, aO, H, af, aP, P, b4, b5 int32
	var aQ, aR, b6, b7, aS, ag, ah, I, aT, b8, b9, aU, ca, aV, cb, aW int32
	var aX, t, u, v, w, x, y, z, r, aY, cc, cd, ce, cf, aZ, a0 int32
	var Q, cg, R, ai, ch, a1, a2, a3, ci, cj, ck, cl, cm, cn, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, co, cp, bc, bd, aj, be, bf, cq, ak, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz int32
	var n, cA, cB, cC, cD, bg, bh, cE, cF, cG, cH, bi, bj, bk, cI, cJ int64
	var cK, cL, cM, cN, bl, cO, al, cP, bm, bn, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, am, an, cY, bo, bp, bq, cZ, c0, c1, c2, br, c3, c4, c5 int64
	var c6, c7, S, c8, c9, da, db, bs, bt, dc, dd, de, df, bu, bv, bw int64
	var bx, dg, dh, di, dj, dk, dl, T, dm, dn, do int64
	var dp, dq, dr, E, by, ao, bz, bA, A, F, bB, ap, bC, ds, dt, du float64
	var G, bD, aq, bE, B, dv, dw, dx, dy, dz, dA, C, bF, ar, bG, D float64
	var bH, as, bI, dB, dC float64
	_, _, _ = b7, b8, ce
	s = 0
	bJ = m.G0
	b = bJ - 2992
	m.G0 = b
	at = -1
	d = s
	e = s
	h = s
	i = s
	f = s
	o = s
	p = s
	U = s
	au = s
n:
	if at == 1 {
		t = d
		u = e
		v = h
		w = i
		x = f
		y = o
		z = p
		r = U
		aY = au
		goto b
	}
	if 33030144 <= uint32(b+912) {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bK-(b+912)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = U
	Fn8678(m, b+912)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = n
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	dp = *(*float64)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cA == 7 {
		goto o
	}
	J = V
p:
	if J == 0 {
		K = V
		goto q
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = bM
q:
	if K == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[22])))
	if int32(uint32(W)>>16) != K {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	av = c + bN
	aw = W & 65535
	ax = aw << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cB
	dq = *(*float64)(unsafe.Add(a, uint32(av+ax+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = dq
r:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	Fn10157(m, b+864, b+416, 267608, 3369984)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	cE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cH
	Fn9881(m, b+896, b+400, b+384)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(bi) != 4 {
		goto s
	}
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bj
	bk = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	Fn9070(m, b+880, 6, b+352, b+336)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+880))
	g = p
	A = dr
t:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto e
	}
	aC = base.I32_trunc_sat_f64_s(A)
	j = o
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	cM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	Fn9067(m, b+744, b+320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	cO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cO
	if base.I32_wrap_i64(bl) == 4 {
		goto v
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	aD = f
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
x:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(aE ^ -1)
	L = aD
	aa = b + 864
f:
	G = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	aF = i
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
z:
	k = aF
	l = L
	B = base.F64_convert_i32_u(aG & 16)
A:
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto g
	}
	q = h
	aI = base.I32_trunc_sat_f64_s(B)
B:
	if aC|aI == 0 {
		a4 = d
		a5 = e
		a6 = q
		a7 = k
		a8 = l
		a9 = j
		ba = g
		bb = c
		goto h
	}
	aJ = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l1)))
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cU == 7 {
		goto C
	}
	N = aJ
D:
	if N == 0 {
		O = aJ
		goto E
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = bY
E:
	if O == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[23])))
	if int32(uint32(ad)>>16) != O {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	aK = c + bZ
	aL = ad & 65535
	aM = aL << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cV
	dw = *(*float64)(unsafe.Add(a, uint32(aK+aM+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+648)) = dw
F:
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	Fn10157(m, b+632, b+240, 214544, 3370128)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cY
	dx = *(*float64)(unsafe.Add(a, uint32(b)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dx
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(bo) != 4 {
		goto G
	}
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bp
	bq = -4602115869219225600
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	Fn9070(m, b+616, 6, b+208, b+192)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+616))
	H = d
	D = dy
H:
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
	P = e
J:
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(aP | 16)
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn9870(m, b+568, b+176, b+160, b+144)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = b5
	b6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if aQ < b6 {
		aV = aR
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	b7 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	ag = *(*int32)(unsafe.Add(a, _consts[25]))
	if aS <= ag {
		aT = ag
		goto K
	}
	ah = ag
L:
	if ah != 0 {
		goto M
	}
	I = 8
N:
	if I < aS {
		ah = I
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = I
	aT = I
K:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[26]))
	aU = Fn8674(m, b9, aT*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = aU
	if aU != 0 {
		goto O
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = b + 2992
	return
k:
	goto P
a:
	cp = int32(m.ExcTag)
	do = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cp == 0 {
		goto Q
	}
	m.ExcPending = 1
R:
	return
h:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = bb
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn9881(m, l0, b+32, b+16)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto k
b:
	if aY != 0 {
		goto S
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = r
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9881(m, b+552, b+128, b+112)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = 2
	cd = *(*int32)(unsafe.Add(a, _consts[24]))
	aZ = cd
T:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = aZ + -1
	dB = *(*float64)(unsafe.Add(a, uint32(l1)))
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dc == 7 {
		goto U
	}
	Q = a0
V:
	if Q == 0 {
		R = a0
		goto W
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(r+Q)+6)))
	R = cg
W:
	if R == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r+R<<2&28)+uint32(_consts[27])))
	if int32(uint32(ai)>>16) != R {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(r+Q)+12))
	a1 = r + ch
	a2 = ai & 65535
	a3 = a2 << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dd
	dC = *(*float64)(unsafe.Add(a, uint32(a1+a3+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = dC
X:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	Fn10157(m, b+488, b+80, 214584, 3370272)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	dg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	Fn9881(m, b+472, b+64, b+48)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if cl != 1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = r
	di = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	Fn10015(m, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = base.I32_trunc_sat_f64_u(dp)
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cD
	Fn9162(m, b+792, b+432, 268136, 3369912)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto r
s:
	if bi != 1 {
		goto Z
	}
	ay = b + 896
aa:
	E = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
	aA = p
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	bA = base.F64_convert_i32_u(az & 8)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bA
	g = aA
	A = bA
	goto t
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	cK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cL
	Fn9067(m, b+760, b+368)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ay = b + 760
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		X = 0
		goto ad
	}
	by = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), by)), E)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto ae
	}
	bz = ao
af:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bz))
ad:
	az = X
	aA = X
	goto ac
ae:
	bz = base.F64_add(ao, by)
	goto af
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	if base.F64_lt(A, float64(0)) != 0 {
		goto ag
	}
	aB = 2147483647
ah:
	if base.F64_ne(A, A) != 0 {
		goto ai
	}
	Y = aB
aj:
	aC = Y
	j = Y
	goto u
ag:
	aB = -2147483648
	goto ah
ai:
	Y = 0
	goto aj
v:
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	ds = *(*float64)(unsafe.Add(a, uint32(b)+880))
	Fn9010(m, b+712, 1, float64(0), ds)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	dt = *(*float64)(unsafe.Add(a, uint32(b)+712))
	Fn9010(m, b+728, 1, dt, float64(1))
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al
	cP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cP
	if base.I32_wrap_i64(al) != 4 {
		goto ak
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bm
	bn = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	Fn9070(m, b+696, 6, b+288, b+272)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+696))
	k = i
	l = f
	B = du
	goto A
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		Z = 0
		goto al
	}
	bB = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), bB)), F)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto am
	}
	bC = ap
an:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bC))
al:
	aD = Z
	aE = Z
	goto x
am:
	bC = base.F64_add(ap, bB)
	goto an
ak:
	if al == 1 {
		L = f
		aa = b + 864
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	cS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cT
	Fn9067(m, b+664, b+304)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	L = f
	aa = b + 664
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		ab = 0
		goto ao
	}
	bD = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), bD)), G)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto ap
	}
	bE = aq
aq:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bE))
ao:
	aF = ab
	aG = ab
	goto z
ap:
	bE = base.F64_add(aq, bD)
	goto aq
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	if base.F64_lt(B, float64(0)) != 0 {
		goto ar
	}
	aH = 2147483647
as:
	if base.F64_ne(B, B) != 0 {
		goto at
	}
	ac = aH
au:
	q = ac
	aI = ac
	goto B
ar:
	aH = -2147483648
	goto as
at:
	ac = 0
	goto au
C:
	N = base.I32_trunc_sat_f64_u(dv)
	goto D
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cX
	Fn9162(m, b+648, b+256, 268136, 3370056)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto F
G:
	if bo != 1 {
		goto av
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+896))
	C = dz
aw:
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
	aO = d
ay:
	H = aO
	D = base.F64_convert_i32_s(aN & -9)
	goto H
av:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c2
	Fn9067(m, b+584, b+224)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+584))
	C = dA
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		ae = 0
		goto az
	}
	bF = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), bF)), C)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto aA
	}
	bG = ar
aB:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bG))
az:
	aN = ae
	aO = ae
	goto ay
aA:
	bG = base.F64_add(ar, bF)
	goto aB
I:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		af = 0
		goto aC
	}
	bH = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), bH)), D)
	if base.F64_lt(as, float64(0)) != 0 {
		goto aD
	}
	bI = as
aE:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bI))
aC:
	aP = af
	P = af
	goto J
aD:
	bI = base.F64_add(as, bH)
	goto aE
j:
	cb = *(*int32)(unsafe.Add(a, _consts[26]))
	aW = cb + aV*164 + -164
	aX = b + 452
	if aX == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	t = H
	u = P
	v = q
	w = k
	x = l
	y = j
	z = g
	r = c
	aY = 0
	goto b
O:
	ca = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = ca
	goto j
M:
	I = ah << 1
	goto N
aF:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[24]))
	bs = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = 1
	aZ = cf
	goto T
U:
	Q = base.I32_trunc_sat_f64_u(dB)
	goto V
l:
	*(*int32)(unsafe.Add(a, uint32(b)+2964)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2960)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2976)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2980)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2984)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = r
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = df
	Fn9162(m, b+504, b+96, 268136, 3370200)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto X
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if cn != 2 {
		a4 = t
		a5 = u
		a6 = v
		a7 = w
		a8 = x
		a9 = y
		ba = z
		bb = r
		goto h
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	goto k
Q:
	bc = int32(do)
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = b + 452
	bf = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bf == 0 {
		goto m
	}
	if be == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cq == be {
		goto aG
	}
	ak = 0
aH:
	if ak != 0 {
		cr = *(*int32)(unsafe.Add(a, uint32(b)+2988))
		cs = *(*int32)(unsafe.Add(a, uint32(b)+2984))
		ct = *(*int32)(unsafe.Add(a, uint32(b)+2980))
		cu = *(*int32)(unsafe.Add(a, uint32(b)+2976))
		cv = *(*int32)(unsafe.Add(a, uint32(b)+2972))
		cw = *(*int32)(unsafe.Add(a, uint32(b)+2968))
		cx = *(*int32)(unsafe.Add(a, uint32(b)+2964))
		cy = *(*int32)(unsafe.Add(a, uint32(b)+2960))
		at = ak
		d = cx
		e = cy
		h = cw
		i = cv
		f = cu
		o = ct
		p = cs
		U = cr
		au = bd
		goto n
	}
	Fn66(m, aj, bd)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ak = bf
	goto aH
}
func Fn5679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, e, c, a1, a2, a3, a4, a5, O, P, a6, a7 int32
	var a8, a9, Q, R, ba, l, p, bb, f, S, bc, bd, be, bf, bg, bh int32
	var T, bi, n, bj, q, J, bk, U, V, W, X, bl, Y, r, bm, s int32
	var K, bn, Z, aa, ab, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var d, ac, bI, bJ, ad, t, ae, bK, bL, bM, bN, bO, af, ag, i, ah int64
	var bP, u, bQ, bR, bS, bT, bU, bV, bW, bX, ai, v, aj, bY, bZ, b0 int64
	var b1, ak, w, al, b2, b3, b4, b5, b6, b7, x, am, b8, b9, ca, cb int64
	var cc, cd, ce, an, y, ao, cf, cg, ch, ci, ap, z, aq, cj, ck, cl int64
	var cm, ar, A, as, cn, co, cp, cq, cr, cs, B, at, ct, cu, cv, cw int64
	var cx, cy, cz, L, au, cA, cB, cC, cD, cE, av, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, aw, ax, cN, cO, cP, cQ, ay, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, az, C, aA, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, h, aB, dc, dd, de, D, aC, aD, j, aE, df, dg, E, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aF, dt, du, o, aG int64
	var aH, aI, k, aJ, dv, dw, F, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, aK, aL, G, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, aM int64
	var dS, aN, dT, dU, aO, dV, H, dW, dX, dY, dZ, d0, aP, d1, d2, d3 int64
	var d4, I, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var aQ, aR, ef, eg, eh, g, ei, ej, ek, el, em, en, eo, ep, eq, er float64
	var es, et, eu, ev, ew, ex, aS, ey, aT, aU, ez, eA, eB, eC, eD, eE float64
	var N, aV, eF, eG, aW, eH, eI, eJ, eK, eL, eM, eN float64
	_ = br
	aX = m.G0
	b = aX - 4208
	m.G0 = b
	if 33030144 <= uint32(b+2128) {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aY-(b+2128)) < 131073 {
		goto c
	}
	Fn8678(m, b+2128)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ac+-1) {
		goto q
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 843456)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	c = e + l1
	ef = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ef
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ad
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = t
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	eg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = t
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ae
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bN
	Fn9876(m, b+4192, b+1528, b+1512, b+1496, b+1480)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	eh = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	af = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = af
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ag
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = i
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = eh
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	ei = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i
	Fn9121(m, b+2048, b+1464, b+1448, b+1432)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = u
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bS
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bX
	Fn9933(m, b+4192, b+1416, b+1400, b+1384, b+1368, b+1352)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ej = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ej
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ai
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = v
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	ek = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = v
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aj
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b1
	Fn9876(m, b+4192, b+1336, b+1320, b+1304, b+1288)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = el
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ak
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = w
	al = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	em = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = w
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = al
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b5
	Fn9876(m, b+4192, b+1272, b+1256, b+1240, b+1224)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	en = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = en
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	eo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b7
	O = 0
	P = Fn10106(m, O, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+P))) = O
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = x
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = x
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = am
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ce
	Fn9933(m, b+4192, b+1208, b+1192, b+1176, b+1160, b+1144)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ep = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ep
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = an
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = y
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	eq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = y
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ao
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ci
	Fn9876(m, b+4192, b+1128, b+1112, b+1096, b+1080)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = er
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ap
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = z
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	es = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aq
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cm
	Fn9876(m, b+4192, b+1064, b+1048, b+1032, b+1016)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = et
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ar
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = A
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	eu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = A
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = as
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cq
	Fn9876(m, b+4192, b+1000, b+984, b+968, b+952)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	ev = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ev
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	ew = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cs
	Q = 0
	R = Fn10106(m, Q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+R))) = Q
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = B
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(R)
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = at
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cz
	Fn9933(m, b+4192, b+936, b+920, b+904, b+888, b+872)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ex = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = g
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = au
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	l = b + 1760
	p = b + 856
	bb = m.G0
	f = bb - 48
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if S == 6 {
		goto r
	}
	if S != 33 {
		goto s
	}
	cB = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cC
	Fn8721(m, f+32, f+16)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cE
	Fn8779(m, l, f)
	a = m.M
f:
	m.G0 = f + 48
	av = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(av+-1) {
		goto t
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if ac == 0 {
		goto e
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bJ
	a0 = Fn10003(m, b+1544)
	a = m.M
	if a0 == 0 {
		goto e
	}
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	ey = *(*float64)(unsafe.Add(a, uint32(p)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+base.I32_trunc_sat_f64_u(ey))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[48]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(be)>>4) & 1)
	goto f
s:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto f
g:
	Fn9120(m, b+2080, 4)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cI
	Fn10157(m, b+2064, b+824, 376, 5852688)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cM
	Fn9306(m, b+4192, b+808, b+792)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = -2251799813685248
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ax
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ax
	T = 0
	Fn9895(m, b+4192, b+776, b+760, b+744, T, b+1752)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cQ
	if base.I32_wrap_i64(L) == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aS
	if L == 7 {
		goto v
	}
	n = 0
w:
	if n == 0 {
		q = T
		goto x
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	q = bj
x:
	if q == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+q<<2&28)+uint32(_consts[53])))
	if int32(uint32(J)>>16) != q {
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	bk = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	U = e + bk
	V = J & 65535
	W = 3
	X = V << (uint(W) % 32)
	ez = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(U+X+J&65528)+8)) = ez
	*(*uint8)(unsafe.Add(a, uint32(U+V+X&524224))) = uint8(ay)
	if uint32(base.I32_wrap_i64(ay)) < uint32(W) {
		goto j
	}
	Fn10056(m, n)
	a = m.M
j:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 0
	Y = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l3)))
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cX == 7 {
		goto y
	}
	r = Y
z:
	if r == 0 {
		s = Y
		goto A
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(e+r)+6)))
	s = bm
A:
	if s == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[54])))
	if int32(uint32(K)>>16) != s {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	Z = e + bn
	aa = K & 65535
	ab = aa << 3
	*(*int64)(unsafe.Add(a, uint32(Z+ab+K&65528)+8)) = 0
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))) = uint8(bo)
B:
	eB = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = eB
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = az
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = C
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	eC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = az
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aA
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c7
	Fn9933(m, b+4192, b+664, b+648, b+632, b+616, b+600)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	eD = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = eD
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = da
	db = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	eE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = db
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	br = base.B2i32(h == 0)
	if h == 0 {
		goto C
	}
	if h != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto l
	}
C:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aB
m:
	aC = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aC
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aD
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	Fn9121(m, b+4192, b+568, b+552, b+536)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dg
D:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = E
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = do
	Fn9933(m, b+4192, b+520, b+504, b+488, b+472, b+456)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	eF = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = eF
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dr
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	eG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ds
	if h == 0 {
		goto E
	}
	if h != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto n
	}
E:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aF
o:
	aH = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aH
	aI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aI
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = k
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	Fn9121(m, b+4192, b+424, b+408, b+392)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dw
F:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = F
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dE
	Fn9933(m, b+4192, b+376, b+360, b+344, b+328, b+312)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	eH = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dF
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = eH
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	eI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dI
	Fn10157(m, b+4192, b+296, 633880, 5853048)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	Fn5677(m, b+2032, l1, b+280)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dL
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	Fn9933(m, b+4192, b+264, b+248, b+232, b+216, b+200)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	aM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aM
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dS
	eK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = eK
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = g
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aN
	eL = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dR
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = eJ
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dU
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	eM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dV
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	Fn9876(m, b+2000, b+184, b+168, b+152, b+136)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	if h != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto b
	}
G:
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d0
	Fn10157(m, b+1984, b+120, 684984, 5853120)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if aP == 0 {
		goto b
	}
	if aP != 7 {
		goto p
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(eN) != 0 {
		goto p
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4684135863238524928
p:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	Fn5678(m, b+1968, b+104, b+88)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ec
	Fn9933(m, b+4192, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ee
	m.G0 = b + 4208
	return
t:
	if av == 0 {
		goto h
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cG
	bf = Fn10003(m, b+840)
	a = m.M
	if bf == 0 {
		goto h
	}
	goto g
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	n = base.I32_trunc_sat_f64_u(aS)
	goto w
i:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cU
	Fn9166(m, b+4192, b+728, 262976, b+712, 5852760, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto j
y:
	r = base.I32_trunc_sat_f64_u(eA)
	goto z
k:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c1
	Fn9166(m, b+4192, b+696, 605704, b+680, 5852832, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto B
l:
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dd
	Fn10157(m, b+2032, b+584, 430656, 5852904)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = de
	D = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = D
	if D == 0 {
		goto m
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if D != 7 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto m
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = aV
	goto D
n:
	dt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = du
	Fn10157(m, b+4192, b+440, 263232, 5852976)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = o
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = o
	if o == 0 {
		goto o
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if o != 7 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto o
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = aW
	goto F
}
func Fn5721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var be, a, bf, bg, q, bh, d, r, bi, bj, bk, bl, E, Y, F, e int32
	var Z, bm, bn, aa, bo, G, bp, bq, br, ab, bs, bt, bu, s, t, bv int32
	var ac, bw, bx, ad, H, by, bz, bA, ae, bB, bC, bD, I, bE, bF, bG int32
	var af, J, g, ag, bH, bI, ah, bJ, K, bK, bL, bM, ai, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, L, aj int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var c, ak, al, am, an, cv, cw, cx, cy, ao, ap, cz, cA, cB, cC, h int64
	var cD, cE, cF, cG, i, aq, ar, cH, cI, cJ, cK, cL, as, at, cM, au int64
	var cN, cO, N, av, aw, cP, cQ, ax, ay, O, az, cR, cS, cT, cU, cV int64
	var v, j, aA, aB, aC, cW, cX, aD, aE, cY, cZ, c0, aF, P, c1, aG int64
	var c2, c3, aH, Q, R, c4, c5, c6, c7, aI, aJ, aK, c8, c9, da, db int64
	var k, dc, dd, de, df, l, aL, aM, dg, dh, di, dj, dk, dl, dm, dn int64
	var n, aN, aO, aP, aQ, do, S, dp, dq, dr, ds, dt, du, aR, aS, aT int64
	var aU, w, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, T, dF, x, dG int64
	var dH, dI, dJ, dK, aV, U, dL, aW, dM, dN, aX, y, o, z, aY, aZ int64
	var dO, V, dP, dQ, dR, dS, dT, dU, a0, a1, dV, dW, A, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, B, d9, ea, eb, ec, ed, p int64
	var a2, a3, ee, W, ef, eg, eh, ei, ej, ek, a4, a5, a6, a7, C, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, D, ez, eA int64
	var eB, eC, eD int64
	var eE, eF, eG, a8, a9, eH, eI, eJ, eK, eL, eM, X, ba, eN, bb, bc float64
	var eO, u, eP, eQ, bd, eR, f, eS, eT float64
	_ = b5
	be = m.G0
	a = be - 3776
	m.G0 = a
	if 33030144 <= uint32(a+1728) {
		goto t
	}
	bf = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bf-(a+1728)) < 131073 {
		goto t
	}
	Fn8678(m, a+1728)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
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
	q = Fn10114(m, l1, 1)
	b = m.M
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	al = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	am = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	Fn8869(m, l0, a+1128, a+1112, a+1096)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	r = q + d
	eE = *(*float64)(unsafe.Add(b, uint32(l0)))
	*(*float64)(unsafe.Add(b, uint32(r)+8)) = eE
	an = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*uint8)(unsafe.Add(b, uint32(r)+16)) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto B
	}
	Fn10056(m, q)
	b = m.M
B:
	cv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cw
	Fn10157(m, a+1712, a+1080, 127048, 5152920)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cy
	Fn10157(m, a+1696, a+1064, 622128, 5152992)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ao
	eF = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	ap = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1704)))
	if ap == 72 {
		goto C
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cA
	Fn9115(m, a+1680, a+1048)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cC
	Fn10116(m, a+1032)
	b = m.M
C:
	bl = 0
	E = *(*int32)(unsafe.Add(b, _consts[3]))
	Y = base.I32_trunc_sat_f64_u(eF)
	F = d + Y
	e = bl
u:
	if ap != 72 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(b, uint32(F)))
	if Z <= e {
		goto c
	}
	if uint32(Z) <= uint32(e) {
		goto d
	}
	bm = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(bm) <= uint32(e) {
		goto d
	}
	bn = *(*int32)(unsafe.Add(b, uint32(F)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+bn+e<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = h
e:
	at = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = at
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cM
	if base.I32_wrap_i64(at) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(Y)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = au
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cN
	Fn9424(m, a+1648, a+968, e)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
F:
	s = e + 1
f:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cO
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = N
	av = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = av
	t = base.I32_wrap_i64(av)
	if uint32(t+-80) < 12 {
		aA = N
		goto v
	}
	eI = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	aw = 0
	if t == 72 {
		v = aw
		goto g
	}
	if t == 195 {
		v = aw
		goto g
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cQ
	Fn9115(m, a+1472, a+952)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ax
	Fn10116(m, a+936)
	b = m.M
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	ac = base.I32_trunc_sat_f64_u(eJ)
	O = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	az = O & 4294967295
	if az != 0 {
		goto G
	}
	if ac == 0 {
		v = O
		goto g
	}
G:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cS
	Fn8912(m, a+1472, a+904)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cU
	Fn9207(m, a+1472, a+888)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	eK = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	I = base.B2i32(az == 0) | base.B2i32(ac != 0)
	Q = cV
	X = eK
	R = O
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = X
	if R != 0 {
		goto H
	}
	if I == 0 {
		goto I
	}
H:
	Fn10117(m)
	b = m.M
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c5
	Fn9116(m, a+1472, a+808)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
I:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c7
	Fn10157(m, a+1472, a+792, 622176, 5153064)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aJ
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = ba
	aK = aJ & 4294967295
	if aK == 72 {
		goto J
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c9
	Fn9115(m, a+1600, a+776)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = db
	Fn10116(m, a+760)
	b = m.M
J:
	af = base.I32_trunc_sat_f64_u(ba)
	J = d + af
	g = 0
x:
	if aK != 72 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(b, uint32(J)))
	if ag <= g {
		goto h
	}
	if uint32(ag) <= uint32(g) {
		goto i
	}
	bH = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(bH) <= uint32(g) {
		goto i
	}
	bI = *(*int32)(unsafe.Add(b, uint32(J)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bI+g<<3)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = k
j:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = U
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dL
	if base.I32_wrap_i64(U) != 0 {
		aX = U
		goto M
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(af)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aW
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dM
	Fn9424(m, a+1584, a+456, g)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	aX = dN
M:
	L = g + 1
	y = aX
N:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = o
	z = y + -1
	aj = base.I32_wrap_i64(z)
	f = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	b4 = *(*int32)(unsafe.Add(b, uint32(r)))
	b5 = base.B2i32(3 < uint64(z))
	if 3 < uint64(z) {
		goto k
	}
	switch aj {
	default:
	case 1, 2:
		goto k
	case 3:
		goto O
	}
	aY = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aY) {
		goto P
	}
	aZ = aY
Q:
	V = aZ
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = V
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dU
	Fn9927(m, a+1472, 2, E+7349, a+440, b4, a+424, a+408, 1, a+1304)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a0
	Fn9115(m, a+1568, a+392)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dW
	Fn10116(m, a+376)
	b = m.M
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dY
	b8 = Fn9956(m, a+360, a+344, 0)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto R
	}
S:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d0
	Fn9957(m, a+1552, a+328)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d2
	cb = Fn9958(m, a+312)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto T
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d4
	Fn9477(m, a+1472, a+296)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d6
T:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d8
	Fn5722(m, a+1472, q, a+280)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ea
	cf = Fn9956(m, a+264, a+248, 0)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto S
	}
R:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if eb != 0 {
		goto U
	}
	eS = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.I32_trunc_sat_f64_u(eS) == 0 {
		goto V
	}
U:
	Fn10117(m)
	b = m.M
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ed
	Fn9116(m, a+1472, a+232)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
V:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = p
	ci = *(*int32)(unsafe.Add(b, uint32(r)))
	if 3 < uint64(z) {
		goto l
	}
	switch aj {
	default:
	case 1, 2:
		goto l
	case 3:
		goto W
	}
	a2 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(a2) {
		goto X
	}
	a3 = a2
Y:
	W = a3
z:
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = W
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ek
	Fn9927(m, a+1472, 2, E+7351, a+216, ci, a+200, a+184, 1, a+1232)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a4
	Fn9115(m, a+1472, a+168)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a6
	Fn10116(m, a+152)
	b = m.M
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	el = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = em
	cl = Fn9956(m, a+136, a+120, 0)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto Z
	}
aa:
	en = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eo
	Fn9957(m, a+1472, a+104)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = es
	co = Fn9958(m, a+88)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto ab
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eu
	Fn9477(m, a+1472, a+72)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ew
ab:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ey
	Fn5722(m, a+1472, q, a+56)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eA
	cs = Fn9956(m, a+40, a+24, 0)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto aa
	}
Z:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if eB != 0 {
		goto ac
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.I32_trunc_sat_f64_u(eT) == 0 {
		g = L
		goto x
	}
ac:
	Fn10117(m)
	b = m.M
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eD
	Fn9116(m, a+1472, a+8)
	b = m.M
	cu = m.ExcPending
	if cu == 0 {
		g = L
		goto x
	}
a:
	return
d:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = as
	goto e
c:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	if cJ != 0 {
		goto ad
	}
	eH = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	if base.I32_trunc_sat_f64_u(eH) == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	b = m.M
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cL
	Fn9116(m, a+1472, a+984)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
ae:
	m.G0 = a + 3776
	return
D:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cE
	Fn9207(m, a+1472, a+1016)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cG
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	G = d + base.I32_trunc_sat_f64_u(eG)
	bp = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(bp) < 3 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(bq) <= 2 {
		goto m
	}
	br = *(*int32)(unsafe.Add(b, uint32(G)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+br)+16))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = i
n:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if 1 < uint64(ar+-1) {
		goto ag
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) != 1 {
		s = e
		goto f
	}
	goto c
E:
	if h&4398046511104 != 0 {
		aa = a + 1472
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
m:
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aq
	goto n
af:
	if i&4398046511104 != 0 {
		ab = a + 1440
		*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto n
ag:
	if ar == 0 {
		s = e
		goto f
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cI
	bs = Fn10003(m, a+1000)
	b = m.M
	if bs == 0 {
		s = e
		goto f
	}
	goto c
b:
	P = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = P
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c1
	if base.I32_wrap_i64(P) != 0 {
		aH = P
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(ad)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aG
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c2
	Fn9424(m, a+1616, a+920, 1)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	aH = c3
ah:
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	I = 0
	Q = aH
	X = eM
	R = v
	goto w
o:
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aF
	goto b
v:
	if t&-129 != 67 {
		goto ai
	}
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aB
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aC
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aC
	Fn9060(m, a+1472, a+840, a+824)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
aj:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	eL = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	I = 0
	Q = c0
	X = eL
	R = aA
	goto w
g:
	if t != 72 {
		aA = v
		goto v
	}
	ad = base.I32_trunc_sat_f64_u(eI)
	H = d + ad
	by = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(by) < 2 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(bz) <= 1 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(b, uint32(H)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bA)+8))
	if j == 0 {
		goto o
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+1472)) = j
		goto b
	}
	if j&4398046511104 != 0 {
		ae = a + 1472
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
ai:
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aD
	aE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aE
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aE
	Fn9878(m, a+1472, a+872, a+856)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto aj
i:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aV
	goto j
h:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if dj != 0 {
		goto ak
	}
	eO = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	if base.I32_trunc_sat_f64_u(eO) == 0 {
		goto al
	}
ak:
	Fn10117(m)
	b = m.M
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dl
	Fn9116(m, a+1472, a+712)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
al:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dn
	Fn10157(m, a+1472, a+696, 622144, 5153568)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = n
	u = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	bQ = *(*int32)(unsafe.Add(b, uint32(r)))
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	aO = aN + -1
	if 3 < uint64(aO) {
		goto p
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto am
	}
	aP = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(aP) {
		goto an
	}
	aQ = aP
ao:
	S = aQ
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = S
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = du
	Fn9927(m, a+1472, 2, E+7374, a+680, bQ, a+664, a+648, 1, a+1160)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aR
	Fn9115(m, a+1472, a+632)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aT
	Fn10116(m, a+616)
	b = m.M
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = w
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dw
	bT = Fn9956(m, a+600, a+584, 0)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto ap
	}
aq:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dy
	Fn9957(m, a+1472, a+568)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	eP = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	bW = Fn9958(m, a+552)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		T = dB
		bd = eP
		goto ar
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dD
	Fn9477(m, a+1472, a+536)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	eQ = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	T = dE
	bd = eQ
ar:
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = T
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dF
	Fn5722(m, a+1472, q, a+520)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dH
	b0 = Fn9956(m, a+504, a+488, 0)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto aq
	}
ap:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if dI != 0 {
		goto as
	}
	eR = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	if base.I32_trunc_sat_f64_u(eR) == 0 {
		e = s
		goto u
	}
as:
	Fn10117(m)
	b = m.M
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dK
	Fn9116(m, a+1472, a+472)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = s
	goto u
K:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dd
	Fn9207(m, a+1472, a+744)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = df
	eN = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	K = d + base.I32_trunc_sat_f64_u(eN)
	bK = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(bK) < 3 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(bL) <= 2 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(b, uint32(K)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+bM)+16))
	if l == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(l) {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = l
r:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if 1 < uint64(aM+-1) {
		goto au
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto s
	}
	goto h
L:
	if k&4398046511104 != 0 {
		ah = a + 1472
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
q:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aL
	goto r
at:
	if l&4398046511104 != 0 {
		ai = a + 1360
		*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto r
s:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	L = g
	y = di
	goto N
au:
	if aM == 0 {
		goto s
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dh
	bN = Fn10003(m, a+728)
	b = m.M
	if bN != 0 {
		goto h
	}
	goto s
p:
	S = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto A
am:
	if base.F64_ge(u, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
av:
	do = Fn9997(m, u)
	b = m.M
	S = do
	goto A
an:
	aQ = 9221120237041090560
	goto ao
k:
	V = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto y
O:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto k
	}
aw:
	dO = Fn9997(m, f)
	b = m.M
	V = dO
	goto y
P:
	aZ = 9221120237041090560
	goto Q
l:
	W = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto z
W:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto l
	}
ax:
	ee = Fn9997(m, f)
	b = m.M
	W = ee
	goto z
X:
	a3 = 9221120237041090560
	goto Y
}
func Fn7263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bv, b, bw, bx, c, e, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, X, g, bO, h, E, bP, Y, Z, aa, bQ int32
	var bR, bS, bT, bU, bV, bW, F, bX, ab, i, bY, j, G, bZ, ac, ad int32
	var ae, b0, b1, b2, b3, af, k, b4, l, H, b5, ag, ah, ai, b6, b7 int32
	var aj, n, b8, o, I, b9, ak, al, am, ca, an, p, cb, q, J, cc int32
	var ao, ap, aq, cd, ce, cf, ar, f, cg, r, K, ch, as, at, au, av int32
	var ci, aw, s, cj, t, L, ck, ax, ay, az, cl, cm, aA, u, cn, v int32
	var N, co, aB, aC, aD, cp, cq, aE, w, cr, x, O, cs, aF, aG, aH int32
	var ct, cu, cv, aI, y, cw, z, P, cx, aJ, aK, aL, cy, cz, cA int32
	var d, aM, cB, cC, cD, aN, cE, cF, aO, aP, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var aQ, c2, aR, c3, c4, c5, aS, c6, c7, aT, aU, aV, aW, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, aX, aY, di, dj, dk, dl, dm, dn, do int64
	var dp, aZ, a0, dq, dr, ds, dt, du, dv, dw, dx, a1, a2, dy, a3, a4 int64
	var dz, dA, dB, dC, dD, dE, a5, a6, A, dF, dG, dH, dI, dJ, dK, dL int64
	var Q, dM, a7, a8, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, a9, ba, B, d3, d4, d5, d6, bb, d7, R, S, C int64
	var d8, d9, bc, ea, eb, ec, ed, bd, be, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, bf, bg, bh, bi, es, et, eu, ev, ew int64
	var bj, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, T, U, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, V, eR, eS, eT, eU, eV, eW, eX, bk int64
	var bl, eY, eZ, e0, e1, e2, e3, bm, bn, e4, e5, e6, e7, e8, e9, fa int64
	var fb int64
	var fc, W, bo, bp, fd, bq, br, fe, ff, fg, fh, fi, fj, fk, fl, fm float64
	var fn, D, bs, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, bt float64
	var bu, fA, fB, fC, fD float64
	bv = m.G0
	b = bv - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bw-(b+1504)) < 131073 {
		goto b
	}
	Fn8678(m, b+1504)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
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
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	e = c + l1
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	fc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aM
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cB
	Fn10157(m, b+1440, b+1184, 455016, 4089696)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	W = base.F64_convert_i32_u(l1)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bz != 6 {
		goto u
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cD
	Fn8778(m, b+1312, b+1104)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aN+-1) {
		goto v
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto c
	}
d:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cX
	Fn9881(m, b+3552, b+1008, b+992)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cZ
w:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c1
x:
	fd = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = W
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aQ
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c2
	Fn10157(m, b+3552, b+976, 455872, 4089840)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aR
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c3
	if base.I32_wrap_i64(aR) != 6 {
		goto y
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c5
	Fn8778(m, b+1296, b+880)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aS+-1) {
		goto z
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto e
	}
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aZ
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dt
	Fn9870(m, b+3552, b+768, b+752, b+736)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dv
A:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dx
B:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a2
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dy
	fe = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fe
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	Fn9878(m, b+3552, b+720, b+704)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dA
	X = 0
	ff = *(*float64)(unsafe.Add(a, uint32(l3)))
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dB == 7 {
		goto C
	}
	g = X
D:
	if g == 0 {
		h = X
		goto E
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bO
E:
	if h == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(E)>>16) != h {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Y = c + bP
	Z = E & 65535
	aa = Z << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dC
	fg = *(*float64)(unsafe.Add(a, uint32(Y+aa+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = fg
F:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a6
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = A
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	Fn9876(m, b+3552, b+672, b+656, b+640, b+624)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = W
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dJ
	fh = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fh
	bS = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if bS != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fi))))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(bT)
	F = b + 1440
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	fj = *(*float64)(unsafe.Add(a, uint32(F)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_add(fj, float64(-1))
H:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dW
	Fn9878(m, b+3552, b+544, b+528)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dY
	ab = 0
	fk = *(*float64)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dZ == 7 {
		goto I
	}
	i = ab
J:
	if i == 0 {
		j = ab
		goto K
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bY
K:
	if j == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(G)>>16) != j {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ac = c + bZ
	ad = G & 65535
	ae = ad << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = d0
	fl = *(*float64)(unsafe.Add(a, uint32(ac+ae+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = fl
L:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ba
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = B
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	Fn9876(m, b+3552, b+496, b+480, b+464, b+448)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fm
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = W
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d7
	Fn10157(m, b+3552, b+432, 431584, 4090128)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = S
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d9
	Fn9870(m, b+1488, b+416, b+400, b+384)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if base.B2i32(bc == 0) == 0 {
		goto M
	}
	D = float64(1)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = D
	bs = float64(0)
	if base.F64_gt(D, bs)|base.F64_lt(D, bs) != 0 {
		goto O
	}
	af = 0
	fo = *(*float64)(unsafe.Add(a, uint32(l3)))
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ea == 7 {
		goto P
	}
	k = af
Q:
	if k == 0 {
		l = af
		goto R
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = b4
R:
	if l == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[57])))
	if int32(uint32(H)>>16) != l {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ag = c + b5
	ah = H & 65535
	ai = ah << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = eb
	fp = *(*float64)(unsafe.Add(a, uint32(ag+ai+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = fp
S:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = be
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	Fn9905(m, b+3552, b+352, b+336)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
O:
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eh
	aj = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l3)))
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ei == 7 {
		goto T
	}
	n = aj
U:
	if n == 0 {
		o = aj
		goto V
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = b8
V:
	if o == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[58])))
	if int32(uint32(I)>>16) != o {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ak = c + b9
	al = I & 65535
	am = al << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ej
	fr = *(*float64)(unsafe.Add(a, uint32(ak+am+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = fr
W:
	em = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = en
	an = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l3)))
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eo == 7 {
		goto X
	}
	p = an
Y:
	if p == 0 {
		q = an
		goto Z
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cb
Z:
	if q == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[59])))
	if int32(uint32(J)>>16) != q {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ao = c + cc
	ap = J & 65535
	aq = ap << 3
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ep
	ft = *(*float64)(unsafe.Add(a, uint32(ao+aq+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = ft
aa:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bg
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bh
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bi
	es = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	Fn9873(m, b+3552, b+288, b+272, b+256)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ev
	cf = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if cf == 0 {
		goto ab
	}
	ar = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l3)))
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ew == 7 {
		goto ac
	}
	f = ar
ad:
	if f == 0 {
		r = ar
		goto ae
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	r = cg
ae:
	if r == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[60])))
	if int32(uint32(K)>>16) != r {
		goto m
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	ch = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	as = c + ch
	at = K & 65535
	au = 3
	av = at << (uint(au) % 32)
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(as+av+K&65528)+8)) = fv
	*(*uint8)(unsafe.Add(a, uint32(as+at+av&524224))) = uint8(bj)
	if uint32(base.I32_wrap_i64(bj)) < uint32(au) {
		goto n
	}
	Fn10056(m, f)
	a = m.M
n:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eE
	aw = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l3)))
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eF == 7 {
		goto af
	}
	s = aw
ag:
	if s == 0 {
		t = aw
		goto ah
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cj
ah:
	if t == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[61])))
	if int32(uint32(L)>>16) != t {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ax = c + ck
	ay = L & 65535
	az = ay << 3
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = eG
	fx = *(*float64)(unsafe.Add(a, uint32(ax+az+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = fx
ai:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eM
	Fn9870(m, b+1344, b+192, b+176, b+160)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aA = 0
	fy = *(*float64)(unsafe.Add(a, uint32(l3)))
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eN == 7 {
		goto aj
	}
	u = aA
ak:
	if u == 0 {
		v = aA
		goto al
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cn
al:
	if v == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[62])))
	if int32(uint32(N)>>16) != v {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aB = c + co
	aC = N & 65535
	aD = aC << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = eO
	fz = *(*float64)(unsafe.Add(a, uint32(aB+aD+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = fz
am:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = V
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eR
	if 1 < uint64(V+-1) {
		goto an
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto q
	}
r:
	aI = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l3)))
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e0 == 7 {
		goto ao
	}
	y = aI
ap:
	if y == 0 {
		z = aI
		goto aq
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cw
aq:
	if z == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[63])))
	if int32(uint32(P)>>16) != z {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aJ = c + cx
	aK = P & 65535
	aL = aK << 3
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = e1
	fD = *(*float64)(unsafe.Add(a, uint32(aJ+aL+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = fD
ar:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e5
	Fn9881(m, b+3552, b+48, b+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
as:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cA == 0 {
		goto at
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e9
	Fn10004(m, l0, b+16, b)
	a = m.M
au:
	m.G0 = b + 3568
	return
a:
	return
u:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cN
	Fn10157(m, b+1328, b+1168, 96720, 6232560)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cT
	Fn9870(m, b+1424, b+1152, b+1136, b+1120)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto x
c:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	Fn10157(m, b+1376, b+1072, 96720, 4089768)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cL
	Fn9870(m, b+1408, b+1056, b+1040, b+1024)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto w
v:
	if aN == 0 {
		goto d
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cF
	bA = Fn10003(m, b+1088)
	a = m.M
	if bA == 0 {
		goto d
	}
	goto c
y:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dh
	Fn10157(m, b+3552, b+960, 96720, 6232632)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aY
	di = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dn
	Fn9876(m, b+3552, b+944, b+928, b+912, b+896)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dp
	goto B
e:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	Fn10157(m, b+3552, b+848, 96720, 4089912)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aW
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aV
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dd
	Fn9876(m, b+3552, b+832, b+816, b+800, b+784)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = df
	goto A
z:
	if aS == 0 {
		goto f
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c7
	bH = Fn10003(m, b+864)
	a = m.M
	if bH == 0 {
		goto f
	}
	goto e
C:
	g = base.I32_trunc_sat_f64_u(ff)
	goto D
g:
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dE
	Fn9162(m, b+3552, b+688, 214592, 4089984)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto F
G:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dL
	Fn9872(m, b+3552, b+608)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Q
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dM
	if base.I32_wrap_i64(Q) != 4 {
		goto av
	}
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a8
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	Fn9070(m, b+3552, 1, b+576, b+560)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dQ
	goto H
av:
	if Q == 1 {
		F = b + 1440
		goto h
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dS
	Fn9067(m, b+3552, b+592)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	F = b + 3552
	goto h
I:
	i = base.I32_trunc_sat_f64_u(fk)
	goto J
i:
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d2
	Fn9162(m, b+3552, b+512, 214592, 4090056)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto L
M:
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	D = base.F64_convert_i32_u(base.B2i32(bc == 7) & base.B2i32(base.I32_trunc_sat_f64_u(fn) == 0))
	goto N
P:
	k = base.I32_trunc_sat_f64_u(fo)
	goto Q
j:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ed
	Fn9162(m, b+3552, b+368, 214592, 4090200)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto S
T:
	n = base.I32_trunc_sat_f64_u(fq)
	goto U
k:
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = el
	Fn9162(m, b+3552, b+320, 430904, 4090272)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto W
X:
	p = base.I32_trunc_sat_f64_u(fs)
	goto Y
l:
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = er
	Fn9162(m, b+3552, b+304, 130592, 4090344)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aa
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	f = base.I32_trunc_sat_f64_u(fu)
	goto ad
m:
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eA
	Fn9166(m, b+3552, b+240, 214592, b+224, 4090416, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto n
af:
	s = base.I32_trunc_sat_f64_u(fw)
	goto ag
o:
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eI
	Fn9162(m, b+3552, b+208, 455472, 4090488)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto ai
aj:
	u = base.I32_trunc_sat_f64_u(fy)
	goto ak
p:
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eQ
	Fn9162(m, b+3552, b+144, 214592, 4090560)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto am
q:
	aE = 0
	fA = *(*float64)(unsafe.Add(a, uint32(l3)))
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eU == 7 {
		goto aw
	}
	w = aE
ax:
	if w == 0 {
		x = aE
		goto ay
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cr
ay:
	if x == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[64])))
	if int32(uint32(O)>>16) != x {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aF = c + cs
	aG = O & 65535
	aH = aG << 3
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = eV
	fB = *(*float64)(unsafe.Add(a, uint32(aF+aH+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = fB
az:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eZ
	Fn9881(m, b+3552, b+96, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto as
an:
	if V == 0 {
		goto r
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eT
	cq = Fn10003(m, b+128)
	a = m.M
	if cq == 0 {
		goto r
	}
	goto q
aw:
	w = base.I32_trunc_sat_f64_u(fA)
	goto ax
t:
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eX
	Fn9162(m, b+3552, b+112, 457408, 4090632)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto az
ao:
	y = base.I32_trunc_sat_f64_u(fC)
	goto ap
s:
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e3
	Fn9162(m, b+3552, b+64, 435272, 4090704)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto ar
at:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto au
}
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bG, b, bH, bI, aa, c, e, bJ, f, F, bK, ab, ac, ad, bL, bM int32
	var ae, g, bN, h, G, bO, af, ag, ah, bP, bQ, bR, bS, ai, i, bT int32
	var j, H, bU, aj, ak, al, bV, bW, am, k, bX, l, I, bY, an, ao int32
	var ap, bZ, b0, aq, n, b1, o, J, b2, ar, as, at, b3, b4, au, p int32
	var b5, q, K, b6, av, aw, ax, b7, b8, ay, r, b9, s, L, ca, az int32
	var aA, aB, cb, cc, aC, t, cd, u, N, ce, aD, aE, aF, cf, cg, ch int32
	var aG, ci, cj, ck, cl, aH, cm, cn, co, aI, v, cp, w, O, cq, aJ int32
	var aK, aL, cr, cs, ct, cu, cv, aM, x, cw, y, P, cx, aN, aO, aP int32
	var cy, cz, aQ, cA, cB, cC, cD, cE, cF, aR, z, cG, A, Q, cH, aS int32
	var aT, aU, cI, cJ, cK, cL, cM, aV, B, cN, C, R, cO, aW, aX, aY int32
	var cP, cQ, cR int32
	var d, cS, cT, cU, cV, cW, cX, S, T, aZ, a0, cY, cZ, c0, c1, c2 int64
	var c3, a1, a2, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, U int64
	var V, a3, a4, dg, dh, di, dj, dk, dl, a5, a6, dm, dn, do, dp, dq int64
	var dr, ds, dt, W, X, a7, a8, du, dv, dw, dx, dy, dz, a9, ba, dA int64
	var dB, dC, dD, dE, dF, dG, dH, Y, Z, bb, bc, dI, dJ, dK, dL, dM int64
	var dN, bd, be, dO, dP, dQ, dR, D, dS, dT, dU, bf, dV, dW, dX, dY int64
	var E, dZ, d0, d1, bg, d2, d3, d4, d5, d6, d7, d8, d9, bh, bi, ea int64
	var eb, ec, ed, bj, bk, ee, ef, eg, eh, ei, ej, ek, el, em, en, bl int64
	var bm, eo, ep, bn, eq, er, bo, es, et, eu, ev, bp, bq, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, br, bs, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, bt, bu, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, bv, bw, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh, fi, fj, bx, by, fk, fl, fm, fn, bz int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD float64
	var fE, bA, bB, fF, bC, bD, fG, fH, fI, fJ, fK, bE, bF, fL, fM, fN float64
	var fO float64
	bG = m.G0
	b = bG - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bH-(b+1440)) < 131073 {
		goto e
	}
	Fn8678(m, b+1440)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
e:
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
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cT
	aa = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	fo = *(*float64)(unsafe.Add(a, uint32(l3)))
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cU == 7 {
		goto u
	}
	e = aa
v:
	if e == 0 {
		f = aa
		goto w
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bJ
w:
	if f == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[65])))
	if int32(uint32(F)>>16) != f {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ab = c + bK
	ac = F & 65535
	ad = ac << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cV
	fp = *(*float64)(unsafe.Add(a, uint32(ab+ad+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fp
x:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = S
	aZ = 4683248282477002752
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = T
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aZ
	Fn9870(m, b+1312, b+1136, b+1120, b+1104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ae = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l3)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c0 == 7 {
		goto y
	}
	g = ae
z:
	if g == 0 {
		h = ae
		goto A
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bN
A:
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[66])))
	if int32(uint32(G)>>16) != h {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	af = c + bO
	ag = G & 65535
	ah = ag << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c1
	fr = *(*float64)(unsafe.Add(a, uint32(af+ah+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fr
B:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a1
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c5
	Fn9881(m, b+1312, b+1072, b+1056)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c7
	Fn10157(m, b+1424, b+1040, 146680, 3885288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c9
	bS = Fn10129(m, b+1024, 97528, 4)
	a = m.M
	if bS == 0 {
		goto C
	}
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = db
	ai = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l3)))
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dc == 7 {
		goto D
	}
	i = ai
E:
	if i == 0 {
		j = ai
		goto F
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bT
F:
	if j == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[67])))
	if int32(uint32(H)>>16) != j {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aj = c + bU
	ak = H & 65535
	al = ak << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dd
	ft = *(*float64)(unsafe.Add(a, uint32(aj+al+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ft
G:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = U
	a3 = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = V
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a3
	Fn9870(m, b+1312, b+992, b+976, b+960)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	am = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l3)))
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if di == 7 {
		goto H
	}
	k = am
I:
	if k == 0 {
		l = am
		goto J
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bX
J:
	if l == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[68])))
	if int32(uint32(I)>>16) != l {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	an = c + bY
	ao = I & 65535
	ap = ao << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dj
	fv = *(*float64)(unsafe.Add(a, uint32(an+ap+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fv
K:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dn
	Fn9881(m, b+1312, b+928, b+912)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
C:
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dp
	aq = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l3)))
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dq == 7 {
		goto L
	}
	n = aq
M:
	if n == 0 {
		o = aq
		goto N
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = b1
N:
	if o == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[69])))
	if int32(uint32(J)>>16) != o {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ar = c + b2
	as = J & 65535
	at = as << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dr
	fx = *(*float64)(unsafe.Add(a, uint32(ar+at+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fx
O:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = W
	a7 = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = X
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a7
	Fn9870(m, b+1312, b+880, b+864, b+848)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	au = 0
	fy = *(*float64)(unsafe.Add(a, uint32(l3)))
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dw == 7 {
		goto P
	}
	p = au
Q:
	if p == 0 {
		q = au
		goto R
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b5
R:
	if q == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[70])))
	if int32(uint32(K)>>16) != q {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	av = c + b6
	aw = K & 65535
	ax = aw << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dx
	fz = *(*float64)(unsafe.Add(a, uint32(av+ax+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fz
S:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a9
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dB
	Fn9881(m, b+1312, b+816, b+800)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dD
	ay = 0
	fA = *(*float64)(unsafe.Add(a, uint32(l3)))
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dE == 7 {
		goto T
	}
	r = ay
U:
	if r == 0 {
		s = ay
		goto V
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b9
V:
	if s == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[71])))
	if int32(uint32(L)>>16) != s {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	az = c + ca
	aA = L & 65535
	aB = aA << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dF
	fB = *(*float64)(unsafe.Add(a, uint32(az+aB+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fB
W:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Y
	bb = 4687774422092742656
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	Fn9870(m, b+1312, b+768, b+752, b+736)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aC = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l3)))
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dK == 7 {
		goto X
	}
	t = aC
Y:
	if t == 0 {
		u = aC
		goto Z
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cd
Z:
	if u == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[72])))
	if int32(uint32(N)>>16) != u {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aD = c + ce
	aE = N & 65535
	aF = aE << 3
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dL
	fD = *(*float64)(unsafe.Add(a, uint32(aD+aF+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fD
aa:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bd
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dP
	Fn9881(m, b+1312, b+704, b+688)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dR
	Fn10157(m, b+1312, b+672, 146384, 3885792)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = D
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dS
	if D == 0 {
		goto b
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	aG = base.I32_trunc_sat_f64_u(fE)
	if D != 7 {
		goto ab
	}
	if aG == 0 {
		goto b
	}
ab:
	if base.I32_wrap_i64(D) != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(ci)
ad:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bf+-1) {
		goto ae
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto b
	}
d:
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d5
	aI = 0
	fG = *(*float64)(unsafe.Add(a, uint32(l3)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d6 == 7 {
		goto af
	}
	v = aI
ag:
	if v == 0 {
		w = aI
		goto ah
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cp
ah:
	if w == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[73])))
	if int32(uint32(O)>>16) != w {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aJ = c + cq
	aK = O & 65535
	aL = aK << 3
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d7
	fH = *(*float64)(unsafe.Add(a, uint32(aJ+aL+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fH
ai:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bh
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cs != 9 {
		goto aj
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eb
	Fn8799(m, b+1360, b+544)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
ak:
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bj
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bk
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eg
	Fn9876(m, b+1312, b+528, b+512, b+496, b+480)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aM = 0
	fI = *(*float64)(unsafe.Add(a, uint32(l3)))
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ek == 7 {
		goto al
	}
	x = aM
am:
	if x == 0 {
		y = aM
		goto an
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cw
an:
	if y == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[74])))
	if int32(uint32(P)>>16) != y {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aN = c + cx
	aO = P & 65535
	aP = aO << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = el
	fJ = *(*float64)(unsafe.Add(a, uint32(aN+aP+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fJ
ao:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bl
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ep
	Fn9881(m, b+1312, b+448, b+432)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(l1)
	aQ = c + l1
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bn
	fK = *(*float64)(unsafe.Add(a, uint32(aQ)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = fK
	if bn != 6 {
		goto ap
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = er
	Fn8778(m, b+1216, b+320)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(bo+-1) {
		goto aq
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto p
	}
q:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eR
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bu
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	Fn9876(m, b+1312, b+192, b+176, b+160, b+144)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eX
ar:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eZ
r:
	aV = 0
	fN = *(*float64)(unsafe.Add(a, uint32(l3)))
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fg == 7 {
		goto as
	}
	B = aV
at:
	if B == 0 {
		C = aV
		goto au
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cN
au:
	if C == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[75])))
	if int32(uint32(R)>>16) != C {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aW = c + cO
	aX = R & 65535
	aY = aX << 3
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fh
	fO = *(*float64)(unsafe.Add(a, uint32(aW+aY+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fO
av:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fl
	Fn9881(m, b+1312, b+16, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR == 0 {
		goto aw
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
ax:
	m.G0 = b + 3488
	return
a:
	return
u:
	e = base.I32_trunc_sat_f64_u(fo)
	goto v
f:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cX
	Fn9162(m, b+1312, b+1152, 444072, 3885144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto x
y:
	g = base.I32_trunc_sat_f64_u(fq)
	goto z
g:
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c3
	Fn9162(m, b+1312, b+1088, 444040, 3885216)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto B
D:
	i = base.I32_trunc_sat_f64_u(fs)
	goto E
h:
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = df
	Fn9162(m, b+1312, b+1008, 444072, 3885360)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto G
H:
	k = base.I32_trunc_sat_f64_u(fu)
	goto I
i:
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dl
	Fn9162(m, b+1312, b+944, 444040, 3885432)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto K
L:
	n = base.I32_trunc_sat_f64_u(fw)
	goto M
j:
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dt
	Fn9162(m, b+1312, b+896, 444056, 3885504)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto O
P:
	p = base.I32_trunc_sat_f64_u(fy)
	goto Q
k:
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dz
	Fn9162(m, b+1312, b+832, 444040, 3885576)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto S
T:
	r = base.I32_trunc_sat_f64_u(fA)
	goto U
l:
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dH
	Fn9162(m, b+1312, b+784, 444072, 3885648)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto W
X:
	t = base.I32_trunc_sat_f64_u(fC)
	goto Y
m:
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dN
	Fn9162(m, b+1312, b+720, 444040, 3885720)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto aa
c:
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e1
	aR = 0
	fL = *(*float64)(unsafe.Add(a, uint32(l3)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e2 == 7 {
		goto ay
	}
	z = aR
az:
	if z == 0 {
		A = aR
		goto aA
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cG
aA:
	if A == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[76])))
	if int32(uint32(Q)>>16) != A {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aS = c + cH
	aT = Q & 65535
	aU = aT << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e3
	fM = *(*float64)(unsafe.Add(a, uint32(aS+aU+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fM
aB:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bv
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cJ != 9 {
		goto aC
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e7
	Fn8799(m, b+1360, b+96)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
aD:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fc
	Fn9870(m, b+1312, b+80, b+64, b+48)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto r
b:
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dY
	Fn10157(m, b+1312, b+624, 146424, 3885864)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = E
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dZ
	if E == 0 {
		goto c
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aH = base.I32_trunc_sat_f64_u(fF)
	if E != 7 {
		goto aE
	}
	if aH == 0 {
		goto c
	}
aE:
	if base.I32_wrap_i64(E) != 72 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	cm = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(cm)
aG:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(bg+-1) {
		goto aH
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto d
	}
	goto c
ac:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dU
	Fn9872(m, b+1408, b+656)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto ad
ae:
	if bf == 0 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dW
	ck = Fn10003(m, b+640)
	a = m.M
	if ck != 0 {
		goto d
	}
	goto b
aF:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d1
	Fn9872(m, b+1392, b+608)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto aG
aH:
	if bg == 0 {
		goto c
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d3
	co = Fn10003(m, b+592)
	a = m.M
	if co == 0 {
		goto c
	}
	goto d
af:
	v = base.I32_trunc_sat_f64_u(fG)
	goto ag
n:
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d9
	Fn9162(m, b+1312, b+576, 443768, 3885936)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ai
aj:
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ed
	Fn10157(m, b+1360, b+560, 46288, 3886008)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ak
al:
	x = base.I32_trunc_sat_f64_u(fI)
	goto am
o:
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = en
	Fn9162(m, b+1312, b+464, 444040, 3886080)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto ao
ap:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eH
	Fn10157(m, b+1328, b+416, 96720, 6221832)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bs
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	Fn9933(m, b+1376, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto r
p:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ev
	Fn10157(m, b+1344, b+288, 96720, 3887736)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bq
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	Fn9933(m, b+1312, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eF
	goto ar
aq:
	if bo == 0 {
		goto q
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = et
	cA = Fn10003(m, b+304)
	a = m.M
	if cA == 0 {
		goto q
	}
	goto p
ay:
	z = base.I32_trunc_sat_f64_u(fL)
	goto az
t:
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e5
	Fn9162(m, b+1312, b+128, 443768, 3887808)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aB
aC:
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e9
	Fn10157(m, b+1360, b+112, 46288, 3887880)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aD
as:
	B = base.I32_trunc_sat_f64_u(fN)
	goto at
s:
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fj
	Fn9162(m, b+1312, b+32, 268064, 3887952)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto av
aw:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto ax
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var by, a, bz, bA, u, Y, d, Z, aa, l, ab, ac, v, bB, bC, bD int32
	var ad, ae, af, G, bE, e, H, ag, bF, bG, ah, bH, I, bI, bJ, bK int32
	var ai, bL, bM, bN, aj, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var p, h, bZ, ak, b0, b1, al, J, b2, b3, b4, am, an, ao, b5, b6 int32
	var b7, q, r, s, b8, b9, ca, ap, aq, K, cb, cc, cd, ar, ce, L int32
	var N, cf, cg, ch, ci, cj, as, at, au, ck, av, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, w, x, aw, ax, ay, cz int32
	var c, az, aA, aB, cA, cB, cC, cD, cE, cF, aC, aD, cG, cH, cI, cJ int64
	var cK, y, i, cL, cM, cN, cO, j, aE, aF, cP, cQ, cR, cS, cT, z int64
	var cU, cV, cW, cX, aG, aH, aI, cY, cZ, c0, aJ, c1, c2, aK, c3, c4 int64
	var c5, c6, aL, c7, c8, c9, da, aM, aN, aO, db, dc, dd, de, df, aP int64
	var aQ, aR, aS, dg, dh, aT, di, dj, aU, dk, dl, aV, aW, dm, aX, dn int64
	var do, O, aY, aZ, dp, dq, a0, a1, P, Q, dr, ds, dt, n, f, du int64
	var R, a2, dv, dw, a3, a4, a5, dx, dy, a6, a7, dz, dA, dB, a8, a9 int64
	var S, t, dC, dD, dE, ba, bb, dF, dG, bc, bd, dH, dI, dJ, be, k int64
	var bf, T, dK, bg, dL, dM, bh, U, V, dN, dO, A, g, dP, dQ, dR int64
	var dS, dT, dU, B, dV, dW, dX, dY, dZ, d0, d1, d2, d3, C, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, bi, ee, ef, eg, eh, bj, bk, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, D, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, bl, bm, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, bn, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, E, eZ, bo, bp, e0, e1, e2, bq, br, e3, bs, e4 float64
	var e5, e6, bt, e7, e8, bu, o, e9, fa, bv, fb, W, X, F, fc, bw float64
	var bx float64
	by = m.G0
	a = by - 3952
	m.G0 = a
	if 33030144 <= uint32(a+1904) {
		goto n
	}
	bz = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bz-(a+1904)) < 131073 {
		goto n
	}
	Fn8678(m, a+1904)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	u = Fn10114(m, l1, 1)
	b = m.M
	Y = 0
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	Z = Fn10106(m, Y, 2)
	b = m.M
	aa = d + Z
	*(*int32)(unsafe.Add(b, uint32(aa))) = Y
	az = 37
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = az
	l = d + u
	ab = *(*int32)(unsafe.Add(b, uint32(l)))
	ac = *(*int32)(unsafe.Add(b, uint32(d+ab)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(ac)
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = az
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_u(ab)
	v = d + ac
	aA = int64(*(*uint8)(unsafe.Add(b, uint32(v)+256)))
	eV = *(*float64)(unsafe.Add(b, uint32(v)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(Z)
	eW = *(*float64)(unsafe.Add(b, uint32(v)+uint32(_consts[77])))
	aB = int64(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aA
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aB
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = 72
	cB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aB
	Fn9876(m, a+1824, a+1232, a+1216, a+1200, a+1184)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cF
	Fn9934(m, a+1808, a+1168)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aC
	aD = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1816)))
	if aD == 72 {
		goto C
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cH
	Fn9115(m, a+1792, a+1152)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cJ
	Fn10116(m, a+1136)
	b = m.M
C:
	ad = 0
	ae = *(*int32)(unsafe.Add(b, _consts[3]))
	eX = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	af = base.I32_trunc_sat_f64_u(eX)
	G = d + af
	bE = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	eY = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	e = ad
	y = cK
	E = eY
	H = ad
o:
	if aD != 72 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(b, uint32(G)))
	if ag <= e {
		goto c
	}
	if uint32(ag) <= uint32(e) {
		goto d
	}
	bF = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(bF) <= uint32(e) {
		goto d
	}
	bG = *(*int32)(unsafe.Add(b, uint32(G)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bG+e<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = i
e:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aW
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dm
	if base.I32_wrap_i64(aW) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(af)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aX
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dn
	Fn9424(m, a+1760, a+752, e)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
F:
	p = e + 1
f:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = do
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = O
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aY
	bs = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	h = base.I32_wrap_i64(aY)
	if uint32(h+-80) < 12 {
		a3 = O
		goto p
	}
	aZ = 0
	if h == 72 {
		n = aZ
		goto g
	}
	if h == 195 {
		n = aZ
		goto g
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dq
	Fn9115(m, a+1584, a+736)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a0
	Fn10116(m, a+720)
	b = m.M
	e4 = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	ak = base.I32_trunc_sat_f64_u(e4)
	P = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	Q = P & 4294967295
	b0 = base.B2i32(Q != 0)
	if Q != 0 {
		goto G
	}
	if ak == 0 {
		n = P
		goto g
	}
G:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ds
	Fn9207(m, a+1584, a+688)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	q = b0
	S = dt
	o = e5
	t = P
	r = base.B2i32(Q != 0) & base.B2i32(ak == 0)
q:
	*(*float64)(unsafe.Add(b, uint32(l)+8)) = o
	s = base.I32_wrap_i64(S)
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(s)
	if uint32(s) < 3 {
		goto H
	}
	Fn10056(m, u)
	b = m.M
	if (q|(r^-1))&1 != 0 {
		goto r
	}
I:
	if h == 72 {
		ap = s
		bv = o
		be = t
		goto s
	}
	if h&-129 != 67 {
		goto J
	}
	ba = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ba
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bb
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bb
	Fn9060(m, a+1584, a+576, a+560)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
K:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	fa = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	L = s
	N = 0
	U = dJ
	W = o
	V = t
	X = fa
t:
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = U
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = X
	if V != 0 {
		goto L
	}
	if N == 0 {
		goto M
	}
L:
	Fn10117(m)
	b = m.M
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dO
	Fn9116(m, a+1584, a+512)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
M:
	cg = *(*int32)(unsafe.Add(b, uint32(l)))
	if H&1 != 0 {
		A = y
		F = E
		goto N
	}
	ch = Fn10113(m, ae+8203, u)
	b = m.M
	A = 6
	F = base.F64_convert_i32_u(ch)
N:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = g
	ci = *(*int32)(unsafe.Add(b, uint32(d+cg)))
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g
	dT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dU
	Fn8454(m, a+1584, a+496, ci, a+480, a+464, a+448, a+432)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = B
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dV
	if B == 0 {
		goto u
	}
	fc = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	as = base.I32_trunc_sat_f64_u(fc)
	if B != 7 {
		goto O
	}
	if as == 0 {
		goto u
	}
O:
	at = Fn10114(m, u, 1)
	b = m.M
	au = d + at
	*(*uint8)(unsafe.Add(b, uint32(au)+16)) = uint8(L)
	*(*float64)(unsafe.Add(b, uint32(au)+8)) = W
	ck = Fn10113(m, ae+8195, at)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(ck)
	av = base.I32_wrap_i64(B)
	if av == 81 {
		goto P
	}
	if av != 72 {
		goto Q
	}
	cl = *(*int32)(unsafe.Add(b, uint32(d+as)+12))
	if cl == 0 {
		goto R
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dX
	Fn10157(m, a+1632, a+272, 97256, 6127224)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d3
	Fn9870(m, a+1648, a+256, a+240, a+224)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
S:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eb
v:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eF
	cw = *(*int32)(unsafe.Add(b, uint32(aa)+12))
	if cw == 0 {
		goto T
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eH
	Fn10157(m, a+1680, a+96, 111680, 6127368)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bl
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eL
	Fn9870(m, a+1584, a+80, a+64, a+48)
	b = m.M
	cy = m.ExcPending
	if cy == 0 {
		eM = *(*int64)(unsafe.Add(b, uint32(a)+1592))
		*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eM
		eN = *(*int64)(unsafe.Add(b, uint32(a)+1584))
		*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eN
		e = p
		y = A
		E = F
		H = 1
		goto o
	}
a:
	return
d:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aV
	goto e
c:
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = E
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if cR != 0 {
		goto U
	}
	e0 = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.I32_trunc_sat_f64_u(e0) == 0 {
		goto V
	}
U:
	Fn10117(m)
	b = m.M
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cT
	Fn9116(m, a+1584, a+1088)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
V:
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = z
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = z
	Fn8728(m, a+1872, a+1072, a+1056)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(a)+1880))
	if aj == 81 {
		goto W
	}
	if aj != 72 {
		goto X
	}
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	bO = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(e1))+12))
	if bO == 0 {
		goto Y
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cX
	Fn10157(m, a+1584, a+912, 97264, 6127440)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	e2 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = e2
	aG = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aI
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c0
	Fn9870(m, a+1856, a+896, a+880, a+864)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
Z:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(l0))) = c4
w:
	m.G0 = a + 3952
	return
D:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cM
	Fn9207(m, a+1584, a+1120)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cO
	eZ = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	I = d + base.I32_trunc_sat_f64_u(eZ)
	bI = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(bI) < 3 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(bJ) <= 2 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(b, uint32(I)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bK)+16))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = j
i:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if 1 < uint64(aF+-1) {
		goto ab
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		p = e
		goto f
	}
	goto c
E:
	if i&4398046511104 != 0 {
		ah = a + 1584
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
h:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aE
	goto i
aa:
	if j&4398046511104 != 0 {
		ai = a + 1552
		*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
ab:
	if aF == 0 {
		p = e
		goto f
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cQ
	bL = Fn10003(m, a+1104)
	b = m.M
	if bL == 0 {
		p = e
		goto f
	}
	goto c
x:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dl
	goto w
j:
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aT
	di = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dj
	aU = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aT
	Fn9179(m, a+1856, a+944, a+928)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto x
X:
	de = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = df
	Fn10157(m, a+1584, a+816, 97264, 6324648)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aQ
	aR = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aP
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dh
	Fn9870(m, l0, a+800, a+784, a+768)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto w
W:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c6
	Fn8778(m, a+1296, a+1040)
	b = m.M
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(aL+-1) {
		goto ac
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto y
	}
	goto j
Y:
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aJ
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c2
	aK = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aJ
	Fn9192(m, a+1856, a+848, a+832)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto Z
y:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = da
	Fn10157(m, a+1584, a+1008, 97264, 6127512)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = e3
	aM = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aO
	db = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dd
	Fn9870(m, a+1856, a+992, a+976, a+960)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto x
ac:
	if aL == 0 {
		goto j
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c8
	bS = Fn10003(m, a+1024)
	b = m.M
	if bS == 0 {
		goto j
	}
	goto y
s:
	aq = base.I32_trunc_sat_f64_u(bs)
	K = d + aq
	cb = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(cb) < 2 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(cc) <= 1 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(b, uint32(K)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cd)+8))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = k
l:
	T = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = T
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dK
	if base.I32_wrap_i64(T) != 0 {
		bh = T
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(aq)
	bg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bg
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dL
	Fn9424(m, a+1728, a+544, 1)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	bh = dM
ae:
	fb = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	L = ap
	N = 0
	U = bh
	W = bv
	V = be
	X = fb
	goto t
z:
	q = 0
	S = a8
	o = bu
	t = a9
	r = 1
	goto q
p:
	if h&-129 != 67 {
		goto af
	}
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = a5
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a5
	Fn9060(m, a+1584, a+640, a+624)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
ag:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	e8 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	a8 = dB
	bu = e8
	a9 = a3
	goto z
g:
	if h != 72 {
		a3 = n
		goto p
	}
	al = base.I32_trunc_sat_f64_u(bs)
	J = d + al
	b2 = *(*int32)(unsafe.Add(b, uint32(J)))
	if b2 == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if b3 == 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(J)+4))
	f = *(*int64)(unsafe.Add(b, uint32(d+b4)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto ah
	}
	am = 1
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(am)
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = f
	ap = am
	bv = base.F64_reinterpret_i64(f)
	be = n
	goto s
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(al)
	a2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a2
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dv
	ao = 0
	Fn9424(m, a+1584, a+704, ao)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	e7 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	q = ao
	S = dw
	o = e7
	t = n
	r = 1
	goto q
ah:
	if f&4398046511104 == 0 {
		goto ai
	}
	an = a + 1584
	*(*int64)(unsafe.Add(b, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	du = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1592)))
	e6 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	R = du
	bt = e6
aj:
	if base.I32_wrap_i64(R) != 0 {
		a8 = R
		bu = bt
		a9 = n
		goto z
	}
	goto b
ai:
	R = int64(uint64(f)>>43) & 255
	bt = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto aj
af:
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = a7
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a7
	Fn9878(m, a+1584, a+672, a+656)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ag
r:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dD
	Fn9207(m, a+1584, a+528)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	e9 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	L = s
	N = q&r ^ 1
	U = dE
	W = o
	V = t
	X = e9
	goto t
H:
	if (q|(r^-1))&1 == 0 {
		goto I
	}
	goto r
J:
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bc
	bd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bd
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bd
	Fn9878(m, a+1584, a+608, a+592)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto K
k:
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bf
	goto l
ad:
	if k&4398046511104 != 0 {
		ar = a + 1584
		*(*int64)(unsafe.Add(b, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
A:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eD
	goto v
m:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = D
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = D
	Fn9106(m, a+1584, a+320, a+304, a+288)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eB
	goto A
u:
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = A
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = F
	Fn10017(m, 42, 97192)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ep
	Fn10157(m, a+1616, a+160, 97256, 6324504)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ev
	Fn9870(m, a+1664, a+144, a+128, a+112)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto v
P:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ed
	Fn8778(m, a+1392, a+416)
	b = m.M
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(bi+-1) {
		goto ak
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto B
	}
	goto m
R:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = C
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = C
	Fn8733(m, a+1584, a+208, a+192, a+176)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d9
	goto S
B:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eh
	Fn10157(m, a+1584, a+384, 97256, 6127296)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bj
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = el
	Fn9870(m, a+1584, a+368, a+352, a+336)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = en
	goto A
ak:
	if bi == 0 {
		goto m
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ef
	cp = Fn10003(m, a+400)
	b = m.M
	if cp == 0 {
		goto m
	}
	goto B
T:
	w = Fn10049(m, bE, 72)
	b = m.M
	x = d + w
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = 2
	aw = 16
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = w + aw
	ax = 0
	*(*int32)(unsafe.Add(b, uint32(x))) = ax
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eP
	Fn10109(m, w, ax, a+32)
	b = m.M
	ay = 1
	*(*int32)(unsafe.Add(b, uint32(x))) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(w)
	bn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bn
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a))) = eS
	Fn9301(m, a+1584, a+aw, a)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eU
	e = p
	y = A
	E = F
	H = ay
	goto o
}
func Fn9096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, eC, bE, eD, eE, L, aE, z, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, aF, aG, aH, aI, bQ, bR, aJ, aK, ab, aL, bS, aM, bT int64
	var ac, eF, eG, N, aN, A, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, aO, aP, aQ, aR, b5, b6, aS, aT, ad, aU, b7, aV, b8, eH, eI int64
	var b9, eJ, eK, aW, eL, eM, eN, eO, ca, cb, eP, eQ, cc, eR, eS, eT int64
	var eU, eV, eW, cd, o, eX, eY, eZ, e0, e1, ce, cf, cg, e2, ch, B int64
	var ci, cj, e3, e4, e5, e6, ae, ck, cl, cm, e7, e8, e9, fa, fb, aX int64
	var r, cn, fc, fd, fe, co, ff, fg, fh, fi, C, cp, fj, fk, aY, cq int64
	var fl, fm, fn, fo, fp, fq, fr, cr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, cs, fE, fF, fG, fH, fI, s, ct, aZ, fJ, fK, fL int64
	var cu, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var cv, f1, f2, f3, f4, f5, cw int64
	var f6, b, e, d, j, g, cx, cy, l, p, f7, f8, f9, cz, af, a0 int32
	var cA, cB, cC, ag, cD, cE, cF, cG, a1, ah, ai, cH, cI, a2, cJ, cK int32
	var aj, ga, gb, gc, cL, cM, a3, a4, D, gd, a5, cN, cO, ge, cP, a6 int32
	var cQ, gf, gg, cR, ak, a7, cS, cT, cU, al, cV, cW, cX, cY, a8, am int32
	var an, cZ, c0, a9, c1, c2, ao, c3, c4, c5, c6, c7, ba, c8, c9, bb int32
	var gh, da, gi, db, dc, gj, gk, gl, dd, gm, bc, gn, gp, gq, bd, gr int32
	var gs, de, gt, gu, gv, df, gw, gx, dg, gy, gz, gA, gB, gC, gD, dh int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, di, dj int32
	var i, be, dk, gS, gT, dl, gU, dm, dn, gV, gW, gX, do, gY, bf, gZ int32
	var g0, g1, bg, g2, g3, dp, g4, g5, g6, O, dq, P, f, dr, E, g7 int32
	var g8, g9, ha, ds, hb, dt, ap, du, dv, hc, dw, aq, hd, ar, as, dx int32
	var Q, dy, dz, R, dA, bh, he, dB, bi, S, dC, dD, dE, hf, hg, hh int32
	var bj, hi, dF, at, hj, hk, hl, dG, au, dH, dI, hm, hn, ho, dJ, hp int32
	var dK, av, hq, aw, ax, dL, T, dM, dN, U, dO, bk, hr, dP, bl, V int32
	var dQ, dR, bm, hs, dS, dT, ht, dU, bn, hu, bo, dV, dW, bp, q, hv int32
	var hw, hx, dX, hy, bq, hz, hA, hB, dY, dZ, hC, hD, hE, d0, hF, d1 int32
	var ay, hG, az, aA, d2, W, d3, d4, X, d5, br, hH, d6, bs, Y, d7 int32
	var d8, bt, hI, d9, ea, hJ, eb, hK, hL, hM int32
	var hN, hO, hP, F, bu, ec, ed, c, h, ee, ef, Z, eg, eh, hQ, hR float64
	var G, bv, ei, ej, H, bw, hS, t, n, ek, el, aa, em, en, eo, u float64
	var v, ep, eq, hT, hU, hV, er, es, hW, hX, hY, I, bx, et, eu, J float64
	var k, hZ, h0, by, bz, h1, K, ev, ew, h2, aB, bA, bB, h3, h4, h5 float64
	var w, ex, h6, h7, aC, ey, bC, ez, h8, h9, ia, ib, ic, id, x, ie float64
	var ig, aD, eA, bD, eB, ih float64
	_ = ga
	y = 0
	f6 = m.G0
	b = f6 - 1104
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = y
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	hN = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(hN)
	j = e + d
	*(*int64)(unsafe.Add(a, uint32(j))) = y
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = y
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(eC)
	if g < 83 {
		l = 1
		goto l
	}
	if 85 <= uint32(g) {
		goto am
	}
	l = 2
l:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.I32_wrap_i64(bE)
	if 1 < uint32(p+-13) {
		goto an
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f7 != 1 {
		goto ao
	}
	hO = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = hO
ap:
	bu = float64(0)
	if base.F64_gt(F, bu)|base.F64_lt(F, bu) != 1 {
		c = bu
		goto m
	}
	if base.F64_ne(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aq
	}
	c = F
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto C
	}
	if base.F64_gt(c, float64(9.007199254740991e+15)) != 0 {
		goto C
	}
	h = base.F64_convert_i32_u(l)
	if base.F64_gt(c, float64(0)) == 0 {
		goto f
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto f
	}
	if base.F64_ne(h, h) != 0 {
		goto f
	}
	f9 = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), l)
	eg = base.F64_convert_i32_s(f9)
ar:
	eh = float64(0)
	if base.F64_ne(eg, eh) != 0 {
		goto as
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	ga = base.B2i32(ac == 0)
	if ac == 0 {
		bw = eh
		goto at
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gb != 1 {
		goto au
	}
	hQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = hQ
av:
	bv = float64(0)
	if base.F64_gt(G, bv)|base.F64_lt(G, bv) != 1 {
		H = bv
		goto n
	}
	if base.F64_ne(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aw
	}
	H = G
n:
	if base.F64_lt(H, float64(0)) != 0 {
		goto D
	}
	if base.F64_gt(H, float64(9.007199254740991e+15)) != 0 {
		goto D
	}
	bw = base.F64_mul(H, h)
at:
	hS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = base.I32_trunc_sat_f64_u(hS)
	cM = 2147483647
	if uint32(cL) < uint32(cM) {
		goto ax
	}
	a3 = cM
ay:
	a4 = e + a3
	D = *(*int32)(unsafe.Add(a, uint32(a4)))
	if D <= -1 {
		goto az
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = gd & 2147483647
	if 2147483645 < uint32(a5) {
		goto aA
	}
	t = base.F64_convert_i32_u(a5)
aB:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto E
	}
	cP = a5
	a6 = base.I32_trunc_sat_f64_s(t)
aC:
	if ac != 0 {
		goto F
	}
	if a6 < 0 {
		goto F
	}
	if base.F64_gt(c, base.F64_convert_i32_u(D)) != 0 {
		goto aD
	}
	cQ = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	ba = cQ
G:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ba
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bb = base.I32_trunc_sat_f64_s(c)
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3 + bb + 4
	if d == 0 {
		goto b
	}
	gh = 0
	da = *(*int32)(unsafe.Add(a, _consts[80]))
	if da == gh {
		goto b
	}
	if uint32(d) < uint32(da) {
		goto aF
	}
	gi = *(*int32)(unsafe.Add(a, _consts[81]))
	db = int32(uint32(d) >> 5)
	dc = gi + db&134217472 + db&224
	eH = *(*int64)(unsafe.Add(a, uint32(dc)))
	eI = *(*int64)(unsafe.Add(a, uint32(dc)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(eI^-1) == 0 {
		goto aG
	}
aF:
	gj = *(*int32)(unsafe.Add(a, _consts[82]))
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(gj+int32(uint32(d)>>9)))) = uint8(gk)
aG:
	if g < 1 {
		goto b
	}
	if uint32(g+-196) < 52 {
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, _consts[83]))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(gl+int32(uint32(d)>>4)))))
	if dd == g&255 {
		goto b
	}
	if dd == 246 {
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, _consts[84]))
	bc = int32(uint32(d) >> 13)
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm+bc))))
	switch gn + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
b:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	m.G0 = b + 1104
	return
am:
	if !(87 <= uint32(g)) {
		l = 4
		goto l
	}
	if g == 90 {
		goto aJ
	}
	cx = 8
aK:
	if g == 89 {
		goto aL
	}
	cy = cx
aM:
	l = cy
	goto l
aJ:
	cx = 4
	goto aK
aL:
	cy = 2
	goto aM
aN:
	if be == 0 {
		goto b
	}
	ih = *(*float64)(unsafe.Add(a, uint32(l2)))
	hM = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ih))+4))
	base.MemoryCopy(m, e+dk+8, e+hM+4, be)
	goto b
I:
	Fn10017(m, 45, 52128)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_lt(base.F64_div(float64(2.147483643e+09), base.F64_convert_i32_u(l)), base.F64_convert_i32_s(i)) != 0 {
		goto aO
	}
	be = i * l
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(be)
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	ck = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cl
	cm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cm
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e7
	dk = Fn8868(m, b+432, b+416, b+400)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dk + 4
	if d == 0 {
		goto c
	}
	gT = 0
	dl = *(*int32)(unsafe.Add(a, _consts[80]))
	if dl == gT {
		goto c
	}
	if uint32(d) < uint32(dl) {
		goto aP
	}
	gU = *(*int32)(unsafe.Add(a, _consts[81]))
	dm = int32(uint32(d) >> 5)
	dn = gU + dm&134217472 + dm&224
	e8 = *(*int64)(unsafe.Add(a, uint32(dn)))
	e9 = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	if e8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(e9^-1) == 0 {
		goto aQ
	}
aP:
	gV = *(*int32)(unsafe.Add(a, _consts[82]))
	gW = 1
	*(*uint8)(unsafe.Add(a, uint32(gV+int32(uint32(d)>>9)))) = uint8(gW)
aQ:
	if g < 1 {
		goto c
	}
	if uint32(g+-196) < 52 {
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, _consts[83]))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(d)>>4)))))
	if do == g&255 {
		goto c
	}
	if do == 246 {
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, _consts[84]))
	bf = int32(uint32(d) >> 13)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+bf))))
	switch gZ + -1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
c:
	if 11 < uint32(df) {
		goto aT
	}
	if p == g {
		goto aN
	}
	if i < 1 {
		goto b
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	O = e + base.I32_trunc_sat_f64_u(hZ)
	h0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dq = e + base.I32_trunc_sat_f64_u(h0)
	P = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	f = 0
aU:
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fb
	if 80 < P {
		goto aV
	}
	if P == 67 {
		goto J
	}
	if base.B2i32(P == 72) == 0 {
		goto K
	}
	by = base.F64_convert_i32_s(f)
	if -1 < f {
		E = f
		goto aW
	}
	if base.F64_gt(by, float64(0)) != 0 {
		goto aX
	}
	dr = 0
aY:
	E = dr
aW:
	if 2147483646 < uint32(E) {
		goto L
	}
	if base.F64_ne(by, base.F64_convert_i32_u(E)) != 0 {
		goto L
	}
	bz = float64(0)
	aX = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(g7) <= uint32(E) {
		C = aX
		K = bz
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(g8) <= uint32(E) {
		C = aX
		K = bz
		goto e
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+g9+E<<3)))
	if r == 0 {
		C = aX
		K = bz
		goto e
	}
	if 18444492273895866367 < uint64(r) {
		goto aZ
	}
	C = 1
	K = base.F64_reinterpret_i64(r)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = K
o:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if bj == 72 {
		goto a0
	}
	if bj == 81 {
		goto a1
	}
	if bj != 0 {
		goto a2
	}
	Fn10017(m, 42, 65952)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if base.F64_gt(base.F64_mul(k, base.F64_convert_i32_u(l)), float64(2.147483643e+09)) == 0 {
		goto a3
	}
	if base.F64_gt(k, float64(9.007199254740991e+15)) == 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = k
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ce
	cf = 4677458804000948224
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e2
	Fn9233(m, b+1072, b+592, b+576)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
a5:
	ch = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ch
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = B
	ci = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = B
	cj = 4680773281802878976
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	Fn9122(m, b+992, b+560, b+544, b+528, b+512)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e6
	Fn10015(m, b+496)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gN != 1 {
		goto a6
	}
	hX = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = hX
a7:
	bx = float64(0)
	if base.F64_gt(I, bx)|base.F64_lt(I, bx) != 1 {
		J = bx
		goto p
	}
	if base.F64_ne(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a8
	}
	J = I
p:
	if base.F64_lt(J, float64(0)) != 0 {
		goto I
	}
	if base.F64_gt(J, float64(9.007199254740991e+15)) != 0 {
		goto I
	}
	k = J
	goto M
N:
	Fn10017(m, 42, 52536)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn10017(m, 45, 52296)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn10017(m, 45, 52384)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn10017(m, 45, 52296)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 42, 52232)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 45, 52128)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 45, 52152)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 45, 52128)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b9
	df = p + -80
	if 11 < uint32(df) {
		goto bb
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eK
	gw = Fn9097(m, b+480)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	if uint32(g+-87) < 2 {
		goto bc
	}
	ep = float64(0)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = ep
	if uint32(p+-87) < 2 {
		goto be
	}
	eq = float64(0)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eq
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eM
	dg = Fn10151(m, b+464, b+448)
	a = m.M
	if dg != 2 {
		goto bg
	}
	goto N
ao:
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eE
	Fn9062(m, b+1088, b+16)
	a = m.M
	f8 = m.ExcPending
	if f8 == 0 {
		hP = *(*float64)(unsafe.Add(a, uint32(b)+1088))
		F = hP
		goto ap
	}
a:
	return
aq:
	ec = float64(0)
	ed = base.F64_trunc(F)
	if base.F64_eq(ed, ec) != 0 {
		c = ec
		goto m
	}
	c = ed
	goto m
f:
	L = base.I64_reinterpret_f64(h)
	aE = L << 1
	if aE == 0 {
		goto O
	}
	if base.F64_ne(h, h) != 0 {
		goto O
	}
	z = base.I64_reinterpret_f64(c)
	cz = 2047
	af = base.I32_wrap_i64(int64(uint64(z)>>52)) & cz
	if af != cz {
		goto bh
	}
O:
	ee = base.F64_mul(c, h)
	Z = base.F64_div(ee, ee)
i:
	eg = Z
	goto ar
bh:
	bF = z << 1
	if uint64(aE) < uint64(bF) {
		goto bi
	}
	if bF == aE {
		goto bj
	}
	ef = c
bk:
	Z = ef
	goto i
bi:
	a0 = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if af != 0 {
		goto bl
	}
	cA = 0
	bG = z << 12
	if bG < 0 {
		ag = cA
		goto bm
	}
	bH = bG
	cB = cA
bn:
	cC = cB + -1
	bI = bH << 1
	if -1 < bI {
		bH = bI
		cB = cC
		goto bn
	}
	ag = cC
bm:
	bJ = z << (uint(base.I64_extend_i32_u(1-ag)) % 64)
	if a0 != 0 {
		bL = bJ
		cD = ag
		goto P
	}
	bM = bJ
	cE = ag
bo:
	bN = L << 12
	if 0 <= bN {
		goto bp
	}
	a1 = 0
bq:
	aF = L << (uint(base.I64_extend_i32_u(1-a1)) % 64)
	aG = bM
	ah = cE
	ai = a1
br:
	if ah <= ai {
		aJ = aG
		a2 = ah
		goto Q
	}
	aH = aG
	cH = ah
bs:
	aI = aH - aF
	if aI <= -1 {
		bQ = aH
		goto R
	}
	if aI != 0 {
		bQ = aI
		goto R
	}
	Z = base.F64_mul(c, float64(0))
	goto i
bj:
	ef = base.F64_mul(c, float64(0))
	goto bk
P:
	aF = L&4503599627370495 | 4503599627370496
	aG = bL
	ah = cD
	ai = a0
	goto br
bl:
	bK = z&4503599627370495 | 4503599627370496
	if a0 == 0 {
		bM = bK
		cE = af
		goto bo
	}
	bL = bK
	cD = af
	goto P
bp:
	bO = bN
	cF = 0
bt:
	cG = cF + -1
	bP = bO << 1
	if -1 < bP {
		bO = bP
		cF = cG
		goto bt
	}
	a1 = cG
	goto bq
Q:
	aK = aJ - aF
	if aK <= -1 {
		ab = aJ
		goto S
	}
	if aK != 0 {
		ab = aK
		goto S
	}
	Z = base.F64_mul(c, float64(0))
	goto i
bu:
	aJ = bR
	a2 = ai
	goto Q
R:
	bR = bQ << 1
	cI = cH + -1
	if ai < cI {
		aH = bR
		cH = cI
		goto bs
	}
	goto bu
S:
	if 4503599627370495 < uint64(ab) {
		aM = ab
		aj = a2
		goto bv
	}
	aL = ab
	cJ = a2
bw:
	cK = cJ + -1
	bS = aL << 1
	if uint64(aL) < 2251799813685248 {
		aL = bS
		cJ = cK
		goto bw
	}
	aM = bS
	aj = cK
bv:
	if aj <= 0 {
		goto bx
	}
	bT = aM + -4503599627370496 | base.I64_extend_i32_u(aj)<<52
by:
	Z = base.F64_reinterpret_i64(bT | z&int64(-9223372036854775807-1))
	goto i
bx:
	bT = int64(uint64(aM) >> (uint(base.I64_extend_i32_u(1-aj)) % 64))
	goto by
au:
	eF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eG
	Fn9062(m, b+1088, b)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	G = hR
	goto av
aw:
	ei = float64(0)
	ej = base.F64_trunc(G)
	if base.F64_eq(ej, ei) != 0 {
		H = ei
		goto n
	}
	H = ej
	goto n
ax:
	a3 = cL
	goto ay
E:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bz
	}
	cN = 2147483647
bA:
	if base.F64_ne(t, t) != 0 {
		goto bB
	}
	cO = cN
bC:
	ge = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cP = ge & 2147483647
	a6 = cO
	goto aC
aA:
	t = float64(-1)
	goto aB
bz:
	cN = -2147483648
	goto bA
bB:
	cO = 0
	goto bC
F:
	if ac == 0 {
		goto bD
	}
	if base.F64_gt(base.F64_add(c, bw), base.F64_convert_i32_u(D)) == 0 {
		eo = bw
		goto T
	}
	Fn10017(m, 45, 52352)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	u = base.F64_div(eo, h)
	if base.B2i32(cP == 2147483646)|base.B2i32(-1 < a6) != 0 {
		goto bE
	}
	v = u
bF:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto U
	}
	c5 = base.I32_trunc_sat_f64_s(v)
bG:
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto V
	}
	ba = base.I32_trunc_sat_f64_s(u)
	goto G
bD:
	n = base.F64_convert_i32_u(D)
	if D == 0 {
		goto q
	}
	if base.F64_ne(n, n) != 0 {
		goto q
	}
	if base.F64_ne(h, h) != 0 {
		goto q
	}
	gg = base.I32_rem_u_s(D, l)
	em = base.F64_convert_i32_u(gg)
bH:
	if base.F64_ne(em, float64(0)) != 0 {
		goto ba
	}
	en = base.F64_sub(n, c)
	if base.F64_lt(en, float64(0)) != 0 {
		goto a9
	}
	eo = en
	goto T
q:
	N = base.I64_reinterpret_f64(h)
	aN = N << 1
	if aN == 0 {
		goto W
	}
	if base.F64_ne(h, h) != 0 {
		goto W
	}
	A = base.I64_reinterpret_f64(n)
	cR = 2047
	ak = base.I32_wrap_i64(int64(uint64(A)>>52)) & cR
	if ak != cR {
		goto bI
	}
W:
	ek = base.F64_mul(n, h)
	aa = base.F64_div(ek, ek)
j:
	em = aa
	goto bH
bI:
	bU = A << 1
	if uint64(aN) < uint64(bU) {
		goto bJ
	}
	if bU == aN {
		goto bK
	}
	el = n
bL:
	aa = el
	goto j
bJ:
	a7 = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if ak != 0 {
		goto bM
	}
	cS = 0
	bV = A << 12
	if bV < 0 {
		al = cS
		goto bN
	}
	bW = bV
	cT = cS
bO:
	cU = cT + -1
	bX = bW << 1
	if -1 < bX {
		bW = bX
		cT = cU
		goto bO
	}
	al = cU
bN:
	bY = A << (uint(base.I64_extend_i32_u(1-al)) % 64)
	if a7 != 0 {
		b0 = bY
		cV = al
		goto X
	}
	b1 = bY
	cW = al
bP:
	b2 = N << 12
	if 0 <= b2 {
		goto bQ
	}
	a8 = 0
bR:
	aO = N << (uint(base.I64_extend_i32_u(1-a8)) % 64)
	aP = b1
	am = cW
	an = a8
bS:
	if am <= an {
		aS = aP
		a9 = am
		goto Y
	}
	aQ = aP
	cZ = am
bT:
	aR = aQ - aO
	if aR <= -1 {
		b5 = aQ
		goto Z
	}
	if aR != 0 {
		b5 = aR
		goto Z
	}
	aa = base.F64_mul(n, float64(0))
	goto j
bK:
	el = base.F64_mul(n, float64(0))
	goto bL
X:
	aO = N&4503599627370495 | 4503599627370496
	aP = b0
	am = cV
	an = a7
	goto bS
bM:
	bZ = A&4503599627370495 | 4503599627370496
	if a7 == 0 {
		b1 = bZ
		cW = ak
		goto bP
	}
	b0 = bZ
	cV = ak
	goto X
bQ:
	b3 = b2
	cX = 0
bU:
	cY = cX + -1
	b4 = b3 << 1
	if -1 < b4 {
		b3 = b4
		cX = cY
		goto bU
	}
	a8 = cY
	goto bR
Y:
	aT = aS - aO
	if aT <= -1 {
		ad = aS
		goto aa
	}
	if aT != 0 {
		ad = aT
		goto aa
	}
	aa = base.F64_mul(n, float64(0))
	goto j
bV:
	aS = b6
	a9 = an
	goto Y
Z:
	b6 = b5 << 1
	c0 = cZ + -1
	if an < c0 {
		aQ = b6
		cZ = c0
		goto bT
	}
	goto bV
aa:
	if 4503599627370495 < uint64(ad) {
		aV = ad
		ao = a9
		goto bW
	}
	aU = ad
	c1 = a9
bX:
	c2 = c1 + -1
	b7 = aU << 1
	if uint64(aU) < 2251799813685248 {
		aU = b7
		c1 = c2
		goto bX
	}
	aV = b7
	ao = c2
bW:
	if ao <= 0 {
		goto bY
	}
	b8 = aV + -4503599627370496 | base.I64_extend_i32_u(ao)<<52
bZ:
	aa = base.F64_reinterpret_i64(b8 | A&int64(-9223372036854775807-1))
	goto j
bY:
	b8 = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(1-ao)) % 64))
	goto bZ
U:
	if base.F64_lt(v, float64(0)) != 0 {
		goto b0
	}
	c3 = 2147483647
b1:
	if base.F64_ne(v, v) != 0 {
		goto b2
	}
	c4 = c3
b3:
	c5 = c4
	goto bG
bE:
	v = float64(-1)
	goto bF
b0:
	c3 = -2147483648
	goto b1
b2:
	c4 = 0
	goto b3
V:
	if base.F64_lt(u, float64(0)) != 0 {
		goto b4
	}
	c6 = 2147483647
b5:
	if base.F64_ne(u, u) != 0 {
		goto b6
	}
	c7 = c6
b7:
	ba = c7
	goto G
b4:
	c6 = -2147483648
	goto b5
b6:
	c7 = 0
	goto b7
H:
	if base.F64_lt(c, float64(0)) != 0 {
		goto b8
	}
	c8 = 2147483647
b9:
	if base.F64_ne(c, c) != 0 {
		goto ca
	}
	c9 = c8
cb:
	bb = c9
	goto aE
b8:
	c8 = -2147483648
	goto b9
ca:
	c9 = 0
	goto cb
ab:
	gv = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(d)>>4)))) = uint8(g)
	goto b
aI:
	if d&8191 != 0 {
		goto b
	}
	goto ab
aH:
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[85]))
	bd = gq + bc*12
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	if gr&8 == gp {
		de = bc
		goto cc
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	de = gs
cc:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	gu = base.I32_rem_u_s(d-de<<13, gt)
	if gu == 0 {
		goto ab
	}
	goto b
bb:
	if p == 1 {
		goto cd
	}
	if p&-129 == 67 {
		goto h
	}
	if p < 6 {
		goto h
	}
	hT = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(bE&4294967295 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hT) != 0) != 0 {
		goto ce
	}
	goto h
bc:
	ep = float64(1)
	goto bd
be:
	eq = float64(1)
	goto bf
cf:
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eO
	i = gw
	goto g
bg:
	if dg == 0 {
		goto N
	}
	goto cf
ce:
	if p != 72 {
		goto cg
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eW
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 72
	hW = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	dh = base.I32_trunc_sat_f64_u(hW)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(dh)
	gE = *(*int32)(unsafe.Add(a, uint32(e+dh)))
	i = gE
	goto g
cd:
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ca
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cb
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ca
	gy = Fn10148(m, b+656, b+640)
	a = m.M
	if 1 < uint32(gy) {
		goto h
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc != 1 {
		goto ci
	}
	hU = *(*float64)(unsafe.Add(a, uint32(l2)))
	er = hU
cj:
	k = base.F64_trunc(er)
	goto M
ci:
	if base.I32_wrap_i64(cc) != 1 {
		goto ck
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eS
cl:
	hV = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	er = hV
	goto cj
ck:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eU
	Fn9062(m, b+1088, b+624)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto cl
cg:
	gA = *(*int32)(unsafe.Add(a, _consts[86]))
	if gA != 0 {
		es = float64(87744)
		goto cm
	}
	gB = Fn9340(m)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	es = base.F64_convert_i32_u(gB)
cm:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = es
	cd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cd
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	eX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	Fn9128(m, b+1056, b+720, b+704, b+688, b+672)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto ch
a6:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e1
	Fn9062(m, b+1088, b+608)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	hY = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	I = hY
	goto a7
a8:
	et = float64(0)
	eu = base.F64_trunc(I)
	if base.F64_eq(eu, et) != 0 {
		J = et
		goto p
	}
	J = eu
	goto p
a3:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	i = base.I32_trunc_sat_f64_s(k)
	goto g
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4677463202047459328
	goto a5
ac:
	if base.F64_lt(k, float64(0)) != 0 {
		goto cn
	}
	di = 2147483647
co:
	if base.F64_ne(k, k) != 0 {
		goto cp
	}
	dj = di
cq:
	i = dj
	goto g
cn:
	di = -2147483648
	goto co
cp:
	dj = 0
	goto cq
aO:
	Fn10017(m, 45, 52352)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	g6 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*uint8)(unsafe.Add(a, uint32(g6+int32(uint32(d)>>4)))) = uint8(g)
	goto c
aS:
	if d&8191 != 0 {
		goto c
	}
	goto ad
aR:
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[85]))
	bg = g1 + bf*12
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
	if g2&8 == g0 {
		dp = bf
		goto cr
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	dp = g3
cr:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	g5 = base.I32_rem_u_s(d-dp<<13, g4)
	if g5 == 0 {
		goto ad
	}
	goto c
aT:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if hu == 0 {
		goto b
	}
	if i < 1 {
		goto b
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bo = e + base.I32_trunc_sat_f64_u(h8)
	h9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dV = e + base.I32_trunc_sat_f64_u(h9)
	dW = 0
	bp = dW
	q = dW
cs:
	hv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(hv) <= uint32(q) {
		goto r
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(hw) <= uint32(q) {
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+(bp+hx))))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto ct
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = s
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aZ
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fL
	cu = aZ & 4294967295
	ia = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if 4294967293 < uint32(g+-89) {
		goto cu
	}
	if cu == 1 {
		goto cv
	}
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ia
	if cu != 1 {
		goto cw
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fN
cx:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fR
cv:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if bq == 72 {
		goto cy
	}
	if bq == 81 {
		goto cz
	}
	if bq != 0 {
		goto cA
	}
	Fn10017(m, 42, 65952)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(f)
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cq
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	fn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fn
	Fn9290(m, b+1088, b+192, b+176)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fp
	goto o
cB:
	ev = base.F64_convert_i32_s(f)
	if -1 < f {
		ap = f
		goto cC
	}
	if base.F64_gt(ev, float64(0)) != 0 {
		goto cD
	}
	dt = 0
cE:
	ap = dt
cC:
	ew = float64(0)
	cp = 0
	if base.F64_ne(ev, base.F64_convert_i32_u(ap)) != 0 {
		aY = cp
		bA = ew
		goto ae
	}
	du = *(*int32)(unsafe.Add(a, uint32(O)))
	if du != -1 {
		dE = du
		goto cF
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fk
	dv = b + 272
	hc = 0
	dw = *(*int32)(unsafe.Add(a, _consts[2]))
	h2 = *(*float64)(unsafe.Add(a, uint32(dv)))
	aq = dw + base.I32_trunc_sat_f64_u(h2)
	hd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	as = *(*int32)(unsafe.Add(a, uint32(dw+(hd-ar)+-4)))
	if hc <= as {
		goto cG
	}
	S = -1
t:
	dC = 0
	if dC < S {
		goto cH
	}
	dD = dC
cI:
	dE = dD
cF:
	if uint32(dE) <= uint32(ap) {
		aY = cp
		bA = ew
		goto ae
	}
	hf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(e+hf+ap)+4)))
	aY = 1
	bA = base.F64_convert_i32_u(hg)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bA
	goto o
af:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	C = fi
	K = h1
	goto e
L:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = by
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = co
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = co
	fh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fh
	Fn9290(m, b+1088, b+224, b+208)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto af
aZ:
	if r&4398046511104 == 0 {
		goto cJ
	}
	ds = b + 1088
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ds))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	goto af
J:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(f)
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cn
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cn
	fe = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fe
	Fn9060(m, b+1040, b+256, b+240)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto o
aV:
	if P == 81 {
		goto cB
	}
	if base.B2i32(P == 195) == 0 {
		goto K
	}
	goto J
aX:
	dr = -1
	goto aY
cJ:
	C = int64(uint64(r)>>43) & 255
	K = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto e
cD:
	dt = -1
	goto cE
cG:
	dx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if -1 < dx {
		bi = dx
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if 83 <= Q {
		goto cK
	}
	R = 1
v:
	dA = -1
	bh = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if dA < bh {
		goto cL
	}
	if as < ar {
		bi = dA
		goto u
	}
	aB = base.F64_floor(base.F64_div(base.F64_convert_i32_s(as-ar), base.F64_convert_i32_u(R)))
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	S = base.I32_trunc_sat_f64_s(aB)
	goto t
u:
	S = bi
	goto t
cK:
	if !(85 <= uint32(Q)) {
		R = 2
		goto v
	}
	if !(87 <= uint32(Q)) {
		R = 4
		goto v
	}
	if Q == 90 {
		goto cM
	}
	dy = 8
cN:
	if Q == 89 {
		goto cO
	}
	dz = dy
cP:
	R = dz
	goto v
cM:
	dy = 4
	goto cN
cO:
	dz = 2
	goto cP
cL:
	if as < bh*R+ar {
		goto cQ
	}
	dB = bh
cR:
	bi = dB
	goto u
ag:
	he = Fn10005(m, aB)
	a = m.M
	S = he
	goto t
cQ:
	dB = -1
	goto cR
cH:
	dD = S
	goto cI
d:
	dU = f + 1
	if dU < f {
		goto cS
	}
	bn = dU
cT:
	if bn < i {
		f = bn
		goto aU
	}
	goto b
a2:
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(f)
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	Fn9292(m, b+1088, b+64, b+48, b+32)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto d
a1:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if fx != 1 {
		goto cU
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	w = h4
cV:
	ex = base.F64_convert_i32_s(f)
	if -1 < f {
		au = f
		goto cW
	}
	if base.F64_gt(ex, float64(0)) != 0 {
		goto cX
	}
	dG = 0
cY:
	au = dG
cW:
	if base.F64_ne(ex, base.F64_convert_i32_u(au)) != 0 {
		goto d
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	dH = e + base.I32_trunc_sat_f64_u(h6)
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI != -1 {
		bm = dI
		goto ah
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(hm-hn+e)))
	if ho&2147483647 == 2147483646 {
		bm = 0
		goto ah
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fD
	dJ = b + 144
	hp = 0
	dK = *(*int32)(unsafe.Add(a, _consts[2]))
	h7 = *(*float64)(unsafe.Add(a, uint32(dJ)))
	av = dK + base.I32_trunc_sat_f64_u(h7)
	hq = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(dK+(hq-aw)+-4)))
	if hp <= ax {
		goto cZ
	}
	V = -1
w:
	dQ = 0
	if dQ < V {
		goto c0
	}
	dR = dQ
c1:
	bm = dR
ah:
	if uint32(bm) <= uint32(au) {
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto c2
	}
	dT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
c3:
	*(*uint8)(unsafe.Add(a, uint32(e+hs+au)+4)) = uint8(dT)
	goto d
a0:
	bB = base.F64_convert_i32_s(f)
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if -1 < f {
		at = f
		goto c4
	}
	if base.F64_gt(bB, float64(0)) != 0 {
		goto c5
	}
	dF = 0
c6:
	at = dF
c4:
	if 2147483646 < uint32(at) {
		goto ai
	}
	if base.F64_ne(bB, base.F64_convert_i32_u(at)) != 0 {
		goto ai
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fr
	Fn10112(m, base.I32_trunc_sat_f64_u(h3), at, b+80)
	a = m.M
	goto d
c5:
	dF = -1
	goto c6
ai:
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bB
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	fu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fs
	Fn9292(m, b+1088, b+128, b+112, b+96)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto d
cU:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if hk != 1 {
		goto c7
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fz
c8:
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	w = h5
	goto cV
c7:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fB
	Fn9062(m, b+1088, b+160)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto c8
cX:
	dG = -1
	goto cY
cZ:
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if -1 < dL {
		bl = dL
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	if 83 <= T {
		goto c9
	}
	U = 1
y:
	dO = -1
	bk = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if dO < bk {
		goto da
	}
	if ax < aw {
		bl = dO
		goto x
	}
	aC = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ax-aw), base.F64_convert_i32_u(U)))
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	V = base.I32_trunc_sat_f64_s(aC)
	goto w
x:
	V = bl
	goto w
c9:
	if !(85 <= uint32(T)) {
		U = 2
		goto y
	}
	if !(87 <= uint32(T)) {
		U = 4
		goto y
	}
	if T == 90 {
		goto db
	}
	dM = 8
dc:
	if T == 89 {
		goto dd
	}
	dN = dM
de:
	U = dN
	goto y
db:
	dM = 4
	goto dc
dd:
	dN = 2
	goto de
da:
	if ax < bk*U+aw {
		goto df
	}
	dP = bk
dg:
	bl = dP
	goto x
aj:
	hr = Fn10005(m, aC)
	a = m.M
	V = hr
	goto w
df:
	dP = -1
	goto dg
c0:
	dR = V
	goto c1
c2:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		dS = 0
		goto dh
	}
	ey = float64(4.294967296e+09)
	bC = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), ey)), w)
	if base.F64_lt(bC, float64(0)) != 0 {
		goto di
	}
	ez = bC
dj:
	dS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ez))
dh:
	dT = dS
	goto c3
di:
	ez = base.F64_add(bC, ey)
	goto dj
cS:
	bn = 2147483647
	goto cT
r:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ct
	goto s
ct:
	if s&4398046511104 != 0 {
		dX = b + 1088
		*(*int64)(unsafe.Add(a, uint32(dX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
cw:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fP
	Fn9062(m, b+752, b+384)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto cx
k:
	eb = q + 1
	if i != eb {
		bp = bp + 8
		q = eb
		goto cs
	}
	goto b
cA:
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(q)
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f1
	Fn9292(m, b+1088, b+320, b+304, b+288)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto k
cz:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if fU != 1 {
		goto dk
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	x = ic
dl:
	ie = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	dY = e + base.I32_trunc_sat_f64_u(ie)
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ != -1 {
		bt = dZ
		goto ak
	}
	hC = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(hC-hD+e)))
	if hE&2147483647 == 2147483646 {
		bt = 0
		goto ak
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f0
	d0 = b + 352
	hF = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[2]))
	ig = *(*float64)(unsafe.Add(a, uint32(d0)))
	ay = d1 + base.I32_trunc_sat_f64_u(ig)
	hG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d1+(hG-az)+-4)))
	if hF <= aA {
		goto dm
	}
	Y = -1
z:
	d7 = 0
	if d7 < Y {
		goto dn
	}
	d8 = d7
do:
	bt = d8
ak:
	if uint32(bt) <= uint32(q) {
		goto k
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto dp
	}
	ea = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
dq:
	*(*uint8)(unsafe.Add(a, uint32(e+(q+hI)+4))) = uint8(ea)
	goto k
cy:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fT
	ib = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Fn10112(m, base.I32_trunc_sat_f64_u(ib), q, b+336)
	a = m.M
	goto k
dk:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if hA != 1 {
		goto dr
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fW
ds:
	id = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	x = id
	goto dl
dr:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fY
	Fn9062(m, b+1088, b+368)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto ds
dm:
	d2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if -1 < d2 {
		bs = d2
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if 83 <= W {
		goto dt
	}
	X = 1
B:
	d5 = -1
	br = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if d5 < br {
		goto du
	}
	if aA < az {
		bs = d5
		goto A
	}
	aD = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aA-az), base.F64_convert_i32_u(X)))
	if base.F64_gt(aD, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(aD, float64(2.147483648e+09)) == 0 {
		goto al
	}
	Y = base.I32_trunc_sat_f64_s(aD)
	goto z
A:
	Y = bs
	goto z
dt:
	if !(85 <= uint32(W)) {
		X = 2
		goto B
	}
	if !(87 <= uint32(W)) {
		X = 4
		goto B
	}
	if W == 90 {
		goto dv
	}
	d3 = 8
dw:
	if W == 89 {
		goto dx
	}
	d4 = d3
dy:
	X = d4
	goto B
dv:
	d3 = 4
	goto dw
dx:
	d4 = 2
	goto dy
du:
	if aA < br*X+az {
		goto dz
	}
	d6 = br
dA:
	bs = d6
	goto A
al:
	hH = Fn10005(m, aD)
	a = m.M
	Y = hH
	goto z
dz:
	d6 = -1
	goto dA
dn:
	d8 = Y
	goto do
dp:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		d9 = 0
		goto dB
	}
	eA = float64(4.294967296e+09)
	bD = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), eA)), x)
	if base.F64_lt(bD, float64(0)) != 0 {
		goto dC
	}
	eB = bD
dD:
	d9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eB))
dB:
	ea = d9
	goto dq
dC:
	eB = base.F64_add(bD, eA)
	goto dD
}
func Fn10278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, c, a, e, f, g int32
	var h int64
	_ = e
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = Fn8704(m, 33555256, a)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	h = *(*int64)(unsafe.Add(b, uint32(a)))
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	g = base.I32_div_s(f, int32(1000000))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(h), float64(1000)), base.F64_convert_i32_s(g))
	m.G0 = a + c
	return
}
