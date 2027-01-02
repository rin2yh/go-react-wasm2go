package p161

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p160"
	"math"
	"unsafe"
)

func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bS, b, bT, bU, c, f, e, S, g, bV, h, B, bW, T, U, V int32
	var bX, bY, bZ, W, i, b0, j, C, b1, X, Y, Z, b2, b3, b4, aa int32
	var k, b5, l, D, b6, ab, ac, ad, b7, b8, b9, ca, ae, n, cb, o int32
	var E, cc, af, ag, ah, cd, ce, ai, p, cf, q, F, cg, aj, ak, al int32
	var ch, ci, cj, am, r, ck, s, G, cl, an, ao, ap, cm, cn, co, aq int32
	var t, cp, u, H, cq, ar, as, at, cr, cs, ct, au, v, cu, w, I int32
	var cv, av, aw, ax, cw, cx, cy, cz, ay, x, cA, y, J, cB, az, aA int32
	var aB, cC, cD, cE, cF, aC, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, aD, z, cU, A, K, cV, aE, aF, aG, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, aH, aI, c4, c5, c6, c7, c8 int32
	var d, aJ, L, c9, da, db, dc, aK, aL, aM, dd, de, df, dg, dh, di int64
	var N, O, aN, aO, dj, dk, aP, dl, dm, dn, do, dp, dq, aQ, aR, aS int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, aT, aU, aV, aW, dA, dB, dC int64
	var dD, dE, dF, aX, aY, aZ, a0, dG, dH, a1, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, a2, a3, a4, a5, dQ, dR, a6, dS, dT, dU, dV, dW, dX, a7 int64
	var a8, dY, dZ, a9, d0, d1, d2, d3, d4, d5, ba, bb, bc, bd, P, d6 int64
	var d7, d8, d9, ea, eb, ec, be, bf, ed, ee, Q, ef, eg, eh, bg, ei int64
	var ej, ek, bh, bi, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var R, ex, ey, ez, eA, eB, bj, bk, eC, eD, bl, bm, bn, eE, eF, bo int64
	var bp, eG, eH, eI, eJ, bq, eK, eL, eM, eN, br, bs, eO, eP, eQ, eR int64
	var eS, eT, bt, bu, eU, eV, eW, eX, eY, eZ, bv, bw, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, bx, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, by, bz, ft, fu, bA, bB, fv, fw, fx, fy, fz, fA float64
	var bC, bD, fB, fC, bE, bF, fD, fE, bG, bH, fF, fG, bI, bJ, fH, fI float64
	var bK, bL, fJ, bM, bN, bO, bP, bQ, bR, fK, fL, fM float64
	bS = m.G0
	b = bS - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bT-(b+1520)) < 131073 {
		goto m
	}
	Fn8678(m, b+1520)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	e = c + f
	fp = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fp
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto D
	}
	Fn10056(m, f)
	a = m.M
D:
	fq = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = fq
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto E
	}
	Fn10056(m, f)
	a = m.M
