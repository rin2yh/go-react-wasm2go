package p109

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p108"
	"unsafe"
)

func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ca, b, cb, cc, E, c, aj, cd, ce, cf, cg, ch, ci, cj, ck, ak int32
	var f, cl, g, F, cm, al, am, an, cn, co, cp, cq, ao, h, cr, i int32
	var G, cs, ap, aq, ar, ct, cu, cv, cw, as, j, cx, k, H, cy, at int32
	var au, av, cz, cA, cB, cC, cD, cE, cF, cG, aw, l, cH, n, I, cI int32
	var ax, ay, az, cJ, cK, cL, cM, cN, cO, cP, cQ, aA, aB, o, cR, p int32
	var J, cS, aC, aD, aE, cT, cU, cV, cW, cX, q, r, aF, cY, cZ, c0 int32
	var c1, c2, aG, s, c3, t, K, c4, aH, aI, aJ, c5, c6, c7, c8, c9 int32
	var da, db, dc, aK, u, dd, v, L, de, aL, aM, aN, df, dg, dh, aO int32
	var w, di, x, N, dj, aP, aQ, aR, dk, dl, dm, dn, aS, y, do, z int32
	var O, dp, aT, aU, aV, dq, dr, aW, A, ds, B, P, dt, aX, aY, aZ int32
	var du, dv, dw, dx, a0, C, dy, D, Q, dz, a1, a2, a3, dA, dB, dC int32
	var dD int32
	var d, dE, dF, dG, dH, dI, dJ, a4, a5, dK, dL, a6, a7, dM, dN, dO int64
	var dP, a8, a9, dQ, dR, dS, dT, ba, bb, dU, dV, bc, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, bd, be, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, R, S, bf, bg, ei, ej, bh, bi, ek, el, bj, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, T, U, bk, bl, ew, ex, ey int64
	var ez, eA, eB, eC, eD, bm, eE, bn, eF, eG, bo, bp, bq, eH, eI, br int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, V, W, bs, bt, eR, eS, bu, bv int64
	var eT, eU, bw, eV, eW, bx, by, eX, eY, bz, eZ, e0, e1, e2, e, bA int64
	var e3, e4, e5, e6, e7, e8, X, Y, bB, bC, e9, fa, fb, fc, bD, bE int64
	var fd, fe, ff, fg, fh, fi, fj, fk, bF, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, bG, bH, fA, fB, bI, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, Z, aa, bJ, bK, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, ab, ac, bL, bM, fS, fT, bN, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, ad, ae, bO, bP, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	var ge, gf, gg, gh, af, ag, bQ, bR, gi, gj, gk, gl, gm, gn, gp, gq int64
	var bS, bT, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, gG, ah, ai, bU, bV, gH, gI, gJ, gK int64
	var bW, bX, gL, gM, gN, gO, bY, bZ, gP, gQ, b0, b1, gR, gS, b2, b3 float64
	var b4, b5, gT, gU, gV, b6, b7, gW, gX, gY, gZ, b8, b9, g0, g1, g2 float64
	var g3, g4, g5, g6, g7 float64
	ca = m.G0
	b = ca - 4160
	m.G0 = b
	if 33030144 <= uint32(b+2112) {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cb-(b+2112)) < 131073 {
		goto i
	}
	Fn8678(m, b+2112)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
i:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dF
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = Fn10106(m, E, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aj)
	cd = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if cd == E {
		goto B
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dJ
	Fn9166(m, b+2064, b+1472, 135176, b+1456, 3149016, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cf == 0 {
		goto C
	}
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a5
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a4
	Fn9166(m, b+2096, b+1440, 158320, b+1424, 3149088, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a7
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a7
	Fn9166(m, b+1904, b+1408, 127936, b+1392, 3149160, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dP
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a8
	a9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a9
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a9
	Fn9166(m, b+1904, b+1376, 111704, b+1360, 3149232, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dT
	ba = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bb
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bb
	Fn9906(m, b+1856, b+1344, b+1328)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(bc+-1) {
		goto D
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto j
	}
c:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ed
	ao = 0
	gN = *(*float64)(unsafe.Add(a, uint32(l1)))
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ee == 7 {
		goto E
	}
	h = ao
F:
	if h == 0 {
		i = ao
		goto G
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cr
G:
	if i == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(G)>>16) != i {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ap = c + cs
	aq = G & 65535
	ar = aq << 3
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ef
	gO = *(*float64)(unsafe.Add(a, uint32(ap+ar+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gO
H:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = R
	bf = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = S
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bf
	Fn9870(m, b+1904, b+1200, b+1184, b+1168)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bh
	bi = 4635189178982727680
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bi
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bi
	Fn9906(m, b+1808, b+1152, b+1136)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bj+-1) {
		goto I
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto l
	}
b:
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
d:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bu
	bv = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bv
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	Fn9906(m, b+1696, b+848, b+832)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(bw+-1) {
		goto J
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) != 1 {
		goto e
	}
f:
	fM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fN
	aK = 0
	gY = *(*float64)(unsafe.Add(a, uint32(l1)))
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fO == 7 {
		goto K
	}
	u = aK
L:
	if u == 0 {
		v = aK
		goto M
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = dd
M:
	if v == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[4])))
	if int32(uint32(L)>>16) != v {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aL = c + de
	aM = L & 65535
	aN = aM << 3
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fP
	gZ = *(*float64)(unsafe.Add(a, uint32(aL+aN+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gZ
N:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ab
	bL = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fS
	Fn9870(m, b+1552, b+736, b+720, b+704)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bN+-1) {
		goto O
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto n
	}
g:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gd
	aS = 0
	g2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ge = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ge == 7 {
		goto P
	}
	y = aS
Q:
	if y == 0 {
		z = aS
		goto R
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = do
R:
	if z == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[5])))
	if int32(uint32(O)>>16) != z {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aT = c + dp
	aU = O & 65535
	aV = aU << 3
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gf
	g3 = *(*float64)(unsafe.Add(a, uint32(aT+aV+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = g3
S:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = af
	bQ = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ag
	gi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	Fn9870(m, b+1904, b+560, b+544, b+528)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gl
	aW = 0
	g4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gm == 7 {
		goto T
	}
	A = aW
U:
	if A == 0 {
		B = aW
		goto V
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = ds
V:
	if B == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[6])))
	if int32(uint32(P)>>16) != B {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aX = c + dt
	aY = P & 65535
	aZ = aY << 3
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gn
	g5 = *(*float64)(unsafe.Add(a, uint32(aX+aZ+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = g5
W:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bS
	gr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gs
	Fn9881(m, b+1904, b+496, b+480)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gu
	dw = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if dw == 0 {
		goto X
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gy
	Fn9166(m, b+1904, b+464, 127960, b+448, 3150528, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gC
	a0 = 0
	g6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gD == 7 {
		goto Y
	}
	C = a0
Z:
	if C == 0 {
		D = a0
		goto aa
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dy
aa:
	if D == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[7])))
	if int32(uint32(Q)>>16) != D {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a1 = c + dz
	a2 = Q & 65535
	a3 = a2 << 3
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gE
	g7 = *(*float64)(unsafe.Add(a, uint32(a1+a3+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = g7
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ai
	bU = 4681838158814380032
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	gH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	Fn9876(m, l0, b+416, b+400, b+384, b+368)
	a = m.M
	dB = m.ExcPending
	if dB == 0 {
		m.G0 = b + 4160
		return
	}
a:
	return
s:
	Fn10017(m, 42, 97192)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dZ
	ak = 0
	gL = *(*float64)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d0 == 7 {
		goto ae
	}
	f = ak
af:
	if f == 0 {
		g = ak
		goto ag
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = cl
ag:
	if g == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[8])))
	if int32(uint32(F)>>16) != g {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	al = c + cm
	am = F & 65535
	an = am << 3
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d1
	gM = *(*float64)(unsafe.Add(a, uint32(al+an+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gM
ah:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bd
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d5
	Fn9881(m, b+1904, b+1280, b+1264)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d7
	cp = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if cp == 0 {
		goto ad
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eb
	Fn9166(m, b+2048, b+1248, 127936, b+1232, 3149376, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
D:
	if bc == 0 {
		goto c
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dX
	ck = Fn10003(m, b+1312)
	a = m.M
	if ck == 0 {
		goto c
	}
	goto j
ae:
	f = base.I32_trunc_sat_f64_u(gL)
	goto af
t:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d3
	Fn9162(m, b+1904, b+1296, 277256, 3149304)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto ah
E:
	h = base.I32_trunc_sat_f64_u(gN)
	goto F
k:
	eg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eh
	Fn9162(m, b+1904, b+1216, 268080, 3149448)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto H
l:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = er
	as = 0
	gP = *(*float64)(unsafe.Add(a, uint32(l1)))
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if es == 7 {
		goto ai
	}
	j = as
aj:
	if j == 0 {
		k = as
		goto ak
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cx
ak:
	if k == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[9])))
	if int32(uint32(H)>>16) != k {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	at = c + cy
	au = H & 65535
	av = au << 3
	et = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = et
	gQ = *(*float64)(unsafe.Add(a, uint32(at+av+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gQ
al:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = T
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bk
	bl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ew
	Fn9870(m, b+2032, b+1088, b+1072, b+1056)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if cB == 0 {
		goto ac
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eB
	Fn9166(m, b+2016, b+1040, 111704, b+1024, 3149592, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eD
	Fn10157(m, b+1904, b+1008, 111704, 3149664)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bm
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eE
	if base.I32_wrap_i64(bm) == 0 {
		goto ab
	}
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bn
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eG
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bn
	Fn9166(m, b+2080, b+992, 368, b+976, 3149736, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bp
	bq = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bq
	eH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bp
	Fn9906(m, b+1744, b+960, b+944)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(br+-1) {
		goto am
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		goto h
	}
	goto b
I:
	if bj == 0 {
		goto b
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = en
	cw = Fn10003(m, b+1120)
	a = m.M
	if cw == 0 {
		goto b
	}
	goto l
ai:
	j = base.I32_trunc_sat_f64_u(gP)
	goto aj
u:
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ev
	Fn9162(m, b+1904, b+1104, 278800, 3149520)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto al
h:
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eM
	aw = 0
	gR = *(*float64)(unsafe.Add(a, uint32(l1)))
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eN == 7 {
		goto an
	}
	l = aw
ao:
	if l == 0 {
		n = aw
		goto ap
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cH
ap:
	if n == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[10])))
	if int32(uint32(I)>>16) != n {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ax = c + cI
	ay = I & 65535
	az = ay << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eO
	gS = *(*float64)(unsafe.Add(a, uint32(ax+az+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gS
aq:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = V
	bs = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = W
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bs
	Fn9870(m, b+1904, b+896, b+880, b+864)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
am:
	if br == 0 {
		goto h
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eK
	cG = Fn10003(m, b+928)
	a = m.M
	if cG != 0 {
		goto b
	}
	goto h
an:
	l = base.I32_trunc_sat_f64_u(gR)
	goto ao
v:
	eP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eQ
	Fn9162(m, b+1904, b+912, 268080, 3149808)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto aq
e:
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bx
	by = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = by
	eX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bx
	Fn9906(m, b+1664, b+800, b+784)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(bz+-1) {
		goto ar
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto f
	}
w:
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e2
	Fn10157(m, b+1904, b+352, 135176, 3149880)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bA
	if e == 0 {
		goto s
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	aA = base.I32_trunc_sat_f64_u(gT)
	if e != 7 {
		goto as
	}
	if aA == 0 {
		goto s
	}
as:
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e4
	aB = 0
	gU = *(*float64)(unsafe.Add(a, uint32(l1)))
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e5 == 7 {
		goto at
	}
	o = aB
au:
	if o == 0 {
		p = aB
		goto av
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cR
av:
	if p == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3149952+p<<2&28)))
	if int32(uint32(J)>>16) != p {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aC = c + cS
	aD = J & 65535
	aE = aD << 3
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	gV = *(*float64)(unsafe.Add(a, uint32(aC+aE+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gV
aw:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = X
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e9
	Fn9870(m, b+1904, b+320, b+304, b+288)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fc
	if base.I32_wrap_i64(e) != 72 {
		goto ax
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+aA)+12))
	if cV == 0 {
		goto ay
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	Fn10157(m, b+1952, b+208, 111680, 3150024)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fi
	Fn9870(m, b+1984, b+192, b+176, b+160)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
az:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fr
aA:
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bG
	bH = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bH
	fA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	Fn9906(m, b+1600, b+96, b+80)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(bI+-1) {
		goto aB
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto d
	}
y:
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fF
	aG = 0
	gW = *(*float64)(unsafe.Add(a, uint32(l1)))
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fG == 7 {
		goto aC
	}
	s = aG
aD:
	if s == 0 {
		t = aG
		goto aE
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = c3
aE:
	if t == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3150096+t<<2&28)))
	if int32(uint32(K)>>16) != t {
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aH = c + c4
	aI = K & 65535
	aJ = aI << 3
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fH
	gX = *(*float64)(unsafe.Add(a, uint32(aH+aJ+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = gX
aF:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Z
	bJ = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	Fn9870(m, b+1904, b+32, b+16, b)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto d
J:
	if bw == 0 {
		goto e
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eW
	cN = Fn10003(m, b+816)
	a = m.M
	if cN != 0 {
		goto f
	}
	goto e
ar:
	if bz == 0 {
		goto w
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e0
	cP = Fn10003(m, b+768)
	a = m.M
	if cP != 0 {
		goto f
	}
	goto w
at:
	o = base.I32_trunc_sat_f64_u(gU)
	goto au
x:
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e8
	Fn9162(m, b+1904, b+336, 278800, 3149952)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aw
ax:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ft
	Fn10157(m, b+1936, b+272, 111680, 6201312)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fz
	Fn9870(m, b+2000, b+256, b+240, b+224)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aA
ay:
	q = Fn10049(m, cL, 72)
	a = m.M
	r = c + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fk
	Fn10109(m, q, aF, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(q)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	Fn9301(m, b+1904, b+128, b+112)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fp
	goto az
aB:
	if bI == 0 {
		goto y
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fD
	c2 = Fn10003(m, b+64)
	a = m.M
	if c2 != 0 {
		goto d
	}
	goto y
aC:
	s = base.I32_trunc_sat_f64_u(gW)
	goto aD
z:
	fI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fJ
	Fn9162(m, b+1904, b+48, 268080, 3150096)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aF
K:
	u = base.I32_trunc_sat_f64_u(gY)
	goto L
m:
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fR
	Fn9162(m, b+1904, b+752, 264544, 3150168)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto N
X:
	Fn10017(m, 42, 96824)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fZ
	aO = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f0 == 7 {
		goto aH
	}
	w = aO
aI:
	if w == 0 {
		x = aO
		goto aJ
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = di
aJ:
	if x == 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[11])))
	if int32(uint32(N)>>16) != x {
		goto A
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aP = c + dj
	aQ = N & 65535
	aR = aQ << 3
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f1
	g1 = *(*float64)(unsafe.Add(a, uint32(aP+aR+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = g1
aK:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ad
	bO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bO
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ae
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	f5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f4
	Fn9870(m, b+1904, b+656, b+640, b+624)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f7
	dm = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if dm == 0 {
		goto aG
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gb
	Fn9166(m, b+1968, b+608, 158320, b+592, 3150312, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto g
O:
	if bN == 0 {
		goto g
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fV
	dh = Fn10003(m, b+688)
	a = m.M
	if dh == 0 {
		goto g
	}
	goto n
aH:
	w = base.I32_trunc_sat_f64_u(g0)
	goto aI
A:
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f3
	Fn9162(m, b+1904, b+672, 278800, 3150240)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aK
P:
	y = base.I32_trunc_sat_f64_u(g2)
	goto Q
o:
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gh
	Fn9162(m, b+1904, b+576, 268080, 3150384)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto S
T:
	A = base.I32_trunc_sat_f64_u(g4)
	goto U
p:
	gp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gq
	Fn9162(m, b+1904, b+512, 277016, 3150456)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto W
Y:
	C = base.I32_trunc_sat_f64_u(g6)
	goto Z
q:
	gF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gG
	Fn9162(m, b+1904, b+432, 245008, 3150600)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn3484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bS, b, bT, bU, bV, f, e, d, bW, bX, bY, z, bZ, b0, b1, b2 int32
	var A, b3, b4, b5, b6, B, b7, b8, b9, ca, C, cb, cc, cd, ce, D int32
	var cf, cg, ch, ci, cj, ck, E, F, cl, cm, cn, co, G, cp, cq, cr int32
	var cs, ct, H, cu, cv, cw, I, cx, cy, cz, cA, cB, cC, cD, J, K int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, L, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var N, O, c9, da, db, P, Q, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var c, dN, dO, R, dP, dQ, S, dR, dS, dT, dU, dV, T, dW, dX, U int64
	var V, dY, dZ, W, X, d0, d1, Y, d2, d3, Z, aa, d4, d5, ab, d6 int64
	var d7, q, d8, ac, d9, ea, ad, eb, ec, ae, af, ed, ee, ef, eg, eh int64
	var ag, ei, ej, ah, ek, el, ai, em, en, eo, aj, ep, eq, ak, er, es int64
	var al, et, am, eu, ev, an, ew, ex, ao, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, i, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ap, aq, ar int64
	var eR, eS, eT, eU, eV, eW, as, eX, eY, eZ, at, au, e0, e1, j, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, av int64
	var aw, ax, fi, fj, ay, az, fk, fl, fm, fn, fo, fp, fq, aA, aB, aC int64
	var fr, fs, aD, aE, ft, fu, fv, fw, fx, fy, fz, aF, aG, fA, fB, aH int64
	var aI, fC, fD, fE, fF, fG, fH, fI, aJ, aK, fJ, fK, fL, fM, fN, fO int64
	var fP, r, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aL, aM, fZ, f0, aN int64
	var aO, aP, f1, f2, aQ, f3, f4, f5, f6, f7, f8, f9, aR, aS, aT, ga int64
	var gb, aU, gc, gd, aV, ge, gf, gg, gh, gi, aW, aX, s, gj, aY, gk int64
	var gl, gm, k, aZ, a0, gn, gp, gq, gr, a1, gs, gt, gu, gv, a2, a3 int64
	var a4, gw, gx, a5, gy, gz, gA, l, a6, a7, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, a8, a9, ba, gK, gL, gM, bb, bc, bd, gN, gO, gP, gQ int64
	var be, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	var hm, bf, bg, bh, hn, ho, hp, hq, t, bi, hr, hs, ht, hu, bj, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, bk, bl, bm, hS, hT, hU, hV, bn, bo, bp int64
	var hW, hX, hY, bq, br, bs, hZ, h0, h1, h2, g, h3, n, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir, is, it, iu, o, iv, iw, ix, iy, bt, bu, bv, iz int64
	var iA, iB, iC, u, bw, iD, iE, iF, iG, h, iH, p, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, bx, by, bz, i4, i5, i6, i7, bA, bB int64
	var i8, bC, bD, bE, bF, i9, ja, jb, bG, bH, bI, jc, jd, je, bJ, jf float64
	var bK, jg, jh, ji, bL, bM, bN, bO, bP, bQ, v, w, bR, x, y float64
	bS = m.G0
	b = bS - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bT-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dO
	Fn10157(m, b+3552, b+1872, 125304, 5770896)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i8)
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bW + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695405926142705664
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bO
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bp
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	Fn10157(m, b+5616, b+704, 747848, 5771400)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	Fn3483(m, b+3392, l1, b+688)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bs+-1) {
		goto L
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto i
	}
j:
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iG
	Fn10157(m, b+5616, b+528, 747848, 5771688)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iH
	if h == 0 {
		goto M
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		p = h
		y = x
		goto k
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		p = h
		y = x
		goto k
	}
M:
	p = 67
	y = float64(831864)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = p
	if p&4294967167 != 67 {
		goto N
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iJ
O:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iO&4294967167 != 67 {
		goto P
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iQ
Q:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iW
	Fn10157(m, b+3472, b+480, 724936, 5771760)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iY
	Fn9896(m, b+3456, b+464)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iZ&4294967167 != 67 {
		goto R
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = i1
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = by
	bz = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695403108644159488
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695403314802589696
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i7
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bB
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bO = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bL
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ba
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gM
	Fn10157(m, b+5616, b+1040, 747848, 5771904)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	Fn3483(m, b+3344, l1, b+1024)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bd+-1) {
		goto S
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto o
	}
p:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hu
	Fn10157(m, b+5616, b+864, 747848, 5772192)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bj
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hv
	if bj&4294967167 != 67 {
		goto T
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hx
U:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hC&4294967167 != 67 {
		goto V
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hE
W:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	Fn10157(m, b+3488, b+816, 725136, 5772264)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hM
	Fn9896(m, b+3472, b+800)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hN&4294967167 != 67 {
		goto X
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hP
Y:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bl
	bm = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695403589680496640
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695403314802589696
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hV
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bo
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bL = float64(127448)
	goto n
d:
	a5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(P)
	Q = e + P
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[14]))))
	ji = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gA
	Fn10157(m, b+3488, b+368, 473728, 5771256)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	a6 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gE
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gF&4294967167 != 67 {
		goto Z
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gH
aa:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695402765046775808
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = s
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gj
	aY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(N)
	O = e + N
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gk
	jg = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jg
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gm
	Fn10157(m, b+3424, b+1696, 212688, 5773200)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	aZ = 4695041850354958336
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aZ
	a0 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aZ
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gr
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jh
	if a1&4294967167 != 67 {
		goto ab
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gt
ac:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a3
	a4 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695405376386891776
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4695405651264798720
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	s = 67
	bK = float64(833344)
	goto r
ad:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gd
	Fn10157(m, b+5616, b+1568, 747848, 5773344)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aV
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ge
	if aV&4294967167 != 67 {
		goto ae
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gg
af:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695406063581659136
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aT
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	aU = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aT
	c6 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c6 != 0 {
		goto ad
	}
	goto b
t:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4695405719984275456
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f9
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aQ
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f3 != aQ {
		goto ai
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jf, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f2
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto u
w:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aO
	aP = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695405032789508096
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695405238947938304
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f0
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto w
al:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	Fn10157(m, b+5616, b+1376, 444352, 5772480)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	cM = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cM == 0 {
		goto am
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fl
	Fn10157(m, b+3520, b+1344, 722640, 5772552)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fm&4294967167 != 67 {
		goto an
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fo
ao:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aB
	aC = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695403795838926848
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4695404208155787264
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aw
	ax = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695403795838926848
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4695404070716833792
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fh
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto x
e:
	bL = float64(127432)
	goto n
aq:
	if q == 0 {
		goto e
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	cJ = Fn10003(m, b+1056)
	a = m.M
	if cJ != 0 {
		goto q
	}
	goto e
f:
	bO = float64(127440)
	goto h
ar:
	if Z == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	cI = Fn10003(m, b+720)
	a = m.M
	if cI != 0 {
		goto m
	}
	goto f
as:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eU
	Fn10157(m, b+3536, b+400, 473728, 5771112)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cB != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jb))))
	bG = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bG
	bI = bG
au:
	if base.F64_eq(bI, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eE
	I = e + l1
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(I)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eF
	ja = *(*float64)(unsafe.Add(a, uint32(I)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = ja
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	Fn10157(m, b+3472, b+64, 45304, 5771040)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eM&4294967167 != 67 {
		goto av
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eO
aw:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aq
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695402352729915392
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695402627607822336
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eC
	Fn9072(m, b+5616, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cs
az:
	if H != 105 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = am
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ev
	an = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = am
	cu = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cu == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ex
	Fn10157(m, b+5616, b+1824, 747848, 5773272)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ey
	if ao&4294967167 != 67 {
		goto ah
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eA
	goto t
K:
	if f != 195 {
		goto aA
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cn
aB:
	if G != 117 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aj
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eq
	ak = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aj
	cp = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cp == 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = es
	Fn10157(m, b+5616, b+1760, 212688, 5773128)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = et
	if base.I32_wrap_i64(al) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cr = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i9))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cr)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = cj
aD:
	F = E & 65535
	if F == 105 {
		goto ag
	}
	if F != 110 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ag
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ej
	ah = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ag
	cl = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cl == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = el
	Fn10157(m, b+5616, b+1504, 748272, 5773056)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ai
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = em
	if ai&4294967167 != 67 {
		goto ak
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eo
	goto w
I:
	if f != 195 {
		goto aE
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = cd
aF:
	if D != 105 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ac
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ea
	ad = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ac
	cf = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cf == 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ec
	Fn10157(m, b+5616, b+1440, 444352, 5772336)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ae
	ch = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ch == 0 {
		goto al
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	Fn10157(m, b+3520, b+1408, 142880, 5772408)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ef&4294967167 != 67 {
		goto ap
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eh
	goto x
E:
	if f != 195 {
		goto aG
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b9
aH:
	if C != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aa
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d5
	ab = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	cb = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cb == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d7
	Fn10157(m, b+5616, b+1072, 723208, 5771832)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = q
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d8
	if 1 < uint64(q+-1) {
		goto aq
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = b5
aJ:
	if B != 116 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = X
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d1
	Y = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	b7 = Fn10130(m, b+768, b+752)
	a = m.M
	if b7 == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	Fn10157(m, b+3536, b+736, 723208, 5771328)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(Z+-1) {
		goto ar
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = b1
aL:
	if A != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = T
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	U = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	b3 = Fn10130(m, b+432, b+416)
	a = m.M
	if b3 != 0 {
		goto as
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = V
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	W = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	b4 = Fn10130(m, b+160, b+144)
	a = m.M
	if b4 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695405926142705664
	goto c
G:
	if f != 195 {
		goto aM
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = bX
aN:
	if z != 105 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = R
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dQ
	S = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	bZ = Fn10130(m, b+128, b+112)
	a = m.M
	if bZ == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	Fn10157(m, b+3536, b+96, 232304, 5770968)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dT&4294967167 != 67 {
		goto ax
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dV
	goto z
aM:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = bY
	goto aN
aK:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = b2
	goto aL
aI:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = b6
	goto aJ
aG:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = ca
	goto aH
aE:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = ce
	goto aF
aC:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = ck
	goto aD
aA:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = co
	goto aB
ay:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = ct
	goto az
av:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	Fn9072(m, b+5616, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(J)
	K = e + J
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[16]))))
	jc = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eZ
	Fn10157(m, b+3456, b+272, 473728, 5771184)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e5
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e6&4294967167 != 67 {
		goto aO
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e8
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fb
	jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695402352729915392
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(as) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bH) != 1 {
		goto d
	}
	goto y
at:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eW
	Fn9872(m, b+3520, b+384)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	as = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if as != 1 {
		goto aQ
	}
	bI = bH
	goto au
aO:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	Fn9072(m, b+5616, b+176)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aP
am:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fs
	Fn10157(m, b+5616, b+1312, 444352, 5772624)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	cQ = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cQ == 0 {
		goto aR
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fu
	Fn10157(m, b+3520, b+1280, 206696, 5772696)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fv&4294967167 != 67 {
		goto aS
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fx
aT:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695404345594740736
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fq
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ao
aR:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fB
	Fn10157(m, b+5616, b+1248, 444352, 5772768)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aH
	cU = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cU == 0 {
		goto aU
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn10157(m, b+3520, b+1216, 137896, 5772840)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fE&4294967167 != 67 {
		goto aV
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fG
aW:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695404620472647680
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fz
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	L = e + l1
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fJ
	je = *(*float64)(unsafe.Add(a, uint32(L)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = je
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fL
	Fn10157(m, b+3504, b+1184, 444352, 5772912)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if r == 0 {
		goto A
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if r != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bJ
aY:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fU&4294967167 != 67 {
		goto aZ
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fW
a0:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695404895350554624
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aW
A:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	Fn10157(m, b+3472, b+1136, 444352, 5772984)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fT
	goto aY
aZ:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fY
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto a0
v:
	s = 195
	bK = float64(0)
	goto r
ai:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f7
	c3 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 1 {
		goto s
	}
	goto v
ae:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gi
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto af
ab:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gv
	Fn9072(m, b+2912, b+1616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ac
Z:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gJ
	Fn9072(m, b+5616, b+288)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aa
o:
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gQ
	Fn10157(m, b+5616, b+992, 747848, 5771976)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = be
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gR
	if be&4294967167 != 67 {
		goto a1
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gT
a2:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gY&4294967167 != 67 {
		goto a3
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g0
a4:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g6
	Fn10157(m, b+3488, b+944, 725136, 5772048)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g8
	Fn9896(m, b+3472, b+928)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g9&4294967167 != 67 {
		goto a5
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hb
a6:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hh
	Fn10157(m, b+3440, b+896, 760424, 5772120)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hi&4294967167 != 67 {
		goto a7
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hk
a8:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bg
	bh = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695403589680496640
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695403314802589696
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hq
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = t
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bi
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bi
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bd == 0 {
		goto p
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gO
	dh = Fn10003(m, b+1008)
	a = m.M
	if dh == 0 {
		goto p
	}
	goto o
a1:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gV
	Fn9072(m, b+5616, b+976)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto a2
a3:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g2
	Fn9072(m, b+5616, b+960)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a4
a5:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hd
	Fn9072(m, b+5616, b+912)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a6
a7:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hm
	Fn9072(m, b+5616, b+880)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a8
T:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hz
	Fn9072(m, b+5616, b+848)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto U
V:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hG
	Fn9072(m, b+5616, b+832)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto W
X:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hR
	Fn9072(m, b+5616, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto Y
i:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h2
	Fn10157(m, b+5616, b+656, 747848, 5771472)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h3
	if g == 0 {
		goto a9
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		n = g
		w = v
		goto B
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		n = g
		w = v
		goto B
	}
a9:
	n = 67
	w = float64(831864)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = n
	if n&4294967167 != 67 {
		goto ba
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h5
bb:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ia&4294967167 != 67 {
		goto bc
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ic
bd:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ij
	Fn10157(m, b+3472, b+608, 724936, 5771544)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = il
	Fn9896(m, b+3456, b+592)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if im&4294967167 != 67 {
		goto be
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = io
bf:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iu
	Fn10157(m, b+3424, b+560, 760424, 5771616)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if o == 0 {
		goto bg
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if o != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4695403452241543168
bh:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iw
bi:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bu
	bv = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695403108644159488
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695403314802589696
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iC
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = u
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bw
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bw
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bs == 0 {
		goto j
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h0
	dy = Fn10003(m, b+672)
	a = m.M
	if dy == 0 {
		goto j
	}
	goto i
ba:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h7
	Fn9072(m, b+5616, b+640)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bb
bc:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ie
	Fn9072(m, b+5616, b+624)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bd
be:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iq
	Fn9072(m, b+5616, b+576)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bf
bj:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	Fn9072(m, b+2912, b+544)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = o
	if o&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iL
	Fn9072(m, b+5616, b+512)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto O
P:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iS
	Fn9072(m, b+5616, b+496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto Q
R:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i3
	Fn9072(m, b+5616, b+448)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bS, b, bT, bU, bV, f, e, d, bW, bX, bY, A, bZ, b0, b1, b2 int32
	var B, b3, b4, b5, b6, C, b7, b8, b9, ca, D, cb, cc, cd, ce, E int32
	var cf, cg, ch, ci, cj, ck, F, G, cl, cm, cn, co, H, cp, cq, cr int32
	var cs, ct, I, cu, cv, cw, J, cx, cy, cz, cA, cB, cC, cD, K, L int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, N, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var O, P, c9, da, db, Q, R, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var c, dN, dO, S, dP, dQ, T, dR, dS, dT, dU, dV, U, dW, dX, V int64
	var W, dY, dZ, X, Y, d0, d1, Z, d2, d3, aa, ab, d4, d5, ac, d6 int64
	var d7, s, d8, ad, d9, ea, ae, eb, ec, af, ag, ed, ee, ef, eg, eh int64
	var ah, ei, ej, ai, ek, el, aj, em, en, eo, ak, ep, eq, al, er, es int64
	var am, et, an, eu, ev, ao, ew, ex, ap, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, i, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, aq, ar, eR int64
	var eS, as, eT, eU, eV, eW, at, eX, eY, eZ, au, av, e0, e1, j, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aw int64
	var ax, ay, fi, fj, az, aA, fk, fl, fm, fn, fo, fp, fq, aB, aC, aD int64
	var fr, fs, aE, aF, ft, fu, fv, fw, fx, fy, fz, aG, aH, aI, fA, fB int64
	var aJ, aK, fC, fD, fE, fF, fG, fH, fI, aL, aM, aN, fJ, fK, fL, fM int64
	var fN, fO, fP, t, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aO, aP, fZ int64
	var f0, aQ, aR, aS, f1, f2, aT, f3, f4, f5, f6, f7, f8, f9, aU, aV int64
	var aW, ga, gb, aX, gc, gd, aY, ge, gf, gg, gh, gi, aZ, a0, a1, gj int64
	var a2, gk, gl, gm, k, a3, a4, gn, gp, gq, gr, a5, gs, gt, gu, gv int64
	var a6, a7, gw, gx, a8, a9, gy, gz, gA, l, ba, bb, gB, gC, gD, gE int64
	var gF, gG, gH, gI, gJ, bc, bd, be, gK, gL, gM, bf, bg, bh, gN, gO int64
	var gP, gQ, bi, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int64
	var hk, hl, hm, bj, bk, hn, ho, n, bl, hp, hq, bm, hr, hs, ht, hu int64
	var bn, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, bo, bp, hS, hT, u, hU, hV, bq int64
	var br, hW, hX, hY, bs, bt, bu, hZ, h0, h1, h2, g, h3, o, h4, h5 int64
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, p, iv, iw, ix, iy, bv, bw, iz int64
	var iA, q, bx, iB, iC, by, iD, iE, iF, iG, h, iH, r, iI, iJ, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, bz, bA, i4, i5, v, i6, i7, bB int64
	var i8, bC, bD, bE, bF, i9, ja, jb, bG, bH, bI, jc, jd, je, bJ, jf float64
	var bK, jg, jh, ji, bL, bM, bN, bO, bP, bQ, w, x, bR, y, z float64
	bS = m.G0
	b = bS - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bT-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dO
	Fn10157(m, b+3552, b+1872, 125304, 5655408)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i8)
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bW + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694810196998881280
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bO
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = br
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	Fn10157(m, b+5616, b+704, 747848, 5655912)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	Fn3607(m, b+3392, l1, b+688)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bu+-1) {
		goto L
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto i
	}
j:
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iG
	Fn10157(m, b+5616, b+528, 747848, 5656200)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iH
	if h == 0 {
		goto M
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		r = h
		z = y
		goto k
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		r = h
		z = y
		goto k
	}
M:
	r = 67
	z = float64(763512)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = r
	if r&4294967167 != 67 {
		goto N
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iJ
O:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iO&4294967167 != 67 {
		goto P
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iQ
Q:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iW
	Fn10157(m, b+3472, b+480, 724936, 5656272)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iY
	Fn9896(m, b+3456, b+464)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iZ&4294967167 != 67 {
		goto R
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = i1
l:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4694805317916033024
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i5
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4676634170280116224
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = v
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bB
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bO = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bL
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = be
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gM
	Fn10157(m, b+5616, b+1040, 747848, 5656416)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bf
	Fn3607(m, b+3344, l1, b+1024)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bh+-1) {
		goto S
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto o
	}
p:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hu
	Fn10157(m, b+5616, b+864, 747848, 5656704)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bn
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hv
	if bn&4294967167 != 67 {
		goto T
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hx
U:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hC&4294967167 != 67 {
		goto V
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hE
W:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	Fn10157(m, b+3488, b+816, 725136, 5656776)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hM
	Fn9896(m, b+3472, b+800)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hN&4294967167 != 67 {
		goto X
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hP
Y:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694805867671846912
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hT
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4676634170280116224
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = u
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bq
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bL = float64(127448)
	goto n
d:
	a9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[14]))))
	ji = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gA
	Fn10157(m, b+3488, b+368, 473728, 5655768)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	ba = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gE
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gF&4294967167 != 67 {
		goto Z
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gH
aa:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4694804493282312192
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bK
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a1
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gj
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	O = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(O)
	P = e + O
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gk
	jg = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jg
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gm
	Fn10157(m, b+3424, b+1696, 212688, 5657712)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	a3 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a3
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gr
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jh
	if a5&4294967167 != 67 {
		goto ab
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gt
ac:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4694809372365160448
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gx
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bK = float64(763976)
	goto r
ad:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gd
	Fn10157(m, b+5616, b+1568, 747848, 5657856)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aY
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ge
	if aY&4294967167 != 67 {
		goto ae
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gg
af:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4694810471876788224
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aW
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	aX = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aW
	c6 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c6 != 0 {
		goto ad
	}
	goto b
t:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4694809784682020864
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f9
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aT
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f3 != aT {
		goto ai
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jf, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f2
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto u
w:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aR
	aS = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4694808547731439616
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4694808822609346560
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f0
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto w
al:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	Fn10157(m, b+5616, b+1376, 444352, 5656992)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	cM = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cM == 0 {
		goto am
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fl
	Fn10157(m, b+3520, b+1344, 722640, 5657064)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fm&4294967167 != 67 {
		goto an
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fo
ao:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aC
	aD = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694806279988707328
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4694806898463997952
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ax
	ay = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694806279988707328
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4694806554866614272
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fh
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto x
e:
	bL = float64(127432)
	goto n
aq:
	if s == 0 {
		goto e
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	cJ = Fn10003(m, b+1056)
	a = m.M
	if cJ != 0 {
		goto q
	}
	goto e
f:
	bO = float64(127440)
	goto h
ar:
	if aa == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	cI = Fn10003(m, b+720)
	a = m.M
	if cI != 0 {
		goto m
	}
	goto f
as:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eU
	Fn10157(m, b+3536, b+400, 473728, 5655624)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cB != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jb))))
	bG = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bG
	bI = bG
au:
	if base.F64_eq(bI, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eE
	J = e + l1
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eF
	ja = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = ja
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	Fn10157(m, b+3472, b+64, 45304, 5655552)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eM&4294967167 != 67 {
		goto av
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eO
aw:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694803806087544832
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eS
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4694804287123881984
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = as
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eC
	Fn9072(m, b+5616, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cs
az:
	if I != 105 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = an
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ev
	ao = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = an
	cu = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cu == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ex
	Fn10157(m, b+5616, b+1824, 747848, 5657784)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ap
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ey
	if ap&4294967167 != 67 {
		goto ah
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eA
	goto t
K:
	if f != 195 {
		goto aA
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cn
aB:
	if H != 117 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ak
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eq
	al = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ak
	cp = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cp == 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = es
	Fn10157(m, b+5616, b+1760, 212688, 5657640)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = am
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = et
	if base.I32_wrap_i64(am) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cr = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i9))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cr)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cj
aD:
	G = F & 65535
	if G == 105 {
		goto ag
	}
	if G != 110 {
		goto b
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ah
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ej
	ai = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ah
	cl = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cl == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = el
	Fn10157(m, b+5616, b+1504, 748272, 5657568)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aj
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = em
	if aj&4294967167 != 67 {
		goto ak
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eo
	goto w
I:
	if f != 195 {
		goto aE
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = cd
aF:
	if E != 105 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ad
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ea
	ae = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ad
	cf = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cf == 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ec
	Fn10157(m, b+5616, b+1440, 444352, 5656848)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = af
	ch = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ch == 0 {
		goto al
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	Fn10157(m, b+3520, b+1408, 142880, 5656920)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ef&4294967167 != 67 {
		goto ap
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eh
	goto x
E:
	if f != 195 {
		goto aG
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b9
aH:
	if D != 116 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ab
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d5
	ac = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	cb = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cb == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d7
	Fn10157(m, b+5616, b+1072, 723208, 5656344)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = s
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d8
	if 1 < uint64(s+-1) {
		goto aq
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b5
aJ:
	if C != 116 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Y
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d1
	Z = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	b7 = Fn10130(m, b+768, b+752)
	a = m.M
	if b7 == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	Fn10157(m, b+3536, b+736, 723208, 5655840)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(aa+-1) {
		goto ar
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = b1
aL:
	if B != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = U
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	V = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	b3 = Fn10130(m, b+432, b+416)
	a = m.M
	if b3 != 0 {
		goto as
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = W
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	X = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	b4 = Fn10130(m, b+160, b+144)
	a = m.M
	if b4 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694810196998881280
	goto c
G:
	if f != 195 {
		goto aM
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bX
aN:
	if A != 105 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = S
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dQ
	T = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	bZ = Fn10130(m, b+128, b+112)
	a = m.M
	if bZ == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	Fn10157(m, b+3536, b+96, 232304, 5655480)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dT&4294967167 != 67 {
		goto ax
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dV
	goto z
aM:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bY
	goto aN
aK:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = b2
	goto aL
aI:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b6
	goto aJ
aG:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = ca
	goto aH
aE:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = ce
	goto aF
aC:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = ck
	goto aD
aA:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = co
	goto aB
ay:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = ct
	goto az
av:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	Fn9072(m, b+5616, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(K)
	L = e + K
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[16]))))
	jc = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eZ
	Fn10157(m, b+3456, b+272, 473728, 5655696)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e5
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e6&4294967167 != 67 {
		goto aO
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e8
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fb
	jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694803806087544832
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(at) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bH) != 1 {
		goto d
	}
	goto y
at:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eW
	Fn9872(m, b+3520, b+384)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	at = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if at != 1 {
		goto aQ
	}
	bI = bH
	goto au
aO:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	Fn9072(m, b+5616, b+176)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aP
am:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fs
	Fn10157(m, b+5616, b+1312, 444352, 5657136)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	cQ = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cQ == 0 {
		goto aR
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fu
	Fn10157(m, b+3520, b+1280, 206696, 5657208)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fv&4294967167 != 67 {
		goto aS
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fx
aT:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aH
	aI = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694806279988707328
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4694807242061381632
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fq
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ao
aR:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fB
	Fn10157(m, b+5616, b+1248, 444352, 5657280)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aJ
	cU = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cU == 0 {
		goto aU
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn10157(m, b+3520, b+1216, 137896, 5657352)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fE&4294967167 != 67 {
		goto aV
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fG
aW:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aM
	aN = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694807585658765312
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4694807860536672256
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fz
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	N = e + l1
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(N)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fJ
	je = *(*float64)(unsafe.Add(a, uint32(N)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = je
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fL
	Fn10157(m, b+3504, b+1184, 444352, 5657424)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if t == 0 {
		goto A
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if t != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bJ
aY:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fU&4294967167 != 67 {
		goto aZ
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fW
a0:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4694808341573009408
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aW
A:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	Fn10157(m, b+3472, b+1136, 444352, 5657496)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fT
	goto aY
aZ:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fY
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto a0
v:
	bK = float64(0)
	goto r
ai:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f7
	c3 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 1 {
		goto s
	}
	goto v
ae:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gi
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto af
ab:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gv
	Fn9072(m, b+2912, b+1616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ac
Z:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gJ
	Fn9072(m, b+5616, b+288)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aa
o:
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gQ
	Fn10157(m, b+5616, b+992, 747848, 5656488)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bi
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gR
	if bi&4294967167 != 67 {
		goto a1
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gT
a2:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gY&4294967167 != 67 {
		goto a3
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g0
a4:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g6
	Fn10157(m, b+3488, b+944, 725136, 5656560)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g8
	Fn9896(m, b+3472, b+928)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g9&4294967167 != 67 {
		goto a5
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hb
a6:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hh
	Fn10157(m, b+3440, b+896, 760424, 5656632)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hi&4294967167 != 67 {
		goto a7
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hk
a8:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4694805867671846912
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ho
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = n
	bl = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bl
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = n
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bm
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bm
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bh == 0 {
		goto p
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gO
	dh = Fn10003(m, b+1008)
	a = m.M
	if dh == 0 {
		goto p
	}
	goto o
a1:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gV
	Fn9072(m, b+5616, b+976)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto a2
a3:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g2
	Fn9072(m, b+5616, b+960)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a4
a5:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hd
	Fn9072(m, b+5616, b+912)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a6
a7:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hm
	Fn9072(m, b+5616, b+880)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a8
T:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hz
	Fn9072(m, b+5616, b+848)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto U
V:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hG
	Fn9072(m, b+5616, b+832)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto W
X:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hR
	Fn9072(m, b+5616, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto Y
i:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h2
	Fn10157(m, b+5616, b+656, 747848, 5655984)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h3
	if g == 0 {
		goto a9
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		o = g
		x = w
		goto B
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		o = g
		x = w
		goto B
	}
a9:
	o = 67
	x = float64(763512)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = o
	if o&4294967167 != 67 {
		goto ba
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h5
bb:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ia&4294967167 != 67 {
		goto bc
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ic
bd:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ij
	Fn10157(m, b+3472, b+608, 724936, 5656056)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = il
	Fn9896(m, b+3456, b+592)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if im&4294967167 != 67 {
		goto be
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = io
bf:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iu
	Fn10157(m, b+3424, b+560, 760424, 5656128)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if p == 0 {
		goto bg
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if p != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4693781741310050304
bh:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iw
bi:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4694805317916033024
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iA
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = q
	bx = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bx
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = q
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = by
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = by
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bu == 0 {
		goto j
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h0
	dy = Fn10003(m, b+672)
	a = m.M
	if dy == 0 {
		goto j
	}
	goto i
ba:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h7
	Fn9072(m, b+5616, b+640)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bb
bc:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ie
	Fn9072(m, b+5616, b+624)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bd
be:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iq
	Fn9072(m, b+5616, b+576)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bf
bj:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	Fn9072(m, b+2912, b+544)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = p
	if p&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iL
	Fn9072(m, b+5616, b+512)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto O
P:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iS
	Fn9072(m, b+5616, b+496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto Q
R:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i3
	Fn9072(m, b+5616, b+448)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bT, b, bU, bV, bW, f, e, d, bX, bY, bZ, C, b0, b1, b2, b3 int32
	var D, b4, b5, b6, b7, E, b8, b9, ca, cb, F, cc, cd, ce, cf, G int32
	var cg, ch, ci, cj, ck, cl, H, I, cm, cn, co, cp, J, cq, cr, cs int32
	var ct, cu, K, cv, cw, cx, L, cy, cz, cA, cB, cC, cD, cE, N, O int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, P, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var Q, R, da, db, dc, S, T, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var c, dO, dP, U, dQ, dR, V, dS, dT, dU, dV, dW, W, dX, dY, X int64
	var Y, dZ, d0, Z, aa, d1, d2, ab, d3, d4, ac, ad, d5, d6, ae, d7 int64
	var d8, u, d9, af, ea, eb, ag, ec, ed, ah, ai, ee, ef, eg, eh, ei int64
	var aj, ej, ek, ak, el, em, al, en, eo, ep, am, eq, er, an, es, et int64
	var ao, eu, ap, ev, ew, aq, ex, ey, ar, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, k, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, as, at, v int64
	var eS, eT, eU, eV, eW, eX, au, eY, eZ, e0, av, aw, e1, e2, l, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, ax, fc, fd, fe, ff, fg, fh, fi int64
	var ay, az, fj, fk, aA, aB, fl, fm, fn, fo, fp, fq, fr, aC, aD, fs int64
	var ft, aE, aF, fu, fv, fw, fx, fy, fz, fA, aG, aH, aI, fB, fC, aJ int64
	var aK, fD, fE, fF, fG, fH, fI, fJ, aL, aM, aN, fK, fL, fM, fN, fO int64
	var fP, fQ, w, fR, fS, fT, fU, fV, fW, fX, fY, fZ, aO, aP, aQ, f0 int64
	var f1, aR, aS, aT, f2, f3, aU, f4, f5, f6, f7, f8, f9, ga, aV, aW int64
	var aX, aY, gb, gc, aZ, gd, ge, a0, gf, gg, gh, gi, gj, a1, a2, a3 int64
	var a4, gk, a5, gl, gm, gn, n, a6, a7, gp, gq, gr, gs, a8, gt, gu int64
	var gv, gw, a9, ba, x, gx, gy, bb, gz, gA, gB, o, bc, bd, gC, gD int64
	var gE, gF, gG, gH, gI, gJ, gK, be, bf, bg, bh, gL, gM, gN, bi, bj int64
	var bk, gO, gP, gQ, gR, bl, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, bm, bn, g, ho, hp, hq, hr, bo, hs, ht int64
	var hu, hv, bp, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, bq, br, p, hT, hU, hV int64
	var hW, bs, bt, hX, hY, hZ, bu, bv, bw, h0, h1, h2, h3, h, h4, q int64
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im, in, io, ip, iq, ir, is, it, iu, iv, r, iw, ix, iy, iz, bx int64
	var by, i, iA, iB, iC, iD, bz, iE, iF, iG, iH, j, iI, s, iJ, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, bA, bB, t, i5, i6, i7, i8, bC int64
	var i9, bD, bE, bF, bG, ja, jb, jc, bH, bI, bJ, jd, je, jf, bK, jg float64
	var bL, jh, ji, jj, bM, bN, bO, bP, bQ, bR, y, z, bS, A, B float64
	bT = m.G0
	b = bT - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bU-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dP
	Fn10157(m, b+3552, b+1872, 125304, 5694720)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i9)
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bX + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694998831962521600
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bP
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bt
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hZ
	Fn10157(m, b+5616, b+704, 747848, 5695224)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	Fn4153(m, b+3392, l1, b+688)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bw+-1) {
		goto L
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto i
	}
j:
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iH
	Fn10157(m, b+5616, b+528, 747848, 5695512)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iI
	if j == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		s = j
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		s = j
		B = A
		goto k
	}
M:
	s = 195
	B = float64(785480)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto N
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iK
O:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iP&4294967167 != 67 {
		goto P
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iR
Q:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iX
	Fn10157(m, b+3472, b+480, 724936, 5695584)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iZ
	Fn9896(m, b+3456, b+464)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i0&4294967167 != 67 {
		goto R
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = i2
l:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bB
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4694994777513394176
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4694995052391301120
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bC
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bP = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bM
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bh
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gN
	Fn10157(m, b+5616, b+1040, 747848, 5695728)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	Fn4153(m, b+3344, l1, b+1024)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bk+-1) {
		goto S
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto o
	}
p:
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hv
	Fn10157(m, b+5616, b+864, 747848, 5696016)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bp
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hw
	if bp&4294967167 != 67 {
		goto T
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hy
U:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hD&4294967167 != 67 {
		goto V
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hF
W:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hL
	Fn10157(m, b+3488, b+816, 725136, 5696088)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hN
	Fn9896(m, b+3472, b+800)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hO&4294967167 != 67 {
		goto X
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hQ
Y:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = br
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694995189830254592
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4694995670866591744
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bs
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bM = float64(127448)
	goto n
d:
	bb = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(S)
	T = e + S
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[14]))))
	jj = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gB
	Fn10157(m, b+3488, b+368, 473728, 5695080)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	bc = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gF
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gG&4294967167 != 67 {
		goto Z
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gI
aa:
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4694993884160196608
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bL
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a4
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gk
	a5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gl
	jh = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jh
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gn
	Fn10157(m, b+3424, b+1696, 212688, 5697024)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	a6 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a6
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gs
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ji = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ji
	if a8&4294967167 != 67 {
		goto ab
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gu
ac:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ba
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4694998419645661184
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bL = float64(474904)
	goto r
ad:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ge
	Fn10157(m, b+5616, b+1568, 747848, 5697168)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a0
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gf
	if a0&4294967167 != 67 {
		goto ae
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gh
af:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4694999038120951808
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aY
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gc
	aZ = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aY
	c7 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c7 != 0 {
		goto ad
	}
	goto b
t:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4694998625804091392
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ga
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aU
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f4 != aU {
		goto ai
	}
	jg = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jg, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f3
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto u
w:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4694997938609324032
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4694998144767754240
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f1
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto w
al:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fk
	Fn10157(m, b+5616, b+1376, 444352, 5696304)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	cN = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cN == 0 {
		goto am
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fm
	Fn10157(m, b+3520, b+1344, 722640, 5696376)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fn&4294967167 != 67 {
		goto an
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fp
ao:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694995808305545216
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4694996564219789312
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694995808305545216
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4694996083183452160
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fi
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto x
e:
	bM = float64(127432)
	goto n
aq:
	if u == 0 {
		goto e
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fg
	cK = Fn10003(m, b+1056)
	a = m.M
	if cK != 0 {
		goto q
	}
	goto e
f:
	bP = float64(127440)
	goto h
ar:
	if ac == 0 {
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fe
	cJ = Fn10003(m, b+720)
	a = m.M
	if cJ != 0 {
		goto m
	}
	goto f
as:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	Fn10157(m, b+3536, b+400, 473728, 5694936)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cC != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cD = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jc))))
	bH = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bH
	bJ = bH
au:
	if base.F64_eq(bJ, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eF
	L = e + l1
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eG
	jb = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jb
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	Fn10157(m, b+3472, b+64, 45304, 5694864)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eN&4294967167 != 67 {
		goto av
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eP
aw:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = at
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694993334404382720
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4694993678001766400
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	Fn9072(m, b+5616, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = ct
az:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ew
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	cv = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cv == 0 {
		goto b
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ey
	Fn10157(m, b+5616, b+1824, 747848, 5697096)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ez
	if ar&4294967167 != 67 {
		goto ah
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eB
	goto t
K:
	if f != 195 {
		goto aA
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = co
aB:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = er
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	cq = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cq == 0 {
		goto b
	}
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = et
	Fn10157(m, b+5616, b+1760, 212688, 5696952)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eu
	if base.I32_wrap_i64(ao) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	ja = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cs = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ja))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cs)
	goto u
J:
	if f != 195 {
		goto aC
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ck
aD:
	I = H & 65535
	if I == 105 {
		goto ag
	}
	if I != 110 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aj
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ek
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	cm = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cm == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = em
	Fn10157(m, b+5616, b+1504, 748272, 5696880)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = en
	if al&4294967167 != 67 {
		goto ak
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ep
	goto w
I:
	if f != 195 {
		goto aE
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = ce
aF:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = af
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eb
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	cg = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cg == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ed
	Fn10157(m, b+5616, b+1440, 444352, 5696160)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	ci = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ci == 0 {
		goto al
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ef
	Fn10157(m, b+3520, b+1408, 142880, 5696232)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if eg&4294967167 != 67 {
		goto ap
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ei
	goto x
E:
	if f != 195 {
		goto aG
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = ca
aH:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d6
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	cc = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cc == 0 {
		goto b
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d8
	Fn10157(m, b+5616, b+1072, 723208, 5695656)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d9
	if 1 < uint64(u+-1) {
		goto aq
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b6
aJ:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d2
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	b8 = Fn10130(m, b+768, b+752)
	a = m.M
	if b8 == 0 {
		goto b
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d4
	Fn10157(m, b+3536, b+736, 723208, 5695152)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ac+-1) {
		goto ar
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b2
aL:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = W
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b4 = Fn10130(m, b+432, b+416)
	a = m.M
	if b4 != 0 {
		goto as
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Y
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d0
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	b5 = Fn10130(m, b+160, b+144)
	a = m.M
	if b5 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694998831962521600
	goto c
G:
	if f != 195 {
		goto aM
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bY
aN:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = U
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dR
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	b0 = Fn10130(m, b+128, b+112)
	a = m.M
	if b0 == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	Fn10157(m, b+3536, b+96, 232304, 5694792)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dU&4294967167 != 67 {
		goto ax
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dW
	goto z
aM:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bZ
	goto aN
aK:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b3
	goto aL
aI:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b7
	goto aJ
aG:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = cb
	goto aH
aE:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cf
	goto aF
aC:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cl
	goto aD
aA:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cp
	goto aB
ay:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cu
	goto az
av:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	Fn9072(m, b+5616, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(N)
	O = e + N
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[16]))))
	jd = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e0
	Fn10157(m, b+3456, b+272, 473728, 5695008)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e2
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e6
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e7&4294967167 != 67 {
		goto aO
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e9
aP:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fc
	je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694993334404382720
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bI) != 1 {
		goto d
	}
	goto y
at:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	Fn9872(m, b+3520, b+384)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bJ = bI
	goto au
aO:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fb
	Fn9072(m, b+5616, b+176)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aP
am:
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ft
	Fn10157(m, b+5616, b+1312, 444352, 5696448)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	cR = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cR == 0 {
		goto aR
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fv
	Fn10157(m, b+3520, b+1280, 206696, 5696520)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fw&4294967167 != 67 {
		goto aS
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fy
aT:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694995808305545216
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4694997045256126464
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fr
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ao
aR:
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fC
	Fn10157(m, b+5616, b+1248, 444352, 5696592)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aJ
	cV = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cV == 0 {
		goto aU
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fE
	Fn10157(m, b+3520, b+1216, 137896, 5696664)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fF&4294967167 != 67 {
		goto aV
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fH
aW:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694997320134033408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4694997526292463616
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fA
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fK
	jf = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jf
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fM
	Fn10157(m, b+3504, b+1184, 444352, 5696736)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fQ
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if w == 0 {
		goto A
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if w != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bK
aY:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fV&4294967167 != 67 {
		goto aZ
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fX
a0:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4694997801170370560
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fJ
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aW
A:
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fS
	Fn10157(m, b+3472, b+1136, 444352, 5696808)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fU
	goto aY
aZ:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fZ
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto a0
v:
	bL = float64(0)
	goto r
ai:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f8
	c4 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 1 {
		goto s
	}
	goto v
ae:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gj
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto af
ab:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gw
	Fn9072(m, b+2912, b+1616)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ac
Z:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gK
	Fn9072(m, b+5616, b+288)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aa
o:
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gR
	Fn10157(m, b+5616, b+992, 747848, 5695800)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bl
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gS
	if bl&4294967167 != 67 {
		goto a1
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gU
a2:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gZ&4294967167 != 67 {
		goto a3
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g1
a4:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g7
	Fn10157(m, b+3488, b+944, 725136, 5695872)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g9
	Fn9896(m, b+3472, b+928)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if ha&4294967167 != 67 {
		goto a5
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hc
a6:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hi
	Fn10157(m, b+3440, b+896, 760424, 5695944)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hj&4294967167 != 67 {
		goto a7
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hl
a8:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bn
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4694995189830254592
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4694995464708161536
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bo
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bo
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bk == 0 {
		goto p
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gP
	di = Fn10003(m, b+1008)
	a = m.M
	if di == 0 {
		goto p
	}
	goto o
a1:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gW
	Fn9072(m, b+5616, b+976)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a2
a3:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g3
	Fn9072(m, b+5616, b+960)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a4
a5:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = he
	Fn9072(m, b+5616, b+912)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto a6
a7:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hn
	Fn9072(m, b+5616, b+880)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a8
T:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hA
	Fn9072(m, b+5616, b+848)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto U
V:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hH
	Fn9072(m, b+5616, b+832)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto W
X:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hS
	Fn9072(m, b+5616, b+784)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto Y
i:
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h3
	Fn10157(m, b+5616, b+656, 747848, 5695296)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h4
	if h == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		q = h
		z = y
		goto B
	}
a9:
	q = 195
	z = float64(785480)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto ba
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h6
bb:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ib&4294967167 != 67 {
		goto bc
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = id
bd:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ik
	Fn10157(m, b+3472, b+608, 724936, 5695368)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = im
	Fn9896(m, b+3456, b+592)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if in&4294967167 != 67 {
		goto be
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ip
bf:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iv
	Fn10157(m, b+3424, b+560, 760424, 5695440)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if r == 0 {
		goto bg
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if r != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bS) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4694987561968336896
bh:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ix
bi:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = by
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4694994296477057024
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4694994571354963968
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bz
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bz
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bw == 0 {
		goto j
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h1
	dz = Fn10003(m, b+672)
	a = m.M
	if dz == 0 {
		goto j
	}
	goto i
ba:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h8
	Fn9072(m, b+5616, b+640)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bb
bc:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ig
	Fn9072(m, b+5616, b+624)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bd
be:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ir
	Fn9072(m, b+5616, b+576)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bf
bj:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iz
	Fn9072(m, b+2912, b+544)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	if r&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iM
	Fn9072(m, b+5616, b+512)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto O
P:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iT
	Fn9072(m, b+5616, b+496)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto Q
R:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i4
	Fn9072(m, b+5616, b+448)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, bX, bY, bZ, f, e, d, b0, b1, b2, C, b3, b4, b5, b6 int32
	var D, b7, b8, b9, ca, E, cb, cc, cd, ce, F, cf, cg, ch, ci, G int32
	var cj, ck, cl, cm, cn, co, H, I, cp, cq, cr, cs, J, ct, cu, cv int32
	var cw, cx, K, cy, cz, cA, L, N, cB, cC, cD, cE, cF, cG, cH, O int32
	var P, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, Q, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, R, S, dd, de, df, T, U, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var c, dR, dS, V, dT, dU, W, dV, dW, dX, dY, dZ, X, d0, d1, Y int64
	var Z, d2, d3, aa, ab, d4, d5, ac, d6, d7, ad, ae, d8, d9, af, ea int64
	var eb, u, ec, ag, ed, ee, ah, ef, eg, ai, aj, eh, ei, ej, ek, el int64
	var ak, em, en, al, eo, ep, am, eq, er, es, an, et, eu, ao, ev, ew int64
	var ap, ex, aq, ey, ez, ar, eA, eB, as, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, k, eM, eN, eO, eP, eQ, eR, eS, eT, eU, at, au, v int64
	var eV, eW, eX, eY, eZ, e0, av, e1, e2, e3, aw, ax, e4, e5, l, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ay, ff, fg, fh, fi, fj, fk, fl int64
	var az, aA, aB, fm, fn, aC, aD, fo, fp, fq, fr, fs, ft, fu, aE, aF int64
	var aG, fv, fw, aH, aI, fx, fy, fz, fA, fB, fC, fD, aJ, aK, aL, fE int64
	var fF, aM, aN, fG, fH, fI, fJ, fK, fL, fM, aO, aP, aQ, fN, fO, fP int64
	var fQ, fR, fS, fT, w, fU, fV, fW, fX, fY, fZ, f0, f1, f2, aR, aS int64
	var aT, f3, f4, aU, aV, aW, f5, f6, aX, f7, f8, f9, ga, gb, gc, gd int64
	var aY, aZ, a0, a1, ge, gf, a2, gg, gh, a3, gi, gj, gk, gl, gm, a4 int64
	var a5, a6, a7, gn, a8, gp, gq, gr, n, a9, ba, gs, gt, gu, gv, bb int64
	var gw, gx, gy, gz, bc, bd, x, gA, gB, be, gC, gD, gE, o, bf, bg int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, bh, bi, bj, bk, gO, gP, gQ int64
	var bl, bm, bn, gR, gS, gT, gU, bo, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, bp, bq, g, hr, hs, ht, hu, br int64
	var hv, hw, hx, hy, bs, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, bt, bu, p, hW int64
	var hX, hY, hZ, bv, bw, h0, h1, h2, bx, by, bz, h3, h4, h5, h6, h int64
	var h7, q, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, r, iz, iA, iB int64
	var iC, bA, bB, i, iD, iE, iF, iG, bC, iH, iI, iJ, iK, j, iL, s int64
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, bD, bE, t, i8, i9, ja, jb, bF int64
	var jc, bG, bH, bI, bJ, jd, je, jf, bK, bL, bM, jg, jh, ji, bN, jj float64
	var bO, jk, jl, jm, bP, bQ, bR, bS, bT, bU, y, z, bV, A, B float64
	bW = m.G0
	b = bW - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dS
	Fn10157(m, b+3552, b+1872, 125304, 5672832)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(jc)
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch b0 + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694606375030882304
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bS
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bw
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h2
	Fn10157(m, b+5616, b+704, 747848, 5673336)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	Fn4570(m, b+3392, l1, b+688)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bz+-1) {
		goto L
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto i
	}
j:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iK
	Fn10157(m, b+5616, b+528, 747848, 5673624)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iL
	if j == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		s = j
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		s = j
		B = A
		goto k
	}
M:
	s = 195
	B = float64(3152)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto N
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iN
O:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iS&4294967167 != 67 {
		goto P
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iU
Q:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i0
	Fn10157(m, b+3472, b+480, 724936, 5673696)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i2
	Fn9896(m, b+3456, b+464)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i3&4294967167 != 67 {
		goto R
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = i5
l:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bE
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4694889636713988096
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4694889980311371776
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bF
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bS = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bP
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bk
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gQ
	Fn10157(m, b+5616, b+1040, 747848, 5673840)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bl
	Fn4570(m, b+3344, l1, b+1024)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bn+-1) {
		goto S
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto o
	}
p:
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hy
	Fn10157(m, b+5616, b+864, 747848, 5674128)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hz
	if bs&4294967167 != 67 {
		goto T
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hB
U:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hG&4294967167 != 67 {
		goto V
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hI
W:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hO
	Fn10157(m, b+3488, b+816, 725136, 5674200)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hQ
	Fn9896(m, b+3472, b+800)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hR&4294967167 != 67 {
		goto X
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hT
Y:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bu
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694890117750325248
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4694889980311371776
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bv
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bP = float64(127448)
	goto n
d:
	be = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	T = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(T)
	U = e + T
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))))
	jm = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gE
	Fn10157(m, b+3488, b+368, 473728, 5673192)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	bf = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gI
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gJ&4294967167 != 67 {
		goto Z
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gL
aa:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4694889293116604416
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bO
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a7
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gn
	a8 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(R)
	S = e + R
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gp
	jk = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jk
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gr
	Fn10157(m, b+3424, b+1696, 212688, 5675136)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	a9 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a9
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gv
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	jl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jl
	if bb&4294967167 != 67 {
		goto ab
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gx
ac:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bd
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4694892248054104064
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bO = float64(474904)
	goto r
ad:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gh
	Fn10157(m, b+5616, b+1568, 747848, 5675280)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a3
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gi
	if a3&4294967167 != 67 {
		goto ae
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gk
af:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4694892660370964480
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a1
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gf
	a2 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a1
	da = Fn10130(m, b+1600, b+1584)
	a = m.M
	if da != 0 {
		goto ad
	}
	goto b
t:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4694892454212534272
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gd
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aX
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f7 != aX {
		goto ai
	}
	jj = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jj, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f6
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto u
w:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4694891835737243648
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f4
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto w
al:
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fn
	Fn10157(m, b+5616, b+1376, 444352, 5674416)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aC
	cQ = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cQ == 0 {
		goto am
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fp
	Fn10157(m, b+3520, b+1344, 722640, 5674488)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fq&4294967167 != 67 {
		goto an
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fs
ao:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694890667506139136
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694890323908755456
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fl
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto x
e:
	bP = float64(127432)
	goto n
aq:
	if u == 0 {
		goto e
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fj
	cN = Fn10003(m, b+1056)
	a = m.M
	if cN != 0 {
		goto q
	}
	goto e
f:
	bS = float64(127440)
	goto h
ar:
	if ad == 0 {
		goto f
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fh
	cM = Fn10003(m, b+720)
	a = m.M
	if cM != 0 {
		goto m
	}
	goto f
as:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eY
	Fn10157(m, b+3536, b+400, 473728, 5673048)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cF != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cG = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jf))))
	bK = base.F64_convert_i32_u(cG)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bK
	bM = bK
au:
	if base.F64_eq(bM, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(L)
	N = e + L
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[18]))))
	je = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	Fn10157(m, b+3456, b+64, 45304, 5672976)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	Fn9870(m, b+3440, b+48, b+32, b+16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if eQ&4294967167 != 67 {
		goto av
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eS
aw:
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = au
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694888880799744000
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4694889155677650944
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	Fn9072(m, b+5616, b+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cw
az:
	if K != 105 {
		goto b
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aq
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ez
	ar = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aq
	cy = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cy == 0 {
		goto b
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eB
	Fn10157(m, b+5616, b+1824, 747848, 5675208)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = as
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eC
	if as&4294967167 != 67 {
		goto ah
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eE
	goto t
K:
	if f != 195 {
		goto aA
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cr
aB:
	if J != 117 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = an
	et = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eu
	ao = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = an
	ct = Fn10130(m, b+1792, b+1776)
	a = m.M
	if ct == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ew
	Fn10157(m, b+5616, b+1760, 212688, 5675064)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ap
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ex
	if base.I32_wrap_i64(ap) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jd))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cv)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cn
aD:
	I = H & 65535
	if I == 105 {
		goto ag
	}
	if I != 110 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ak
	em = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = en
	al = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ak
	cp = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cp == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ep
	Fn10157(m, b+5616, b+1504, 748272, 5674992)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = am
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eq
	if am&4294967167 != 67 {
		goto ak
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = es
	goto w
I:
	if f != 195 {
		goto aE
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = ch
aF:
	if G != 105 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ag
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ee
	ah = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ag
	cj = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cj == 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eg
	Fn10157(m, b+5616, b+1440, 444352, 5674272)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ai
	cl = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cl == 0 {
		goto al
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ei
	Fn10157(m, b+3520, b+1408, 142880, 5674344)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ej&4294967167 != 67 {
		goto ap
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = el
	goto x
E:
	if f != 195 {
		goto aG
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cd
aH:
	if F != 116 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ae
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d9
	af = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ae
	cf = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cf == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eb
	Fn10157(m, b+5616, b+1072, 723208, 5673768)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ec
	if 1 < uint64(u+-1) {
		goto aq
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b9
aJ:
	if E != 116 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ab
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d5
	ac = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ab
	cb = Fn10130(m, b+768, b+752)
	a = m.M
	if cb == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d7
	Fn10157(m, b+3536, b+736, 723208, 5673264)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ad+-1) {
		goto ar
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b5
aL:
	if D != 105 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = X
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d1
	Y = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	b7 = Fn10130(m, b+432, b+416)
	a = m.M
	if b7 != 0 {
		goto as
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Z
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d3
	aa = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	b8 = Fn10130(m, b+160, b+144)
	a = m.M
	if b8 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694606375030882304
	goto c
G:
	if f != 195 {
		goto aM
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b1
aN:
	if C != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = V
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dU
	W = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	b3 = Fn10130(m, b+128, b+112)
	a = m.M
	if b3 == 0 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
	Fn10157(m, b+3536, b+96, 232304, 5672904)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dX&4294967167 != 67 {
		goto ax
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dZ
	goto z
aM:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b2
	goto aN
aK:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b6
	goto aL
aI:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = ca
	goto aJ
aG:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = ce
	goto aH
aE:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = ci
	goto aF
aC:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = co
	goto aD
aA:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cs
	goto aB
ay:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cx
	goto az
av:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	Fn9072(m, b+5616, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	O = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(O)
	P = e + O
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[16]))))
	jg = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e3
	Fn10157(m, b+3456, b+272, 473728, 5673120)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e9
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if fa&4294967167 != 67 {
		goto aO
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fc
aP:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ff
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694888880799744000
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(av) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bL) != 1 {
		goto d
	}
	goto y
at:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e0
	Fn9872(m, b+3520, b+384)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	av = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if av != 1 {
		goto aQ
	}
	bM = bL
	goto au
aO:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	Fn9072(m, b+5616, b+176)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aP
am:
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fw
	Fn10157(m, b+5616, b+1312, 444352, 5674560)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aH
	cU = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cU == 0 {
		goto aR
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fy
	Fn10157(m, b+3520, b+1280, 206696, 5674632)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fz&4294967167 != 67 {
		goto aS
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fB
aT:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694891011103522816
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fu
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto ao
aR:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fF
	Fn10157(m, b+5616, b+1248, 444352, 5674704)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aM
	cY = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cY == 0 {
		goto aU
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fH
	Fn10157(m, b+3520, b+1216, 137896, 5674776)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fI&4294967167 != 67 {
		goto aV
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fK
aW:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694891354700906496
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fD
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	Q = e + l1
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fN
	ji = *(*float64)(unsafe.Add(a, uint32(Q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = ji
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fP
	Fn10157(m, b+3504, b+1184, 444352, 5674848)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fT
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if w == 0 {
		goto A
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if w != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bN
aY:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fY&4294967167 != 67 {
		goto aZ
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f0
a0:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4694891698298290176
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fM
	Fn9072(m, b+5616, b+1200)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aW
A:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fV
	Fn10157(m, b+3472, b+1136, 444352, 5674920)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fX
	goto aY
aZ:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f2
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto a0
v:
	bO = float64(0)
	goto r
ai:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gb
	c7 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 1 {
		goto s
	}
	goto v
ae:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gm
	Fn9072(m, b+5616, b+1552)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto af
ab:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gz
	Fn9072(m, b+2912, b+1616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ac
Z:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gN
	Fn9072(m, b+5616, b+288)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aa
o:
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gU
	Fn10157(m, b+5616, b+992, 747848, 5673912)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bo
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gV
	if bo&4294967167 != 67 {
		goto a1
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gX
a2:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if g2&4294967167 != 67 {
		goto a3
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g4
a4:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ha
	Fn10157(m, b+3488, b+944, 725136, 5673984)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hc
	Fn9896(m, b+3472, b+928)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hd&4294967167 != 67 {
		goto a5
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hf
a6:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hl
	Fn10157(m, b+3440, b+896, 760424, 5674056)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hm&4294967167 != 67 {
		goto a7
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ho
a8:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bq
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4694890117750325248
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4694889842872418304
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = br
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = br
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bn == 0 {
		goto p
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gS
	dl = Fn10003(m, b+1008)
	a = m.M
	if dl == 0 {
		goto p
	}
	goto o
a1:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gZ
	Fn9072(m, b+5616, b+976)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a2
a3:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g6
	Fn9072(m, b+5616, b+960)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto a4
a5:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hh
	Fn9072(m, b+5616, b+912)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a6
a7:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hq
	Fn9072(m, b+5616, b+880)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto a8
T:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hD
	Fn9072(m, b+5616, b+848)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto U
V:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hK
	Fn9072(m, b+5616, b+832)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto W
X:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hV
	Fn9072(m, b+5616, b+784)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto Y
i:
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h6
	Fn10157(m, b+5616, b+656, 747848, 5673408)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h7
	if h == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		q = h
		z = y
		goto B
	}
a9:
	q = 195
	z = float64(3152)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto ba
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = h9
bb:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ie&4294967167 != 67 {
		goto bc
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ih
bd:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = in
	Fn10157(m, b+3472, b+608, 724936, 5673480)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ip
	Fn9896(m, b+3456, b+592)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iq&4294967167 != 67 {
		goto be
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = is
bf:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iy
	Fn10157(m, b+3424, b+560, 760424, 5673552)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if r == 0 {
		goto bg
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if r != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bV) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4683735366128107520
bh:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iA
bi:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bB
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4694889636713988096
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4694889842872418304
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bC
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bC
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bz == 0 {
		goto j
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h4
	dC = Fn10003(m, b+672)
	a = m.M
	if dC == 0 {
		goto j
	}
	goto i
ba:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ib
	Fn9072(m, b+5616, b+640)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bb
bc:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ij
	Fn9072(m, b+5616, b+624)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bd
be:
	it = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iu
	Fn9072(m, b+5616, b+576)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto bf
bj:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iC
	Fn9072(m, b+2912, b+544)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = r
	if r&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iP
	Fn9072(m, b+5616, b+512)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto O
P:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iW
	Fn9072(m, b+5616, b+496)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto Q
R:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i7
	Fn9072(m, b+5616, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var df, a, dg, dh, di, dj, dk, dl, R, d, ax, S, ay, az, aA, aB int32
	var aC, e, aD, dm, dn, aE, do, T, dp, dq, dr, aF, ds, dt, du, z int32
	var A, dv, aG, dw, dx, aH, U, dy, dz, dA, aI, dB, dC, dD, V, dE int32
	var dF, dG, aJ, W, f, aK, dH, dI, aL, dJ, X, dK, dL, dM, aM, dN int32
	var dO, dP, dQ, aN, Y, g, aO, dR, dS, aP, dT, Z, dU, dV, dW, aQ int32
	var aR, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aS int32
	var eb, ec, ed, ee, ef, B, C, aT, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, aU, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, aV, eF, eG, eH, eI, eJ, D, eK, eL, eM, eN, eO, eP, aW int32
	var aa, h, aX, eQ, eR, aY, eS, ab, eT, eU, eV, aZ, eW, eX, eY, G int32
	var j, eZ, a0, a1, ac, e0, e1, e2, a2, e3, e4, e5, e6, e7, a3, ad int32
	var e8, e9, fa, a4, fb, fc, fd, a5, fe, ff, fg, fh, fi int32
	var c, fj, fk, fl, fm, a6, a7, fn, fo, fp, fq, k, fr, fs, ft, fu int64
	var l, a8, a9, fv, fw, fx, fy, fz, ba, bb, bc, fA, bd, fB, fC, ae int64
	var be, bf, fD, fE, bg, bh, af, bi, fF, fG, fH, fI, fJ, H, n, bj int64
	var bk, bl, fK, fL, bm, bn, fM, fN, fO, bo, ag, fP, bp, fQ, fR, bq int64
	var ah, ai, fS, fT, fU, fV, br, bs, bt, fW, fX, fY, fZ, o, f0, f1 int64
	var f2, f3, p, bu, bv, f4, f5, f6, f7, f8, f9, ga, bw, bx, by, gb int64
	var gc, bz, bA, q, gd, ge, r, bB, bC, gf, gg, gh, gi, gj, gk, gl int64
	var w, bD, bE, bF, bG, gm, aj, gn, gp, gq, gr, gs, gt, bH, bI, bJ int64
	var bK, I, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var bL, bM, bN, gI, gJ, gK, gL, gM, bO, bP, bQ, bR, bS, gN, gO, J int64
	var gP, gQ, gR, gS, gT, bT, bU, gU, bV, gV, gW, gX, E, bW, x, K int64
	var bX, bY, gY, ak, gZ, g0, g1, g2, g3, g4, bZ, b0, g5, g6, L, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, b1, b2, hh, hi, b3, hj, hk int64
	var hl, hm, hn, b4, b5, b6, b7, b8, ho, hp, N, hq, hr, hs, ht, hu int64
	var y, b9, ca, hv, al, hw, hx, hy, hz, hA, hB, cb, cc, cd, ce, O int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cf, cg, hO, hP int64
	var ch, hQ, hR, hS, hT, hU, ci, cj, ck, cl, cm, hV, hW, P, hX, hY int64
	var hZ, h0, h1, cn, co, h2, cp, h3, cq, cr, cs, ct, h4, h5, h6, h7 int64
	var h8, h9, ia, cu, cv, cw, ib, ic, id, ie, ig, ih, am, cx, cy, cz int64
	var ii, ij, cA, cB, s, ik, il, im, in, t, cC, cD, io, ip, iq, ir int64
	var is, cE, cF, it, cG, iu, cH, an, ao, cI, iv, iw, cJ, cK, ap, cL int64
	var Q, u, aq, cM, ix, iy, cN, cO, cP, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, iK, cQ, cR, iL, cS, iM, iN, iO, ar, cT, cU, v int64
	var iP, as, cV, iQ, iR, at, cW, cX, iS, iT, iU, iV, cY, cZ, iW, iX int64
	var iY, iZ, i0, i1, c0, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc int64
	var jd, je, jf, jg, jh, ji, c1, c2, au, jj, jk, jl, jm int64
	var jn, jo, c3, c4, jp, jq, jr, js, jt, ju, av, c5, jv, c6, c7, jw float64
	var c8, jx, c9, da, jy, F, jz, i, jA, jB, jC, jD, db, dc, jE, dd float64
	var jF, jG, de, jH, aw, jI float64
	_ = eg
	df = m.G0
	a = df - 5072
	m.G0 = a
	if 33030144 <= uint32(a+3024) {
		goto I
	}
	dg = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dg-(a+3024)) < 131073 {
		goto I
	}
	Fn8678(m, a+3024)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
I:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	fj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fk
	Fn10157(m, a+3008, a+1864, 127048, 5009496)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fm
	Fn10157(m, a+2992, a+1848, 622128, 5009568)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = a6
	jn = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	a7 = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3000)))
	if a7 == 72 {
		goto Y
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fo
	Fn9115(m, a+2976, a+1832)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fq
	Fn10116(m, a+1816)
	b = m.M
Y:
	dl = 0
	R = *(*int32)(unsafe.Add(b, _consts[20]))
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	ax = base.I32_trunc_sat_f64_u(jn)
	S = d + ax
	ay = a + 1896
	az = a + 2016
	aA = a + 2136
	aB = a + 2320
	aC = a + 2496
	e = dl
J:
	if a7 != 72 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(b, uint32(S)))
	if aD <= e {
		goto d
	}
	if uint32(aD) <= uint32(e) {
		goto e
	}
	dm = *(*int32)(unsafe.Add(b, uint32(S)+8))
	if uint32(dm) <= uint32(e) {
		goto e
	}
	dn = *(*int32)(unsafe.Add(b, uint32(S)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+dn+e<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = k
f:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bc
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = fA
	if base.I32_wrap_i64(bc) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(ax)
	bd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = bd
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fB
	Fn9424(m, a+2944, a+1752, e)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
ab:
	z = e + 1
g:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = fC
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ae
	be = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = be
	A = base.I32_wrap_i64(be)
	if uint32(A+-80) < 12 {
		bj = ae
		goto K
	}
	jq = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	bf = 0
	if A == 72 {
		H = bf
		goto h
	}
	if A == 195 {
		H = bf
		goto h
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fE
	Fn9115(m, a+2640, a+1736)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bg
	Fn10116(m, a+1720)
	b = m.M
	jr = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	aG = base.I32_trunc_sat_f64_u(jr)
	af = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	bi = af & 4294967295
	if bi != 0 {
		goto ac
	}
	if aG == 0 {
		H = af
		goto h
	}
ac:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fG
	Fn8912(m, a+2640, a+1688)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fI
	Fn9207(m, a+2640, a+1672)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	js = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	V = base.B2i32(bi == 0) | base.B2i32(aG != 0)
	av = js
	ah = fJ
	ai = af
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = av
	if ai != 0 {
		goto ad
	}
	if V == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	b = m.M
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = fT
	Fn9116(m, a+2640, a+1592)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
ae:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fV
	Fn10157(m, a+2640, a+1576, 623648, 5009640)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	br = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bs
	c5 = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = c5
	bt = bs & 4294967295
	if bt == 72 {
		goto af
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fX
	Fn9115(m, a+2896, a+1560)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fZ
	Fn10116(m, a+1544)
	b = m.M
af:
	aJ = base.I32_trunc_sat_f64_u(c5)
	W = d + aJ
	f = 0
M:
	if bt != 72 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(b, uint32(W)))
	if aK <= f {
		goto i
	}
	if uint32(aK) <= uint32(f) {
		goto j
	}
	dH = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(dH) <= uint32(f) {
		goto j
	}
	dI = *(*int32)(unsafe.Add(b, uint32(W)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+dI+f<<3)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = o
k:
	co = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = co
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = h2
	if base.I32_wrap_i64(co) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(aJ)
	cp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cp
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = h3
	Fn9424(m, a+2864, a+520, f)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
ai:
	D = f + 1
l:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cq
	Fn10157(m, a+2640, a+504, 594416, 5010792)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = cs
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = h5
	Fn10157(m, a+2832, a+488, 111736, 5010864)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if h6&4294967167 != 67 {
		goto aj
	}
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = h8
ak:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = cv
	*(*int64)(unsafe.Add(b, uint32(aC))) = cv
	*(*int64)(unsafe.Add(b, uint32(aC)+8)) = cu
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = 4693972918894329856
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 0
	Fn10143(m, a+2800, 3, a+2480)
	b = m.M
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ie
	Fn5729(m, a+2640, l1, a+456, a+440)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ih
	Fn10157(m, a+2640, a+424, 623672, 5010936)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = am
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cx
	cy = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = cx
	cz = am & 4294967295
	if cz == 72 {
		goto al
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ij
	Fn9115(m, a+2640, a+408)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cA
	Fn10116(m, a+392)
	b = m.M
al:
	jC = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	aW = base.I32_trunc_sat_f64_u(jC)
	aa = d + aW
	h = 0
am:
	if cz != 72 {
		goto an
	}
	aX = *(*int32)(unsafe.Add(b, uint32(aa)))
	if aX <= h {
		goto m
	}
	if uint32(aX) <= uint32(h) {
		goto n
	}
	eQ = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(eQ) <= uint32(h) {
		goto n
	}
	eR = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+eR+h<<3)))
	if s == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(s) {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = s
o:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = cF
	it = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = it
	if base.I32_wrap_i64(cF) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(aW)
	cG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cG
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iu
	Fn9424(m, a+2784, a+328, h)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
ap:
	G = h + 1
p:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = cH
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ao
	dd = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	j = base.I32_wrap_i64(ao)
	if uint32(j+-80) < 12 {
		aq = an
		goto N
	}
	cI = 0
	if j == 72 {
		Q = cI
		goto O
	}
	if j == 195 {
		Q = cI
		goto O
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = iw
	Fn9115(m, a+2640, a+312)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cJ
	Fn10116(m, a+296)
	b = m.M
	jF = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	a0 = base.I32_trunc_sat_f64_u(jF)
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	cL = ap & 4294967295
	if cL != 0 {
		goto P
	}
	if a0 != 0 {
		goto P
	}
	Q = ap
O:
	if j != 72 {
		aq = Q
		goto N
	}
	a1 = base.I32_trunc_sat_f64_u(dd)
	ac = d + a1
	e0 = *(*int32)(unsafe.Add(b, uint32(ac)))
	if e0 == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if e1 == 0 {
		goto q
	}
	e2 = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+e2)))
	if u == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(u) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = u
r:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = cR
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = iL
	if base.I32_wrap_i64(cR) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(a1)
	cS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cS
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = iM
	Fn9424(m, a+2720, a+280, 0)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
ar:
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iO
	ar = Q
Q:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = cT
	if j != 72 {
		goto as
	}
	a3 = base.I32_trunc_sat_f64_u(dd)
	ad = d + a3
	e8 = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(e8) < 2 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if uint32(e9) < 2 {
		goto b
	}
	fa = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+fa)+8))
	if v == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(v) {
		goto at
	}
	aw = base.F64_reinterpret_i64(v)
	at = 1
R:
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = aw
S:
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = i1
	a5 = 0
	c0 = ar
au:
	if c0 != 0 {
		goto av
	}
	if a5 == 0 {
		goto aw
	}
av:
	Fn10117(m)
	b = m.M
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i3
	Fn9116(m, a+2640, a+88)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
aw:
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if i6&4294967167 != 67 {
		goto ax
	}
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = i8
ay:
	jb = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	jI = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	Fn10157(m, a+2704, a+56, 111736, 5011008)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if je&4294967167 != 67 {
		goto az
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = jg
T:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c2
	*(*int64)(unsafe.Add(b, uint32(aB))) = c2
	*(*int64)(unsafe.Add(b, uint32(aB)+8)) = c1
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 4693973331211190272
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = jd
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = jI
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = 4693973125052760064
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 0
	Fn10143(m, a+2672, 5, a+2272)
	b = m.M
	jj = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = jm
	Fn5729(m, a+2640, l1, a+24, a+8)
	b = m.M
	fi = m.ExcPending
	if fi == 0 {
		h = G
		goto am
	}
a:
	return
e:
	bb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bb
	goto f
d:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if fx != 0 {
		goto aA
	}
	jp = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	if base.I32_trunc_sat_f64_u(jp) == 0 {
		goto aB
	}
aA:
	Fn10117(m)
	b = m.M
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fz
	Fn9116(m, a+2640, a+1768)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
aB:
	ba = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(b, uint32(l0))) = ba
	m.G0 = a + 5072
	return
Z:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fs
	Fn9207(m, a+2640, a+1800)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = fu
	jo = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	T = d + base.I32_trunc_sat_f64_u(jo)
	dp = *(*int32)(unsafe.Add(b, uint32(T)))
	if uint32(dp) < 3 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(dq) <= 2 {
		goto s
	}
	dr = *(*int32)(unsafe.Add(b, uint32(T)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+dr)+16))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = l
t:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if 1 < uint64(a9+-1) {
		goto aD
	}
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		z = e
		goto g
	}
	goto d
aa:
	if k&4398046511104 != 0 {
		aE = a + 2640
		*(*int64)(unsafe.Add(b, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
s:
	a8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = a8
	goto t
aC:
	if l&4398046511104 != 0 {
		aF = a + 2608
		*(*int64)(unsafe.Add(b, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto t
aD:
	if a9 == 0 {
		z = e
		goto g
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fw
	ds = Fn10003(m, a+1784)
	b = m.M
	if ds == 0 {
		z = e
		goto g
	}
	goto d
c:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ag
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = fP
	if base.I32_wrap_i64(ag) != 0 {
		bq = ag
		goto aE
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(aH)
	bp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bp
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fQ
	Fn9424(m, a+2912, a+1704, 1)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	bq = fR
aE:
	ju = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	V = 0
	av = ju
	ah = bq
	ai = H
	goto L
u:
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bo
	goto c
K:
	if A&-129 != 67 {
		goto aF
	}
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bk
	bl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bl
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fL
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bl
	Fn9060(m, a+2640, a+1624, a+1608)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
aG:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	jt = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	V = 0
	av = jt
	ah = fO
	ai = bj
	goto L
h:
	if A != 72 {
		bj = H
		goto K
	}
	aH = base.I32_trunc_sat_f64_u(jq)
	U = d + aH
	dy = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(dy) < 2 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(dz) <= 1 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(b, uint32(U)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+dA)+8))
	if n == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+2640)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		aI = a + 2640
		*(*int64)(unsafe.Add(b, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
aF:
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bm
	bn = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bn
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bn
	Fn9878(m, a+2640, a+1656, a+1640)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aG
j:
	cn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = cn
	goto k
i:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if f6 != 0 {
		goto aH
	}
	jw = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	if base.I32_trunc_sat_f64_u(jw) == 0 {
		goto aI
	}
aH:
	Fn10117(m)
	b = m.M
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = f8
	Fn9116(m, a+2640, a+1496)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aI:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ga
	Fn10157(m, a+2640, a+1480, 622176, 5011080)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bx
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = c8
	by = bx & 4294967295
	if by == 72 {
		goto aJ
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gc
	Fn9115(m, a+2640, a+1464)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bz
	Fn10116(m, a+1448)
	b = m.M
aJ:
	aN = base.I32_trunc_sat_f64_u(c8)
	Y = d + aN
	g = 0
U:
	if by != 72 {
		goto aK
	}
	aO = *(*int32)(unsafe.Add(b, uint32(Y)))
	if aO <= g {
		goto v
	}
	if uint32(aO) <= uint32(g) {
		goto w
	}
	dR = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(dR) <= uint32(g) {
		goto w
	}
	dS = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dS+g<<3)))
	if q == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(q) {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = q
x:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bU
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = gU
	if base.I32_wrap_i64(bU) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(aN)
	bV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bV
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gV
	Fn9424(m, a+2640, a+1080, g)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = gX
aM:
	B = a + 2864
	C = g + 1
y:
	E = *(*int64)(unsafe.Add(b, uint32(B)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = E
	bW = *(*int64)(unsafe.Add(b, uint32(B)))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = E
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = x
	K = E + -1
	aT = base.I32_wrap_i64(K)
	i = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	eg = base.B2i32(3 < uint64(K))
	if 3 < uint64(K) {
		goto z
	}
	switch aT {
	default:
	case 1, 2:
		goto z
	case 3:
		goto aN
	}
	bX = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bX) {
		goto aO
	}
	bY = bX
aP:
	ak = bY
V:
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ak
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = g4
	Fn9927(m, a+2640, 2, R+7349, a+1064, l1, a+1048, a+1032, 1, a+2184)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bZ
	Fn9115(m, a+2848, a+1016)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = g6
	Fn10116(m, a+1000)
	b = m.M
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = L
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = g8
	ej = Fn9956(m, a+984, a+968, 0)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		goto aQ
	}
aR:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ha
	Fn9957(m, a+2816, a+952)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hc
	em = Fn9958(m, a+936)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto aS
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = he
	Fn9477(m, a+2640, a+920)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = hg
aS:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = b1
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hi
	Fn10157(m, a+2640, a+904, 111736, 5011152)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = b3
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hj
	if b3&4294967167 != 67 {
		goto aT
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hl
aU:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = b5
	*(*int64)(unsafe.Add(b, uint32(aA))) = b5
	*(*int64)(unsafe.Add(b, uint32(aA)+8)) = b4
	b6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 4693973537369620480
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = 4672774884466622464
	aU = a + 2640
	Fn10143(m, aU, 3, a+2120)
	b = m.M
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = b8
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = b7
	Fn5729(m, aU, l1, a+872, a+856)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = N
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hr
	es = Fn9956(m, a+840, a+824, 0)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		goto aR
	}
aQ:
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if hs != 0 {
		goto aV
	}
	jA = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if base.I32_trunc_sat_f64_u(jA) == 0 {
		goto aW
	}
aV:
	Fn10117(m)
	b = m.M
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hu
	Fn9116(m, a+2640, a+808)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
aW:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = y
	if 3 < uint64(K) {
		goto A
	}
	switch aT {
	default:
	case 1, 2:
		goto A
	case 3:
		goto aX
	}
	b9 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(b9) {
		goto aY
	}
	ca = b9
aZ:
	al = ca
W:
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = al
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = hB
	Fn9927(m, a+2640, 2, R+7351, a+792, l1, a+776, a+760, 1, a+2064)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cb
	Fn9115(m, a+2640, a+744)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cd
	Fn10116(m, a+728)
	b = m.M
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = O
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hD
	ex = Fn9956(m, a+712, a+696, 0)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex != 0 {
		goto a0
	}
a1:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hF
	Fn9957(m, a+2640, a+680)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = hJ
	eA = Fn9958(m, a+664)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto a2
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hL
	Fn9477(m, a+2640, a+648)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = hN
a2:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = cf
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hP
	Fn10157(m, a+2640, a+632, 111736, 5011224)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ch
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hQ
	if ch&4294967167 != 67 {
		goto a3
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hS
a4:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = cj
	*(*int64)(unsafe.Add(b, uint32(az))) = cj
	*(*int64)(unsafe.Add(b, uint32(az)+8)) = ci
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 4693973537369620480
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = 4672774884466622464
	aV = a + 2640
	Fn10143(m, aV, 3, a+2000)
	b = m.M
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = cm
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hW
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cl
	Fn5729(m, aV, l1, a+600, a+584)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = P
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = hY
	eG = Fn9956(m, a+568, a+552, 0)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		goto a1
	}
a0:
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if hZ != 0 {
		goto a5
	}
	jB = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if base.I32_trunc_sat_f64_u(jB) == 0 {
		g = C
		goto U
	}
a5:
	Fn10117(m)
	b = m.M
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = h1
	Fn9116(m, a+2640, a+536)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	g = C
	goto U
ag:
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = f1
	Fn9207(m, a+2640, a+1528)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = f3
	jv = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	X = d + base.I32_trunc_sat_f64_u(jv)
	dK = *(*int32)(unsafe.Add(b, uint32(X)))
	if uint32(dK) < 3 {
		goto B
	}
	dL = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if uint32(dL) <= 2 {
		goto B
	}
	dM = *(*int32)(unsafe.Add(b, uint32(X)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+dM)+16))
	if p == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(p) {
		goto a6
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = p
C:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	if 1 < uint64(bv+-1) {
		goto a7
	}
	c6 = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) != 1 {
		D = f
		goto l
	}
	goto i
ah:
	if o&4398046511104 != 0 {
		aL = a + 2640
		*(*int64)(unsafe.Add(b, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
B:
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bu
	goto C
a6:
	if p&4398046511104 != 0 {
		aM = a + 2528
		*(*int64)(unsafe.Add(b, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto C
a7:
	if bv == 0 {
		D = f
		goto l
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = f5
	dN = Fn10003(m, a+1512)
	b = m.M
	if dN == 0 {
		D = f
		goto l
	}
	goto i
w:
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bT
	goto x
v:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if gh != 0 {
		goto a8
	}
	jy = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	if base.I32_trunc_sat_f64_u(jy) == 0 {
		goto a9
	}
a8:
	Fn10117(m)
	b = m.M
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gj
	Fn9116(m, a+2640, a+1400)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
a9:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gl
	Fn10157(m, a+2640, a+1384, 622144, 5011296)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = w
	F = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	bE = bD + -1
	if 3 < uint64(bE) {
		goto D
	}
	switch base.I32_wrap_i64(bE) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto ba
	}
	bF = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(bF) {
		goto bb
	}
	bG = bF
bc:
	aj = bG
X:
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aj
	gn = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gt
	Fn9927(m, a+2640, 2, R+7374, a+1368, l1, a+1352, a+1336, 1, a+1944)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bH
	Fn9115(m, a+2640, a+1320)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bJ
	Fn10116(m, a+1304)
	b = m.M
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = I
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gv
	d2 = Fn9956(m, a+1288, a+1272, 0)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		goto bd
	}
be:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = gx
	Fn9957(m, a+2880, a+1256)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gz
	d5 = Fn9958(m, a+1240)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto bf
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gB
	Fn9477(m, a+2640, a+1224)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = gD
bf:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gH
	Fn10157(m, a+2640, a+1208, 622144, 5011368)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bL
	Fn10157(m, a+2640, a+1192, 111736, 5011440)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bN
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gI
	if bN&4294967167 != 67 {
		goto bg
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gK
bh:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bP
	*(*int64)(unsafe.Add(b, uint32(ay))) = bP
	*(*int64)(unsafe.Add(b, uint32(ay)+8)) = bO
	bQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = 4693973743528050688
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = 4672774884466622464
	aS = a + 2640
	Fn10143(m, aS, 3, a+1880)
	b = m.M
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bS
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bR
	Fn5729(m, aS, l1, a+1160, a+1144)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = J
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gQ
	ec = Fn9956(m, a+1128, a+1112, 0)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto be
	}
bd:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if gR != 0 {
		goto bi
	}
	jz = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	if base.I32_trunc_sat_f64_u(jz) == 0 {
		e = z
		goto J
	}
bi:
	Fn10117(m)
	b = m.M
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gT
	Fn9116(m, a+2640, a+1096)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	e = z
	goto J
aK:
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ge
	Fn9207(m, a+2688, a+1432)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	jx = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	Z = d + base.I32_trunc_sat_f64_u(jx)
	dU = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(dU) < 3 {
		goto E
	}
	dV = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(dV) <= 2 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+dW)+16))
	if r == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(r) {
		goto bj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = r
F:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if 1 < uint64(bC+-1) {
		goto bk
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		B = a + 2688
		C = g
		goto y
	}
	goto v
aL:
	if q&4398046511104 != 0 {
		aP = a + 2640
		*(*int64)(unsafe.Add(b, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto x
E:
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bB
	goto F
bj:
	if r&4398046511104 != 0 {
		aQ = a + 2240
		*(*int64)(unsafe.Add(b, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto F
bk:
	aR = a + 2688
	if bC == 0 {
		B = aR
		C = g
		goto y
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gg
	dX = Fn10003(m, a+1416)
	b = m.M
	if dX == 0 {
		B = aR
		C = g
		goto y
	}
	goto v
D:
	aj = bD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto X
ba:
	if base.F64_ge(F, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto D
	}
bl:
	gm = Fn9997(m, F)
	b = m.M
	aj = gm
	goto X
bb:
	bG = 9221120237041090560
	goto bc
bg:
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gM
	Fn9072(m, a+2640, a+1176)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto bh
z:
	ak = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto V
aN:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto z
	}
bm:
	gY = Fn9997(m, i)
	b = m.M
	ak = gY
	goto V
aO:
	bY = 9221120237041090560
	goto aP
aT:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hn
	Fn9072(m, a+2640, a+888)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto aU
A:
	al = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto W
aX:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto A
	}
bn:
	hv = Fn9997(m, i)
	b = m.M
	al = hv
	goto W
aY:
	ca = 9221120237041090560
	goto aZ
a3:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hU
	Fn9072(m, a+2640, a+616)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto a4
aj:
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ia
	Fn9072(m, a+2640, a+472)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto ak
n:
	cE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = cE
	goto o
m:
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if iq != 0 {
		goto bo
	}
	jE = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	if base.I32_trunc_sat_f64_u(jE) == 0 {
		f = D
		goto M
	}
bo:
	Fn10117(m)
	b = m.M
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = is
	Fn9116(m, a+2640, a+344)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	f = D
	goto M
an:
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = il
	Fn9207(m, a+2640, a+376)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = in
	jD = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	ab = d + base.I32_trunc_sat_f64_u(jD)
	eT = *(*int32)(unsafe.Add(b, uint32(ab)))
	if uint32(eT) < 3 {
		goto G
	}
	eU = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(eU) <= 2 {
		goto G
	}
	eV = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+eV)+16))
	if t == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(t) {
		goto bp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = t
H:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	if 1 < uint64(cD+-1) {
		goto bq
	}
	db = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) != 1 {
		G = h
		goto p
	}
	goto m
ao:
	if s&4398046511104 != 0 {
		aY = a + 2640
		*(*int64)(unsafe.Add(b, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto o
G:
	cC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cC
	goto H
bp:
	if t&4398046511104 != 0 {
		aZ = a + 2448
		*(*int64)(unsafe.Add(b, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto H
bq:
	if cD == 0 {
		G = h
		goto p
	}
	io = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ip
	eW = Fn10003(m, a+360)
	b = m.M
	if eW == 0 {
		G = h
		goto p
	}
	goto m
q:
	cQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = cQ
	goto r
P:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = iE
	Fn9207(m, a+2752, a+264)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = iI
	Fn9207(m, a+2640, a+248)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iK
	a5 = base.B2i32(cL == 0) | base.B2i32(a0 != 0)
	c0 = ap
	goto au
N:
	if j&-129 != 67 {
		goto br
	}
	cM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = cM
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = iy
	cN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cM
	Fn9060(m, a+2736, a+200, a+184)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ar = aq
	goto Q
aq:
	if u&4398046511104 != 0 {
		a2 = a + 2640
		*(*int64)(unsafe.Add(b, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto r
br:
	cO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = cO
	cP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cP
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cP
	Fn9878(m, a+2640, a+232, a+216)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iC
	ar = aq
	goto Q
as:
	if j&-129 != 67 {
		goto bs
	}
	cW = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cW
	cX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cX
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = iT
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cX
	Fn9060(m, a+2640, a+136, a+120)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = iV
	goto S
b:
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(a3)
	cV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cV
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = iQ
	Fn9424(m, a+2640, a+104, 1)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	jH = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	aw = jH
	at = iR
	goto R
at:
	if v&4398046511104 == 0 {
		goto bt
	}
	a4 = a + 2640
	*(*int64)(unsafe.Add(b, uint32(a4)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	jG = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	de = jG
	as = iP
bu:
	if base.I32_wrap_i64(as) != 0 {
		aw = de
		at = as
		goto R
	}
	goto b
bt:
	de = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	as = int64(uint64(v)>>43) & 255
	goto bu
bs:
	cY = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = cY
	cZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = cZ
	iW = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = iX
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cZ
	Fn9878(m, a+2640, a+168, a+152)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = iZ
	goto S
ax:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ja
	Fn9072(m, a+2640, a+72)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto ay
az:
	jh = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ji
	Fn9072(m, a+2640, a+40)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto T
	goto T
}