E:
	S = 0
	fr = *(*float64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 7 {
		goto F
	}
	g = S
G:
	if g == 0 {
		h = S
		goto H
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bV
H:
	if h == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[2])))
	if int32(uint32(B)>>16) != h {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	T = c + bW
	U = B & 65535
	V = U << 3
	da = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = da
	fs = *(*float64)(unsafe.Add(a, uint32(T+V+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fs
I:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aK
	Fn10157(m, b+1488, b+1104, 263464, 3584760)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(aM+-1) {
		goto J
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto g
	}
c:
	ae = 0
	fx = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto K
	}
	n = ae
L:
	if n == 0 {
		o = ae
		goto M
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cb
M:
	if o == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[3])))
	if int32(uint32(E)>>16) != o {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	af = c + cc
	ag = E & 65535
	ah = ag << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dx
	fy = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fy
N:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aT
	Fn10157(m, b+1312, b+912, 262944, 3585120)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aV
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dB
	ai = 0
	fz = *(*float64)(unsafe.Add(a, uint32(l2)))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dC == 7 {
		goto O
	}
	p = ai
P:
	if p == 0 {
		q = ai
		goto Q
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cf
Q:
	if q == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[4])))
	if int32(uint32(F)>>16) != q {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aj = c + cg
	ak = F & 65535
	al = ak << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dD
	fA = *(*float64)(unsafe.Add(a, uint32(aj+al+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fA
R:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aZ
	a0 = 4638566878703255552
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aX
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dG
	Fn9870(m, b+1408, b+880, b+864, b+848)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(a1+-1) {
		goto S
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto q
	}
d:
	au = 0
	fF = *(*float64)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 7 {
		goto T
	}
	v = au
U:
	if v == 0 {
		w = au
		goto V
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cu
V:
	if w == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[5])))
	if int32(uint32(I)>>16) != w {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	av = c + cv
	aw = I & 65535
	ax = aw << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d3
	fG = *(*float64)(unsafe.Add(a, uint32(av+ax+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fG
W:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	Fn10157(m, b+1312, b+512, 97528, 3585768)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	Fn1472(m, b+1344, b+496)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = P
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d6
	if 1 < uint64(P+-1) {
		goto X
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto s
	}
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Q
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ef
	if 1 < uint64(Q+-1) {
		goto Y
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto i
	}
t:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = R
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ex
	if 1 < uint64(R+-1) {
		goto Z
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto j
	}
aa:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eB
	Fn10157(m, b+1312, b+256, 97528, 3585984)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	cM = Fn10129(m, b+240, 99944, 22)
	a = m.M
	if cM != 0 {
		goto e
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eD
	Fn10157(m, b+1312, b+224, 97528, 3586056)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	cO = Fn10129(m, b+208, 99976, 22)
	a = m.M
	if cO != 0 {
		goto e
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bn+-1) {
		goto ab
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto e
	}
k:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bq+-1) {
		goto ac
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto u
	}
f:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
v:
	m.G0 = b + 3568
	return
a:
	return
F:
	g = base.I32_trunc_sat_f64_u(fr)
	goto G
n:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dc
	Fn9162(m, b+1312, b+1120, 245536, 3584688)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto I
b:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e7
	Fn10155(m, b+1312, b+672, 245448, 3585408, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(c+c3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(aH)
	aI = c + aH
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+1232)))
	fM = *(*float64)(unsafe.Add(a, uint32(aI)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bx
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fa
	Fn10157(m, b+1392, b+656, 301720, 3585480)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fc
	Fn10155(m, b+1376, b+640, 245536, 3585552, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fe
	Fn10157(m, b+1360, b+624, 262944, 3585624)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fh
	Fn9876(m, b+1200, b+608, b+592, b+576, b+560)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fo
	Fn10015(m, b+544)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 0
	ft = *(*float64)(unsafe.Add(a, uint32(l2)))
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if df == 7 {
		goto af
	}
	i = W
ag:
	if i == 0 {
		j = W
		goto ah
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = b0
ah:
	if j == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[6])))
	if int32(uint32(C)>>16) != j {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	X = c + b1
	Y = C & 65535
	Z = Y << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dg
	fu = *(*float64)(unsafe.Add(a, uint32(X+Z+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fu
ai:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = N
	aN = 4638566878703255552
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dj
	Fn9870(m, b+1296, b+1056, b+1040, b+1024)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aP+-1) {
		goto aj
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto c
	}
ak:
	aa = 0
	fv = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto al
	}
	k = aa
am:
	if k == 0 {
		l = aa
		goto an
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = b5
an:
	if l == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(D)>>16) != l {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ab = c + b6
	ac = D & 65535
	ad = ac << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = do
	fw = *(*float64)(unsafe.Add(a, uint32(ab+ad+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fw
ao:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aQ
	b8 = *(*int32)(unsafe.Add(a, _consts[8]))
	b9 = Fn10113(m, b8+2384, f)
	a = m.M
	aS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aS
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(b9)
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aS
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dt
	Fn9870(m, l0, b+976, b+960, b+944)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto v
J:
	if aM == 0 {
		goto g
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = de
	bZ = Fn10003(m, b+1088)
	a = m.M
	if bZ != 0 {
		goto c
	}
	goto g
af:
	i = base.I32_trunc_sat_f64_u(ft)
	goto ag
w:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	Fn9162(m, b+1312, b+1072, 267832, 3584832)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ai
aj:
	if aP == 0 {
		goto c
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dm
	b4 = Fn10003(m, b+1008)
	a = m.M
	if b4 == 0 {
		goto c
	}
	goto ak
al:
	k = base.I32_trunc_sat_f64_u(fv)
	goto am
x:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dq
	Fn9162(m, b+1312, b+992, 308296, 3584904)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ao
K:
	n = base.I32_trunc_sat_f64_u(fx)
	goto L
o:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dz
	Fn9162(m, b+1312, b+928, 245536, 3585048)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto N
O:
	p = base.I32_trunc_sat_f64_u(fz)
	goto P
p:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dF
	Fn9162(m, b+1312, b+896, 267904, 3585192)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto R
q:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dL
	am = 0
	fB = *(*float64)(unsafe.Add(a, uint32(l2)))
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dM == 7 {
		goto ap
	}
	r = am
aq:
	if r == 0 {
		s = am
		goto ar
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ck
ar:
	if s == 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[9])))
	if int32(uint32(G)>>16) != s {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	an = c + cl
	ao = G & 65535
	ap = ao << 3
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dN
	fC = *(*float64)(unsafe.Add(a, uint32(an+ap+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fC
as:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a4
	a5 = 4638566878703255552
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a2
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	Fn9870(m, b+1248, b+800, b+784, b+768)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(a6+-1) {
		goto at
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto l
	}
	goto b
S:
	if a1 == 0 {
		goto d
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dJ
	cj = Fn10003(m, b+832)
	a = m.M
	if cj == 0 {
		goto d
	}
	goto q
ap:
	r = base.I32_trunc_sat_f64_u(fB)
	goto aq
y:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dP
	Fn9162(m, b+1312, b+816, 267832, 3585264)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto as
l:
	aq = 0
	fD = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == 7 {
		goto au
	}
	t = aq
av:
	if t == 0 {
		u = aq
		goto aw
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cp
aw:
	if u == 0 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[10])))
	if int32(uint32(H)>>16) != u {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ar = c + cq
	as = H & 65535
	at = as << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dV
	fE = *(*float64)(unsafe.Add(a, uint32(ar+at+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fE
ax:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a7
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dZ
	Fn9881(m, b+1216, b+720, b+704)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(a9+-1) {
		goto ay
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto b
	}
	goto d
at:
	if a6 == 0 {
		goto l
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dT
	co = Fn10003(m, b+752)
	a = m.M
	if co != 0 {
		goto b
	}
	goto l
au:
	t = base.I32_trunc_sat_f64_u(fD)
	goto av
z:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dX
	Fn9162(m, b+1312, b+736, 279672, 3585336)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ax
ay:
	if a9 == 0 {
		goto b
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d1
	ct = Fn10003(m, b+688)
	a = m.M
	if ct == 0 {
		goto b
	}
	goto d
T:
	v = base.I32_trunc_sat_f64_u(fF)
	goto U
r:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d5
	Fn9162(m, b+1312, b+528, 245536, 3585696)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto W
s:
	ay = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 7 {
		goto az
	}
	x = ay
aA:
	if x == 0 {
		y = ay
		goto aB
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cA
aB:
	if y == 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[11])))
	if int32(uint32(J)>>16) != y {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	az = c + cB
	aA = J & 65535
	aB = aA << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ea
	fI = *(*float64)(unsafe.Add(a, uint32(az+aB+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fI
aC:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ee
	Fn9881(m, b+1504, b+448, b+432)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto h
X:
	if P == 0 {
		goto h
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d8
	cz = Fn10003(m, b+480)
	a = m.M
	if cz == 0 {
		goto h
	}
	goto s
az:
	x = base.I32_trunc_sat_f64_u(fH)
	goto aA
A:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ec
	Fn9162(m, b+1312, b+464, 308424, 3585840)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto aC
i:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = c + cF
	fJ = *(*float64)(unsafe.Add(a, uint32(aC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fJ
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ei
	Fn10157(m, b+1456, b+400, 376, 3585912)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ek
	Fn8763(m, b+1184, b+384)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bh
	bi = 4688554663031603200
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	el = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eo
	Fn9218(m, b+1440, b+368, b+352, b+336)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eu
	Fn9870(m, b+1312, b+320, b+304, b+288)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ew
	goto t
Y:
	if Q == 0 {
		goto i
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eh
	cE = Fn10003(m, b+416)
	a = m.M
	if cE != 0 {
		goto t
	}
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto v
Z:
	if R == 0 {
		goto j
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ez
	cK = Fn10003(m, b+272)
	a = m.M
	if cK != 0 {
		goto aa
	}
	goto j
e:
	if L&4294967295 == 0 {
		goto ae
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bo
	bp = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eG
	Fn9166(m, b+1312, b+176, 146680, b+160, 3586128, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eJ
	goto k
ab:
	if bn == 0 {
		goto k
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eF
	cP = Fn10003(m, b+192)
	a = m.M
	if cP == 0 {
		goto k
	}
	goto e
u:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eN
	Fn10157(m, b+1312, b+128, 97528, 3586200)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	cT = Fn10129(m, b+112, 100280, 25)
	a = m.M
	if cT != 0 {
		goto f
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eP
	aD = 0
	fK = *(*float64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eQ == 7 {
		goto aD
	}
	z = aD
aE:
	if z == 0 {
		A = aD
		goto aF
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cU
aF:
	if A == 0 {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[12])))
	if int32(uint32(K)>>16) != A {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aE = c + cV
	aF = K & 65535
	aG = aF << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eR
	fL = *(*float64)(unsafe.Add(a, uint32(aE+aG+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fL
C:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eU
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eZ
	Fn9876(m, b+1312, b+80, b+64, b+48, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if cY == 0 {
		goto ad
	}
	bv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bv
	bw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bw
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e1
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn9166(m, b+1312, b+16, 135424, b, 3586344, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto f
ac:
	if bq == 0 {
		goto f
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eL
	cR = Fn10003(m, b+144)
	a = m.M
	if cR == 0 {
		goto f
	}
	goto u
aD:
	z = base.I32_trunc_sat_f64_u(fK)
	goto aE
B:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eT
	Fn9162(m, b+1312, b+96, 245576, 3586272)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto C
	goto C
}
func Fn2663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, aq, ar, g, f, c, as, d, at, j, au, av, h, aw int32
	var k, ax, ay, az, aA, i, aB, aC, l, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, n, aR, aS, aT, aU, aV, aW, aX, o int32
	var aY, aZ, a0, a1, p, a2, a3, a4, a5, q, a6, a7, a8, a9, r, ba int32
	var bb, bc, bd, s, be, bf, bg, bh, t, bi, bj, bk, bl, u, bm, bn int32
	var bo, bp, v, bq, br, bs, bt, w, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, x, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co int32
	var e, y, cp, cq, z, cr, cs, ct, A, B, cu, cv, cw, cx, cy, cz int64
	var cA, cB, C, cC, cD, cE, D, E, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, F, cP, G, H, cQ, I, J, cR, cS, cT, cU, cV, cW, K int64
	var cX, cY, cZ, L, N, O, c0, P, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, Q, dg, dh, di, dj, dk, dl, dm, R int64
	var dn, S, T, do, dp, dq, dr, ds, dt, U, du, V, W, dv, dw, dx int64
	var dy, dz, dA, X, dB, Y, Z, dC, dD, dE, dF, dG, dH, aa, dI, ab int64
	var ac, dJ, dK, dL, dM, dN, dO, ad, dP, ae, af, dQ, dR, dS, dT, dU int64
	var dV, ag, dW, ah, ai, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, aj int64
	var fr, ak, fs, al, ft, am, fu, an, fv, fw, fx, fy, fz, fA, fB, fC float64
	ao = m.G0
	b = ao - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+1312)) < 131073 {
		goto c
	}
	Fn8678(m, b+1312)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	e = 0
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
	ar = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, ar, 4)
	a = m.M
	c = g + f
	fr = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = fr
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto e
	}
	Fn10056(m, f)
	a = m.M
e:
	as = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	at = Fn10113(m, d+4655, f)
	a = m.M
	j = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(at)
	Fn10056(m, f)
	a = m.M
	au = Fn10113(m, d+4671, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(au)
	Fn10056(m, f)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cq
	av = Fn10113(m, d+4647, as)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	ak = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ak
	Fn9120(m, b+1264, 2)
	a = m.M
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	h = g + base.I32_trunc_sat_f64_u(fs)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ak
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aw)
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if k != 0 {
		goto f
	}
	ax = Fn10115(m, 521168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(ax)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ct
	Fn9394(m, b+1136, b+1072, 2317344, b+1056)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = A
	B = 4692694599188086784
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = B
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = A
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cx
	Fn9304(m, b+1136, b+1040, b+1024, b+1008)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cz
	aA = Fn10113(m, d+4648, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	al = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = al
	Fn9120(m, b+1136, 2)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cB
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	i = g + base.I32_trunc_sat_f64_u(ft)
	aB = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = al
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aC)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if l != 0 {
		goto h
	}
	aD = Fn10115(m, 521352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aD)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cE
	Fn9394(m, b+1136, b+992, 2317416, b+976)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	E = 4692697622845063168
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = E
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cI
	Fn9304(m, b+1136, b+960, b+944, b+928)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cK
	Fn10157(m, b+1296, b+912, 436496, 4448112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aH == 0 {
		goto j
	}
	cL = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	Fn10157(m, b+1280, b+896, 436496, 4448184)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	Fn10157(m, b+1136, b+880, 248384, 4448256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = F
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	G = F & 4294967295
	if G == 6 {
		goto k
	}
	am = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = am
	if G != 6 {
		goto m
	}
	aK = Fn10113(m, d+4649, 0)
	a = m.M
	aL = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(aK)
d:
	Fn10056(m, f)
	a = m.M
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fu = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cQ
	Fn10157(m, b+1136, b+864, 376, 4449192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	n = 0
	aR = Fn10113(m, d+4656, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aS == n {
		goto n
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cU
	Fn9166(m, b+1232, b+848, 46656, b+832, 4449336, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cV
	cW = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cW
	Fn10157(m, b+1136, b+816, 436496, 4449408)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = K
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cX
	if base.I32_wrap_i64(K) == 0 {
		goto o
	}
	cY = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cZ
	Fn10157(m, b+1136, b+800, 436496, 4449480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	Fn10157(m, b+1136, b+784, 248384, 4449552)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = O
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	P = O & 4294967295
	if P == 6 {
		goto p
	}
	an = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = an
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c1
	fv = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = fv
	if P != 6 {
		goto r
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c3
	Fn10157(m, b+1216, b+720, 376, 4449624)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	o = 0
	aY = Fn10113(m, d+4657, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if aZ == o {
		goto s
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c7
	Fn9166(m, b+1136, b+704, 521528, b+688, 4449840, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fx = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dn
	Fn10157(m, b+1136, b+624, 376, 4450416)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = S
	r = 0
	ba = Fn10113(m, d+4660, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bb == r {
		goto t
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dr
	Fn9166(m, b+1136, b+608, 521616, b+592, 4450488, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dt
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fy = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	du = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = du
	Fn10157(m, b+1136, b+576, 376, 4450560)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = V
	s = 0
	be = Fn10113(m, d+4661, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bf == s {
		goto u
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dy
	Fn9166(m, b+1136, b+560, 521632, b+544, 4450848, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dA
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fz = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dB
	Fn10157(m, b+1136, b+528, 376, 4450920)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	t = 0
	bi = Fn10113(m, d+4662, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bj == t {
		goto v
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dF
	Fn9166(m, b+1136, b+512, 521744, b+496, 4450992, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dH
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fA = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dI
	Fn10157(m, b+1136, b+480, 376, 4451064)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ab
	u = 0
	bm = Fn10113(m, d+4663, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bn == u {
		goto w
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dM
	Fn9166(m, b+1136, b+464, 521760, b+448, 4451280, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dO
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fB = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dP
	Fn10157(m, b+1136, b+432, 376, 4451352)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	v = 0
	bq = Fn10113(m, d+4664, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bq)
	br = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if br == v {
		goto x
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dT
	Fn9166(m, b+1136, b+416, 521856, b+400, 4451496, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dV
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fC = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dW
	Fn10157(m, b+1136, b+384, 376, 4451568)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ah
	w = 0
	bu = Fn10113(m, d+4665, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bv == w {
		goto y
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d0
	Fn9166(m, b+1136, b+368, 521872, b+352, 4451712, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d4
	bx = Fn10113(m, d+4666, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if by == 0 {
		goto z
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	Fn9166(m, b+1136, b+336, 521888, b+320, 4451856, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ec
	bA = Fn10113(m, d+4667, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bB == 0 {
		goto A
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eg
	Fn9166(m, b+1136, b+304, 521904, b+288, 4452000, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ek
	bD = Fn10113(m, d+4668, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bE == 0 {
		goto B
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eo
	Fn9166(m, b+1136, b+272, 521944, b+256, 4452144, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = es
	bG = Fn10113(m, d+4669, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bH == 0 {
		goto C
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ew
	Fn9166(m, b+1136, b+240, 521984, b+224, 4452288, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eA
	bJ = Fn10113(m, d+4670, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bK == 0 {
		goto D
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eE
	Fn9166(m, b+1136, b+208, 522024, b+192, 4452504, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eI
	bM = Fn10113(m, d+4672, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bN == 0 {
		goto E
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eM
	Fn9166(m, b+1136, b+176, 522104, b+160, 4452936, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eQ
	bP = Fn10113(m, d+4673, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bQ == 0 {
		goto F
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eU
	Fn9166(m, b+1136, b+144, 522400, b+128, 4453224, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eY
	bS = Fn10113(m, d+4674, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bT == 0 {
		goto G
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e2
	Fn9166(m, b+1136, b+112, 522416, b+96, 4453512, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e6
	bV = Fn10113(m, d+4675, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bW == 0 {
		goto H
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fa
	Fn9166(m, b+1136, b+80, 217088, b+64, 4453656, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fe
	bY = Fn10113(m, d+4676, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bZ == 0 {
		goto I
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fi
	Fn9166(m, b+1136, b+48, 522624, b+32, 4453800, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fm
	x = 0
	b1 = Fn10113(m, d+4677, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if b2 == x {
		goto J
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	Fn9166(m, b+1136, b+16, 522656, b, 4453944, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		m.G0 = b + 3360
		return
	}
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(k)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(l)
	goto i
j:
	aO = Fn10113(m, d+4651, 0)
	a = m.M
	aP = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(aO)
	goto d
k:
	am = float64(1)
	goto l
m:
	aM = Fn10113(m, d+4650, 0)
	a = m.M
	aN = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(aM)
	goto d
J:
	Fn10017(m, 42, 96824)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 96824)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fw = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dg
	Fn10157(m, b+1136, b+672, 376, 4450200)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = di
	q = 0
	a6 = Fn10113(m, d+4659, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if a7 == q {
		goto K
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dm
	Fn9166(m, b+1248, b+656, 521528, b+640, 4450344, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
p:
	an = float64(1)
	goto q
r:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c9
	Fn10157(m, b+1136, b+768, 376, 4449912)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = db
	p = 0
	a2 = Fn10113(m, d+4658, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if a3 == p {
		goto L
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = df
	Fn9166(m, b+1136, b+752, 521528, b+736, 4450128, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, d, n, L, o, N, O, P, p, q, f, Q, g int32
	var k, R, r, s, t, S, T, U, u, h, V, i, l, W, v, w int32
	var x, X, Y, Z, aa int32
	var c, y, ab, z, ac, ad, ae, af, ag, ah, ai, A, B, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, C, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, D, E, j, e, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, F int64
	var aQ, G, H, aR, aS, aT, aU, aV float64
	I = m.G0
	b = I - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	n = d + l1
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	o = d + L
	y = int64(*(*uint8)(unsafe.Add(a, uint32(o)+96)))
	aQ = *(*float64)(unsafe.Add(a, uint32(o)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn10157(m, b+432, b+176, 428392, 4172136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(z+-1) {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+432))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2512
	return
a:
	return
d:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	p = d + P
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(p)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	aR = *(*float64)(unsafe.Add(a, uint32(p)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aR
	q = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if af == 7 {
		goto i
	}
	f = q
j:
	if f == 0 {
		g = q
		goto k
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = Q
k:
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[17])))
	if int32(uint32(k)>>16) != g {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	r = d + R
	s = k & 65535
	t = s << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	aT = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aT
l:
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn9881(m, b+416, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if al&4294967167 != 67 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
n:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	u = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto o
	}
	h = u
p:
	if h == 0 {
		i = u
		goto q
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = V
q:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[18])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	v = d + W
	w = l & 65535
	x = w << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	aV = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aV
r:
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	if C&4294967167 != 67 {
		goto s
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
t:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aD&4294967167 != 67 {
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
g:
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4676634170280116224
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	Fn10143(m, b+336, 7, b+208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9870(m, b+320, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
h:
	if z == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	O = Fn10003(m, b+160)
	a = m.M
	if O == 0 {
		goto b
	}
	goto d
i:
	f = base.I32_trunc_sat_f64_u(aS)
	goto j
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	Fn9162(m, b+320, b+144, 463416, 4172208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn9072(m, b+320, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(aU)
	goto p
f:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn9162(m, b+320, b+80, 97528, 4172280)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto r
s:
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn9072(m, b+320, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto t
u:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn9072(m, b+320, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bw, b, bx, by, bz, bA, d, bB, f, c, bC, D, E, bD, bE, F int32
	var G, bF, H, I, bG, bH, J, K, bI, bJ, L, N, bK, bL, O, P int32
	var bM, bN, Q, R, bO, bP, S, T, bQ, bR, U, V, bS, bT, bU, bV int32
	var bW, W, bX, bY, bZ, b0, b1, b2, X, i, b3, Y, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, n, o, cc, j, Z, cd, ce, cf, cg, ch, aa, ab int32
	var ci, cj, ck, cl, cm, cn, ac, k, co, ad, cp, cq, cr, ae, af, ag int32
	var ah, h, ai, cs, ct, cu, l, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, aj, g, ak, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var e, al, cR, cS, cT, am, an, p, cU, ao, ap, q, cV, aq, ar, as int64
	var r, cW, at, au, av, s, cX, aw, ax, ay, t, cY, az, aA, aB, u int64
	var cZ, aC, aD, aE, v, c0, aF, aG, aH, w, c1, aI, aJ, c2, c3, z int64
	var c4, c5, c6, c7, c8, aK, aL, aM, c9, aN, da, db, aO, aP, aQ, aR int64
	var x, aS, aT, aU, y, aV, aW, aX, aY, aZ, dc, dd, de, df, a0, dg int64
	var dh, di, dj, dk, a1, dl, dm, dn, do, a2, a3, a4, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, a5, a6, dz, dA, dB, dC, dD, dE, a7, dF int64
	var dG, dH, A, dI, dJ, a8, dK, dL, B, C, dM, a9, dN, dO, dP, ba int64
	var bb, bc, bd, dQ, dR, dS, dT, be, bf, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bg, ed, ee, ef int64
	var bh, bi, eg, eh, ei, ej, ek, el, em, en, bj int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, bk, bl, ez, eA, eB float64
	var eC, bm, eD, bn, bo, bp, bq, eE, br, bs, eF, bt, eG, bu, bv, eH float64
	var eI, eJ, eK, eL, eM, eN, eO, eP float64
	_ = bz
	bw = m.G0
	b = bw - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bx-(b+1632)) < 131073 {
		goto c
	}
	Fn8678(m, b+1632)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	d = Fn10114(m, l1, 22)
	a = m.M
	bB = Fn10113(m, bA+5161, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + f
	bC = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(bC)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(bB)
	Fn10056(m, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(D)
	E = f + D
	al = int64(*(*uint8)(unsafe.Add(a, uint32(E)+912)))
	eo = *(*float64)(unsafe.Add(a, uint32(E)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cR
	Fn9881(m, b+1584, b+1072, b+1056)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cT
	Fn3476(m, b+1392, b+1040)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	am = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = ep
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(F)
	G = f + F
	an = int64(*(*uint8)(unsafe.Add(a, uint32(G)+880)))
	eq = *(*float64)(unsafe.Add(a, uint32(G)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = an
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cU
	Fn9881(m, b+1392, b+1024, b+1008)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = er
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(H)
	I = f + H
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(I)+992)))
	es = *(*float64)(unsafe.Add(a, uint32(I)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ap
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cV
	Fn9881(m, b+1392, b+992, b+976)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aq
	Fn3476(m, b+1568, b+960)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(J)
	K = f + J
	as = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1008)))
	et = *(*float64)(unsafe.Add(a, uint32(K)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = as
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cW
	Fn9881(m, b+1392, b+944, b+928)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	Fn3476(m, b+1552, b+912)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(L)
	N = f + L
	av = int64(*(*uint8)(unsafe.Add(a, uint32(N)+1024)))
	eu = *(*float64)(unsafe.Add(a, uint32(N)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = av
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = s
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cX
	Fn9881(m, b+1392, b+896, b+880)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aw
	Fn3476(m, b+1536, b+864)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(O)
	P = f + O
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1040)))
	ev = *(*float64)(unsafe.Add(a, uint32(P)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ay
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	Fn9881(m, b+1392, b+848, b+832)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	Fn3476(m, b+1520, b+816)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(Q)
	R = f + Q
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(R)+1056)))
	ew = *(*float64)(unsafe.Add(a, uint32(R)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aB
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cZ
	Fn9881(m, b+1392, b+800, b+784)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	Fn3476(m, b+1504, b+768)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(S)
	T = f + S
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(T)+1072)))
	ex = *(*float64)(unsafe.Add(a, uint32(T)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aE
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c0
	Fn9881(m, b+1392, b+752, b+736)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	Fn3476(m, b+1488, b+720)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(U)
	V = f + U
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(V)+1088)))
	ey = *(*float64)(unsafe.Add(a, uint32(V)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aH
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c1
	Fn9881(m, b+1392, b+704, b+688)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aI
	Fn3476(m, b+1472, b+672)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c3
	Fn10157(m, b+1616, b+656, 585592, 4531128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = z
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c4
	if 1 < uint64(z+-1) {
		goto l
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) != 1 {
		goto b
	}
d:
	W = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4680891479302864896
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4680825508605198336
	Fn10056(m, d)
	a = m.M
	bX = Fn9339(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bX)
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aM
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c9
	Fn10157(m, b+1392, b+608, 2904, 2345568)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ez
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	b0 = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 4681248270826078208
	Fn10056(m, d)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = db
	Fn10157(m, b+1392, b+592, 376, 4531272)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	Fn10157(m, b+1600, b+576, 2904, 4531344)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = eA
	if uint32(base.I32_wrap_i64(aQ)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	X = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	b3 = Fn10113(m, i+5145, X)
	a = m.M
	Y = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(b3)
	Fn10056(m, d)
	a = m.M
	b4 = Fn10113(m, i+5146, X)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(b4)
	Fn10056(m, d)
	a = m.M
	aR = 4693316166855163904
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aR
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = x
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	Fn9329(m, b+1392, b+560, b+544)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = eB
	if uint32(base.I32_wrap_i64(aT)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	aU = 4691409819851030528
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aU
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	aV = 4691426037647540224
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	Fn9329(m, b+1392, b+528, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = eC
	if uint32(base.I32_wrap_i64(aW)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1464)))
	if aX == 6 {
		aZ = aX
		goto q
	}
	b7 = Fn10113(m, i+5147, 0)
	a = m.M
	aY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(b7)
	aZ = aY
q:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dd
	Fn10157(m, b+1392, b+496, 376, 4531992)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = df
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	if b9 != 0 {
		bm = float64(87784)
		goto r
	}
	ca = Fn9337(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bm = base.F64_convert_i32_u(ca)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bm
	a0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dg
	n = b + 1184
	o = b + 480
	cc = m.G0
	j = cc - 48
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Z == 6 {
		goto s
	}
	if Z != 33 {
		goto t
	}
	dh = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = di
	Fn8721(m, j+32, j+16)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = dk
	Fn8779(m, n, j)
	a = m.M
e:
	m.G0 = j + 48
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(a1+-1) {
		goto u
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243928)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	c7 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c7
	c8 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c8
	Fn10157(m, b+1392, b+624, 48336, 4531200)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aK
	goto d
l:
	if z == 0 {
		goto b
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c6
	bV = Fn10003(m, b+640)
	a = m.M
	if bV != 0 {
		goto d
	}
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = *(*float64)(unsafe.Add(a, uint32(o)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+base.I32_trunc_sat_f64_u(eD))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(cf)>>4) & 1)
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto e
f:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	Fn10157(m, b+1392, b+448, 376, 4532064)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	aa = b + 1168
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	ab = *(*int32)(unsafe.Add(a, uint32(b+432)+8))
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(base.B2i32(5 < ab) & base.B2i32(ab&-129 != 67))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(a4+-1) {
		goto v
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243984)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if a1 == 0 {
		goto g
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dm
	cg = Fn10003(m, b+464)
	a = m.M
	if cg == 0 {
		goto g
	}
	goto f
h:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = du
	Fn9306(m, b+1392, b+400, b+384)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dy
	Fn9306(m, b+1392, b+368, b+352)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a5 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dC
	Fn9136(m, b+1392, b+336, b+320, b+304, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if base.I32_wrap_i64(aZ) != 6 {
		goto w
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bs = eE
x:
	cn = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(cn)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bs
	Fn10056(m, d)
	a = m.M
	ac = 5
	Fn9120(m, b+1392, ac)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dE
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	k = f + base.I32_trunc_sat_f64_u(eF)
	co = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(k)+17)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4689136167243743232
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4689132318953046016
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 4689135067732115456
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 4689135754926882816
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = 4689134792854208512
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if ad != 0 {
		goto y
	}
	cp = Fn10115(m, 590192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cp)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dH
	Fn9394(m, b+1392, b+288, 2345712, b+272)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
z:
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = bt
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto A
	}
	Fn10056(m, d)
	a = m.M
A:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dJ
	Fn9551(m, b+1392, b+256)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = eG
	if uint32(base.I32_wrap_i64(a8)) < 3 {
		goto B
	}
	Fn10056(m, d)
	a = m.M
B:
	ae = 0
	af = 2
	ag = Fn10106(m, ae, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+ag))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bt
	bu = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = bu
	ah = 10
	Fn9120(m, b+1392, ah)
	a = m.M
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dL
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	h = f + base.I32_trunc_sat_f64_u(bv)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = 9218868437227405312
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = B
	*(*float64)(unsafe.Add(a, uint32(h)+80)) = bu
	*(*int64)(unsafe.Add(a, uint32(h)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 5188710824524513794
	*(*uint8)(unsafe.Add(a, uint32(h)+88)) = uint8(af)
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(h)+104)) = eH
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(h)+89)) = uint8(dM)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if ai != 0 {
		goto C
	}
	cs = Fn10115(m, 590336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(cs)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	Fn9394(m, b+1392, b+240, 2345784, b+224)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
D:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = bv
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto E
	}
	Fn10056(m, d)
	a = m.M
E:
	cu = Fn10113(m, i+5164, d)
	a = m.M
	l = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = base.F64_convert_i32_u(cu)
	Fn10056(m, d)
	a = m.M
	cv = Fn10113(m, i+5166, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = base.F64_convert_i32_u(cv)
	Fn10056(m, d)
	a = m.M
	cw = Fn10113(m, i+5168, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = base.F64_convert_i32_u(cw)
	Fn10056(m, d)
	a = m.M
	cx = Fn10113(m, i+5169, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = base.F64_convert_i32_u(cx)
	Fn10056(m, d)
	a = m.M
	cy = Fn10113(m, i+5170, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = base.F64_convert_i32_u(cy)
	Fn10056(m, d)
	a = m.M
	cz = Fn10113(m, i+5171, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = base.F64_convert_i32_u(cz)
	Fn10056(m, d)
	a = m.M
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1448)))
	if bb == 6 {
		bd = bb
		goto F
	}
	cA = Fn10113(m, i+5173, d)
	a = m.M
	bc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(cA)
	bd = bc
F:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dT
	Fn10157(m, b+1392, b+208, 6328, 4538688)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = be
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dV
	Fn10157(m, b+1392, b+192, 6328, 4538760)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dX
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	Fn10157(m, b+1392, b+176, 6328, 4538832)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d0
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	Fn10157(m, b+1392, b+160, 6328, 4538904)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d3
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	Fn10157(m, b+1392, b+144, 6328, 4538976)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d6
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	Fn10157(m, b+1392, b+128, 6328, 4539048)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	Fn10157(m, b+1392, b+112, 6328, 4539120)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	aj = 7
	Fn9120(m, b+1424, aj)
	a = m.M
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	g = f + base.I32_trunc_sat_f64_u(eO)
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = eP
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ec)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dY)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(d1)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(d4)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(d7)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(eb)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = eI
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = eJ
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = eK
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = eL
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = eM
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = eN
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	if ak != 0 {
		goto G
	}
	cI = Fn10115(m, 591960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(cI)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ef
	Fn9394(m, b+1392, b+96, 2346072, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
H:
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bh
	bi = 4688250785505476608
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bi
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ej
	Fn9183(m, b+1392, b+64, b+48, b+32, 1828879169)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if base.I32_wrap_i64(bd) == 6 {
		goto I
	}
	cL = Fn10113(m, i+5173, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(cL)
I:
	cM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cM == 0 {
		goto J
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	Fn9166(m, b+1392, b+16, 96504, b, 4539192, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = b + 3680
	return
v:
	if a4 == 0 {
		goto i
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dq
	ci = Fn10003(m, b+416)
	a = m.M
	if ci == 0 {
		goto i
	}
	goto h
w:
	cm = Fn10113(m, i+5147, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	br = base.F64_convert_i32_u(cm)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = br
	bs = br
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ad)
	goto z
C:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ai)
	goto D
G:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ak)
	goto H
J:
	Fn10017(m, 42, 96824)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a8, b, a9, ba, e, c, G, l, bb, bc, bd, be, bf, bg, bh, bi int32
	var v, bj, n, bk, H, bl, bm, bn, bo, I, bp, J, bq, K, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, L, N, bC, w, bD, bE, O int32
	var i, bF, bG, P, bH, bI, Q, k, R, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, x, S, y, bR, bS, bT, bU, bV, bW, bX, bY, T, U, V, bZ int32
	var W, h, b0, X, b1, b2, b3, Y, b4, b5, b6, Z, b7, b8, aa, f int32
	var b9, ab, ca, cb int32
	var d, o, cc, cd, ac, ce, cf, cg, ch, ci, ad, cj, ae, ck, cl, cm int64
	var af, ag, cn, co, ah, cp, cq, ai, cr, cs, aj, ct, cu, cv, ak, cw int64
	var cx, cy, p, cz, cA, cB, cC, cD, cE, al, cF, q, cG, am, an, ao int64
	var ap, cH, cI, cJ, cK, cL, cM, r, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, aq, cX, cY, ar, as, z, A, cZ, c0, c1, c2, c3, c4, at int64
	var au, B, C, c5, c6, c7, c8, s, c9, da, db, dc, dd, de, df, dg int64
	var av, dh, t, di, dj, aw, dk, ax, ay, az, dl, dm, aA, dn, do, dp int64
	var dq, dr, aB, aC, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, aD int64
	var dD, aE, dE, dF, dG, aF, aG, aH, dH, dI, dJ, dK, dL, dM, aI, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, D, dV, dW, aJ, j, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, aK, E, aL, aM, d6, d7, d8, d9, ea, eb, aN int64
	var F, aO, ec, ed, ee, ef, eg, eh, aP, ei, ej, ek, aQ, el, em, aR int64
	var aS, aT, aU, en, eo, aV, ep, eq, er, aW, es, et, eu int64
	var aX, ev, g, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aY, aZ, eG float64
	var u, a0, a1, eH, a2, eI, eJ, eK, eL, eM, a3, eN, eO, eP, eQ, eR float64
	var eS, eT, a4, eU, a5, eV, eW, a6, a7, eX, eY, eZ, e0, e1 float64
	a8 = m.G0
	b = a8 - 3888
	m.G0 = b
	if 33030144 <= uint32(b+1824) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a9-(b+1824)) < 131073 {
		goto e
	}
	Fn8678(m, b+1824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o
	aX = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = aX
	l = e + G
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1600)))
	ev = *(*float64)(unsafe.Add(a, uint32(l)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cc
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = o
	ew = *(*float64)(unsafe.Add(a, uint32(l)+1608))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = ew
	Fn9120(m, b+1712, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = g
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	ex = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ac
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ci
	Fn9876(m, b+1664, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ey = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ey
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ad
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cj
	Fn10157(m, b+1632, b+1168, 430584, 5236296)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	ez = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ae
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ck
	Fn10157(m, b+1600, b+1152, 430584, 5236368)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if be != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bf = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eA))))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(bf)
	v = b + 1584
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	eB = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_add(eB, float64(-1))
n:
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ai
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cs
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ai
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cu
	Fn9874(m, b+1552, b+1072, b+1056, b+1040)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn9120(m, b+1536, 2)
	a = m.M
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	n = e + base.I32_trunc_sat_f64_u(eC)
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = eD
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cv)
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bk)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if H != 0 {
		goto o
	}
	bl = Fn10115(m, 685696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(bl)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ak
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cy
	Fn9394(m, b+3872, b+1024, 2443632, b+1008)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
p:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = p
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = p
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cE
	Fn9876(m, b+1808, b+992, b+976, b+960, b+944)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	eE = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = eE
	al = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = al
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cF
	Fn10157(m, b+1776, b+928, 430584, 5236440)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = q
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cG
	if q == 0 {
		goto g
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	I = base.I32_trunc_sat_f64_u(eF)
	if q != 7 {
		goto q
	}
	if I == 0 {
		goto g
	}
q:
	bp = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	bq = Fn10113(m, J+8247, bp)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(bq)
	K = base.I32_wrap_i64(q)
	if K == 81 {
		goto r
	}
	if K != 72 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+I)+12))
	if br == 0 {
		goto t
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = am
	Fn10157(m, b+1680, b+768, 460416, 5236584)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cK
	Fn9870(m, b+3872, b+752, b+736, b+720)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cM
u:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cU
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = e + L
	av = int64(*(*uint8)(unsafe.Add(a, uint32(N)+1120)))
	eG = *(*float64)(unsafe.Add(a, uint32(N)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(L)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = av
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dh
	t = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	u = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	Fn10157(m, b+1760, b+592, 487464, 5236728)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 2
	if base.F64_ne(u, float64(-1)) != 0 {
		goto v
	}
	a0 = float64(0)
w:
	if t == 1 {
		goto x
	}
	a1 = float64(1)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = a1
	di = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dj
	w = Fn10106(m, 0, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = g
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	eH = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dk
	Fn10157(m, b+3872, b+576, 183536, 5236800)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	Fn10157(m, b+3872, b+560, 128032, 5236872)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = az
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = a2
	O = 3
	Fn9120(m, b+3872, O)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dm
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	i = e + base.I32_trunc_sat_f64_u(eI)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(az)
	bF = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bF)
	bG = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	if P != 0 {
		goto z
	}
	bH = Fn10115(m, 685800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bH)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dp
	Fn9394(m, b+3872, b+544, 2443704, b+528)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
A:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dr
	Fn10112(m, w, 0, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+w))) = 1
	Q = 4
	Fn9120(m, b+1616, Q)
	a = m.M
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	k = e + base.I32_trunc_sat_f64_u(eJ)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 122161091
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694137502041112576
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = aB
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if R != 0 {
		goto B
	}
	bJ = Fn10115(m, 685840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bJ)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = du
	Fn9394(m, b+3872, b+496, 2443776, b+480)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
C:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dC
	Fn9876(m, b+3872, b+464, b+448, b+432, b+416)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	eK = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dD
	Fn10157(m, b+3872, b+400, 430584, 5236944)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aE
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dE
	if base.I32_wrap_i64(aE) != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bN = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eL))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(bN)
	x = b + 1744
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	eM = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_add(eM, float64(-1))
E:
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = t
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if t != 1 {
		goto F
	}
	if aI != 1 {
		goto b
	}
	if base.F64_eq(u, a3) != 0 {
		goto c
	}
b:
	D = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = g
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dV
	eN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eN
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dW
	eO = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = eO
	bT = Fn10113(m, J+8244, l1)
	a = m.M
	aJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(bT)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d3
	Fn2997(m, b+3872, b+208, bU, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d5
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = eP
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto j
	}
G:
	Fn10056(m, l1)
	a = m.M
j:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	F = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	eT = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = F
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(T)
	U = e + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = F
	a4 = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = base.I64_extend_i32_u(V) & 255
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	eU = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ec
	Fn10157(m, b+1696, b+112, 593160, 5237016)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ee
	W = 5
	Fn9120(m, b+3872, W)
	a = m.M
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eg
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	h = e + base.I32_trunc_sat_f64_u(a5)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4693863036451028992
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bY)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eT
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4681760093488807936
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = a4
	b0 = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(b0)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(V)
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = eV
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(eh)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if X != 0 {
		goto H
	}
	b1 = Fn10115(m, 685888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(b1)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ek
	Fn9394(m, b+3872, b+96, 2443848, b+80)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
I:
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	eW = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	el = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	Fn10157(m, b+3872, b+64, 111736, 5237088)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = g
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aS
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = a6
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = base.I64_extend_i32_u(Y) & 255
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aU
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	Fn3492(m, b+3872, b4, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eo
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	eX = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = eX
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aV
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = e + b6
	eY = *(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[27]))))
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn10157(m, b+3872, b+32, 111736, 5237160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	aa = 7
	Fn9120(m, l0, aa)
	a = m.M
	e0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = e + base.I32_trunc_sat_f64_u(e0)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a5
	b9 = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(b9)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693387085355155456
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = a6
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(em)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = a7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(Y)
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = e1
	er = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(eq)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = eY
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = eZ
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if ab != 0 {
		goto J
	}
	ca = Fn10115(m, 685944)
	a = m.M
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ca)
	es = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9394(m, b+3872, b+16, 2443920, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
K:
	m.G0 = b + 3888
	return
a:
	return
m:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cm
	Fn9872(m, b+1584, b+1136)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if base.I32_wrap_i64(af) != 4 {
		goto L
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ag
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = co
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	Fn9070(m, b+1568, 1, b+1104, b+1088)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto n
L:
	if af == 1 {
		v = b + 1584
		goto f
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cq
	Fn9067(m, b+3872, b+1120)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	v = b + 3872
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(H)
	goto p
k:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dg
	goto h
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = s
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	Fn9502(m, b+3872, b+816, b+800, b+784)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = de
	goto k
g:
	Fn10017(m, 42, 97192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	Fn10157(m, b+3872, b+656, 460416, 6282240)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c8
	Fn9870(m, b+1728, b+640, b+624, b+608)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto h
r:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cW
	Fn8778(m, b+1392, b+912)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aq+-1) {
		goto M
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto l
	}
	goto d
t:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = r
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	Fn8726(m, b+3872, b+704, b+688, b+672)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cS
	goto u
l:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ar
	Fn10157(m, b+3872, b+880, 460416, 5236656)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c2
	Fn9870(m, b+3872, b+864, b+848, b+832)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c4
	goto k
M:
	if aq == 0 {
		goto d
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cY
	bv = Fn10003(m, b+896)
	a = m.M
	if bv == 0 {
		goto d
	}
	goto l
v:
	a0 = float64(1)
	goto w
x:
	a1 = a0
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(P)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(R)
	goto C
D:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dG
	Fn9872(m, b+1744, b+384)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if base.I32_wrap_i64(aF) != 4 {
		goto N
	}
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aH
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	Fn9070(m, b+3872, 1, b+352, b+336)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dK
	goto E
N:
	if aF == 1 {
		x = b + 1744
		goto i
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dM
	Fn9067(m, b+3872, b+368)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	x = b + 3872
	goto i
c:
	E = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = g
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	eQ = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aL
	eR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = eR
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aM
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn2996(m, b+3872, bW, b+256, b+240, b+224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eb
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = eS
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) <= 2 {
		goto j
	}
	goto G
F:
	S = base.I32_wrap_i64(aI)
	y = base.I32_wrap_i64(t)
	if y&-129 != 67 {
		goto O
	}
	if S&-129 == 67 {
		goto P
	}
O:
	if y != S {
		goto b
	}
	if y != 4 {
		goto Q
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dQ
	bR = Fn10146(m, b+320, b+304)
	a = m.M
	if bR == 0 {
		goto c
	}
	goto b
Q:
	if base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(a3) {
		goto c
	}
	goto b
P:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dU
	bS = Fn10130(m, b+288, b+272)
	a = m.M
	if bS == 0 {
		goto b
	}
	goto c
H:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(X)
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ab)
	goto K
}
func Fn4093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var bn, a, bo, bp, bq, br, bs, bt, T, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, U, bD, bE, bF, bG, bH, bI, d, f, bJ, bK, bL, bM, bN int32
	var V, B, e, W, bO, bP, bQ, C, bR, bS, bT, X, Y, bU, bV, bW int32
	var r, s, h, bX, Z, aa, D, bY, bZ, b0, b1, b2, b3, ab, E, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, F, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, ac, g, cn, ad, co, cp, cq, cr int32
	var c, cs, ct, cu, cv, cw, cx, ae, cy, t, cz, cA, cB, cC, af, cD int64
	var cE, cF, cG, ag, cH, i, ah, ai, aj, cI, cJ, cK, cL, cM, cN, ak int64
	var al, am, an, ao, cO, u, cP, cQ, cR, cS, ap, cT, cU, cV, cW, aq int64
	var cX, j, ar, as, at, cY, cZ, c0, c1, c2, c3, au, av, aw, c4, v int64
	var ax, c5, c6, c7, c8, c9, ay, da, db, dc, dd, az, de, aA, aB, df int64
	var dg, aC, aD, k, dh, di, l, aE, aF, dj, dk, dl, dm, dn, aG, aH int64
	var do, aI, dp, dq, G, H, aJ, dr, ds, aK, aL, I, aM, q, n, dt int64
	var J, aN, du, K, aO, aP, dv, dw, aQ, aR, dx, dy, L, dz, w, x int64
	var dA, o, aS, aT, dB, dC, aU, aV, dD, dE, dF, dG, dH, aW, aX, dI int64
	var dJ, dK, aY, N, dL, aZ, dM, dN, a0, O, P, dO, dP, a1, dQ, y int64
	var dR, dS, dT, dU, dV, dW, a2, dX, a3, a4, z, dY, dZ, d0, d1, a5 int64
	var d2, d3, a6, d4, a7, a8, A, d5, d6, d7, d8, d9, ea, eb, a9, ba int64
	var bb, p, bc, bd, be, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, bf int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, bg, bh, eH, eI, bi, bj, eJ, Q float64
	var eK, eL, bk, eM, R, eN, eO, eP, S, eQ, eR, bl, bm, eS, eT, eU float64
	var eV float64
	bn = m.G0
	a = bn - 4240
	m.G0 = a
	if 33030144 <= uint32(a+2176) {
		goto n
	}
	bo = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bo-(a+2176)) < 131073 {
		goto n
	}
	Fn8678(m, a+2176)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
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
	cs = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ct
	Fn10157(m, a+2160, a+1296, 317016, 4398288)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cv
	Fn10157(m, a+2144, a+1280, 97528, 4398360)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cx
	bs = Fn10129(m, a+1264, 316048, 3)
	b = m.M
	if bs == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(b, _consts[0]))
	T = bt + l1
	ez = *(*float64)(unsafe.Add(b, uint32(T)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = ez
	ae = int64(*(*uint8)(unsafe.Add(b, uint32(T)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ae
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cy
	Fn10157(m, a+2112, a+1248, 509464, 4398432)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = t
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cC
	Fn9870(m, a+4224, a+1232, a+1216, a+1200)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = af
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = eA
	if af&4294967167 != 67 {
		goto v
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cE
w:
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = 4692532558661943296
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cH
	eB = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ag
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = i
	Fn10143(m, a+2080, 3, a+1824)
	b = m.M
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = i
	ai = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = i
	aj = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = i
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cJ
	Fn9118(m, a+1808, a+1168, a+1152, a+1136, a+1120)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cL
	Fn10015(m, a+1104)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
u:
	cM = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cN
	Fn10157(m, a+4224, a+1088, 317016, 4398504)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ak
	Fn10157(m, a+4224, a+1072, 97528, 4398576)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = am
	bB = Fn10129(m, a+1056, 507416, 9)
	b = m.M
	if bB == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(b, _consts[0]))
	U = bC + l1
	eC = *(*float64)(unsafe.Add(b, uint32(U)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = eC
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(U)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ao
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cO
	Fn10157(m, a+2112, a+1040, 509464, 4398648)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = u
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cS
	Fn9870(m, a+4224, a+1024, a+1008, a+992)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	eD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = eD
	if ap&4294967167 != 67 {
		goto y
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cU
z:
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = 4692533245856710656
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cX
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aq
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = j
	Fn10143(m, a+2080, 3, a+1696)
	b = m.M
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = j
	as = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = j
	at = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = j
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cZ
	Fn9118(m, a+1680, a+960, a+944, a+928, a+912)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c1
	Fn10015(m, a+896)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cG
	Fn9072(m, a+1872, a+1184)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto w
x:
	c2 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c3
	Fn10157(m, a+4224, a+880, 317016, 4398720)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	f = d + l1
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(f)+64)))
	eF = *(*float64)(unsafe.Add(b, uint32(f)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aw
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c4
	Fn10157(m, a+4224, a+864, 507400, 4398792)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = eG
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = v
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ax
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c9
	Fn9876(m, a+2048, a+848, a+832, a+816, a+800)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(ay+-1) {
		goto A
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto o
	}
b:
	cr = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cr == 0 {
		goto B
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ew
	Fn10004(m, l0, a+16, a)
	b = m.M
C:
	m.G0 = a + 4240
	return
y:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cW
	Fn9072(m, a+1872, a+976)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto z
o:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dd
	Fn9934(m, a+4224, a+768)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = az
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = de
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aA
	aB = az & 4294967295
	if aB == 72 {
		goto D
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dg
	Fn9115(m, a+4224, a+752)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aC
	Fn10116(m, a+736)
	b = m.M
D:
	eH = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	V = base.I32_trunc_sat_f64_u(eH)
	B = d + V
	e = 0
E:
	if aB != 72 {
		goto F
	}
	W = *(*int32)(unsafe.Add(b, uint32(B)))
	if W <= e {
		goto d
	}
	if uint32(W) <= uint32(e) {
		goto e
	}
	bO = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bO) <= uint32(e) {
		goto e
	}
	bP = *(*int32)(unsafe.Add(b, uint32(B)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bP+e<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = k
f:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aH
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = do
	if base.I32_wrap_i64(aH) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(V)
	aI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aI
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dp
	Fn9424(m, a+2112, a+672, e)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
H:
	r = a + 2112
	s = e + 1
g:
	dq = *(*int64)(unsafe.Add(b, uint32(r)))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dq
	G = *(*int64)(unsafe.Add(b, uint32(r)+8))
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = G
	Q = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = Q
	h = base.I32_wrap_i64(G)
	if uint32(h+-80) < 12 {
		K = H
		goto p
	}
	aJ = 0
	if h == 72 {
		q = aJ
		goto q
	}
	if h == 195 {
		q = aJ
		goto q
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ds
	Fn9115(m, a+4224, a+656)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aK
	Fn10116(m, a+640)
	b = m.M
	eK = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	Z = base.I32_trunc_sat_f64_u(eK)
	I = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	aM = I & 4294967295
	if aM != 0 {
		goto r
	}
	if Z != 0 {
		goto r
	}
	q = I
q:
	if h != 72 {
		K = q
		goto p
	}
	aa = base.I32_trunc_sat_f64_u(Q)
	D = d + aa
	bY = *(*int32)(unsafe.Add(b, uint32(D)))
	if bY == 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if bZ == 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(D)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+b0)))
	if n == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto I
	}
	w = 1
	R = base.F64_reinterpret_i64(n)
	x = q
s:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = w
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dA
	if h != 72 {
		goto J
	}
	ab = base.I32_trunc_sat_f64_u(Q)
	E = d + ab
	b4 = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(b4) < 2 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(b5) <= 1 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(E)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+b6)+8))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = o
i:
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = N
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dL
	if base.I32_wrap_i64(N) != 0 {
		a0 = N
		goto L
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(ab)
	aZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aZ
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dM
	Fn9424(m, a+2080, a+448, 1)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	a0 = dN
L:
	eP = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	F = 0
	O = a0
	S = eP
	P = x
t:
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = O
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = S
	if P != 0 {
		goto M
	}
	if F == 0 {
		goto N
	}
M:
	Fn10117(m)
	b = m.M
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dP
	Fn9116(m, a+4224, a+432)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
N:
	a1 = int64(*(*uint8)(unsafe.Add(b, uint32(f)+64)))
	eQ = *(*float64)(unsafe.Add(b, uint32(f)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a1
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dQ
	Fn10157(m, a+1968, a+416, 150128, 4398864)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	dU = *(*int64)(unsafe.Add(b, uint32(l4)))
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dT
	Fn9876(m, a+1984, a+400, a+384, a+368, a+352)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a2 = int64(*(*uint8)(unsafe.Add(b, uint32(f)+64)))
	eR = *(*float64)(unsafe.Add(b, uint32(f)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a2
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dX
	Fn10157(m, a+4224, a+336, 508632, 4398936)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a4
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a3
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d1
	Fn9876(m, a+1952, a+320, a+304, a+288, a+272)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if 1 < uint64(a5+-1) {
		goto O
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto j
	}
P:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	eT = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	ac = 3
	Fn9120(m, a+4224, ac)
	b = m.M
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ek
	eU = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	g = d + base.I32_trunc_sat_f64_u(eU)
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = eT
	cn = 195
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(cn)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4692460952967184384
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(ei)
	eV = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = eV
	el = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*uint8)(unsafe.Add(b, uint32(g)+18)) = uint8(el)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[33])))
	if ad != 0 {
		goto Q
	}
	co = Fn10115(m, 511696)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(co)
	bf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bf
	em = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eo
	Fn9394(m, a+4224, a+240, 2310216, a+224)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
R:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = es
	Fn4090(m, a+4224, l1, a+208, a+192)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e = s
	goto E
A:
	if ay == 0 {
		goto b
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = db
	bL = Fn10003(m, a+784)
	b = m.M
	if bL == 0 {
		goto b
	}
	goto o
e:
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aG
	goto f
d:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	if dl != 0 {
		goto S
	}
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	if base.I32_trunc_sat_f64_u(eJ) == 0 {
		goto b
	}
S:
	Fn10117(m)
	b = m.M
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dn
	Fn9116(m, a+4224, a+688)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
F:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = di
	Fn9207(m, a+2096, a+720)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	eI = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	C = d + base.I32_trunc_sat_f64_u(eI)
	bR = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(bR) < 3 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bS) <= 2 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(b, uint32(C)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+bT)+16))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = l
l:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if 1 < uint64(aF+-1) {
		goto U
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		r = a + 2096
		s = e
		goto g
	}
	goto d
G:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
k:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aE
	goto l
T:
	if l&4398046511104 != 0 {
		X = a + 1584
		*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
U:
	Y = a + 2096
	if aF == 0 {
		r = Y
		s = e
		goto g
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dk
	bU = Fn10003(m, a+704)
	b = m.M
	if bU == 0 {
		r = Y
		s = e
		goto g
	}
	goto d
h:
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aY
	goto i
r:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dH
	Fn9207(m, a+4224, a+608)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aW
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dJ
	Fn9207(m, a+4224, a+592)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	eO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	F = base.B2i32(aM == 0) | base.B2i32(Z != 0)
	O = dK
	S = eO
	P = I
	goto t
m:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	eM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	w = dz
	R = eM
	x = L
	goto s
p:
	if h&-129 != 67 {
		goto V
	}
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aO
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aP
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aP
	Fn9060(m, a+4224, a+544, a+528)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	L = K
	goto m
c:
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(aa)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aN
	du = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = du
	Fn9424(m, a+4224, a+624, 0)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	L = q
	goto m
I:
	if n&4398046511104 == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	eL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	J = dt
	bk = eL
X:
	if base.I32_wrap_i64(J) != 0 {
		w = J
		R = bk
		x = q
		goto s
	}
	goto c
W:
	J = int64(uint64(n)>>43) & 255
	bk = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto X
V:
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aR
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aR
	Fn9878(m, a+4224, a+576, a+560)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	L = K
	goto m
J:
	if h&-129 != 67 {
		goto Y
	}
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aS
	aT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aT
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aT
	Fn9060(m, a+4224, a+480, a+464)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
Z:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	eN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	F = 0
	O = dF
	S = eN
	P = x
	goto t
K:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
Y:
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aU
	aV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aV
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aV
	Fn9878(m, a+4224, a+512, a+496)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto Z
j:
	a6 = int64(*(*uint8)(unsafe.Add(b, uint32(f)+64)))
	eS = *(*float64)(unsafe.Add(b, uint32(f)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a6
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d4
	Fn10157(m, a+4224, a+176, 509464, 4399008)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a8
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a7
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d6
	Fn9870(m, a+1936, a+160, a+144, a+128)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if d7&4294967167 != 67 {
		goto aa
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = d9
ab:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bb
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = 4692534070490431488
	Fn10143(m, a+1904, 3, a+1392)
	b = m.M
	bc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = p
	bd = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = p
	be = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ed
	Fn9118(m, a+1376, a+96, a+80, a+64, a+48)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ef
	Fn10015(m, a+32)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if a5 == 0 {
		goto j
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d3
	ch = Fn10003(m, a+256)
	b = m.M
	if ch != 0 {
		goto P
	}
	goto j
aa:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eb
	Fn9072(m, a+4224, a+112)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ab
Q:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(ad)
	goto R
B:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ey
	goto C
}
func Fn4641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bY, b, bZ, b0, al, c, g, b1, h, K, b2, am, an, ao, b3, b4 int32
	var ap, i, b5, j, L, b6, aq, ar, as, b7, b8, b9, at, k, ca, l int32
	var N, cb, au, av, aw, cc, cd, ce, ax, n, cf, o, O, cg, ay, az int32
	var aA, ch, ci, cj, aB, p, ck, q, P, cl, aC, aD, aE, cm, aF, cn int32
	var aG, r, co, s, Q, cp, aH, aI, aJ, cq, cr, cs, ct, aK, t, cu int32
	var u, R, cv, aL, aM, aN, cw, cx, cy, aO, v, cz, w, S, cA, aP int32
	var aQ, aR, cB, aS, cC, aT, x, cD, y, T, cE, aU, aV, aW, cF, cG int32
	var cH, aX, z, cI, A, U, cJ, aY, aZ, a0, cK, cL, cM, a1, B, cN int32
	var C, V, cO, a2, a3, a4, cP, a5, cQ, a6, D, cR, E, W, cS, a7 int32
	var a8, a9, cT, cU, cV, X, Y, cW, Z, cX, aa, cY, ba, F, cZ, G int32
	var ab, c0, bb, bc, bd, c1, c2, c3, be, H, c4, I, ac, c5, bf, bg int32
	var bh, c6, c7 int32
	var d, c8, c9, da, db, ad, dc, dd, de, e, df, dg, dh, di, dj, dk int64
	var bi, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, ae, af, bj, bk int64
	var dw, dx, bl, dy, dz, dA, dB, dC, dD, bm, bn, J, bo, bp, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, bq, dO, dP, dQ, dR, dS, br, bs int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bt, bu, d5, d6 int64
	var bv, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, bw, eh, ei, ej, ek int64
	var el, bx, by, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, bz int64
	var bA, ey, ez, bB, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, bC, eK int64
	var eL, eM, eN, eO, bD, bE, eP, eQ, eR, eS, eT, eU, eV, eW, ag, eX int64
	var eY, eZ, ah, e0, e1, e2, ai, e3, e4, e5, e6, e7, e8, e9, bF, bG int64
	var fa, fb, aj, fc, fd, fe, ff, fg, fh, fi, bH, bI, fj, fk, fl, fm int64
	var fn, fo, fp, f, fq, fr, fs, ft, bJ, bK, fu, fv, fw, fx, fy, fz float64
	var fA, fB, fC, fD, bL, bM, fE, fF, fG, fH, fI, fJ, fK, bN, bO, fL float64
	var fM, fN, fO, fP, ak, bP, bQ, bR, bS, bT, bU, bV, fQ, fR, bW, bX float64
	var fS, fT float64
	bY = m.G0
	b = bY - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bZ-(b+1280)) < 131073 {
		goto h
	}
	Fn8678(m, b+1280)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
h:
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
	al = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fn = *(*float64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c8 == 7 {
		goto M
	}
	g = al
N:
	if g == 0 {
		h = al
		goto O
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = b1
O:
	if h == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(K)>>16) != h {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	am = c + b2
	an = K & 65535
	ao = an << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c9
	fo = *(*float64)(unsafe.Add(a, uint32(am+ao+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fo
P:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ad
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dc
	if ad == 0 {
		goto j
	}
	if ad != 7 {
		goto Q
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(fp) == 0 {
		goto j
	}
Q:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = de
	Fn10157(m, b+1248, b+896, 97528, 3458112)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	e = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if e != 1 {
		goto R
	}
	if base.F64_eq(f, float64(26)) != 0 {
		goto k
	}
b:
	aK = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 7 {
		goto S
	}
	t = aK
T:
	if t == 0 {
		u = aK
		goto U
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cu
U:
	if u == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[35])))
	if int32(uint32(R)>>16) != u {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aL = c + cv
	aM = R & 65535
	aN = aM << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d2
	fD = *(*float64)(unsafe.Add(a, uint32(aL+aN+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fD
V:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d6
	Fn9881(m, b+944, b+512, b+496)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(bv+-1) {
		goto W
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto m
	}
n:
	aX = 0
	fJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eu == 7 {
		goto X
	}
	z = aX
Y:
	if z == 0 {
		A = aX
		goto Z
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cI
Z:
	if A == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[36])))
	if int32(uint32(U)>>16) != A {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aY = c + cJ
	aZ = U & 65535
	a0 = aZ << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ev
	fK = *(*float64)(unsafe.Add(a, uint32(aY+a0+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fK
aa:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bz
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ez
	Fn9881(m, b+928, b+320, b+304)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(bB+-1) {
		goto ab
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto p
	}
q:
	if e != 1 {
		goto ac
	}
	X = base.F64_eq(f, float64(74))
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	ak = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ak
	bP = float64(0)
	if base.F64_gt(ak, bP)|base.F64_lt(ak, bP) != 0 {
		goto ad
	}
	if e != 1 {
		goto ae
	}
	Y = base.F64_eq(f, float64(75))
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(Y)
ad:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ag
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eX
	if 1 < uint64(ag+-1) {
		goto af
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) != 1 {
		goto c
	}
t:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ah
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e0
	if 1 < uint64(ah+-1) {
		goto ag
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto d
	}
u:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ai
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e3
	if 1 < uint64(ai+-1) {
		goto ah
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto e
	}
v:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aj
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fc
	if 1 < uint64(aj+-1) {
		goto ai
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) != 1 {
		goto f
	}
w:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
g:
	m.G0 = b + 3328
	return
a:
	return
M:
	g = base.I32_trunc_sat_f64_u(fn)
	goto N
i:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = db
	Fn9162(m, b+1040, b+912, 245536, 3458040)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto P
j:
	Fn10017(m, 42, 96968)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ap = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if df == 7 {
		goto aj
	}
	i = ap
ak:
	if i == 0 {
		j = ap
		goto al
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = b5
al:
	if j == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[37])))
	if int32(uint32(L)>>16) != j {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aq = c + b6
	ar = L & 65535
	as = ar << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dg
	fr = *(*float64)(unsafe.Add(a, uint32(aq+as+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fr
am:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dk
	b8 = Fn10115(m, 295888)
	a = m.M
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(b8)
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dn
	Fn9870(m, b+1040, b+864, b+848, b+832)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dr
	at = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ds == 7 {
		goto an
	}
	k = at
ao:
	if k == 0 {
		l = at
		goto ap
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ca
ap:
	if l == 0 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[38])))
	if int32(uint32(N)>>16) != l {
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	au = c + cb
	av = N & 65535
	aw = av << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dt
	ft = *(*float64)(unsafe.Add(a, uint32(au+aw+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ft
aq:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	bj = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dw
	Fn9870(m, b+1024, b+800, b+784, b+768)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(bl+-1) {
		goto ar
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto b
	}
as:
	ax = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dA == 7 {
		goto at
	}
	n = ax
au:
	if n == 0 {
		o = ax
		goto av
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cf
av:
	if o == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[39])))
	if int32(uint32(O)>>16) != o {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ay = c + cg
	az = O & 65535
	aA = az << 3
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dB
	fv = *(*float64)(unsafe.Add(a, uint32(ay+aA+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fv
aw:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bn
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	bo = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bo
	bp = 4688800816197271552
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bm
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dE
	Fn9876(m, b+992, b+720, b+704, b+688, b+672)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if cj != 2 {
		goto A
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(fw) != 1 {
		goto A
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dH
	aB = 0
	fx = *(*float64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dI == 7 {
		goto ax
	}
	p = aB
ay:
	if p == 0 {
		q = aB
		goto az
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = ck
az:
	if q == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[40])))
	if int32(uint32(P)>>16) != q {
		goto B
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aC = c + cl
	aD = P & 65535
	aE = aD << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dJ
	fy = *(*float64)(unsafe.Add(a, uint32(aC+aE+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fy
aA:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	aF = c + l1
	fz = *(*float64)(unsafe.Add(a, uint32(aF)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = fz
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dO
	Fn10157(m, b+1088, b+640, 234448, 3458472)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aG = 0
	fA = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto aB
	}
	r = aG
aC:
	if r == 0 {
		s = aG
		goto aD
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = co
aD:
	if s == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[41])))
	if int32(uint32(Q)>>16) != s {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aH = c + cp
	aI = Q & 65535
	aJ = aI << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dQ
	fB = *(*float64)(unsafe.Add(a, uint32(aH+aJ+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fB
aE:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	Fn10157(m, b+1056, b+608, 262944, 3458616)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dV
	Fn9876(m, b+1040, b+592, b+576, b+560, b+544)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto g
R:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 26 {
		goto b
	}
	goto k
aj:
	i = base.I32_trunc_sat_f64_u(fq)
	goto ak
x:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = di
	Fn9162(m, b+1040, b+880, 266632, 3458184)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto am
an:
	k = base.I32_trunc_sat_f64_u(fs)
	goto ao
y:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dv
	Fn9162(m, b+1040, b+816, 245184, 3458256)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto aq
ar:
	if bl == 0 {
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dz
	ce = Fn10003(m, b+752)
	a = m.M
	if ce == 0 {
		goto b
	}
	goto as
at:
	n = base.I32_trunc_sat_f64_u(fu)
	goto au
z:
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dD
	Fn9162(m, b+1040, b+736, 244760, 3458328)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto aw
ax:
	p = base.I32_trunc_sat_f64_u(fx)
	goto ay
B:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dL
	Fn9162(m, b+1040, b+656, 245448, 3458400)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto aA
aB:
	r = base.I32_trunc_sat_f64_u(fA)
	goto aC
C:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dS
	Fn9162(m, b+1040, b+624, 245536, 3458544)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto aE
S:
	t = base.I32_trunc_sat_f64_u(fC)
	goto T
l:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d4
	Fn9162(m, b+1040, b+528, 293456, 3458688)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto V
m:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ea
	aO = 0
	fE = *(*float64)(unsafe.Add(a, uint32(l2)))
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eb == 7 {
		goto aF
	}
	v = aO
aG:
	if v == 0 {
		w = aO
		goto aH
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cz
aH:
	if w == 0 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[42])))
	if int32(uint32(S)>>16) != w {
		goto D
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aP = c + cA
	aQ = S & 65535
	aR = aQ << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ec
	fF = *(*float64)(unsafe.Add(a, uint32(aP+aR+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fF
aI:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eg
	aS = c + l1
	fG = *(*float64)(unsafe.Add(a, uint32(aS)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = fG
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eh
	Fn10157(m, b+1168, b+448, 238256, 3458832)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aT = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ei == 7 {
		goto aJ
	}
	x = aT
aK:
	if x == 0 {
		y = aT
		goto aL
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cD
aL:
	if y == 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[43])))
	if int32(uint32(T)>>16) != y {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aU = c + cE
	aV = T & 65535
	aW = aV << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ej
	fI = *(*float64)(unsafe.Add(a, uint32(aU+aW+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fI
aM:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	Fn10157(m, b+1120, b+416, 262944, 3458976)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eo
	Fn9876(m, b+1040, b+400, b+384, b+368, b+352)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto g
W:
	if bv == 0 {
		goto n
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d8
	cy = Fn10003(m, b+480)
	a = m.M
	if cy == 0 {
		goto n
	}
	goto m
aF:
	v = base.I32_trunc_sat_f64_u(fE)
	goto aG
D:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ee
	Fn9162(m, b+1040, b+464, 245448, 3458760)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aI
aJ:
	x = base.I32_trunc_sat_f64_u(fH)
	goto aK
E:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = el
	Fn9162(m, b+1040, b+432, 245536, 3458904)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aM
X:
	z = base.I32_trunc_sat_f64_u(fJ)
	goto Y
o:
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ex
	Fn9162(m, b+1040, b+336, 293560, 3459048)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aa
p:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eD
	a1 = 0
	fL = *(*float64)(unsafe.Add(a, uint32(l2)))
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eE == 7 {
		goto aN
	}
	B = a1
aO:
	if B == 0 {
		C = a1
		goto aP
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cN
aP:
	if C == 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[44])))
	if int32(uint32(V)>>16) != C {
		goto F
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a2 = c + cO
	a3 = V & 65535
	a4 = a3 << 3
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eF
	fM = *(*float64)(unsafe.Add(a, uint32(a2+a4+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fM
aQ:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eJ
	a5 = c + l1
	fN = *(*float64)(unsafe.Add(a, uint32(a5)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = fN
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eK
	Fn10157(m, b+1168, b+256, 238256, 3459192)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	a6 = 0
	fO = *(*float64)(unsafe.Add(a, uint32(l2)))
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eL == 7 {
		goto aR
	}
	D = a6
aS:
	if D == 0 {
		E = a6
		goto aT
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cR
aT:
	if E == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[45])))
	if int32(uint32(W)>>16) != E {
		goto G
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	a7 = c + cS
	a8 = W & 65535
	a9 = a8 << 3
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eM
	fP = *(*float64)(unsafe.Add(a, uint32(a7+a9+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fP
aU:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	Fn10157(m, b+1120, b+224, 262944, 3459336)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eR
	Fn9876(m, b+1040, b+208, b+192, b+176, b+160)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto g
ab:
	if bB == 0 {
		goto q
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eB
	cM = Fn10003(m, b+288)
	a = m.M
	if cM == 0 {
		goto q
	}
	goto p
aN:
	B = base.I32_trunc_sat_f64_u(fL)
	goto aO
F:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eH
	Fn9162(m, b+1040, b+272, 245448, 3459120)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aQ
aR:
	D = base.I32_trunc_sat_f64_u(fO)
	goto aS
G:
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eO
	Fn9162(m, b+1040, b+240, 245536, 3459264)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aU
ac:
	if base.I32_wrap_i64(e) != 1 {
		X = 0
		goto r
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(f) == 74)
	goto r
ae:
	if base.I32_wrap_i64(e) != 1 {
		Y = 0
		goto s
	}
	Y = base.B2i32(base.I32_trunc_sat_f64_u(f) == 75)
	goto s
c:
	if e != 1 {
		goto aV
	}
	Z = base.F64_eq(f, float64(68))
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(Z)
	goto t
af:
	if ag == 0 {
		goto c
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eZ
	cW = Fn10003(m, b+144)
	a = m.M
	if cW != 0 {
		goto t
	}
	goto c
aV:
	if base.I32_wrap_i64(e) != 1 {
		Z = 0
		goto H
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(f) == 68)
	goto H
d:
	if e != 1 {
		goto aW
	}
	aa = base.F64_eq(f, float64(80))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aa)
	goto u
ag:
	if ah == 0 {
		goto d
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e2
	cX = Fn10003(m, b+128)
	a = m.M
	if cX != 0 {
		goto u
	}
	goto d
aW:
	if base.I32_wrap_i64(e) != 1 {
		aa = 0
		goto I
	}
	aa = base.B2i32(base.I32_trunc_sat_f64_u(f) == 80)
	goto I
e:
	ba = 0
	fQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e6 == 7 {
		goto aX
	}
	F = ba
aY:
	if F == 0 {
		G = ba
		goto aZ
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = cZ
aZ:
	if G == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[46])))
	if int32(uint32(ab)>>16) != G {
		goto J
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bb = c + c0
	bc = ab & 65535
	bd = bc << 3
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e7
	fR = *(*float64)(unsafe.Add(a, uint32(bb+bd+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fR
a0:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fb
	Fn9881(m, b+1216, b+80, b+64)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto v
ah:
	if ai == 0 {
		goto e
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	cY = Fn10003(m, b+112)
	a = m.M
	if cY != 0 {
		goto v
	}
	goto e
aX:
	F = base.I32_trunc_sat_f64_u(fQ)
	goto aY
J:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e9
	Fn9162(m, b+1040, b+96, 217632, 3459408)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto a0
f:
	be = 0
	fS = *(*float64)(unsafe.Add(a, uint32(l2)))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ff == 7 {
		goto a1
	}
	H = be
a2:
	if H == 0 {
		I = be
		goto a3
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = c4
a3:
	if I == 0 {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[47])))
	if int32(uint32(ac)>>16) != I {
		goto K
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bf = c + c5
	bg = ac & 65535
	bh = bg << 3
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fg
	fT = *(*float64)(unsafe.Add(a, uint32(bf+bh+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fT
L:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	Fn9881(m, b+1200, b+16, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto w
ai:
	if aj == 0 {
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fe
	c3 = Fn10003(m, b+48)
	a = m.M
	if c3 != 0 {
		goto w
	}
	goto f
a1:
	H = base.I32_trunc_sat_f64_u(fS)
	goto a2
K:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fi
	Fn9162(m, b+1040, b+32, 294248, 3459480)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto L
	goto L
}
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var br, b, bs, bt, bu, bv, bw, bx, d, L, N, u, O, e, P, by int32
	var bz, Q, bA, v, bB, bC, bD, R, bE, bF, bG, r, p, bH, S, w int32
	var o, bI, bJ, bK, T, bL, bM, bN, U, bO, bP, bQ, bR, V, bS, bT int32
	var bU, bV, x, bW, bX, bY, W, y, f, X, bZ, b0, Y, b1, z, b2 int32
	var b3, b4, Z, b5, b6, b7, b8, b9, ca, cb, s, cc, cd, ce, cf, cg int32
	var ch, A, ci, cj, aa, B, ck, ab, h, cl, cm, ac, cn, co, ad, g int32
	var cp, cq, ae, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var c, af, ag, ah, cC, cD, ai, aj, cE, cF, cG, cH, i, cI, cJ, cK int64
	var cL, j, ak, al, cM, cN, cO, cP, cQ, am, an, ao, cR, ap, cS, cT int64
	var C, aq, ar, cU, cV, as, at, D, au, t, q, cW, av, aw, cX, ax int64
	var ay, az, cY, cZ, c0, c1, c2, c3, c4, k, aA, aB, c5, c6, aC, aD int64
	var c7, c8, aE, aF, c9, da, db, aG, E, dc, aH, dd, de, aI, F, G int64
	var df, dg, dh, di, aJ, aK, aL, dj, dk, dl, dm, l, dn, do, dp, dq int64
	var n, aM, aN, dr, ds, dt, du, dv, dw, dx, aO, aP, dy, dz, dA, dB int64
	var dC, aQ, aR, dD, aS, dE, H, I, aT, dF, dG, dH, dI, dJ, aU, dK int64
	var dL, aV, aW, aX, aY, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, aZ, dY, dZ, d0, d1, a0, d2, d3, d4, d5, d6, a1, a2, a3, d7 int64
	var d8, d9, ea, a4, eb, ec, ed, ee, ef, a5, a6, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, es, a7, et, eu, a8, a9, ev, ew, ba int64
	var bb, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, bc, eH, eI, eJ, eK int64
	var eL, eM, eN int64
	var eO, bd, eP, be, bf, eQ, eR, eS, eT, eU, eV, J, bg, K, eW, bh float64
	var bi, eX, bj, eY, eZ, bk, bl, bm, bn, e0, e1, e2, e3, bo, bp, bq float64
	br = m.G0
	b = br - 3888
	m.G0 = b
	if 33030144 <= uint32(b+1840) {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bs-(b+1840)) < 131073 {
		goto p
	}
	Fn8678(m, b+1840)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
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
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = af
	ag = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ag
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	Fn8869(m, b+1824, b+1120, b+1104, b+1088)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cD
	Fn10157(m, b+1808, b+1072, 622128, 4651656)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ai
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1816)))
	if aj == 72 {
		goto D
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cF
	Fn9115(m, b+1792, b+1056)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cH
	Fn10116(m, b+1040)
	a = m.M
D:
	bx = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = d + l1
	N = base.I32_trunc_sat_f64_u(eO)
	u = d + N
	O = b + 1216
	bd = float64(0)
	e = bx
E:
	if aj != 72 {
		goto F
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P <= e {
		goto b
	}
	if uint32(P) <= uint32(e) {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(by) <= uint32(e) {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bz+e<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ao
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cR
	if base.I32_wrap_i64(ao) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(N)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ap
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cS
	Fn9424(m, b+1760, b+976, e)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
H:
	r = e + 1
e:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cT
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = C
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aq
	p = base.I32_wrap_i64(aq)
	if uint32(p+-80) < 12 {
		ax = C
		goto q
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ar = 0
	if p == 72 {
		t = ar
		goto r
	}
	if p == 195 {
		t = ar
		goto r
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cV
	Fn9115(m, b+1440, b+960)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	Fn10116(m, b+944)
	a = m.M
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	S = base.I32_trunc_sat_f64_u(eS)
	D = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	au = D & 4294967295
	if au != 0 {
		goto s
	}
	if S != 0 {
		goto s
	}
	t = D
r:
	if p != 72 {
		ax = t
		goto q
	}
	w = base.I32_trunc_sat_f64_u(eR)
	o = d + w
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if bI == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bJ == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+bK)))
	if q == 0 {
		goto f
	}
	if uint64(q) <= 18444492273895866367 {
		goto t
	}
	if q&4398046511104 == 0 {
		goto I
	}
	T = b + 1440
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1448)))
	av = cW
J:
	if av != 0 {
		goto t
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(w)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aw
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cX
	Fn9424(m, b+1440, b+928, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
t:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bM) < 2 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 < uint32(bN) {
		goto K
	}
u:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aG
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = E
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dc
	if base.I32_wrap_i64(E) != 0 {
		aI = E
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(w)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aH
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dd
	Fn9424(m, b+1728, b+912, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	aI = de
L:
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	x = 0
	F = aI
	J = eV
	G = t
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = J
	if G != 0 {
		goto M
	}
	if x == 0 {
		goto N
	}
M:
	Fn10117(m)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dg
	Fn9116(m, b+1440, b+736)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
N:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = di
	Fn10157(m, b+1440, b+720, 622176, 4651728)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aK
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bg
	aL = aK & 4294967295
	if aL == 72 {
		goto O
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dk
	Fn9115(m, b+1712, b+704)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dm
	Fn10116(m, b+688)
	a = m.M
O:
	W = base.I32_trunc_sat_f64_u(bg)
	y = d + W
	K = bd
	f = 0
P:
	if aL != 72 {
		goto Q
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if X <= f {
		goto h
	}
	if uint32(X) <= uint32(f) {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bZ) <= uint32(f) {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+b0+f<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aR
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dD
	if base.I32_wrap_i64(aR) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(W)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dE
	Fn9424(m, b+1664, b+560, f)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
S:
	s = f + 1
k:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	eZ = *(*float64)(unsafe.Add(a, uint32(L)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = H
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(L)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aT
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dF
	Fn10157(m, b+1616, b+544, 487464, 4651800)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dJ
	Fn8778(m, b+1264, b+528)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aU+-1) {
		goto T
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto w
	}
x:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dV
	Fn8803(m, b+1440, b+416, b+400)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dX
U:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(aZ+-1) {
		goto V
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bn = float64(0)
	A = base.F64_gt(bm, bn) | base.F64_lt(bm, bn) ^ 1
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(A)
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d1
	Fn1980(m, b+1440, l1, b+368)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a0
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d2
	if a0&4294967167 != 67 {
		goto W
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d4
X:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a2
	*(*int64)(unsafe.Add(a, uint32(O))) = a2
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = a1
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4693630764619661312
	aa = b + 1440
	Fn10143(m, aa, 3, b+1200)
	a = m.M
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	B = Fn10106(m, 0, 2)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d9
	Fn10157(m, aa, b+336, 128032, 4698312)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	ab = 3
	Fn9120(m, b+1520, ab)
	a = m.M
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	h = d + base.I32_trunc_sat_f64_u(e2)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ea)
	cl = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cl)
	cm = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cm)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = e1
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if ac != 0 {
		goto Y
	}
	cn = Fn10115(m, 626752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(cn)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ed
	Fn9394(m, b+1440, b+320, 2379408, b+304)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
Z:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	Fn10112(m, B, 0, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+B))) = 1
	ad = 4
	Fn9120(m, b+1504, ad)
	a = m.M
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	g = d + base.I32_trunc_sat_f64_u(e3)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(d7)
	cp = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cp)
	cq = 1864
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(cq)
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a5
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = e0
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = a5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if ae != 0 {
		goto aa
	}
	cr = Fn10115(m, 626792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(cr)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ei
	Fn9394(m, b+1440, b+272, 2379480, b+256)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
ab:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eq
	Fn9876(m, b+1440, b+240, b+224, b+208, b+192)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = es
	Fn8778(m, b+1152, b+176)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(a7+-1) {
		goto ac
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto z
	}
A:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eE
	Fn8871(m, b+1440, b+64, b+48)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
ad:
	bq = base.F64_add(K, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bq
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eG
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eH
	Fn3492(m, b+1440, l1, b+32)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eJ
	cz = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if cz == 0 {
		goto B
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eN
	Fn9166(m, b+1600, b+16, 111736, b, 4698384, 1)
	a = m.M
	cA = m.ExcPending
	if cA == 0 {
		K = bq
		f = s
		goto P
	}
a:
	return
B:
	Fn10017(m, 42, 96824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = an
	goto d
b:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if cO != 0 {
		goto ae
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.I32_trunc_sat_f64_u(eQ) == 0 {
		goto af
	}
ae:
	Fn10117(m)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cQ
	Fn9116(m, b+1440, b+992)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
af:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 3888
	return
F:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cJ
	Fn9207(m, b+1440, b+1024)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cL
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	v = d + base.I32_trunc_sat_f64_u(eP)
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bB) < 3 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bC) <= 2 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bD)+16))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(al+-1) {
		goto ah
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		r = e
		goto e
	}
	goto b
G:
	if i&4398046511104 != 0 {
		Q = b + 1440
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
l:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ak
	goto m
ag:
	if j&4398046511104 != 0 {
		R = b + 1408
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
ah:
	if al == 0 {
		r = e
		goto e
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cN
	bE = Fn10003(m, b+1008)
	a = m.M
	if bE == 0 {
		r = e
		goto e
	}
	goto b
C:
	if U != 67 {
		goto ai
	}
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aD
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
	Fn9060(m, b+1440, b+768, b+752)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
aj:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	x = 0
	F = db
	J = eU
	G = ax
	goto v
ak:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aB
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aB
	Fn9060(m, b+1440, b+832, b+816)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto C
K:
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bR)+8))
	if k == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(k) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	goto g
s:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c1
	Fn9207(m, b+1440, b+896)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c3
	Fn9207(m, b+1440, b+880)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	x = base.B2i32(au == 0) | base.B2i32(S != 0)
	F = c4
	J = eT
	G = D
	goto v
q:
	U = p & -129
	if U == 67 {
		goto ak
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	Fn9878(m, b+1440, b+864, b+848)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto C
I:
	av = int64(uint64(q)>>43) & 255
	goto J
al:
	if k&4398046511104 != 0 {
		V = b + 1440
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
ai:
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aF
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	Fn9878(m, b+1440, b+800, b+784)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto aj
i:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aQ
	goto j
h:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if dt != 0 {
		goto am
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.I32_trunc_sat_f64_u(eX) == 0 {
		goto an
	}
am:
	Fn10117(m)
	a = m.M
	du = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dv
	Fn9116(m, b+1440, b+640)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
an:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dx
	Fn10157(m, b+1440, b+624, 622144, 4698456)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	bj = base.F64_add(K, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bj
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aP
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = eY
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dy
	Fn3492(m, b+1696, l1, b+608)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if base.I32_wrap_i64(aP) == 0 {
		goto ao
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dC
	Fn9166(m, b+1680, b+592, 111736, b+576, 4698528, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bd = bj
	e = r
	goto E
Q:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = do
	Fn9207(m, b+1440, b+672)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dq
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	z = d + base.I32_trunc_sat_f64_u(eW)
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(b2) < 3 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(b3) <= 2 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+b4)+16))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = n
o:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aN+-1) {
		goto aq
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		s = f
		goto k
	}
	goto h
R:
	if l&4398046511104 != 0 {
		Y = b + 1440
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
n:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aM
	goto o
ap:
	if n&4398046511104 != 0 {
		Z = b + 1280
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
aq:
	if aN == 0 {
		s = f
		goto k
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ds
	b5 = Fn10003(m, b+656)
	a = m.M
	if b5 == 0 {
		s = f
		goto k
	}
	goto h
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aW
	aX = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	Fn9303(m, b+1552, b+496, b+480, -1535856657)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	Fn9870(m, b+1584, b+464, b+448, b+432)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto U
T:
	if aU == 0 {
		goto x
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dL
	cd = Fn10003(m, b+512)
	a = m.M
	if cd == 0 {
		goto x
	}
	goto w
V:
	if base.B2i32(aZ == 0) != 0 {
		A = 1
		goto y
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dZ
	ch = Fn10003(m, b+384)
	a = m.M
	A = base.B2i32(ch == 0)
	goto y
W:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d6
	Fn9072(m, b+1440, b+352)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ac)
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ae)
	goto ab
z:
	a8 = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a9
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	Fn9303(m, b+1440, b+144, b+128, -130334799)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eA
	Fn9870(m, b+1440, b+112, b+96, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto ad
ac:
	if a7 == 0 {
		goto A
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eu
	cu = Fn10003(m, b+160)
	a = m.M
	if cu == 0 {
		goto A
	}
	goto z
	goto B
}
func Fn8641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bm, a, bn, bo, bp, bq, d, br, c, bs, bt, bu, i, j, bv, bw int32
	var bx, k, l, by, bz, bA, bB, bC, bD, bE, bF, bG, f, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, n, bQ, bR, bS, h, bT, bU, bV, bW, bX int32
	var bY, bZ, o, p, b0, b1, b2, b3, q, r, b4, b5, b6, b7, s, b8 int32
	var b9, ca, cb, t, cc, cd, ce, u, v, cf, cg, ch, ci, cj, ck, w int32
	var cl, cm, cn, x, y, co, cp, cq, cr, z, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var e, A, cN, cO, B, C, D, cP, E, cQ, cR, F, G, cS, cT, H int64
	var I, cU, cV, J, K, cW, cX, L, N, cY, cZ, O, P, c0, c1, Q int64
	var R, c2, c3, S, T, c4, c5, U, V, c6, c7, W, X, c8, c9, Y int64
	var Z, da, db, aa, ab, dc, dd, ac, ad, de, df, ae, af, dg, dh, ag int64
	var ah, di, dj, ai, aj, dk, dl, ak, al, dm, dn, am, an, do, dp, ao int64
	var ap, dq, dr, aq, ar, ds, dt, as, at, du, dv, au, av, dw, dx, aw int64
	var ax, dy, dz, ay, az, dA, dB, aA, aB, dC, dD, aC, aD, dE, dF, aE int64
	var aF, dG, dH, aG, aH, dI, dJ, aI, aJ, dK, dL, aK, aL, dM, dN, aM int64
	var aN, dO, dP, aO, aP, dQ, dR, aQ, aR, dS, dT, aS, aT, dU, dV, aU int64
	var aV, dW, dX, aW, aX, dY, dZ, aY, aZ, d0, d1, a0, d2, d3, d4, d5 int64
	var d6, d7, a1, d8, d9, a2, a3, ea, eb, a4, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, a5, em, en, a6, a7, eo, ep, a8, a9, eq, er, ba int64
	var bb, es, et, bc, bd, be, eu, ev, ew, ex, ey, bf, bg, bh, g, bi int64
	var bj, bk, ez, eA, eB, eC int64
	var eD, eE, bl float64
	bm = m.G0
	a = bm - 4592
	m.G0 = a
	if 33030144 <= uint32(a+2480) {
		goto h
	}
	bn = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bn-(a+2480)) < 131073 {
		goto h
	}
	Fn8678(m, a+2480)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
h:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if A == e {
		goto i
	}
	if A != 7 {
		goto m
	}
	eD = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(eD) == 0 {
		goto i
	}
m:
	cN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cO
	Fn10157(m, a+2448, a+1632, 3152, 4968024)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = B
	Fn10157(m, a+4576, a+1616, 139696, 4968096)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = D
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cP
	d = base.I32_wrap_i64(D)
	if d|128 != 195 {
		goto a
	}
	br = *(*int32)(unsafe.Add(b, _consts[0]))
	eE = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	c = br + base.I32_trunc_sat_f64_u(eE)
	bs = *(*int32)(unsafe.Add(b, uint32(c)))
	switch bs + -5 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 13:
		goto y
	case 19:
		goto z
	}
a:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bd
	Fn10157(m, a+2416, a+96, 139696, 4969032)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if eu&4294967167 != 67 {
		goto A
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = ew
j:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = 4693946874212646912
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = 4681425292198150144
	Fn10143(m, a+2384, 3, a+1648)
	b = m.M
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = g
	bi = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bi
	bj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bj
	bk = 7
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bk
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	Fn9118(m, a+4576, a+64, a+48, a+32, a+16)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a))) = eC
	Fn10015(m, a)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
f:
	m.G0 = a + 4592
	return
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto f
B:
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bb
	es = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = et
	bc = 4693355817993240576
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bb
	cI = Fn10130(m, a+272, a+256)
	b = m.M
	if cI == 0 {
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto f
e:
	if f != 79 {
		goto a
	}
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a9
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = er
	ba = 4681506106302791680
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a9
	cH = Fn10130(m, a+624, a+608)
	b = m.M
	if cH == 0 {
		goto a
	}
	goto d
C:
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = a7
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ep
	a8 = 4681773837384155136
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a7
	cG = Fn10130(m, a+688, a+672)
	b = m.M
	if cG != 0 {
		goto b
	}
	goto e
i:
	Fn10017(m, 42, 96968)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if j == 83 {
		goto B
	}
	goto a
E:
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = a5
	em = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = en
	a6 = 4693454636600786944
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a5
	cE = Fn10130(m, a+304, a+288)
	b = m.M
	if cE == 0 {
		goto a
	}
	goto d
g:
	ec = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ed
	Fn10157(m, a+2432, a+1024, 594632, 4968744)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ef
	Fn10157(m, a+2416, a+1008, 183536, 4968816)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eh
	Fn10157(m, a+2400, a+992, 97528, 4968888)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto c
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ej
	Fn10157(m, a+2384, a+976, 139696, 4968960)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = el
	cD = Fn10129(m, a+960, 595928, 9)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	if cD != 0 {
		goto F
	}
	bl = float64(1)
G:
	*(*float64)(unsafe.Add(b, uint32(l0))) = bl
	goto f
H:
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a3
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eb
	a4 = 4693396568642945024
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = a3
	cy = Fn10130(m, a+1184, a+1168)
	b = m.M
	if cy == 0 {
		goto a
	}
	goto g
I:
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a1
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d9
	a2 = 4693365713597890560
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a1
	cx = Fn10130(m, a+208, a+192)
	b = m.M
	if cx == 0 {
		goto a
	}
	goto b
J:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d1
	a0 = 4693421032776663040
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aZ
	ct = Fn10130(m, a+176, a+160)
	b = m.M
	if ct == 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d3
	Fn10157(m, a+2432, a+144, 594632, 4968600)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d5
	Fn10157(m, a+2416, a+128, 137896, 4968672)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d7
	Fn8640(m, l0, a, a+112)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	goto f
z:
	if d != 195 {
		goto K
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	z = cq
L:
	if z != 84 {
		goto a
	}
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dZ
	aY = 4681776036407410688
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aX
	cs = Fn10130(m, a+1600, a+1584)
	b = m.M
	if cs != 0 {
		goto g
	}
	goto a
x:
	if d != 195 {
		goto M
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	x = cm
N:
	y = x & 65535
	if y == 79 {
		goto O
	}
	if y != 66 {
		goto a
	}
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dV
	aU = 4681477519000469504
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aT
	co = Fn10130(m, a+1536, a+1520)
	b = m.M
	if co != 0 {
		goto b
	}
	goto a
p:
	if d != 195 {
		goto P
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	w = cj
Q:
	if w != 68 {
		goto a
	}
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dT
	aS = 4693564450324611072
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aR
	cl = Fn10130(m, a+1504, a+1488)
	b = m.M
	if cl != 0 {
		goto b
	}
	goto a
w:
	if d != 195 {
		goto R
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	u = cd
S:
	v = u & 65535
	switch v + -84 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	if v != 65 {
		goto a
	}
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dN
	aM = 4681450031209775104
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aL
	cg = Fn10130(m, a+1472, a+1456)
	b = m.M
	if cg != 0 {
		goto d
	}
	goto a
o:
	if d != 195 {
		goto V
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	t = ca
W:
	if t != 74 {
		goto a
	}
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dJ
	aI = 4681907428046929920
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aH
	cc = Fn10130(m, a+1344, a+1328)
	b = m.M
	if cc != 0 {
		goto b
	}
	goto a
q:
	if d != 195 {
		goto X
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	s = b6
Y:
	switch s&65535 + -76 {
	case 0:
		goto Z
	default:
		goto a
	case 4:
		goto aa
	}
y:
	if d != 195 {
		goto ab
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	q = b2
ac:
	r = q & 65535
	if r == 70 {
		goto ad
	}
	if r != 84 {
		goto a
	}
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = az
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dB
	aA = 4681758444221366272
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = az
	b4 = Fn10130(m, a+1216, a+1200)
	b = m.M
	if b4 != 0 {
		goto b
	}
	goto a
r:
	if d != 195 {
		goto ae
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	o = bY
af:
	p = o & 65535
	switch p + -76 {
	case 0:
		goto ag
	case 1:
		goto H
	default:
	}
	if p != 83 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = av
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dx
	aw = 4693360284759228416
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = av
	b0 = Fn10130(m, a+1120, a+1104)
	b = m.M
	if b0 != 0 {
		goto b
	}
	goto a
v:
	if d != 195 {
		goto ah
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	h = bR
ai:
	switch h + -67 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	switch h + -78 {
	case 0:
		goto k
	default:
		goto a
	case 2:
		goto al
	}
n:
	if d != 195 {
		goto am
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	n = bO
an:
	if n != 65 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dl
	ak = 4693469136410378240
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aj
	bQ = Fn10130(m, a+848, a+832)
	b = m.M
	if bQ != 0 {
		goto b
	}
	goto a
t:
	if d != 195 {
		goto ao
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	f = bF
ap:
	if f != 80 {
		goto aq
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = V
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c7
	W = 4693483086464155648
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = V
	bH = Fn10130(m, a+592, a+576)
	b = m.M
	if bH != 0 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = X
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c9
	Y = 4693390796206899200
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = X
	bI = Fn10130(m, a+560, a+544)
	b = m.M
	if bI != 0 {
		goto b
	}
	goto a
u:
	if d != 195 {
		goto ar
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	k = bw
as:
	l = k & 65535
	switch l + -74 {
	case 0:
		goto at
	case 1, 2, 3, 5, 7:
		goto a
	case 4:
		goto au
	case 6:
		goto av
	case 8:
		goto aw
	default:
	}
	switch l + -67 {
	case 0:
		goto ax
	default:
		goto a
	case 3:
		goto ay
	}
s:
	if d != 195 {
		goto az
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	i = bt
aA:
	j = i & 65535
	switch j + -68 {
	case 0:
		goto J
	case 1, 2, 4, 5, 7:
		goto a
	case 3:
		goto aB
	case 6:
		goto E
	case 8:
		goto I
	default:
		goto D
	}
az:
	bu = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	i = bu
	goto aA
aB:
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = E
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cR
	F = 4693554760878391296
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = E
	bv = Fn10130(m, a+240, a+224)
	b = m.M
	if bv != 0 {
		goto b
	}
	goto a
ar:
	bx = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	k = bx
	goto as
au:
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = T
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c5
	U = 4681765591046946816
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = T
	bE = Fn10130(m, a+528, a+512)
	b = m.M
	if bE != 0 {
		goto d
	}
	goto a
at:
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = R
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c3
	S = 4693453537089159168
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = R
	bD = Fn10130(m, a+496, a+480)
	b = m.M
	if bD != 0 {
		goto d
	}
	goto a
ax:
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = P
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c1
	Q = 4693430309906022400
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = P
	bC = Fn10130(m, a+464, a+448)
	b = m.M
	if bC != 0 {
		goto d
	}
	goto a
av:
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = K
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cX
	L = 4693483842378399744
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	bA = Fn10130(m, a+368, a+352)
	b = m.M
	if bA != 0 {
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = N
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cZ
	O = 4693429622711255040
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = N
	bB = Fn10130(m, a+336, a+320)
	b = m.M
	if bB != 0 {
		goto d
	}
	goto a
aw:
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = I
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cV
	J = 4681763941779505152
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = I
	bz = Fn10130(m, a+432, a+416)
	b = m.M
	if bz != 0 {
		goto d
	}
	goto a
ay:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = G
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cT
	H = 4693596817198153728
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = G
	by = Fn10130(m, a+400, a+384)
	b = m.M
	if by != 0 {
		goto b
	}
	goto a
ao:
	bG = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	f = bG
	goto ap
aq:
	switch f + -67 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2, 3, 4, 5:
		goto e
	case 6:
		goto aE
	default:
	}
	if f == 77 {
		goto C
	}
	if f != 83 {
		goto e
	}
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = Z
	da = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = db
	aa = 4693359460125507584
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Z
	bJ = Fn10130(m, a+752, a+736)
	b = m.M
	if bJ != 0 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ab
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dd
	ac = 4693597229515014144
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ab
	bK = Fn10130(m, a+720, a+704)
	b = m.M
	if bK == 0 {
		goto e
	}
	goto b
aD:
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ah
	di = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dj
	ai = 4693547751491764224
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ah
	bN = Fn10130(m, a+656, a+640)
	b = m.M
	if bN != 0 {
		goto b
	}
	goto e
aE:
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = af
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dh
	ag = 4693555860390019072
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = af
	bM = Fn10130(m, a+816, a+800)
	b = m.M
	if bM == 0 {
		goto e
	}
	goto b
aC:
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ad
	de = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = df
	ae = 4693393338827538432
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ad
	bL = Fn10130(m, a+784, a+768)
	b = m.M
	if bL == 0 {
		goto e
	}
	goto b
am:
	bP = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	n = bP
	goto an
ah:
	bS = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	h = bS
	goto ai
aj:
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ar
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dt
	as = 4693464875802820608
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ar
	bW = Fn10130(m, a+1088, a+1072)
	b = m.M
	if bW != 0 {
		goto b
	}
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = at
	du = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dv
	au = 4681533044337672192
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = at
	bX = Fn10130(m, a+1056, a+1040)
	b = m.M
	if bX != 0 {
		goto g
	}
	goto a
k:
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ap
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dr
	aq = 4693560670753390592
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ap
	bV = Fn10130(m, a+880, a+864)
	b = m.M
	if bV != 0 {
		goto b
	}
	goto a
l:
	if h != 78 {
		goto a
	}
	goto k
ak:
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = an
	do = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dp
	ao = 4693529472110952448
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = an
	bU = Fn10130(m, a+912, a+896)
	b = m.M
	if bU != 0 {
		goto b
	}
	goto l
al:
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = al
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dn
	am = 4693464257327529984
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = al
	bT = Fn10130(m, a+944, a+928)
	b = m.M
	if bT == 0 {
		goto l
	}
	goto b
ae:
	bZ = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	o = bZ
	goto af
ag:
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ax
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dz
	ay = 4693365232561553408
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ax
	b1 = Fn10130(m, a+1152, a+1136)
	b = m.M
	if b1 != 0 {
		goto b
	}
	goto a
ab:
	b3 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	q = b3
	goto ac
ad:
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dD
	aC = 4681508855081861120
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aB
	b5 = Fn10130(m, a+1248, a+1232)
	b = m.M
	if b5 != 0 {
		goto d
	}
	goto a
X:
	b7 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	s = b7
	goto Y
aa:
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dH
	aG = 4693366194634227712
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aF
	b9 = Fn10130(m, a+1312, a+1296)
	b = m.M
	if b9 != 0 {
		goto b
	}
	goto a
Z:
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dF
	aE = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aD
	b8 = Fn10130(m, a+1280, a+1264)
	b = m.M
	if b8 != 0 {
		goto b
	}
	goto a
V:
	cb = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	t = cb
	goto W
R:
	ce = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	u = ce
	goto S
U:
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dP
	aO = 4681728207651602432
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aN
	ch = Fn10130(m, a+1440, a+1424)
	b = m.M
	if ch != 0 {
		goto b
	}
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dR
	aQ = 4693352519458357248
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aP
	ci = Fn10130(m, a+1408, a+1392)
	b = m.M
	if ci != 0 {
		goto d
	}
	goto a
T:
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dL
	aK = 4681729856919044096
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aJ
	cf = Fn10130(m, a+1376, a+1360)
	b = m.M
	if cf != 0 {
		goto b
	}
	goto a
P:
	ck = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	w = ck
	goto Q
M:
	cn = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	x = cn
	goto N
O:
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dX
	aW = 4681739752523694080
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aV
	cp = Fn10130(m, a+1568, a+1552)
	b = m.M
	if cp != 0 {
		goto d
	}
	goto a
K:
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	z = cr
	goto L
F:
	bl = float64(0)
	goto G
A:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ey
	Fn9072(m, a+4576, a+80)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto c
	}
	goto j
	goto j
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, bN, bO, bP, bQ, F, e, G, bR, bS, H, I, bT, bU, o, J int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, K, j, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, L, N, O, cj, ck, P int64
	var cl, Q, cm, cn, co, R, cp, cq, cr, cs, S, T, U, V, ct, cu int64
	var W, X, cv, cw, Y, Z, cx, cy, aa, ab, cz, cA, cB, cC, ac, ad int64
	var cD, cE, ae, af, cF, cG, cH, cI, cJ, cK, ag, ah, cL, cM, ai, aj int64
	var ak, al, cN, cO, am, an, cP, cQ, ao, cR, cS, ap, aq, cT, cU, ar int64
	var as, cV, cW, at, cX, cY, au, av, cZ, c0, aw, ax, ay, az, c1, c2 int64
	var c3, c4, aA, aB, c5, c6, p, c7, c8, c9, aC, aD, aE, da, db, dc int64
	var dd, de, aF, aG, df, dg, q, dh, di, dj, aH, aI, aJ, dk, dl, dm int64
	var dn, do, aK, aL, dp, dq, r, dr, ds, dt, aM, aN, aO, du, dv, dw int64
	var aP, dx, dy, dz, aQ, dA, dB, dC, dD, aR, dE, dF, aS, aT, dG, dH int64
	var aU, dI, dJ, aV, aW, dK, dL, aX, aY, dM, dN, aZ, a0, a1, a2, a3 int64
	var a4, dO, dP, dQ, dR, a5, a6, dS, dT, k, a7, dU, dV, a8, dW, dX int64
	var dY, dZ int64
	var d0, a, d1, a9, d2, d3, c, ba, s, d4, d5, d6, d7, d8, d9, t int32
	var ea, eb, bb, ec, ed, ee, u, bc, ef, eg, v, eh, ei, ej, ek, el int32
	var bd, em, w, x, be, bf, bg, en, bh, bi, bj, eo, bk, bl, bm, bn int32
	var ep, bo, bp, bq, eq, br, bs, bt, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, y, eI, eJ, eK, z, eL, eM int32
	var eN, A, eO, B, C, bu, eP, eQ, D, eR, eS, eT, l, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd int32
	var fe, bv, ff, fg, fh, fi, bw, bx, fj, E, by, bz, f, g, h, i float64
	var fk, fl, bA, bB, bC, bD, bE, bF, fm, bG, bH, fn, n, bI, fo, bJ float64
	var bK, bL, bM float64
	d = 0
	d0 = m.G0
	a = d0 - 2176
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = d
	bN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bO
	Fn8720(m, a+2128, a+1408)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bQ
	a9 = a + 2112
	d2 = 0
	d3 = m.G0
	c = d3 - 16
	m.G0 = c
	ba = *(*int32)(unsafe.Add(b, _consts[0]))
	fe = *(*float64)(unsafe.Add(b, uint32(a+1392)))
	s = ba + base.I32_trunc_sat_f64_u(fe)
	d4 = *(*int32)(unsafe.Add(b, uint32(s)))
	if d4 == d2 {
		goto B
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if d5 != 0 {
		goto C
	}
B:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(c))) = F
c:
	bR = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(a9)+8)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(a9))) = bS
	m.G0 = c + 16
	H = 4679249908442595328
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = I
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bU
	Fn9224(m, a+2160, a+1376, a+1360)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	o = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	J = o & 4294967295
	if J != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto k
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bY
	Fn9305(m, l0, a+16, a)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
f:
	m.G0 = a + 2176
	return
a:
	return
C:
	d6 = *(*int32)(unsafe.Add(b, uint32(s)+4))
	e = *(*int64)(unsafe.Add(b, uint32(ba+d6)))
	if e == 0 {
		G = 0
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = G
		*(*int64)(unsafe.Add(b, uint32(c))) = G
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(b, uint32(c))) = e
		goto c
	}
	if e&4398046511104 != 0 {
		Fn9998(m, c, e)
		b = m.M
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
D:
	Fn10017(m, 42, 71600)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 71496)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 71288)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 71224)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 71128)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 71040)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 70960)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 70880)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if J != 6 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = o
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = b5
	Fn9876(m, a+2080, a+1344, a+1328, a+1312, a+1296)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = b6
	K = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = K
	ff = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	t = base.I32_trunc_sat_f64_u(ff)
	j = K & 4294967295
	if j != 0 {
		goto l
	}
	if t != 0 {
		goto l
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ca
	Fn9305(m, a+2160, a+1248, a+1232)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cc
K:
	if t != 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(b, uint32(a)+2056))
	if ed != 0 {
		goto n
	}
	fg = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	if base.I32_trunc_sat_f64_u(fg) != 0 {
		goto n
	}
	L = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(b, uint32(l0))) = L
	goto f
m:
	el = 0
	bd = *(*int32)(unsafe.Add(b, _consts[0]))
	em = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
	w = Fn10049(m, em, 7)
	b = m.M
	x = bd + w
	*(*int64)(unsafe.Add(b, uint32(x))) = 281474976841728
	*(*int32)(unsafe.Add(b, uint32(x)+8)) = el
	be = w + 16
	bf = 2147483647
	if uint32(be) < uint32(bf) {
		goto L
	}
	bg = bf
M:
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = bg
	T = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = T
	U = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = U
	bz = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = U
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = bz
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = V
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = T
	Fn8774(m, a+2160, a+1216, a+1200)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto o
	}
	bj = base.I32_trunc_sat_f64_s(f)
N:
	W = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = X
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = X
	Fn8774(m, a+2144, a+1184, a+1168)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bm = base.I32_trunc_sat_f64_s(g)
O:
	bn = bm | bj
	if bn == 0 {
		goto P
	}
	Y = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = Z
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = Z
	Fn8774(m, a+2160, a+1152, a+1136)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	bq = base.I32_trunc_sat_f64_s(h)
Q:
	aa = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ab
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ab
	Fn8774(m, a+2144, a+1120, a+1104)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bt = base.I32_trunc_sat_f64_s(i)
R:
	if bt|bq != 0 {
		goto H
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cC
	ac = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ad
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ad
	Fn9303(m, a+2064, a+1088, a+1072, -1892672149)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ae
	af = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ae
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cI
	Fn9183(m, a+2160, a+1056, a+1040, a+1024, -1892672149)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cK
	ag = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ah
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cM
	Fn9303(m, a+2160, a+1008, a+992, 1512546099)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aj
	ak = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = al
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ai
	Fn9183(m, a+2160, a+976, a+960, a+944, 1512546099)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	am = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = an
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cQ
	Fn9303(m, a+1840, a+928, a+912, -1892672149)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(b, uint32(a)+1848))
	if ew != 0 {
		goto S
	}
	fk = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	if base.I32_trunc_sat_f64_u(fk) == 0 {
		goto T
	}
S:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ao
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cS
	ap = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ao
	Fn9303(m, a+1808, a+896, a+880, -1892672149)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(b, uint32(a)+1816))
	if ey != 6 {
		goto G
	}
T:
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aq
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cU
	ar = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aq
	Fn9303(m, a+1776, a+864, a+848, 1512546099)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(b, uint32(a)+1784))
	if eA != 0 {
		goto U
	}
	fl = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.I32_trunc_sat_f64_u(fl) == 0 {
		goto h
	}
U:
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = as
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cW
	at = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = as
	Fn9303(m, a+1744, a+832, a+816, 1512546099)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(b, uint32(a)+1752))
	if eC == 6 {
		goto h
	}
	Fn10017(m, 42, 71256)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = base.I32_wrap_i64(j)
	if bb&-129 == 67 {
		goto g
	}
	if bb < 6 {
		goto g
	}
	if base.B2i32(j == 7)&base.B2i32(t == 0) != 0 {
		goto g
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cg
	Fn9305(m, a+2160, a+1280, a+1264)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ci
	if j != 0 {
		goto m
	}
	goto K
J:
	Fn10017(m, 42, 70808)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = O
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = O
	Fn9303(m, a+2160, a+96, a+80, 378559351)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = P
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cl
	if base.I32_wrap_i64(P) != 2 {
		goto V
	}
	fh = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(fh) == 0 {
		goto I
	}
V:
	u = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	if u&-129 == 67 {
		goto d
	}
	if u < 6 {
		goto d
	}
	fi = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fi) == 0) != 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = Q
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = cm
	bc = base.I32_wrap_i64(Q)
	if bc == 7 {
		goto s
	}
	if bc != 33 {
		goto W
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = co
	Fn8776(m, a+2160, a+64)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if 1 < uint64(R+-1) {
		goto X
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bx = float64(0)
	v = base.F64_gt(bw, bx) | base.F64_lt(bw, bx) ^ 1
t:
	E = base.F64_convert_i32_u(v)
Y:
	by = float64(0)
	if base.F64_gt(E, by)|base.F64_lt(E, by) == 1 {
		goto d
	}
Z:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(b, uint32(l0))) = S
	goto f
s:
	ej = *(*int32)(unsafe.Add(b, _consts[0]))
	fj = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	ek = int32(*(*uint8)(unsafe.Add(b, uint32(ej+base.I32_trunc_sat_f64_u(fj))+4)))
	E = base.F64_convert_i32_u(ek & 1)
	goto Y
W:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cs
	Fn9295(m, a+2144, a+32)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(b, uint32(a)+2152))
	if ei != 7 {
		goto Z
	}
	goto s
X:
	if base.B2i32(R == 0) != 0 {
		v = 1
		goto t
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cq
	eg = Fn10003(m, a+48)
	b = m.M
	v = base.B2i32(eg == 0)
	goto t
L:
	bg = be
	goto M
o:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aa
	}
	bh = 2147483647
ab:
	if base.F64_ne(f, f) != 0 {
		goto ac
	}
	bi = bh
ad:
	bj = bi
	goto N
aa:
	bh = -2147483648
	goto ab
ac:
	bi = 0
	goto ad
p:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ae
	}
	bk = 2147483647
af:
	if base.F64_ne(g, g) != 0 {
		goto ag
	}
	bl = bk
ah:
	bm = bl
	goto O
ae:
	bk = -2147483648
	goto af
ag:
	bl = 0
	goto ah
h:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = de
	aF = 4659044183258955776
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aG
	df = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aG
	Fn9303(m, a+2160, a+624, a+608, -2091850227)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = q
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dh
	if 1 < uint64(q+-1) {
		goto ai
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bD = float64(0)
	z = base.F64_gt(bC, bD) | base.F64_lt(bC, bD)
u:
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_s(z)
	aH = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aH
	aI = 4659044183258955776
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aJ
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aH
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dm
	Fn9183(m, a+2160, a+576, a+560, a+544, -2091850227)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = do
	aK = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aL
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dq
	Fn9303(m, a+2160, a+528, a+512, 378559351)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = r
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dr
	if 1 < uint64(r+-1) {
		goto aj
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bF = float64(0)
	A = base.F64_gt(bE, bF) | base.F64_lt(bE, bF)
v:
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_s(A)
	aM = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aM
	aN = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aO
	du = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aM
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dw
	Fn9183(m, a+2160, a+480, a+464, a+448, 378559351)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	if C&-129 == 67 {
		l = B
		goto i
	}
	if C < 6 {
		l = B
		goto i
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fm) == 0) != 0 {
		l = B
		goto i
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aP
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dx
	bu = base.I32_wrap_i64(aP)
	if bu == 7 {
		goto w
	}
	if bu != 33 {
		goto ak
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dz
	Fn8776(m, a+2160, a+432)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if 1 < uint64(aQ+-1) {
		goto al
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bH = float64(0)
	D = base.F64_gt(bG, bH) | base.F64_lt(bG, bH) ^ 1
x:
	n = base.F64_convert_i32_u(D)
y:
	bI = float64(0)
	l = base.F64_gt(n, bI) | base.F64_lt(n, bI) ^ 1
i:
	eU = *(*int32)(unsafe.Add(b, uint32(a)+2056))
	if eU != 0 {
		goto z
	}
	fo = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	if base.I32_trunc_sat_f64_u(fo) != 0 {
		goto z
	}
	if l == 0 {
		goto F
	}
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dF
	aS = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aR
	Fn9303(m, a+1584, a+144, a+128, 378559351)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if 1 < uint64(aT+-1) {
		goto am
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto j
	}
b:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dZ
	goto f
P:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cY
	au = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = av
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = av
	Fn9303(m, a+2160, a+800, a+784, 344506837)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ax
	ay = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = az
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aw
	Fn9183(m, a+2160, a+768, a+752, a+736, 344506837)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c4
	aA = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aB
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c6
	Fn9303(m, a+2160, a+720, a+704, 1217607948)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = p
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c7
	if 1 < uint64(p+-1) {
		goto an
	}
	bA = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	bB = float64(0)
	y = base.F64_gt(bA, bB) | base.F64_lt(bA, bB)
A:
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_s(y)
	aC = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aC
	aD = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aE
	da = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aC
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dc
	Fn9183(m, a+2160, a+672, a+656, a+640, 1217607948)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto h
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ao
	}
	bo = 2147483647
ap:
	if base.F64_ne(h, h) != 0 {
		goto aq
	}
	bp = bo
ar:
	bq = bp
	goto Q
ao:
	bo = -2147483648
	goto ap
aq:
	bp = 0
	goto ar
r:
	if base.F64_lt(i, float64(0)) != 0 {
		goto as
	}
	br = 2147483647
at:
	if base.F64_ne(i, i) != 0 {
		goto au
	}
	bs = br
av:
	bt = bs
	goto R
as:
	br = -2147483648
	goto at
au:
	bs = 0
	goto av
an:
	if base.B2i32(p == 0) != 0 {
		y = 0
		goto A
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c9
	eH = Fn10003(m, a+688)
	b = m.M
	y = eH
	goto A
ai:
	if base.B2i32(q == 0) != 0 {
		z = 0
		goto u
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dj
	eK = Fn10003(m, a+592)
	b = m.M
	z = eK
	goto u
aj:
	if base.B2i32(r == 0) != 0 {
		A = 0
		goto v
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dt
	eN = Fn10003(m, a+496)
	b = m.M
	A = eN
	goto v
w:
	fn = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	eT = int32(*(*uint8)(unsafe.Add(b, uint32(bd+base.I32_trunc_sat_f64_u(fn))+4)))
	n = base.F64_convert_i32_u(eT & 1)
	goto y
ak:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dD
	Fn9295(m, a+2144, a+400)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(b, uint32(a)+2152))
	if eS != 7 {
		n = float64(0)
		goto y
	}
	goto w
al:
	if base.B2i32(aQ == 0) != 0 {
		D = 1
		goto x
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dB
	eQ = Fn10003(m, a+416)
	b = m.M
	D = base.B2i32(eQ == 0)
	goto x
z:
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aU
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dJ
	aV = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aU
	Fn9303(m, a+1552, a+384, a+368, 378559351)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if 1 < uint64(aW+-1) {
		goto aw
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		goto e
	}
	goto b
j:
	Fn10017(m, 42, 71384)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if aT == 0 {
		goto j
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dH
	eW = Fn10003(m, a+112)
	b = m.M
	if eW != 0 {
		goto b
	}
	goto j
e:
	aX = 4658921037956644864
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aY
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aY
	Fn9303(m, a+2160, a+336, a+320, 378559351)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = a1
	a2 = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aZ
	e1 = Fn10154(m, a+304, a+288)
	b = m.M
	if e1 == 0 {
		goto E
	}
	a3 = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = a4
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a4
	Fn9303(m, a+2160, a+272, a+256, 1217607948)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dR
	a5 = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a6
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dT
	Fn9303(m, a+1472, a+240, a+224, 1217607948)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	k = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = k
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dV
	e4 = Fn10154(m, a+208, a+192)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = k
	a8 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dX
	e5 = Fn10154(m, a+176, a+160)
	b = m.M
	if e4 == 0 {
		goto b
	}
	if e5 == 0 {
		goto b
	}
	if bn == 0 {
		goto D
	}
	goto b
aw:
	if aW == 0 {
		goto e
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dL
	eZ = Fn10003(m, a+352)
	b = m.M
	if eZ != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn9262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, dg, bk, dh, di, dj, dk, dl, bl, dm, dn, bm, do, bn, dp, dq int64
	var dr, ds, dt, du, dv, bo, dw, dx, bp, W, dy, dz, dA, bq, X, dB int64
	var dC, dD, dE, dF, dG, br, dH, dI, dJ, dK, dL, dM, dN, u, bs, dO int64
	var dP, dQ, bt, bu, dR, dS, dT, dU, dV, dW, dX, bv, dY, dZ, bw, d0 int64
	var d1, bx, Y, d2, d3, d4, by, Z, d5, d6, d7, d8, bz, d9, ea, eb int64
	var ec, bA, v, bB, ed, ee, ef, eg, bC, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, aa, aF, aG, es, et, eu, ev, ew, ex, ey, ez, bD int64
	var eA, eB, bE, eC, bF, bG, ab, eD, eE, bH, bI, ac, eF, eG, eH, eI int64
	var bJ, ad, eJ, eK, eL, bK, ae, eM, eN, eO, bL, bM, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, bN, af, eX, eY, eZ, bO, ag, e0, e1, e2, bP, bQ int64
	var e3, e4 int64
	var e5, b, w, g, ah, bR, e6, ai, aj, bS, bT, H, aH, bU, bV, aI int32
	var bW, bX, bY, I, bZ, e, b0, e7, ak, al, J, b1, b2, K, aJ, b3 int32
	var b4, aK, b5, b6, b7, j, am, b8, d, e8, e9, an, c, fa, fb, fc int32
	var fd, fe, b9, ff, ca, f, fg, fh, fi, fj, cb, fk, cc, cd, L, ao int32
	var ce, fl, ap, aq, N, cf, cg, O, aL, ch, ci, aM, cj, ck, cl, aN int32
	var cm, cn, aO, co, fm, fn, P, aP, cp, Q, fo, fp, fq, fr, cq, fs int32
	var cr, cs, aQ, ar, aR, aS, ct, as, at, ft, fu, fv, cu, fw, aT, aU int32
	var h, fx, fy, fz, fA, cv, fB, fC, fD, fE, cw, aV, fF, fG, R, fH int32
	var cx, B, o, cy, aW, fI, fJ, fK, fL, cz, au, cA, cB, cC, fM, cD int32
	var av, fN, aw, ax, cE, S, cF, cG, T, aX, fO, aY, aZ, fP, cH, cI int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, cJ, i, cK, fY, fZ, a0, f0, f1 int32
	var a1, a2, f2, f3 int32
	var cL, ay, C, k, f4, az, D, l, f5, E, cM, a3, x, p, cN, cO float64
	var a4, cP, cQ, a5, a6, cR, q, cS, cT, a7, cU, cV, a8, a9, f6, y float64
	var f7, aA, F, n, G, cW, cX, cY, r, cZ, c0, ba, c1, c2, bb, bc float64
	var f8, z, bd, f9, c3, be, s, c4, bf, c5, c6, bg, bh, ga, c7, c8 float64
	var U, V, c9, aB, gb, aC, t, bi, aD, da, db, gc, aE, bj, dc, dd float64
	var de, df float64
	_, _, _, _, _, _ = e8, e9, fa, fg, fo, fx
	A = 0
	e5 = m.G0
	b = e5 - 1168
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = A
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = g + base.I32_trunc_sat_f64_u(cL)
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bR != -1 {
		I = bR
		goto p
	}
	ay = float64(0)
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g+(e6-ai)+-4)))
	if aj < 0 {
		k = ay
		goto d
	}
	if 83 <= w {
		goto ar
	}
	H = 1
j:
	aH = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if -1 < aH {
		goto as
	}
	if aj < ai {
		k = ay
		goto d
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aj-ai), base.F64_convert_i32_u(H)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aI = base.I32_trunc_sat_f64_s(C)
at:
	if aI < 0 {
		k = ay
		goto d
	}
	bW = aI
au:
	k = base.F64_convert_i32_u(bW)
d:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto r
	}
	I = base.I32_trunc_sat_f64_s(k)
p:
	f4 = *(*float64)(unsafe.Add(a, uint32(l6)))
	bZ = base.I32_trunc_sat_f64_u(f4)
	e = g + bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b0 != -1 {
		j = b0
		goto s
	}
	az = float64(0)
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g+(e7-ak)+-4)))
	if al < 0 {
		l = az
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 83 <= J {
		goto av
	}
	K = 1
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < aJ {
		goto aw
	}
	if al < ak {
		l = az
		goto e
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(al-ak), base.F64_convert_i32_u(K)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aK = base.I32_trunc_sat_f64_s(D)
ax:
	if aK < 0 {
		l = az
		goto e
	}
	b5 = aK
ay:
	l = base.F64_convert_i32_u(b5)
e:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto u
	}
	j = base.I32_trunc_sat_f64_s(l)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 0
	if j < 1 {
		goto az
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	am = g + base.I32_trunc_sat_f64_u(f5)
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	E = base.F64_convert_i32_u(bZ)
	cM = base.F64_convert_i32_s(I)
	a3 = base.F64_convert_i32_s(l3)
	dg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	d = base.I32_wrap_i64(dg)
	e8 = base.B2i32(d != 195)
	e9 = base.B2i32(d != 67)
	x = cL
	an = 0
aA:
	c = an
aB:
	fa = base.B2i32(c < 0)
	if c < 0 {
		goto v
	}
	if d != 195 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if fb <= c {
		goto w
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e+c)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(fc)
aC:
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dn
	bm = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bl
	ca = Fn10151(m, b+912, b+896)
	a = m.M
	if ca != 2 {
		goto aD
	}
	i = c + 1
b:
	if i < j {
		c = i
		goto aB
	}
	a2 = an
aE:
	if a2 != 0 {
		goto aF
	}
az:
	eV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
aG:
	m.G0 = b + 1168
	return
ar:
	if !(85 <= uint32(w)) {
		H = 2
		goto j
	}
	if !(87 <= uint32(w)) {
		H = 4
		goto j
	}
	if w == 90 {
		goto aH
	}
	bS = 8
aI:
	if w == 89 {
		goto aJ
	}
	bT = bS
aK:
	H = bT
	goto j
aH:
	bS = 4
	goto aI
aJ:
	bT = 2
	goto aK
q:
	if base.F64_lt(C, float64(0)) != 0 {
		goto aL
	}
	bU = 2147483647
aM:
	if base.F64_ne(C, C) != 0 {
		goto aN
	}
	bV = bU
aO:
	aI = bV
	goto at
as:
	if aH*H+ai <= aj {
		bW = aH
		goto au
	}
	k = ay
	goto d
aL:
	bU = -2147483648
	goto aM
aN:
	bV = 0
	goto aO
r:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aP
	}
	bX = 2147483647
aQ:
	if base.F64_ne(k, k) != 0 {
		goto aR
	}
	bY = bX
aS:
	I = bY
	goto p
aP:
	bX = -2147483648
	goto aQ
aR:
	bY = 0
	goto aS
av:
	if !(85 <= uint32(J)) {
		K = 2
		goto k
	}
	if !(87 <= uint32(J)) {
		K = 4
		goto k
	}
	if J == 90 {
		goto aT
	}
	b1 = 8
aU:
	if J == 89 {
		goto aV
	}
	b2 = b1
aW:
	K = b2
	goto k
aT:
	b1 = 4
	goto aU
aV:
	b2 = 2
	goto aW
t:
	if base.F64_lt(D, float64(0)) != 0 {
		goto aX
	}
	b3 = 2147483647
aY:
	if base.F64_ne(D, D) != 0 {
		goto aZ
	}
	b4 = b3
a0:
	aK = b4
	goto ax
aw:
	if aJ*K+ak <= al {
		b5 = aJ
		goto ay
	}
	l = az
	goto e
aX:
	b3 = -2147483648
	goto aY
aZ:
	b4 = 0
	goto a0
u:
	if base.F64_lt(l, float64(0)) != 0 {
		goto a1
	}
	b6 = 2147483647
a2:
	if base.F64_ne(l, l) != 0 {
		goto a3
	}
	b7 = b6
a4:
	j = b7
	goto s
a1:
	b6 = -2147483648
	goto a2
a3:
	b7 = 0
	goto a4
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	de = base.F64_convert_i32_s(j)
	df = base.F64_convert_i32_s(a2)
	if d != 195 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = de
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bN
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = af
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eZ
	Fn9531(m, b+1008, b+64, b+48, b+32)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
x:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn9234(m, l0, b+16, b)
	a = m.M
	goto aG
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	dc = base.F64_convert_i32_s(c)
	dd = base.F64_convert_i32_s(an)
	if d != 195 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dc
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bJ
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eL
	Fn9531(m, b+1008, b+224, b+208, b+192)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
a7:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bM
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	Fn9234(m, b+1072, b+176, b+160)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eU
	Fn9234(m, b+1104, b+144, b+128)
	a = m.M
	a1 = a0 + c
	if a1 < j {
		x = bj
		an = a1
		goto aA
	}
	a2 = a1
	goto aE
f:
	bj = aE
	a0 = 2
	goto l
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	if w != 195 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a3
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bF
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bG
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ab
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eE
	Fn9531(m, b+1008, b+704, b+688, b+672)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
ba:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eI
	aE = x
	goto f
y:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bE
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eC
	if base.I32_wrap_i64(bE) != 0 {
		goto z
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(gc) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
z:
	if ct != 0 {
		goto bb
	}
	cK = 2
bc:
	bj = x
	a0 = cK
	goto l
g:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eB
	goto y
m:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bD
	goto g
A:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ez
	cJ = h - c + 1
	if cJ != 0 {
		bj = x
		a0 = cJ
		goto l
	}
	i = f
	goto b
B:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ex
	goto A
C:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ev
	Fn9072(m, b+1136, b+352)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = db
	goto C
bd:
	Fn10017(m, 42, 7056)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn10017(m, 42, 7056)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn10017(m, 42, 7056)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dl
	goto aC
w:
	p = base.F64_convert_i32_s(c)
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = base.F64_convert_i32_s(fe)
	if c < 0 {
		goto F
	}
	if base.F64_lt(p, cN) == 0 {
		goto F
	}
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) != 0 {
		a5 = p
		goto G
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		b9 = 0
		goto bg
	}
	cO = float64(4.294967296e+09)
	a4 = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cO)), p)
	if base.F64_lt(a4, float64(0)) != 0 {
		goto bh
	}
	cP = a4
bi:
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
bg:
	a5 = base.F64_convert_i32_s(b9)
G:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(a5, E)))+4)))
	a6 = base.F64_convert_i32_u(ff)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = a6
	goto E
v:
	if d == 195 {
		goto w
	}
	if d != 67 {
		goto bf
	}
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_s(c)
	dh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bk
	Fn8877(m, b+1072, b+944, b+928)
	a = m.M
	fd = m.ExcPending
	if fd == 0 {
		goto E
	}
a:
	return
F:
	cQ = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		a6 = cQ
		goto H
	}
	if base.F64_ge(p, cN) != 0 {
		a6 = cQ
		goto H
	}
	a5 = p
	goto G
bh:
	cP = base.F64_add(a4, cO)
	goto bi
aD:
	f = c + 1
	if ca == 0 {
		i = f
		goto b
	}
	if j <= f {
		i = f
		goto b
	}
	fg = base.B2i32(c < -1)
	if c < -1 {
		goto I
	}
	if d != 195 {
		goto I
	}
	do = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if do <= base.I64_extend_i32_u(f) {
		goto J
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	cR = base.F64_convert_i32_u(fh)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cR
	y = cR
bj:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto K
	}
	L = base.I32_trunc_sat_f64_s(y)
bk:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bo
	switch L + -36 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	default:
	}
	if L == 96 {
		goto a8
	}
bm:
	P = L + -48
	if 9 < uint32(P) {
		goto bp
	}
	aP = 2
	cp = 1
	Q = c + aP
	if Q < j {
		goto bq
	}
	ar = P
	aR = cp
	aS = aP
L:
	ct = aR | base.B2i32(ar <= b8)
	if ct != 0 {
		goto br
	}
	as = P
bs:
	if as == 0 {
		i = f
		goto b
	}
	if b8 < as {
		i = f
		goto b
	}
	at = as + -1
	bd = base.F64_convert_i32_u(at)
	if base.F64_ne(bd, bd) != 0 {
		goto bt
	}
	ft = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(ft) <= uint32(at) {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(fu) <= uint32(at) {
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(am)+4))
	u = *(*int64)(unsafe.Add(a, uint32(g+fv+at<<3)))
	if u == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(u) {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u
	goto g
M:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dv
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	y = f6
	goto bj
J:
	q = base.F64_convert_i32_s(f)
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	cS = base.F64_convert_i32_s(fj)
	if c < -1 {
		goto N
	}
	if base.F64_lt(q, cS) == 0 {
		goto N
	}
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) != 0 {
		a8 = q
		goto O
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		cb = 0
		goto bv
	}
	cT = float64(4.294967296e+09)
	a7 = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cT)), q)
	if base.F64_lt(a7, float64(0)) != 0 {
		goto bw
	}
	cU = a7
bx:
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
bv:
	a8 = base.F64_convert_i32_s(cb)
O:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(a8, E)))+4)))
	a9 = base.F64_convert_i32_u(fk)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = a9
	goto M
I:
	if d == 195 {
		goto J
	}
	if d != 67 {
		goto be
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(f)
	dp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l6)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	Fn8877(m, b+1152, b+880, b+864)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dt
	goto M
N:
	cV = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -1 {
		a9 = cV
		goto P
	}
	if base.F64_ge(q, cS) != 0 {
		a9 = cV
		goto P
	}
	a8 = q
	goto O
bw:
	cU = base.F64_add(a7, cT)
	goto bx
K:
	if base.F64_lt(y, float64(0)) != 0 {
		goto by
	}
	cc = 2147483647
bz:
	if base.F64_ne(y, y) != 0 {
		goto bA
	}
	cd = cc
bB:
	L = cd
	goto bk
by:
	cc = -2147483648
	goto bz
bA:
	cd = 0
	goto bB
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4664559333583880192
	aE = x
	goto f
bo:
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = g + base.I32_trunc_sat_f64_u(f7)
	ce = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ce != -1 {
		aN = ce
		goto Q
	}
	aA = float64(0)
	fl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g+(fl-ap)+-4)))
	if aq < 0 {
		n = aA
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= N {
		goto bC
	}
	O = 1
n:
	aL = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if -1 < aL {
		goto bD
	}
	if aq < ap {
		n = aA
		goto h
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aq-ap), base.F64_convert_i32_u(O)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto R
	}
	aM = base.I32_trunc_sat_f64_s(F)
bE:
	if aM < 0 {
		n = aA
		goto h
	}
	cj = aM
bF:
	n = base.F64_convert_i32_u(cj)
h:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto S
	}
	aN = base.I32_trunc_sat_f64_s(n)
Q:
	G = base.F64_add(a3, base.F64_convert_i32_s(aN))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto T
	}
	aO = base.I32_trunc_sat_f64_s(G)
bG:
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cW))
	if aO < I {
		goto bH
	}
	co = I
bI:
	cX = base.F64_convert_i32_s(co)
	if w != 195 {
		goto bJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cM
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bp
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dA
	Fn9531(m, b+1008, b+800, b+784, b+768)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
bK:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dF
	aE = cW
	goto f
bn:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dx
	aE = x
	goto f
bC:
	if !(85 <= uint32(N)) {
		O = 2
		goto n
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto n
	}
	if N == 90 {
		goto bL
	}
	cf = 8
bM:
	if N == 89 {
		goto bN
	}
	cg = cf
bO:
	O = cg
	goto n
bL:
	cf = 4
	goto bM
bN:
	cg = 2
	goto bO
R:
	if base.F64_lt(F, float64(0)) != 0 {
		goto bP
	}
	ch = 2147483647
bQ:
	if base.F64_ne(F, F) != 0 {
		goto bR
	}
	ci = ch
bS:
	aM = ci
	goto bE
bD:
	if aL*O+ap <= aq {
		cj = aL
		goto bF
	}
	n = aA
	goto h
bP:
	ch = -2147483648
	goto bQ
bR:
	ci = 0
	goto bS
S:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bT
	}
	ck = 2147483647
bU:
	if base.F64_ne(n, n) != 0 {
		goto bV
	}
	cl = ck
bW:
	aN = cl
	goto Q
bT:
	ck = -2147483648
	goto bU
bV:
	cl = 0
	goto bW
T:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bX
	}
	cm = 2147483647
bY:
	if base.F64_ne(G, G) != 0 {
		goto bZ
	}
	cn = cm
b0:
	aO = cn
	goto bG
bX:
	cm = -2147483648
	goto bY
bZ:
	cn = 0
	goto b0
bH:
	co = aO
	goto bI
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cM
	bq = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bq
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dD
	Fn9566(m, b+1008, b+848, b+832, b+816)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto bK
bp:
	if L != 60 {
		i = f
		goto b
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	aT = base.I32_trunc_sat_f64_u(f9)
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if bt != 0 {
		goto b1
	}
	if aT == 0 {
		i = f
		goto b
	}
b1:
	aU = c + 2
	if j <= aU {
		i = f
		goto b
	}
	h = aU
b2:
	fx = base.B2i32(h < 0)
	if h < 0 {
		goto U
	}
	if d != 195 {
		goto U
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	c3 = base.F64_convert_i32_s(fy)
	if base.F64_lt(base.F64_convert_i32_u(h), c3) == 0 {
		be = c3
		goto V
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(e+h)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(fz)
b3:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bv
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dZ
	bw = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	fE = Fn10151(m, b+624, b+608)
	a = m.M
	switch fE {
	case 0, 2:
		goto b4
	default:
	}
	if h == -1 {
		i = f
		goto b
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d1
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ga))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	c7 = base.F64_convert_i32_s(h)
	c8 = base.F64_convert_i32_s(aU)
	if d != 195 {
		goto b5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c7
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bx
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Y
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d4
	Fn9531(m, b+1008, b+544, b+528, b+512)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
b6:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d8
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bz
	if base.I32_wrap_i64(bz) != 1 {
		goto b7
	}
	R = base.I32_wrap_i64(bt)
	if 80 < R {
		goto b8
	}
	if R == 67 {
		goto W
	}
	if R != 72 {
		goto X
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_gt(U, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	B = base.I32_trunc_sat_f64_u(U)
b9:
	if 2147483646 < uint32(B) {
		goto Z
	}
	if base.F64_ne(U, base.F64_convert_i32_u(B)) != 0 {
		goto Z
	}
	o = b + 1152
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = cy + aT
	fI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(fI) <= uint32(B) {
		goto ca
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if uint32(B) < uint32(fJ) {
		goto cb
	}
ca:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(o))) = bA
c:
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if aa == 1 {
		db = bi
		goto D
	}
	if base.I32_wrap_i64(aa) != 0 {
		da = bi
		aG = aa
		goto aa
	}
	aD = bi
	aF = aa
ab:
	if base.I32_trunc_sat_f64_u(aD) != 0 {
		da = aD
		aG = aF
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	goto A
bq:
	fo = base.B2i32(c < -2)
	if c < -2 {
		goto ac
	}
	if d != 195 {
		goto ac
	}
	dG = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if dG <= base.I64_extend_i32_u(Q) {
		goto ad
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	cY = base.F64_convert_i32_u(fp)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cY
	z = cY
cc:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	aQ = base.I32_trunc_sat_f64_s(z)
cd:
	if 9 < uint32(aQ+-48) {
		ar = P
		aR = cp
		aS = aP
		goto L
	}
	ar = P*10 + aQ + -48
	aR = 0
	aS = 3
	goto L
af:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dN
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	z = f8
	goto cc
ad:
	r = base.F64_convert_i32_s(Q)
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	cZ = base.F64_convert_i32_s(fr)
	if c < -2 {
		goto ag
	}
	if base.F64_lt(r, cZ) == 0 {
		goto ag
	}
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) != 0 {
		bb = r
		goto ah
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		cq = 0
		goto ce
	}
	c0 = float64(4.294967296e+09)
	ba = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), c0)), r)
	if base.F64_lt(ba, float64(0)) != 0 {
		goto cf
	}
	c1 = ba
cg:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
ce:
	bb = base.F64_convert_i32_s(cq)
ah:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(bb, E)))+4)))
	bc = base.F64_convert_i32_u(fs)
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bc
	goto af
ac:
	if d == 195 {
		goto ad
	}
	if d != 67 {
		goto bd
	}
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(Q)
	dH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l6)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dH
	Fn8877(m, b+1152, b+336, b+320)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dL
	goto af
ag:
	c2 = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -2 {
		bc = c2
		goto ai
	}
	if base.F64_ge(r, cZ) != 0 {
		bc = c2
		goto ai
	}
	bb = r
	goto ah
cf:
	c1 = base.F64_add(ba, c0)
	goto cg
ae:
	if base.F64_lt(z, float64(0)) != 0 {
		goto ch
	}
	cr = 2147483647
ci:
	if base.F64_ne(z, z) != 0 {
		goto cj
	}
	cs = cr
ck:
	aQ = cs
	goto cd
ch:
	cr = -2147483648
	goto ci
cj:
	cs = 0
	goto ck
br:
	as = ar
	goto bs
bt:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bd
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	Fn9290(m, b+1088, b+304, b+288)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto y
bu:
	if u&4398046511104 != 0 {
		cu = b + 1152
		*(*int64)(unsafe.Add(a, uint32(cu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto g
aj:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dX
	goto b3
cl:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_s(h)
	dR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l6)))
	dT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dR
	Fn8877(m, b+1152, b+656, b+640)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dV
	goto aj
cm:
	Fn10017(m, 42, 7056)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	s = base.F64_convert_i32_s(h)
	if h < 0 {
		goto ak
	}
	if base.F64_gt(be, s) == 0 {
		goto ak
	}
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) != 0 {
		bg = s
		goto al
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cv = 0
		goto cn
	}
	c4 = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), c4)), s)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto co
	}
	c5 = bf
cp:
	cv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c5))
cn:
	bg = base.F64_convert_i32_s(cv)
al:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(bg, E)))+4)))
	bh = base.F64_convert_i32_u(fB)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bh
	goto aj
U:
	if d == 67 {
		goto cl
	}
	if d != 195 {
		goto cm
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	be = base.F64_convert_i32_s(fA)
	goto V
ak:
	c6 = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < 0 {
		bh = c6
		goto am
	}
	if base.F64_le(be, s) != 0 {
		bh = c6
		goto am
	}
	bg = s
	goto al
co:
	c5 = base.F64_add(bf, c4)
	goto cp
b4:
	cw = h + 1
	if cw < h {
		goto cq
	}
	aV = cw
cr:
	if aV < j {
		h = aV
		goto b2
	}
	i = f
	goto b
cq:
	aV = 2147483647
	goto cr
b5:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c7
	by = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = by
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d7
	Fn9566(m, b+1008, b+592, b+576, b+560)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto b6
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aG
	if aG&4294967167 != 67 {
		goto C
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = et
	goto B
b7:
	eo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = er
	Fn9290(m, b+1152, b+496, b+480)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto c
X:
	ek = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = en
	Fn9290(m, b+1152, b+384, b+368)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto c
cs:
	V = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_gt(V, float64(-1)) == 0 {
		goto an
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto an
	}
	au = base.I32_trunc_sat_f64_u(V)
ct:
	c9 = float64(0)
	bC = 0
	if base.F64_ne(V, base.F64_convert_i32_u(au)) != 0 {
		aD = c9
		aF = bC
		goto ab
	}
	cA = g + aT
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB != -1 {
		cI = cB
		goto cu
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	cC = b + 464
	aB = float64(0)
	fM = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	gb = *(*float64)(unsafe.Add(a, uint32(cC)))
	av = cD + base.I32_trunc_sat_f64_u(gb)
	fN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(cD+(fN-aw)+-4)))
	if ax < fM {
		t = aB
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(av)))
	if -1 < cE {
		aZ = cE
		goto ao
	}
	ej = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	S = base.I32_wrap_i64(ej)
	if 83 <= S {
		goto cv
	}
	T = 1
o:
	aX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if -1 < aX {
		goto cw
	}
	if ax < aw {
		t = aB
		goto i
	}
	aC = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ax-aw), base.F64_convert_i32_u(T)))
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	aY = base.I32_trunc_sat_f64_s(aC)
cx:
	if aY < 0 {
		t = aB
		goto i
	}
	aZ = aY
ao:
	t = base.F64_convert_i32_u(aZ)
i:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	cH = base.I32_trunc_sat_f64_s(t)
cy:
	cI = cH
cu:
	if uint32(cI) <= uint32(au) {
		aD = c9
		aF = bC
		goto ab
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g+fQ+au)+4)))
	db = base.F64_convert_i32_u(fR)
	goto D
Y:
	if base.F64_gt(U, float64(0)) != 0 {
		goto cz
	}
	cx = 0
cA:
	B = cx
	goto b9
W:
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ec
	Fn9060(m, b+1152, b+448, b+432)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto c
b8:
	if R == 81 {
		goto cs
	}
	if R != 195 {
		goto X
	}
	goto W
cz:
	cx = -1
	goto cA
Z:
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eg
	Fn9290(m, b+1152, b+416, b+400)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto c
cb:
	fK = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	v = *(*int64)(unsafe.Add(a, uint32(cy+fK+B<<3)))
	if v == 0 {
		bB = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bB
		*(*int64)(unsafe.Add(a, uint32(o))) = bB
		goto c
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = v
		goto c
	}
	if v&4398046511104 != 0 {
		Fn9998(m, o, v)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto c
an:
	if base.F64_gt(V, float64(0)) != 0 {
		goto cB
	}
	cz = 0
cC:
	au = cz
	goto ct
cB:
	cz = -1
	goto cC
cv:
	if !(85 <= uint32(S)) {
		T = 2
		goto o
	}
	if !(87 <= uint32(S)) {
		T = 4
		goto o
	}
	if S == 90 {
		goto cD
	}
	cF = 8
cE:
	if S == 89 {
		goto cF
	}
	cG = cF
cG:
	T = cG
	goto o
cD:
	cF = 4
	goto cE
cF:
	cG = 2
	goto cG
ap:
	fO = Fn10005(m, aC)
	a = m.M
	aY = fO
	goto cx
cw:
	if aX*T+aw <= ax {
		aZ = aX
		goto ao
	}
	t = aB
	goto i
aq:
	fP = Fn10005(m, t)
	a = m.M
	cH = fP
	goto cy
bb:
	cK = aS
	goto bc
a9:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a3
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bH
	bI = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bI
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ac
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eG
	Fn9566(m, b+1008, b+752, b+736, b+720)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto ba
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dc
	bK = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bK
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eO
	Fn9566(m, b+1008, b+272, b+256, b+240)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto a7
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = de
	bO = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bO
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ag
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	Fn9566(m, b+1008, b+112, b+96, b+80)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto x
	goto x
}
