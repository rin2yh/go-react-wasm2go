package p136

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p135"
	"unsafe"
)

func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cC, b, cD, cE, cF, az, c, h, cG, q, V, cH, aA, aB, aC, aD int32
	var cI, cJ, cK, aE, r, cL, s, W, cM, aF, aG, aH, cN, cO, cP, aI int32
	var cQ, cR, aJ, cS, cT, X, cU, cV, cW, cX, aK, i, cY, t, Y, cZ int32
	var aL, aM, aN, aO, c0, c1, c2, c3, c4, u, v, aP, c5, c6, c7, c8 int32
	var w, x, aQ, c9, Z, da, db, dc, dd, aR, j, de, y, aa, df, aS int32
	var aT, aU, aV, dg, z, aW, A, dh, B, ab, di, aX, aY, aZ, dj, a0 int32
	var a1, C, dk, D, ac, dl, a2, a3, a4, dm, a5, dn, a6, E, do, F int32
	var ad, dp, a7, a8, a9, dq, dr, ds, ba, G, dt, H, ae, du, bb, bc int32
	var bd, dv, dw, dx, dy, dz, dA, dB, dC, be, I, dD, J, af, dE, bf int32
	var bg, bh, dF, dG, dH, dI, dJ, dK, bi, K, dL, L, ag, dM, bj, bk int32
	var bl, dN, dO, dP, dQ, ah, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5 int32
	var d, d6, bm, d7, d8, d9, ea, e, bn, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, bo, bp, ek, el, em, bq, br, bs, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, bt, bu, ex, ey, ez, bv, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, bw, bx, eM, eN, eO, eP, eQ, by, eR, eS int64
	var eT, eU, eV, eW, eX, eY, bz, eZ, bA, bB, e0, e1, e2, e3, bC, e4 int64
	var e5, e6, e7, e8, e9, fa, bD, fb, bE, bF, fc, fd, fe, ff, fg, fh int64
	var bG, fi, fj, fk, bH, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, bI, bJ, fy, fz, fA, fB, fC, fD, k, fE, fF, fG, fH, N int64
	var fI, fJ, fK, fL, fM, O, fN, fO, fP, fQ, fR, P, fS, fT, fU, fV int64
	var fW, fX, bK, bL, bM, fY, fZ, bN, f0, f1, f2, f3, f4, f5, ai, aj int64
	var bO, bP, f6, f7, f8, f9, ga, gb, bQ, bR, bS, gc, gd, ge, gf, gg int64
	var gh, ak, al, gi, gj, bT, bU, bV, bW, bX, bY, gk, am, bZ, b0, b1 int64
	var gl, an, b2, b3, b4, gm, ao, b5, b6, b7, gn, ap, b8, b9, ca, gp int64
	var aq, cb, cc, cd, gq, ar, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA int64
	var as, gB, gC, gD, ce, gE, Q, gF, gG, cf, gH, R, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, at, au, av, aw, gQ, gR, gS, gT, cg, gU, gV, ch int64
	var ci, gW, gX, gY, gZ, g0, g1, g2, g3, g4, cj, ck, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, cl, cm, hf, hg, ax, cn, co, hh, hi, cp int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, cq, cr, ht, hu, cs int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK float64
	var hL, S, T, U, hM, hN, hO, ay, ct, hP, hQ, cu, cv, cw, cx, hR float64
	var hS, l, n, cy, hT, hU, f, g, o, p, hV, hW, cz, cA, hX, hY float64
	var hZ, h0, cB float64
	cC = m.G0
	b = cC - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1840) {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cD-(b+1840)) < 131073 {
		goto l
	}
	Fn8678(m, b+1840)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cF == 0 {
		goto U
	}
	az = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d6 == 7 {
		goto V
	}
	h = az
W:
	if h == 0 {
		q = az
		goto X
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	q = cG
X:
	if q == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[2])))
	if int32(uint32(V)>>16) != q {
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aA = c + cH
	aB = V & 65535
	aC = 3
	aD = aB << (uint(aC) % 32)
	hw = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(aA+aD+V&65528)+8)) = hw
	*(*uint8)(unsafe.Add(a, uint32(aA+aB+aD&524224))) = uint8(bm)
	if uint32(base.I32_wrap_i64(bm)) < uint32(aC) {
		goto n
	}
	Fn10056(m, h)
	a = m.M
n:
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e == 1 {
		goto Y
	}
	if base.I32_wrap_i64(e) == 1 {
		goto o
	}
Z:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bz
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eZ
	if base.I32_wrap_i64(bz) == 0 {
		goto aa
	}
	bA = 4691328181112668160
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bB
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bB
	Fn8916(m, b+3888, b+1040, b+1024, -1489460235, 3777720)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = 4607182418800017408
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bC
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e4 != bC {
		goto ab
	}
	hH = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(hH, float64(1)) != 0 {
		goto p
	}
ac:
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	w = Fn10049(m, c8, 72)
	a = m.M
	x = c + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fh
	Fn10109(m, w, aQ, b+976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(w)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bG
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fi
	Fn9495(m, b+3888, b+960)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fk
ad:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	Z = base.I32_wrap_i64(bH)
	if Z == 58 {
		goto q
	}
	if Z == 195 {
		goto q
	}
	if Z != 67 {
		goto ae
	}
q:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fo
	Fn9281(m, b+3888, b+880, b+864)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fq
r:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if dc != 58 {
		goto af
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bI
	bJ = 4691328181112668160
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bJ
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fy
	Fn9241(m, b+3888, b+784, b+768, -1489460235, b+752, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	hK = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	N = fC
	T = hK
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = T
ag:
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	if e != 1 {
		goto ah
	}
	z = base.F64_eq(U, float64(32))
s:
	aW = 0
	hM = *(*float64)(unsafe.Add(a, uint32(l2)))
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fI == 7 {
		goto ai
	}
	A = aW
aj:
	if A == 0 {
		B = aW
		goto ak
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dh
ak:
	if B == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[4])))
	if int32(uint32(ab)>>16) != B {
		goto t
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aX = c + di
	aY = ab & 65535
	aZ = aY << 3
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	a0 = aX + aZ + ab&65528 + 8
	O = fJ
al:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = O
	hN = *(*float64)(unsafe.Add(a, uint32(a0)))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = hN
	if e != 1 {
		goto am
	}
	if base.F64_ne(U, float64(10)) != 0 {
		goto e
	}
an:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = he
	Fn10157(m, b+3888, b+128, 222232, 3779088)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	Fn9067(m, b+3888, b+112)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hg
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ax
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = cB
	if base.I32_wrap_i64(ax) != 4 {
		goto ao
	}
	cn = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	Fn9085(m, b+3888, b+96)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hi
ap:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hm
	Fn9558(m, b+3888, b+80, b+64)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ho
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if d1 == 0 {
		goto ar
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hs
	Fn9166(m, b+3888, b+48, 222232, b+32, 3779160, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if base.I32_wrap_i64(O) == 0 {
		goto as
	}
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cq
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cr
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hu
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	Fn9166(m, b+3888, b+16, 222240, b, 3779232, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
u:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	m.G0 = b + 3904
	return
a:
	return
v:
	bt = 4691328181112668160
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bu
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ex
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	hD = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	Fn8916(m, b+1792, b+1216, b+1200, -1489460235, 3777576)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	X = base.I32_wrap_i64(bv)
	if X == 58 {
		goto w
	}
	if X == 195 {
		goto w
	}
	if X != 67 {
		goto at
	}
w:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eD
	Fn9281(m, b+3888, b+1184, b+1168)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eF
x:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if cW != 58 {
		goto au
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bw
	bx = 4691328181112668160
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bx
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eP
	Fn9241(m, b+1728, b+1088, b+1072, -1489460235, b+1056, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
av:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eY
	goto ag
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(l1)
	aI = c + l1
	em = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = em
	hB = *(*float64)(unsafe.Add(a, uint32(aI)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = hB
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(bq) != 4 {
		goto aw
	}
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = br
	bs = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bs
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = br
	Fn9070(m, b+1776, 3, b+1280, b+1264)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
ax:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eu
	Fn9878(m, b+3888, b+1248, b+1232)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ew
	goto v
U:
	Fn10017(m, 42, 96824)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	h = base.I32_trunc_sat_f64_u(hv)
	goto W
m:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ea
	Fn9166(m, b+3888, b+1408, 441504, b+1392, 3777432, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = 4634204016564240384
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bn
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eb != bn {
		goto ay
	}
	hy = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ge(hy, float64(64)) != 0 {
		goto z
	}
	goto y
Y:
	hx = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(hx, float64(-1)) != 0 {
		goto Z
	}
	goto o
z:
	aE = 0
	hz = *(*float64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eg == 7 {
		goto az
	}
	r = aE
aA:
	if r == 0 {
		s = aE
		goto aB
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cL
aB:
	if s == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[5])))
	if int32(uint32(W)>>16) != s {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aF = c + cM
	aG = W & 65535
	aH = aG << 3
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = eh
	hA = *(*float64)(unsafe.Add(a, uint32(aF+aH+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = hA
aC:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bo
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = el
	Fn9911(m, b+1824, b+1328, b+1312)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto v
ay:
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ef
	cJ = Fn10149(m, b+1376, b+1360)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if 1 < uint32(cJ) {
		goto y
	}
	goto z
az:
	r = base.I32_trunc_sat_f64_u(hz)
	goto aA
A:
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ej
	Fn9162(m, b+3888, b+1344, 441544, 3777504)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aC
aw:
	if bq == 1 {
		aJ = l4
		goto aD
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eq
	Fn9067(m, b+3888, b+1296)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aJ = b + 3888
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	hC = *(*float64)(unsafe.Add(a, uint32(aJ)))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_mul(hC, float64(0.5))
	goto ax
at:
	if bv != 1 {
		goto aE
	}
	if ez == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
		hE = *(*float64)(unsafe.Add(a, uint32(b)+1792))
		*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_add(hE, hD)
		goto x
	}
aE:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eJ
	Fn9558(m, b+3888, b+1152, b+1136)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eL
	goto x
au:
	aK = 0
	hF = *(*float64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eQ == 7 {
		goto aF
	}
	i = aK
aG:
	if i == 0 {
		t = aK
		goto aH
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	t = cY
aH:
	if t == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[6])))
	if int32(uint32(Y)>>16) != t {
		goto B
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	cZ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aL = c + cZ
	aM = Y & 65535
	aN = 3
	aO = aM << (uint(aN) % 32)
	hG = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(aL+aO+Y&65528)+8)) = hG
	*(*uint8)(unsafe.Add(a, uint32(aL+aM+aO&524224))) = uint8(by)
	if uint32(base.I32_wrap_i64(by)) < uint32(aN) {
		goto C
	}
	Fn10056(m, i)
	a = m.M
C:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eW
	goto av
aF:
	i = base.I32_trunc_sat_f64_u(hF)
	goto aG
B:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eU
	Fn9166(m, b+3888, b+1120, 441480, b+1104, 3777648, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto C
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	u = Fn10049(m, c4, 72)
	a = m.M
	v = c + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fa
	Fn10109(m, u, aP, b+944)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(u)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bD
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fb
	Fn9495(m, b+3888, b+928)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bE
	fc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fd
	Fn9911(m, b+3888, b+912, b+896)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ff
	goto ad
ab:
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e8
	c2 = Fn10149(m, b+1008, b+992)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 1 {
		goto ac
	}
	goto p
ae:
	if bH != 1 {
		goto aI
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if fr == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
		hI = *(*float64)(unsafe.Add(a, uint32(b)+1792))
		hJ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
		*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_add(hI, hJ)
		goto r
	}
aI:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fv
	Fn9558(m, b+3888, b+848, b+832)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fx
	goto r
af:
	aR = 0
	hL = *(*float64)(unsafe.Add(a, uint32(l2)))
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fD == 7 {
		goto aJ
	}
	j = aR
aK:
	if j == 0 {
		y = aR
		goto aL
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	y = de
aL:
	k = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	S = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if y == 0 {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[7])))
	if int32(uint32(aa)>>16) != y {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aS = c + df
	aT = aa & 65535
	aU = 3
	aV = aT << (uint(aU) % 32)
	*(*float64)(unsafe.Add(a, uint32(aS+aV+aa&65528)+8)) = S
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+aV&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(aU) {
		N = k
		T = S
		goto d
	}
	Fn10056(m, j)
	a = m.M
	N = k
	T = S
	goto d
aJ:
	j = base.I32_trunc_sat_f64_u(hL)
	goto aK
D:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fH
	Fn9166(m, b+3888, b+816, 441480, b+800, 3777792, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	N = k
	T = S
	goto d
ah:
	if base.I32_wrap_i64(e) != 1 {
		z = 0
		goto s
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(U) == 32)
	goto s
ai:
	A = base.I32_trunc_sat_f64_u(hM)
	goto aj
t:
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fL
	Fn9162(m, b+3888, b+736, 441576, 3777864)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	a0 = b + 3888
	O = fM
	goto al
as:
	Fn10017(m, 42, 96824)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = 0
	hO = *(*float64)(unsafe.Add(a, uint32(l2)))
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fN == 7 {
		goto aM
	}
	C = a1
aN:
	if C == 0 {
		D = a1
		goto aO
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dk
aO:
	if D == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[8])))
	if int32(uint32(ac)>>16) != D {
		goto E
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a2 = c + dl
	a3 = ac & 65535
	a4 = a3 << 3
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	a5 = a2 + a4 + ac&65528 + 8
	P = fO
aP:
	ay = *(*float64)(unsafe.Add(a, uint32(a5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = P
	if 1 < uint64(P+-1) {
		goto aQ
	}
	ct = float64(0)
	if base.F64_gt(ay, ct)|base.F64_lt(ay, ct) == 1 {
		goto F
	}
b:
	if base.I32_wrap_i64(O) == 0 {
		goto aR
	}
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cg
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gV
	ch = 4686876121092849664
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cg
	Fn8916(m, b+1712, b+304, b+288, 1607568847, 3778944)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	ah = base.I32_wrap_i64(ci)
	if ah == 58 {
		goto G
	}
	if ah == 195 {
		goto G
	}
	if ah != 67 {
		goto aS
	}
G:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gZ
	Fn9281(m, b+1696, b+272, b+256)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
H:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if dT != 58 {
		goto aT
	}
	cj = 4686876121092849664
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ck
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g8
	Fn9241(m, b+3888, b+176, b+160, 1607568847, b+144, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto u
am:
	if base.I32_wrap_i64(e) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(U) == 10 {
		goto an
	}
	goto e
aM:
	C = base.I32_trunc_sat_f64_u(hO)
	goto aN
E:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fQ
	Fn9162(m, b+3888, b+720, 440760, 3777936)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	a5 = b + 3888
	P = fR
	goto aP
F:
	a6 = 0
	hP = *(*float64)(unsafe.Add(a, uint32(l2)))
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fU == 7 {
		goto aU
	}
	E = a6
aV:
	if E == 0 {
		F = a6
		goto aW
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = do
aW:
	if F == 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[9])))
	if int32(uint32(ad)>>16) != F {
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	a7 = c + dp
	a8 = ad & 65535
	a9 = a8 << 3
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = fV
	hQ = *(*float64)(unsafe.Add(a, uint32(a7+a9+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = hQ
aX:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bK
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bM+-1) {
		goto aY
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l5)))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto J
	}
c:
	bi = 0
	hX = *(*float64)(unsafe.Add(a, uint32(l2)))
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gM == 7 {
		goto aZ
	}
	K = bi
a0:
	if K == 0 {
		L = bi
		goto a1
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = dL
a1:
	if L == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[10])))
	if int32(uint32(ag)>>16) != L {
		goto K
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bj = c + dM
	bk = ag & 65535
	bl = bk << 3
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = gN
	hY = *(*float64)(unsafe.Add(a, uint32(bj+bl+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = hY
a2:
	at = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	Fn10157(m, b+3888, b+368, 441008, 3778872)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gT
	Fn9870(m, b+3888, b+352, b+336, b+320)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
aQ:
	if P == 0 {
		goto b
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fT
	dn = Fn10003(m, b+704)
	a = m.M
	if dn == 0 {
		goto b
	}
	goto F
aU:
	E = base.I32_trunc_sat_f64_u(hP)
	goto aV
I:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fX
	Fn9162(m, b+3888, b+688, 441624, 3778008)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aX
J:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bN+-1) {
		goto a3
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		goto c
	}
a4:
	ba = 0
	hR = *(*float64)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f2 == 7 {
		goto a5
	}
	G = ba
a6:
	if G == 0 {
		H = ba
		goto a7
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dt
a7:
	if H == 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[11])))
	if int32(uint32(ae)>>16) != H {
		goto L
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bb = c + du
	bc = ae & 65535
	bd = bc << 3
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = f3
	hS = *(*float64)(unsafe.Add(a, uint32(bb+bd+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = hS
a8:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	Fn10157(m, b+3888, b+624, 441008, 3778152)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bO
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f9
	Fn10157(m, b+3888, b+608, 222232, 3778224)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gb
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	l = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	Fn10157(m, b+3888, b+592, 222240, 3778296)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	n = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	cy = float64(0)
	bS = 0
	if z != 0 {
		ak = bS
		al = bS
		f = cy
		g = cy
		goto a9
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gd
	Fn10157(m, b+3888, b+576, 222320, 3778368)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	hT = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	Fn10157(m, b+3888, b+560, 441648, 3778440)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	hU = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	ak = gg
	al = gh
	f = hT
	g = hU
a9:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gj
	Fn10157(m, b+3888, b+544, 222304, 3778512)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	o = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	p = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	bW = bV + -1
	if 3 < uint64(bW) {
		goto f
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ba
	}
	bX = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bX) {
		goto bb
	}
	bY = bX
bc:
	am = bY
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = am
	bZ = bQ + -1
	if 3 < uint64(bZ) {
		goto g
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto bd
	}
	b0 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(b0) {
		goto be
	}
	b1 = b0
bf:
	an = b1
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = an
	b2 = bR + -1
	if 3 < uint64(b2) {
		goto h
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bg
	}
	b3 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(b3) {
		goto bh
	}
	b4 = b3
bi:
	ao = b4
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ao
	b5 = ak + -1
	if 3 < uint64(b5) {
		goto i
	}
	switch base.I32_wrap_i64(b5) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bj
	}
	b6 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(b6) {
		goto bk
	}
	b7 = b6
bl:
	ap = b7
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ap
	b8 = al + -1
	if 3 < uint64(b8) {
		goto j
	}
	switch base.I32_wrap_i64(b8) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bm
	}
	b9 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(b9) {
		goto bn
	}
	ca = b9
bo:
	aq = ca
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aq
	cb = bU + -1
	if 3 < uint64(cb) {
		goto k
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bp
	}
	cc = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cc) {
		goto bq
	}
	cd = cc
br:
	ar = cd
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ar
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gw
	Fn9895(m, b+3888, b+528, b+512, b+496, 6, b+1520)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	be = 0
	hV = *(*float64)(unsafe.Add(a, uint32(l2)))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gx == 7 {
		goto bs
	}
	I = be
bt:
	if I == 0 {
		J = be
		goto bu
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = dD
bu:
	if J == 0 {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[12])))
	if int32(uint32(af)>>16) != J {
		goto S
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bf = c + dE
	bg = af & 65535
	bh = bg << 3
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = gy
	hW = *(*float64)(unsafe.Add(a, uint32(bf+bh+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = hW
bv:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = as
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gB
	if 1 < uint64(as+-1) {
		goto bw
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto T
	}
	goto b
aY:
	if bM == 0 {
		goto c
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fZ
	dr = Fn10003(m, b+672)
	a = m.M
	if dr == 0 {
		goto c
	}
	goto J
a3:
	if bN == 0 {
		goto c
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f1
	ds = Fn10003(m, b+656)
	a = m.M
	if ds == 0 {
		goto c
	}
	goto a4
a5:
	G = base.I32_trunc_sat_f64_u(hR)
	goto a6
L:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f5
	Fn9162(m, b+3888, b+640, 440760, 3778080)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto a8
f:
	am = bV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto M
ba:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto f
	}
bx:
	gk = Fn9997(m, p)
	a = m.M
	am = gk
	goto M
bb:
	bY = 9221120237041090560
	goto bc
g:
	an = bQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto N
bd:
	if base.F64_ge(l, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
by:
	gl = Fn9997(m, l)
	a = m.M
	an = gl
	goto N
be:
	b1 = 9221120237041090560
	goto bf
h:
	ao = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto O
bg:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bz
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
bz:
	gm = Fn9997(m, n)
	a = m.M
	ao = gm
	goto O
bh:
	b4 = 9221120237041090560
	goto bi
i:
	ap = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto P
bj:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto i
	}
bA:
	gn = Fn9997(m, f)
	a = m.M
	ap = gn
	goto P
bk:
	b7 = 9221120237041090560
	goto bl
j:
	aq = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto Q
bm:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bB
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
bB:
	gp = Fn9997(m, g)
	a = m.M
	aq = gp
	goto Q
bn:
	ca = 9221120237041090560
	goto bo
k:
	ar = bU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto R
bp:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto k
	}
bC:
	gq = Fn9997(m, o)
	a = m.M
	ar = gq
	goto R
bq:
	cd = 9221120237041090560
	goto br
bs:
	I = base.I32_trunc_sat_f64_u(hV)
	goto bt
S:
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gA
	Fn9162(m, b+3888, b+480, 441520, 3778584)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bv
T:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ce
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gE
	if base.I32_wrap_i64(ce) == 0 {
		goto bD
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Q
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	Fn9166(m, b+1808, b+448, 222320, b+432, 3778656, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cf
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gH
	if base.I32_wrap_i64(cf) == 0 {
		goto bE
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = R
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	Fn9166(m, b+3888, b+416, 441648, b+400, 3778728, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gL
	goto b
bw:
	if as == 0 {
		goto b
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gD
	dG = Fn10003(m, b+464)
	a = m.M
	if dG == 0 {
		goto b
	}
	goto T
bE:
	Fn10017(m, 42, 96824)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn10017(m, 42, 96824)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	K = base.I32_trunc_sat_f64_u(hX)
	goto a0
K:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gP
	Fn9162(m, b+3888, b+384, 440760, 3778800)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto a2
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if ci != 1 {
		goto bF
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g0 == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
		hZ = *(*float64)(unsafe.Add(a, uint32(b)+1712))
		h0 = *(*float64)(unsafe.Add(a, uint32(l4)))
		*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_add(hZ, h0)
		goto H
	}
bF:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g4
	Fn9558(m, b+1696, b+240, b+224)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto H
aT:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hc
	Fn9166(m, b+3888, b+208, 222240, b+192, 3779016, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto u
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = 4607182418800017408
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cp
	if ax != cp {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_add(cB, float64(1))
	goto aq
}
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bv, b, bw, bx, by, bz, bA, ab, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var ac, bZ, b0, b1, b2, ad, i, d, b3, b4, ae, b5, b6, b7, b8, b9 int32
	var ca, C, D, af, cb, cc, cd, ce, ag, j, cf, ah, cg, ch, ai, k int32
	var aj, ci, cj, ck, cl, cm, cn, co, x, E, cp, cq, ak, e, cr, al int32
	var cs, ct, am, l, an, cu, cv, cw, cx, cy, cz, cA, cB, cC, y, ao int32
	var ap, cD, aq, f, cE, cF, ar, cG, cH, as, n, at, cI, cJ, cK, au int32
	var cL, cM, cN, cO, cP, av, o, g, cQ, cR, aw, cS, cT, cU, cV, cW int32
	var cX, F, G, ax, cY, cZ, c0, c1, ay, p, c2, az, c3, c4, aA, q int32
	var aB, c5, c6, h int32
	var c, aC, aD, aE, c7, c8, c9, Q, z, da, db, v, aF, aG, dc, dd int64
	var aH, aI, de, df, dg, dh, r, aJ, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, aK, aL, R, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, aM, aN, dJ, dK, aO, dL, dM, dN, dO, aP int64
	var aQ, H, dP, dQ, dR, aR, aS, dS, dT, aT, dU, dV, dW, dX, A, aU int64
	var dY, dZ, d0, d1, d2, d3, d4, aV, d5, d6, d7, d8, d9, I, J, ea int64
	var eb, ec, aW, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var aX, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, aY, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, aZ, eW, eX, eY, s, a0, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, a1, a2, K, e9, fa, fb, fc, fd, L, fe, ff, fg, fh, fi int64
	var fj, fk, fl, a3, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, a4, fA, fB, fC, fD, fE, a5, a6, fF, fG, a7, fH, fI, fJ int64
	var fK, a8, a9, S, t, fL, ba, bb, N, fM, fN, fO, fP, fQ, fR, fS int64
	var bc, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bd, f4, f5, f6 int64
	var f7, f8, B, be, f9, ga, bf, gb, gc, gd, ge, bg, bh, bi, gf, gg int64
	var gh, gi, O, P, gj, gk, gl, bj, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, bk, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, bl, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, g2, bm, g3, g4, g5, g6, g7 int64
	var bn, T, g8, w, g9, U, bo, bp, bq, V, br, bs, ha, hb, W, X float64
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr float64
	var hs, ht, bt, bu, Y, u, hu, hv, hw, hx, hy, hz, hA, hB, Z, aa float64
	var hC, hD, hE, hF, hG, hH, hI, hJ float64
	bv = m.G0
	b = bv - 6656
	m.G0 = b
	if 33030144 <= uint32(b+2512) {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bw-(b+2512)) < 131073 {
		goto f
	}
	Fn8678(m, b+2512)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(aC) != 0 {
		aE = aC
		goto q
	}
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	aE = aD
q:
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c8
	Fn10157(m, b+2496, b+1728, 214592, 4562448)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c9
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Q
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	Fn10157(m, b+4560, b+1712, 128032, 4562520)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = z
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = da
	if z == 0 {
		goto r
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if z != 7 {
		v = z
		w = T
		goto g
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		v = z
		w = T
		goto g
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(l1)
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bA + l1
	db = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[15]))))
	g8 = *(*float64)(unsafe.Add(a, uint32(ab)+uint32(_consts[16])))
	v = db
	w = g8
g:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aF
	aG = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aG
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aF
	Fn9900(m, b+2464, b+1696, b+1680)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aH
	aI = 4682411554128265216
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aI
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aH
	Fn9900(m, b+2448, b+1664, b+1648)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aE != 7 {
		goto s
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(g9) == 0 {
		goto t
	}
s:
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dh
u:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dw
	Fn10157(m, b+4560, b+1520, 214592, 4562592)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aK
	Fn10157(m, b+4560, b+1504, 130528, 4562664)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = U
	if 1 < uint64(R+-1) {
		goto v
	}
	bo = float64(0)
	if base.F64_gt(U, bo)|base.F64_lt(U, bo) == 1 {
		goto h
	}
d:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dI
	Fn10157(m, b+4560, b+672, 104176, 4562952)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dK
	Fn9881(m, b+2112, b+656, b+640)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(aO+-1) {
		goto w
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto i
	}
j:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fE
	Fn10157(m, b+4560, b+576, 106000, 4563168)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a5
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fG
	Fn9881(m, b+2096, b+560, b+544)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(a7+-1) {
		goto x
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto k
	}
l:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f8
	Fn10157(m, b+4560, b+352, 262976, 4563384)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = B
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = be
	if B == 0 {
		goto y
	}
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	au = base.I32_trunc_sat_f64_u(hA)
	if B != 7 {
		goto m
	}
	if au != 0 {
		goto m
	}
y:
	Fn10017(m, 42, 97192)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	bD = *(*int32)(unsafe.Add(a, _consts[17]))
	bE = Fn10113(m, bD+7481, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(bE)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
	aJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = r
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dm
	Fn5816(m, b+4560, b+1632, l1, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dq
	Fn6915(m, b+2128, l1, b+1552, b+1536)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ds
	goto u
b:
	g6 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g7
	m.G0 = b + 6656
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(l1)
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = y + l1
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fL
	hu = *(*float64)(unsafe.Add(a, uint32(ao)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = hu
	ap = b + 4560
	Fn9120(m, ap, 2)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bb
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fP
	Fn9876(m, ap, b+480, b+464, b+448, b+432)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fR
	aq = 4
	Fn9120(m, b+2352, aq)
	a = m.M
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	f = y + base.I32_trunc_sat_f64_u(hv)
	cE = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cE)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693390796206899200
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = hw
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(fS)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = u
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = w
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aq)
	cF = base.I32_wrap_i64(t)
	ar = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	if ar != 0 {
		goto z
	}
	cG = Fn10115(m, 598808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(cG)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fV
	Fn9394(m, b+4560, b+416, 2353056, b+400)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
A:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = u
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fZ
	as = 3
	Fn9120(m, b+4560, as)
	a = m.M
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f1
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	n = y + base.I32_trunc_sat_f64_u(hx)
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = hy
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = u
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(f2)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cF)
	hz = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = hz
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(f3)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	if at != 0 {
		goto B
	}
	cI = Fn10115(m, 598856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(cI)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f6
	Fn9394(m, b+4560, b+384, 2353128, b+368)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	h = b + 2384
	goto b
C:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dR
	Fn10157(m, b+4560, b+1408, 101728, 4563744)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dT
	Fn9881(m, b+1920, b+1392, b+1376)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(aT+-1) {
		goto D
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto e
	}
E:
	cl = *(*int32)(unsafe.Add(a, _consts[17]))
	cm = Fn10113(m, cl+7481, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(cm)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = s
	a0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e3
	Fn5816(m, b+4560, b+1344, l1, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e7
	Fn6915(m, b+2192, l1, b+1264, b+1248)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(l1)
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	E = x + l1
	e8 = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e8
	hl = *(*float64)(unsafe.Add(a, uint32(E)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = hl
	Fn9120(m, b+4560, 2)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a2
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = K
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a1
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fc
	Fn9876(m, b+2384, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fd
	hm = *(*float64)(unsafe.Add(a, uint32(E)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = hm
	Fn9120(m, b+2352, 2)
	a = m.M
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = L
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fj
	Fn9876(m, b+2336, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ak = 4
	Fn9120(m, b+2304, ak)
	a = m.M
	hn = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	e = x + base.I32_trunc_sat_f64_u(hn)
	cr = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693393338827538432
	ho = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ho
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(fk)
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = hp
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = w
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	if al != 0 {
		goto F
	}
	cs = Fn10115(m, 599104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(cs)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a3
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fo
	Fn9394(m, b+4560, b+1104, 2353416, b+1088)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
G:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fu
	am = 3
	Fn9120(m, b+4560, am)
	a = m.M
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fw
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = x + base.I32_trunc_sat_f64_u(hq)
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = hr
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(fx)
	hs = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = hs
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(fy)
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = ht
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(fz)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	if an != 0 {
		goto H
	}
	cu = Fn10115(m, 599152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(cu)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a4
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fC
	Fn9394(m, b+4560, b+1072, 2353488, b+1056)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	h = b + 2384
	goto b
h:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dA
	Fn10157(m, b+2480, b+1472, 214592, 4562736)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dC
	Fn10157(m, b+2416, b+1456, 111688, 4562808)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dE
	Fn10157(m, b+2400, b+1440, 97528, 4562880)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dG
	bN = Fn10129(m, b+1424, 102032, 14)
	a = m.M
	if bN == 0 {
		goto C
	}
	goto d
v:
	if R == 0 {
		goto d
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dy
	bJ = Fn10003(m, b+1488)
	a = m.M
	if bJ == 0 {
		goto d
	}
	goto h
i:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dO
	Fn10157(m, b+4560, b+608, 214592, 4563024)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	Fn10157(m, b+4560, b+592, 368, 4563096)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = H
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dP
	V = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if 33030144 <= uint32(b+4560) {
		t = H
		u = V
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bT-(b+4560)) < 131073 {
		t = H
		u = V
		goto c
	}
	Fn8678(m, b+4560)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	t = H
	u = V
	goto c
w:
	if aO == 0 {
		goto j
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dM
	bQ = Fn10003(m, b+624)
	a = m.M
	if bQ == 0 {
		goto j
	}
	goto i
e:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dX
	Fn10157(m, b+4560, b+1040, 262976, 4563816)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = A
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aU
	if A == 0 {
		goto n
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	ac = base.I32_trunc_sat_f64_u(ha)
	if A != 7 {
		goto I
	}
	if ac == 0 {
		goto n
	}
I:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dZ
	Fn10157(m, b+2384, b+1024, 97528, 4563888)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if d0&4294967167 != 67 {
		goto J
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d2
K:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 4693389559256317952
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d5
	hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 4693391689560096768
	Fn10143(m, b+2368, 3, b+1872)
	a = m.M
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d7
	Fn10157(m, b+2352, b+992, 214592, 4563960)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d9
	Fn10157(m, b+2336, b+976, 128032, 4564032)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if I == 0 {
		goto L
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if I != 7 {
		J = I
		X = W
		goto o
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		J = I
		X = W
		goto o
	}
L:
	J = 7
	X = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = J
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ea
	ad = 4
	Fn9120(m, b+2288, ad)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	hc = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	d = i + base.I32_trunc_sat_f64_u(hc)
	hd = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = hd
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4693368118779576320
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(eb)
	b3 = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(b3)
	he = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = he
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ec)
	b4 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if ae != 0 {
		goto M
	}
	b5 = Fn10115(m, 598960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(b5)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aW
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ef
	Fn9394(m, b+4560, b+960, 2353200, b+944)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
N:
	if base.I32_wrap_i64(A) != 72 {
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i+ac)+12))
	if b7 == 0 {
		goto P
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eh
	Fn10157(m, b+2224, b+864, 111680, 4564104)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = en
	Fn9870(m, b+2256, b+848, b+832, b+816)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
Q:
	et = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eu
R:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eG
	Fn9896(m, b+4560, b+752)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = bn
	ag = 3
	Fn9120(m, b+4560, ag)
	a = m.M
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eK
	hf = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	j = i + base.I32_trunc_sat_f64_u(hf)
	cf = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693352519458357248
	hg = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = hg
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = w
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	if ah != 0 {
		goto S
	}
	cg = Fn10115(m, 599008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(cg)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eO
	Fn9394(m, b+4560, b+736, 2353272, b+720)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
T:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eQ
	ai = 3
	Fn9120(m, b+4560, ai)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eS
	hh = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	k = i + base.I32_trunc_sat_f64_u(hh)
	hi = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = hi
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(eT)
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = hj
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(eU)
	hk = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = hk
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(eV)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if aj != 0 {
		goto U
	}
	ci = Fn10115(m, 599048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ci)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aZ
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eY
	Fn9394(m, b+4560, b+704, 2353344, b+688)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	h = b + 2336
	goto b
D:
	if aT == 0 {
		goto e
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dV
	bX = Fn10003(m, b+1360)
	a = m.M
	if bX != 0 {
		goto E
	}
	goto e
n:
	Fn10017(m, 42, 97192)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d4
	Fn9072(m, b+4560, b+1008)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto K
M:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ae)
	goto N
O:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ew
	Fn10157(m, b+2176, b+928, 111680, 6261000)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eC
	Fn9870(m, b+2272, b+912, b+896, b+880)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto R
P:
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	C = Fn10049(m, ca, 72)
	a = m.M
	D = i + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = af
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ep
	Fn10109(m, C, af, b+800)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(C)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aX
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = es
	Fn9301(m, b+2256, b+784, b+768)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto Q
S:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ah)
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aj)
	h = b + 2336
	goto b
F:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(al)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(an)
	h = b + 2384
	goto b
k:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fK
	Fn10157(m, b+4560, b+512, 214592, 4563240)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	Fn10157(m, b+2384, b+496, 3152, 4563312)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if 33030144 <= uint32(b+4560) {
		t = S
		u = Y
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cB-(b+4560)) < 131073 {
		t = S
		u = Y
		goto c
	}
	Fn8678(m, b+4560)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	t = S
	u = Y
	goto c
x:
	if a7 == 0 {
		goto l
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fI
	cy = Fn10003(m, b+528)
	a = m.M
	if cy == 0 {
		goto l
	}
	goto k
z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ar)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(at)
	h = b + 2384
	goto b
m:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ga
	Fn10157(m, b+4560, b+336, 97528, 4563456)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = hB
	if bf&4294967167 != 67 {
		goto V
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gc
W:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4693389146939457536
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4693389559256317952
	Fn10143(m, b+2352, 3, b+2048)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gg
	Fn10157(m, b+2336, b+304, 214592, 4563528)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gi
	Fn10157(m, b+2320, b+288, 128032, 4563600)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if O == 0 {
		goto X
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if O != 7 {
		P = O
		aa = Z
		goto p
	}
	if base.I32_trunc_sat_f64_u(Z) != 0 {
		P = O
		aa = Z
		goto p
	}
X:
	P = 7
	aa = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = P
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gj
	av = 4
	Fn9120(m, b+2272, av)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	g = o + base.I32_trunc_sat_f64_u(hC)
	hD = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = hD
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4693368118779576320
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(gk)
	cQ = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cQ)
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = hE
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(gl)
	cR = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(cR)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	if aw != 0 {
		goto Y
	}
	cS = Fn10115(m, 598664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(cS)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gp
	Fn9394(m, b+4560, b+272, 2352840, b+256)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
Z:
	if base.I32_wrap_i64(B) != 72 {
		goto aa
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o+au)+12))
	if cU == 0 {
		goto ab
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gr
	Fn10157(m, b+2208, b+176, 111680, 4563672)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gx
	Fn9870(m, b+2240, b+160, b+144, b+128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
ac:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gE
ad:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gQ
	Fn9896(m, b+2384, b+64)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ay = 3
	Fn9120(m, b+4560, ay)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gS
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	p = o + base.I32_trunc_sat_f64_u(hF)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(Q)
	c2 = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4693352519458357248
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = bn
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = w
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if az != 0 {
		goto ae
	}
	c3 = Fn10115(m, 598712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(c3)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gV
	Fn9394(m, b+4560, b+48, 2352912, b+32)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
af:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gX
	aA = 3
	Fn9120(m, b+4560, aA)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gZ
	hG = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	q = o + base.I32_trunc_sat_f64_u(hG)
	hH = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = hH
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(g0)
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = hI
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(g1)
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(q)+40)) = hJ
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(g2)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	if aB != 0 {
		goto ag
	}
	c5 = Fn10115(m, 598752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(c5)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b))) = g5
	Fn9394(m, b+4560, b+16, 2352984, b)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	h = b + 2320
	goto b
V:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ge
	Fn9072(m, b+6640, b+320)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto W
Y:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aw)
	goto Z
aa:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gG
	Fn10157(m, b+2176, b+240, 111680, 6260928)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gM
	Fn9870(m, b+2256, b+224, b+208, b+192)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto ad
ab:
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	F = Fn10049(m, cX, 72)
	a = m.M
	G = o + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ax
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gz
	Fn10109(m, F, ax, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(F)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gC
	Fn9301(m, b+2240, b+96, b+80)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ac
ae:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(az)
	goto af
ag:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aB)
	h = b + 2320
	goto b
}
func Fn5640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, b, am, an, ao, ap, h, c, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, i, aA, j, w, aB, y, z, A, B, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL int32
	var C, D, aM, aN, E, k, F, aO, aP, aQ, aR, aS, G, H, d, I int64
	var aT, l, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, J, K, e, L int64
	var N, O, n, a4, a5, a6, a7, a8, a9, ba, bb, o, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, p, bm, bn, bo, bp, bq, br, bs, bt, P int64
	var Q, f, R, x, S, bu, bv, bw, bx, T, q, U, by, bz, bA, bB int64
	var V, r, W, bC, bD, bE, bF, X, s, Y, bG, bH, bI, bJ, Z, g int64
	var aa, ab, bK, bL, bM, bN, ac, t, ad, bO, bP, bQ, bR, bS, bT, ae int64
	var u, af, bU, bV, bW, bX, bY, bZ, ag, v, ah, b0, b1, b2, b3, b4 int64
	var b5, b6, b7 int64
	var ai, aj, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ak, ci, cj, ck float64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw float64
	al = m.G0
	b = al - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+1504)) < 131073 {
		goto c
	}
	Fn8678(m, b+1504)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(D+-1) {
		goto g
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 897136)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ap = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = E
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = b8
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = F
	b9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = E
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aR
	Fn9876(m, b+3568, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aS
	ca = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ca
	G = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = G
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = H
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aT
	cb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	Fn9121(m, b+1440, b+992, b+976, b+960)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aW
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a1
	Fn9933(m, b+3568, b+944, b+928, b+912, b+896, b+880)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a2
	cc = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cc
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a3
	cd = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cd
	J = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = K
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	Fn9121(m, b+3568, b+864, b+848, b+832)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = O
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	Fn9933(m, b+3568, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ba
	ce = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ce
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bb
	cf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cf
	Fn5625(m, b+1440, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bj
	Fn9933(m, b+3568, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bk
	cg = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(l1)
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bl
	ch = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = ch
	Fn5625(m, b+1440, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	Fn9933(m, b+3568, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = P
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	ak = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	Fn9121(m, b+1488, b+576, b+560, b+544)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if base.I32_wrap_i64(x) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = ak
	if x == 7 {
		goto i
	}
	i = 0
j:
	if i == 0 {
		j = ap
		goto k
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = aA
k:
	if j == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[44])))
	if int32(uint32(w)>>16) != j {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	aB = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	y = h + aB
	z = w & 65535
	A = 3
	B = z << (uint(A) % 32)
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(y+B+w&65528)+8)) = ci
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < uint32(A) {
		goto b
	}
	Fn10056(m, i)
	a = m.M
b:
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = T
	cj = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cj
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = q
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = U
	ck = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	by = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	Fn9876(m, b+3568, b+496, b+480, b+464, b+448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = V
	cl = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cl
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = r
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = W
	cm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	Fn9876(m, b+3568, b+432, b+416, b+400, b+384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = X
	cn = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cn
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = s
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = Y
	co = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	Fn9876(m, b+3568, b+368, b+352, b+336, b+320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Z
	cp = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cp
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = g
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ab
	cq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn9933(m, b+3568, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ac
	cr = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cr
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ad
	cs = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	Fn9933(m, b+3568, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ae
	ct = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ct
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = u
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = af
	cu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	Fn9933(m, b+3568, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ag
	cv = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cv
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = v
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ah
	cw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	Fn9933(m, b+3568, b+64, b+48, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	m.G0 = b + 3584
	return
g:
	if D == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aN
	ao = Fn10003(m, b+1072)
	a = m.M
	if ao == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = base.I32_trunc_sat_f64_u(ak)
	goto j
f:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	Fn9166(m, b+3568, b+528, 626448, b+512, 6128304, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bs, b, bt, bu, d, i, g, bv, v, n, bw, bx, by, W, X, bz int32
	var bA, u, h, o, bB, bC, Y, bD, Z, aa, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, ab, f, bT, ac, bU, bV, bW int32
	var bX, ad, bY, bZ, b0, b1, ae, b2, b3, b4, af, b5, b6, b7, ag, b8 int32
	var ah, ai, b9, aj, p, ca, ak, cb, cc, cd, al, am, ce, an, q, cf int32
	var ao, cg, ch, ci, w, cj, ck, ap, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, aq int32
	var ar, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, as, e, at, cT int32
	var au, cU, cV, cW, cX, cY, cZ, c0, av, aw, c1, ax, ay, c2, az, r int32
	var c3, aA, c4, c5, c6, c7, x, c8, c9, aB, da, db, dc, dd, de, df int32
	var dg, dh int32
	var c, aC, aD, aE, aF, di, dj, aG, dk, dl, aH, dm, dn, aI, do, dp int64
	var aJ, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, j, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, y, z, d5, d6, d7 int64
	var d8, d9, aK, ea, eb, ec, aL, ed, ee, aM, ef, eg, eh, ei, I, aN int64
	var ej, ek, aO, aP, el, em, aQ, aR, en, eo, aS, aT, ep, eq, er, es int64
	var et, eu, ev, aU, ew, ex, ey, ez, eA, eB, eC, eD, eE, aV, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, k, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, aW, aX, e6, e7, e8, e9 int64
	var fa, fb, A, fc, fd, fe, ff, aY, aZ, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, a0, fq, fr, a1, fs, ft, fu, fv, fw, fx, fy, fz, fA int64
	var a2, a3, a4, s, a5, a6, a7, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, B, C, fL, fM, fN, D, E, fO, fP, fQ, l, fR, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, F, J, f5, f6, f7, f8 int64
	var f9, ga, gb, G, K, gc, gd, ge, a8, gf, gg, gh, H, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, a9, gt, gu, ba, bb, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, bc, gE, gF, bd, be, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, bf, bg, bh, t int64
	var bi, bj, bk, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, bl, bm, bn, bo, L float64
	var N, hd, he, hf, hg, hh, bp, hi, hj, hk, hl, hm, hn, O, P, Q float64
	var R, S, T, ho, hp, bq, br, U, V, hq, hr, hs, ht, hu, hv, hw float64
	_, _ = bJ, cL
	bs = m.G0
	b = bs - 4736
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bt-(b+2624)) < 131073 {
		goto g
	}
	Fn8678(m, b+2624)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn10114(m, l2, 4)
	a = m.M
	g = d + i
	g2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = g2
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aC)
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto r
	}
	Fn10056(m, i)
	a = m.M
r:
	g3 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = g3
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto s
	}
	Fn10056(m, i)
	a = m.M
s:
	g4 = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = g4
	aE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto t
	}
	Fn10056(m, i)
	a = m.M
t:
	g5 = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = g5
	aF = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(aF)
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto u
	}
	Fn10056(m, i)
	a = m.M
u:
	di = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dj
	Fn10157(m, b+2608, b+1856, 139696, 5906688)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if v|128 != 195 {
		goto d
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	n = d + base.I32_trunc_sat_f64_u(g6)
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	switch bw + -4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 4:
		goto x
	}
d:
	fs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fv
	Fn10157(m, b+2576, b+96, 139696, 5908704)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if fw&4294967167 != 67 {
		goto y
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = fy
z:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 4695725540429004800
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 4687006138342834176
	Fn10143(m, b+2544, 3, b+1872)
	a = m.M
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = s
	a5 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn9118(m, b+4720, b+64, b+48, b+32, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = fE
	Fn10015(m, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 4736
	return
c:
	gP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gQ
	Fn10157(m, b+2576, b+224, 368, 5906832)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gS
	Fn10157(m, b+2544, b+208, 368, 5906904)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if gT&4294967167 != 67 {
		goto A
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gV
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 4695722585491505152
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4687006138342834176
	Fn10143(m, b+2512, 3, b+2096)
	a = m.M
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = t
	bi = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	Fn9118(m, b+4720, b+176, b+160, b+144, b+128)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g1
	Fn10015(m, b+112)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if u != 195 {
		goto B
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	av = cZ
C:
	aw = av & 65535
	if aw == 65 {
		goto D
	}
	if aw != 82 {
		goto c
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a9
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gu
	ba = 4693974705600724992
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	c1 = Fn10130(m, b+320, b+304)
	a = m.M
	if c1 == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	ay = d + ax
	hu = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[61])))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[62]))))
	az = 2
	Fn9120(m, b+2544, az)
	a = m.M
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	r = d + base.I32_trunc_sat_f64_u(hv)
	c3 = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(c3)
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(c2)
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = hu
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if aA != 0 {
		goto E
	}
	c4 = Fn10115(m, 870192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(c4)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gx
	Fn9394(m, b+4720, b+288, 2582880, b+272)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c6 == 0 {
		goto G
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gB
	Fn10004(m, l0, b+256, b+240)
	a = m.M
	goto b
H:
	fH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fK
	Fn10157(m, b+2576, b+1104, 657688, 5907624)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if B == 0 {
		goto I
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if B != 7 {
		C = B
		P = O
		goto i
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		C = B
		P = O
		goto i
	}
I:
	aq = 0
	ar = Fn10106(m, aq, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ar))) = aq
	C = 72
	P = base.F64_convert_i32_u(ar)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = C
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fN
	Fn10157(m, b+2528, b+1088, 657912, 5907696)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if D == 0 {
		goto J
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if D != 7 {
		E = D
		R = Q
		goto j
	}
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		E = D
		R = Q
		goto j
	}
J:
	E = 195
	R = float64(653768)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = E
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fQ
	Fn10157(m, b+2464, b+1072, 127960, 5907768)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[17]))
	cL = Fn10113(m, cK+7576, i)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = l
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = l
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f2
	Fn6729(m, b+2448, b+1056, cM, b+1040, b+1024, b+1008, b+992, b+976, b+960, b+944)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f4
	Fn10157(m, b+4720, b+928, 656376, 5907840)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if F == 0 {
		goto K
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if F != 7 {
		J = F
		T = S
		goto k
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		J = F
		T = S
		goto k
	}
K:
	J = 195
	T = float64(645368)
k:
	f5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f6
	Fn10157(m, b+4720, b+912, 665928, 5907912)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	ho = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	f7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f8
	Fn10157(m, b+4720, b+896, 624512, 5907984)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	hp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	ga = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gb
	Fn10157(m, b+4720, b+880, 657184, 5908056)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(ho) == 1 {
		goto L
	}
	bq = float64(0)
M:
	if cQ == 2 {
		goto N
	}
	br = float64(0)
O:
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if G == 0 {
		goto P
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if G != 7 {
		K = G
		V = U
		goto l
	}
	if base.I32_trunc_sat_f64_u(U) != 0 {
		K = G
		V = U
		goto l
	}
P:
	K = 7
	V = float64(0)
l:
	as = 9
	Fn9120(m, b+2416, as)
	a = m.M
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e = d + base.I32_trunc_sat_f64_u(hq)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693750199070228480
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = hr
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(gc)
	hs = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = hs
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4691818425859702784
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(gd)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(at)
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ht
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(f9)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ge)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(J)
	cT = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(e)+88)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = T
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = br
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = hp
	*(*float64)(unsafe.Add(a, uint32(e)+96)) = V
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(as)
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	if au != 0 {
		goto Q
	}
	cU = Fn10115(m, 870360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(cU)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gh
	Fn9394(m, b+4720, b+864, 2583096, b+848)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
R:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = H
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	Fn6727(m, b+2400, cW, b+832, b+816, b+800)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY == 0 {
		goto S
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gq
	Fn10004(m, l0, b+784, b+768)
	a = m.M
	goto b
T:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	goto b
U:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a0
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fr
	a1 = 4693750336509181952
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a0
	cC = Fn10130(m, b+1136, b+1120)
	a = m.M
	if cC != 0 {
		goto H
	}
	goto d
m:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e3
	Fn9550(m, b+4720, b+1792)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e5
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[17]))
	cu = Fn10113(m, ct+7577, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(cu)
	hn = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cv = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hn))+12))
	if cv == cs {
		goto V
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aW
	Fn10157(m, b+2480, b+1776, 97256, 5908632)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fb
	Fn9870(m, b+2512, b+1760, b+1744, b+1728)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
W:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aY
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aZ
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	fg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aZ
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fj
	Fn6728(m, b+2496, cz, b+1664, b+1648, b+1632)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cB == 0 {
		goto X
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fn
	Fn10004(m, l0, b+1616, b+1600)
	a = m.M
	goto b
n:
	Fn9120(m, b+2544, 2)
	a = m.M
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e1
	goto m
o:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = k
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k
	Fn6724(m, b+2368, co, b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cq == 0 {
		goto Y
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eX
	Fn10004(m, l0, b+1168, b+1152)
	a = m.M
	goto b
Z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ac)
	goto o
aa:
	if o == 3 {
		goto e
	}
	goto c
ab:
	Fn9120(m, b+2576, 2)
	a = m.M
	hm = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	w = d + base.I32_trunc_sat_f64_u(hm)
	cj = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(cj)
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4693366194634227712
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ck)
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if ap != 0 {
		goto ac
	}
	cl = Fn10115(m, 870168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(cl)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eH
	Fn9394(m, b+4720, b+480, 2582808, b+464)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn == 0 {
		goto ae
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eL
	Fn10004(m, l0, b+448, b+432)
	a = m.M
	goto b
af:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	am = d + al
	hk = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[66])))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[67]))))
	an = 2
	Fn9120(m, b+2544, an)
	a = m.M
	hl = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	q = d + base.I32_trunc_sat_f64_u(hl)
	cf = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(ce)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = hk
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if ao != 0 {
		goto ag
	}
	cg = Fn10115(m, 870136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(cg)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ey
	Fn9394(m, b+4720, b+576, 2582736, b+560)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ci == 0 {
		goto ai
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eC
	Fn10004(m, l0, b+544, b+528)
	a = m.M
	goto b
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	ai = d + ah
	hi = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[69])))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[70]))))
	aj = 2
	Fn9120(m, b+2544, aj)
	a = m.M
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	p = d + base.I32_trunc_sat_f64_u(hj)
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(b9)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = hi
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if ak != 0 {
		goto ak
	}
	cb = Fn10115(m, 870104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(cb)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aT
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = er
	Fn9394(m, b+4720, b+672, 2582664, b+656)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
al:
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd == 0 {
		goto T
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ev
	Fn10004(m, l0, b+640, b+624)
	a = m.M
	goto b
f:
	if u != 195 {
		goto am
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ag = b6
an:
	if ag != 80 {
		goto ao
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aR
	en = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eo
	aS = 4693366194634227712
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	b8 = Fn10130(m, b+512, b+496)
	a = m.M
	if b8 != 0 {
		goto ab
	}
ao:
	if o != 3 {
		goto c
	}
	goto e
p:
	if u != 195 {
		goto ap
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	af = b3
aq:
	if af != 77 {
		goto ar
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aP
	el = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = em
	aQ = 4695644863763316736
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	b5 = Fn10130(m, b+608, b+592)
	a = m.M
	if b5 != 0 {
		goto af
	}
ar:
	if o == 3 {
		goto e
	}
	if o != 9 {
		goto c
	}
	goto f
as:
	if u != 195 {
		goto at
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ae = b0
au:
	if ae != 65 {
		goto av
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aN
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ek
	aO = 4676845276512649216
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aN
	b2 = Fn10130(m, b+704, b+688)
	a = m.M
	if b2 != 0 {
		goto aj
	}
av:
	switch o + -9 {
	case 0:
		goto f
	case 1, 2, 3:
		goto c
	case 4:
		goto p
	default:
		goto aa
	}
w:
	if v != 195 {
		goto aw
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	ad = bW
ax:
	if ad != 111 {
		goto d
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aL
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ee
	aM = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aL
	bY = Fn10130(m, b+1840, b+1824)
	a = m.M
	if bY == 0 {
		goto d
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ei
	Fn10157(m, b+2576, b+1808, 130624, 5908128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if I == 0 {
		goto n
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if I != 7 {
		goto ay
	}
	if base.I32_trunc_sat_f64_u(bp) == 0 {
		goto n
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bp
	goto m
x:
	if v != 195 {
		goto az
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	Y = bB
aA:
	if Y != 102 {
		goto d
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aI
	do = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dp
	aJ = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aI
	bD = Fn10130(m, b+1584, b+1568)
	a = m.M
	if bD == 0 {
		goto d
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dr
	Z = 0
	aa = Fn10106(m, Z, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(aa)
	ds = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dt
	Fn10157(m, b+2560, b+1552, 657688, 5906976)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dx
	Fn10157(m, b+2528, b+1536, 657912, 5907048)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dB
	Fn10157(m, b+2496, b+1520, 658088, 5907120)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dF
	Fn10157(m, b+2448, b+1504, 127960, 5907192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[17]))
	bJ = Fn10113(m, bI+7576, i)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = j
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dR
	Fn6729(m, b+4720, b+1488, bK, b+1472, b+1456, b+1440, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	dT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dU
	Fn10157(m, b+4720, b+1360, 656376, 5907264)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	dW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dX
	Fn10157(m, b+4720, b+1344, 665928, 5907336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	ha = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	dY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dZ
	Fn10157(m, b+4720, b+1328, 657648, 5907408)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	d0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d1
	Fn10157(m, b+4720, b+1312, 624512, 5907480)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	d3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d4
	Fn10157(m, b+4720, b+1296, 657184, 5907552)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(ha) == 1 {
		goto aB
	}
	bl = float64(0)
aC:
	if bO == 2 {
		goto aD
	}
	bm = float64(0)
aE:
	if base.I32_trunc_sat_f64_u(hb) == 1 {
		goto aF
	}
	bn = float64(0)
aG:
	if bQ == 2 {
		goto aH
	}
	bo = float64(0)
aI:
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if y == 0 {
		goto aJ
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if y != 7 {
		z = y
		N = L
		goto q
	}
	if base.I32_trunc_sat_f64_u(L) != 0 {
		z = y
		N = L
		goto q
	}
aJ:
	z = 7
	N = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = z
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d5
	ab = 9
	Fn9120(m, b+2384, ab)
	a = m.M
	hd = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	f = d + base.I32_trunc_sat_f64_u(hd)
	he = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = he
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(d6)
	hf = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = hf
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(d7)
	hg = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = hg
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = g8
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(d8)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = g9
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(dS)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = bm
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(dV)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = bo
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = hc
	bT = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(bT)
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(d2)
	hh = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = hh
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(d9)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	if ac != 0 {
		goto Z
	}
	bU = Fn10115(m, 870272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(bU)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aK
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ec
	Fn9394(m, b+4720, b+1280, 2583024, b+1264)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto o
v:
	if v != 195 {
		goto aK
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	W = bx
aL:
	X = W & 65535
	if X == 104 {
		goto U
	}
	if X != 116 {
		goto d
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aG
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dl
	aH = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	bz = Fn10130(m, b+752, b+736)
	a = m.M
	if bz == 0 {
		goto d
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dn
	Fn10157(m, b+2592, b+720, 368, 5906760)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if u|128 != 195 {
		goto c
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	h = d + base.I32_trunc_sat_f64_u(g7)
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	switch base.I32_rotl(o+-3, int32(31)) {
	case 0:
		goto e
	case 1:
		goto as
	default:
		goto c
	case 3:
		goto f
	case 5:
		goto p
	}
aK:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	W = by
	goto aL
az:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	Y = bC
	goto aA
aB:
	bl = float64(1)
	goto aC
aD:
	bm = bl
	goto aE
aF:
	bn = float64(1)
	goto aG
aH:
	bo = bn
	goto aI
aw:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	ad = bX
	goto ax
at:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ae = b1
	goto au
ap:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	af = b4
	goto aq
am:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ag = b7
	goto an
ak:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ak)
	goto al
ag:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(ao)
	goto ah
ai:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eE
	goto b
ac:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(ap)
	goto ad
ae:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
	goto b
Y:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eZ
	goto b
V:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = A
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = A
	Fn8733(m, b+2512, b+1712, b+1696, b+1680)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto W
X:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fp
	goto b
y:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fA
	Fn9072(m, b+4720, b+80)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto z
L:
	bq = float64(1)
	goto M
N:
	br = bq
	goto O
Q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(au)
	goto R
S:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gs
	goto b
B:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	av = c0
	goto C
D:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bc
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gF
	bd = 4695422831133982720
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	c7 = Fn10130(m, b+416, b+400)
	a = m.M
	if c7 == 0 {
		goto c
	}
	Fn9120(m, b+2576, 2)
	a = m.M
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	x = d + base.I32_trunc_sat_f64_u(hw)
	c8 = 195
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(c8)
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4695510448466821120
	c9 = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(c9)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if aB != 0 {
		goto aM
	}
	da = Fn10115(m, 870224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(da)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gI
	Fn9394(m, b+4720, b+384, 2582952, b+368)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
aN:
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dc == 0 {
		goto aO
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gM
	Fn10004(m, l0, b+352, b+336)
	a = m.M
	goto b
E:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(aA)
	goto F
G:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gD
	goto b
aM:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(aB)
	goto aN
aO:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gO
	goto b
A:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gX
	Fn9072(m, b+4720, b+192)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ce, b, cf, cg, d, G, e, ch, ci, cj, ck, cl, cm, H, T, i int32
	var cn, j, I, co, U, V, W, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, X int32
	var Y, Z, aa, ab, cN, ac, f, ad, cO, cP, cQ, cR, cS, cT, k, l int32
	var ae, cU, cV, cW, cX, cY, af, n, ag, o, cZ, p, J, c0, ah, ai int32
	var aj, c1, ak, c2, c3, c4, al, am, K, q, c5, c6, c7, c8, g, an int32
	var c9, r, ao, ap, da, db, aq, ar, dc, dd, de, df, as, dg, dh, di int32
	var dj, dk, at, s, dl, dm, au, dn, do, L, dp, av, aw, dq, dr, ds int32
	var ax, ay, dt, az, aA, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var c, aB, dD, dE, aC, dF, dG, N, aD, dH, dI, aE, dJ, dK, dL, dM int64
	var dN, aF, dO, t, aG, dP, dQ, dR, dS, dT, dU, aH, aI, dV, dW, aJ int64
	var dX, dY, dZ, d0, aK, d1, d2, d3, d4, d5, d6, aL, aM, aN, aO, d7 int64
	var d8, O, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, aP, el int64
	var em, en, eo, ep, eq, aQ, aR, er, es, et, eu, ev, ew, aS, aT, ex int64
	var ey, aU, aV, ez, eA, aW, eB, eC, aX, eD, eE, eF, eG, P, Q, aY int64
	var aZ, a0, a1, eH, eI, eJ, eK, R, eL, eM, eN, eO, eP, a2, a3, h int64
	var a4, eQ, eR, eS, u, a5, eT, eU, eV, eW, eX, a6, eY, eZ, e0, a7 int64
	var a8, a9, ba, e1, e2, e3, e4, e5, e6, bb, e7, e8, e9, bc, bd, be int64
	var bf, fa, fb, fc, fd, bg, bh, fe, ff, bi, bj, bk, bl, bm, fg, fh int64
	var fi, fj, fk, fl, fm, S, fn, bn, bo, bp, fo, fp, fq, bq, v, fr int64
	var fs, ft, br, fu, fv, fw, fx, fy, w, fz, fA, fB, fC, fD, fE, bs int64
	var x, fF, fG, fH, fI, fJ, fK, fL, bt, y, fM, fN, fO, fP, fQ, z int64
	var fR, fS, fT, fU, bu, bv, bw, bx, fV, fW, fX, fY, by, bz, bA, bB int64
	var fZ, f0, f1, f2, f3, bC, A, bD, bE, f4, bF, bG, B, f5, f6, f7 int64
	var f8, f9, ga, bH, gb, gc, gd, ge, gf, bI, bJ, C, gg, gh, bK, gi int64
	var gj, bL, D, gk, gl, gm, gn, gp, bM, E, gq, gr, gs, gt, gu, gv int64
	var gw, F, bN, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bO, bP int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, bQ, bR, bS, bT, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, bU, bV, hb, hc, bW, bX, bY, bZ, b0, hd, b1 float64
	var b2, b3, b4, b5, b6, he, hf, hg, hh, hi, b7, hj, hk, hl, hm, hn float64
	var ho, b8, b9, hp, hq, hr, hs, ht, hu, ca, cb, hv, cc, cd, hw, hx float64
	ce = m.G0
	b = ce - 4896
	m.G0 = b
	if 33030144 <= uint32(b+2832) {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cf-(b+2832)) < 131073 {
		goto g
	}
	Fn8678(m, b+2832)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn10114(m, l1, 1)
	a = m.M
	e = d + G
	g6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = g6
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto E
	}
	Fn10056(m, G)
	a = m.M
E:
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ch != 0 {
		goto F
	}
	Fn9120(m, b+2816, 2)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dE
F:
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aC == 0 {
		goto h
	}
	if aC != 7 {
		goto G
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(g7) == 0 {
		goto h
	}
G:
	dF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dG
	Fn10157(m, b+4880, b+1936, 458240, 4108344)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = N
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aD
	if N != 0 {
		goto i
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.I32_trunc_sat_f64_u(g8) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4607182418800017408
i:
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dI
	Fn10157(m, b+2768, b+1920, 458264, 4108416)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aE
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dJ
	if aE != 0 {
		goto j
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.I32_trunc_sat_f64_u(g9) != 0 {
		goto j
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dL
j:
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dN
	Fn10157(m, b+2736, b+1904, 458296, 4108488)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aF
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dO
	if aF != 0 {
		goto k
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(ha) != 0 {
		goto k
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = t
	Fn6850(m, b+4880, G, b+1888)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if 1 < uint64(aG+-1) {
		goto H
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	bV = float64(0)
	H = base.F64_gt(bU, bV) | base.F64_lt(bU, bV) ^ 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(H)
k:
	T = 0
	hb = *(*float64)(unsafe.Add(a, uint32(l3)))
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dR == 7 {
		goto I
	}
	i = T
J:
	if i == 0 {
		j = T
		goto K
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = cn
K:
	if j == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[76])))
	if int32(uint32(I)>>16) != j {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	U = d + co
	V = I & 65535
	W = V << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = dS
	hc = *(*float64)(unsafe.Add(a, uint32(U+W+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = hc
L:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aH
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dW
	Fn9881(m, b+2352, b+1840, b+1824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(aJ+-1) {
		goto M
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto n
	}
o:
	gY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g1
	Fn10155(m, b+2688, b+64, 454800, 4108704, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bQ = 4691617764987633664
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g2
	Fn9870(m, b+2336, b+48, b+32, b+16)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b))) = g5
	Fn10015(m, b)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	m.G0 = b + 4896
	return
p:
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dz == 0 {
		goto N
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gV
	Fn10004(m, l0, b+1504, b+1488)
	a = m.M
	goto c
q:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = R
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eL
	if 1 < uint64(R+-1) {
		goto O
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto r
	}
b:
	bg = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bh
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bh
	Fn9900(m, b+4880, b+1072, b+1056)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bi
	Fn10157(m, b+4880, b+1040, 434816, 4123536)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bl
	bm = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bm
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = b7
	n = d + af
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(n)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fg
	hj = *(*float64)(unsafe.Add(a, uint32(n)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = hj
	hk = *(*float64)(unsafe.Add(a, uint32(n)+120))
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fh
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = hk
	ag = 0
	hl = *(*float64)(unsafe.Add(a, uint32(l3)))
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fi == 7 {
		goto P
	}
	o = ag
Q:
	if o == 0 {
		p = ag
		goto R
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = cZ
R:
	if p == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[77])))
	if int32(uint32(J)>>16) != p {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	ah = d + c0
	ai = J & 65535
	aj = ai << 3
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	ak = ah + aj + J&65528 + 8
	S = fj
S:
	hm = *(*float64)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = S
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fn
	Fn10157(m, b+4880, b+1008, 435528, 4123680)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = hn
	bn = 4689914621476208640
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bp
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fq
	Fn9870(m, b+2480, b+992, b+976, b+960)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = 2
	al = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[78]))))
	K = al * 12
	q = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79])))
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[80])))
	if uint32(c5) <= uint32(q) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79]))) = q + am
	c6 = *(*int32)(unsafe.Add(a, _consts[81]))
	c7 = 72
	*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(q)>>4)))) = uint8(c7)
	g = q
U:
	an = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = c9 + g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(ao)
	ap = d + ao
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+144)))
	ho = *(*float64)(unsafe.Add(a, uint32(ap)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = ho
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = v
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fr
	Fn9881(m, b+2176, b+944, b+928)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ft
	Fn10112(m, g, 0, b+912)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(br+-1) {
		goto V
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto t
	}
u:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	as = d + df
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(as)+160)))
	hq = *(*float64)(unsafe.Add(a, uint32(as)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bs
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = x
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fH
	Fn9870(m, b+4880, b+816, b+800, b+784)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fJ
W:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fL
	Fn10112(m, g, 1, b+768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(g)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bt
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fQ
	Fn9876(m, b+2400, b+752, b+736, b+720, b+704)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fU
	Fn9870(m, b+4880, b+688, b+672, b+656)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bv
	bw = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bx
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	Fn9876(m, b+4880, b+640, b+624, b+608, b+592)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	Fn10157(m, b+4880, b+576, 435256, 4123824)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(at)
	s = d + at
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(s)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fZ
	hr = *(*float64)(unsafe.Add(a, uint32(s)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = hr
	hs = *(*float64)(unsafe.Add(a, uint32(s)+168))
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(s)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = f0
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = hs
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f2
	Fn10157(m, b+4880, b+560, 214592, 4123896)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = f3
	ht = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = ht
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	au = d + dm
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(au)+160)))
	hu = *(*float64)(unsafe.Add(a, uint32(au)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bC
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = A
	bD = 4686368696476631040
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	Fn9870(m, b+4880, b+544, b+528, b+512)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bG
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	Fn9876(m, b+4880, b+496, b+480, b+464, b+448)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ga
	L = Fn10106(m, 0, 2)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(bH+-1) {
		goto X
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto v
	}
w:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(bK+-1) {
		goto Y
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(az)
	aA = d + az
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+144)))
	hx = *(*float64)(unsafe.Add(a, uint32(aA)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bM
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gq
	Fn9881(m, b+4880, b+288, b+272)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gs
Z:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gu
aa:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gw
	Fn10112(m, L, 0, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+L))) = 1
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(L)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gB
	Fn9876(m, b+2416, b+240, b+224, b+208, b+192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gH
	Fn9870(m, b+4880, b+176, b+160, b+144)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bO = 4691649925702746112
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gJ
	Fn9900(m, b+4880, b+128, b+112)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gL
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dy == 0 {
		goto ab
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gP
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto c
d:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eG
	Fn10157(m, b+4880, b+1456, 268120, 4123176)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	Fn10157(m, b+2672, b+1440, 433736, 4123248)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aZ
	a0 = 4691649101069025280
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aY
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eI
	Fn9870(m, b+4880, b+1424, b+1408, b+1392)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eK
	goto q
z:
	Fn10017(m, 42, 96968)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if base.B2i32(aG == 0) != 0 {
		H = 1
		goto l
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dQ
	cm = Fn10003(m, b+1872)
	a = m.M
	H = base.B2i32(cm == 0)
	goto l
I:
	i = base.I32_trunc_sat_f64_u(hb)
	goto J
m:
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dU
	Fn9162(m, b+4880, b+1856, 97816, 4108632)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto L
n:
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d0
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(aK+-1) {
		goto ac
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) != 1 {
		goto e
	}
A:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ek
	Fn6839(m, b+2640, cv, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if aP == 0 {
		goto z
	}
	if aP != 7 {
		goto ad
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.I32_trunc_sat_f64_u(hd) == 0 {
		goto z
	}
ad:
	el = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = em
	Fn10157(m, b+2720, b+1648, 460032, 4122744)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eq
	Fn10157(m, b+4880, b+1632, 460080, 4122816)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aQ
	er = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = es
	Fn10157(m, b+2688, b+1616, 460096, 4122888)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ew
	Fn10157(m, b+4880, b+1600, 217112, 4122960)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aS
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ey
	Fn9881(m, b+4880, b+1584, b+1568)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aU = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aV
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eA
	Fn6848(m, b+4880, b+1552, b+1536)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(aW+-1) {
		goto ae
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) != 1 {
		goto f
	}
	goto p
M:
	if aJ == 0 {
		goto o
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dY
	cr = Fn10003(m, b+1808)
	a = m.M
	if cr == 0 {
		goto o
	}
	goto n
e:
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d6
	Fn10157(m, b+2704, b+1776, 458400, 4108776)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aM
	aN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aN
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aL
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d7
	Fn9870(m, b+4880, b+1760, b+1744, b+1728)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if O == 0 {
		goto B
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if O != 7 {
		goto af
	}
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto B
	}
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = b0
ag:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ec
	goto A
ac:
	if aK == 0 {
		goto e
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d2
	cs = Fn10003(m, b+1792)
	a = m.M
	if cs != 0 {
		goto A
	}
	goto e
B:
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ea
	goto ag
f:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(aX+-1) {
		goto ah
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto C
	}
	goto d
ae:
	if aW == 0 {
		goto f
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eC
	cD = Fn10003(m, b+1520)
	a = m.M
	if cD != 0 {
		goto p
	}
	goto f
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	goto q
ah:
	if aX == 0 {
		goto d
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eE
	cE = Fn10003(m, b+1472)
	a = m.M
	if cE == 0 {
		goto d
	}
	goto C
D:
	Fn10017(m, 42, 97192)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eP
	Fn10157(m, b+4880, b+1360, 428544, 4123320)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a2
	Fn10157(m, b+4880, b+1344, 268120, 4123392)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a4
	if h == 0 {
		goto D
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	X = base.I32_trunc_sat_f64_u(he)
	if h != 7 {
		goto ai
	}
	if X == 0 {
		goto D
	}
ai:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(Y)
	Z = d + Y
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eS
	hf = *(*float64)(unsafe.Add(a, uint32(Z)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = hf
	aa = 0
	ab = Fn10106(m, aa, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = aa
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(ab)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a5
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = u
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eV
	Fn9870(m, b+4880, b+1328, b+1312, b+1296)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	ac = 2
	Fn9120(m, b+2512, ac)
	a = m.M
	hh = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	f = d + base.I32_trunc_sat_f64_u(hh)
	hi = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = hi
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(eX)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(eW)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = hg
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	if ad != 0 {
		goto aj
	}
	cO = Fn10115(m, 460176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(cO)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a6
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e0
	Fn9394(m, b+4880, b+1280, 2272632, b+1264)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
ak:
	if base.I32_wrap_i64(h) != 72 {
		goto al
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+X)+12))
	if cQ == 0 {
		goto am
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a7
	Fn10157(m, b+2464, b+1184, 111680, 4123464)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a9
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e4
	Fn9870(m, b+2496, b+1168, b+1152, b+1136)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
O:
	if R == 0 {
		goto b
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eN
	cK = Fn10003(m, b+1376)
	a = m.M
	if cK == 0 {
		goto b
	}
	goto r
aj:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ad)
	goto ak
al:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bc
	Fn10157(m, b+2432, b+1248, 111680, 6233568)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = be
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fd
	Fn9870(m, b+4880, b+1232, b+1216, b+1200)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
am:
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	k = Fn10049(m, cT, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e6
	Fn10109(m, k, ae, b+1120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(k)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bb
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e9
	Fn9301(m, b+2496, b+1104, b+1088)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
P:
	o = base.I32_trunc_sat_f64_u(hl)
	goto Q
s:
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fl
	Fn9162(m, b+4880, b+1024, 430896, 4123608)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	ak = b + 4880
	S = fm
	goto S
T:
	c8 = Fn10019(m, am, 72)
	a = m.M
	g = c8
	goto U
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(aq)
	ar = d + aq
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+160)))
	hp = *(*float64)(unsafe.Add(a, uint32(ar)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = hp
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fw
	Fn10157(m, b+2384, b+880, 368, 4123752)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fC
	Fn9870(m, b+4880, b+864, b+848, b+832)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fE
	goto W
V:
	if br == 0 {
		goto u
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fv
	db = Fn10003(m, b+896)
	a = m.M
	if db == 0 {
		goto u
	}
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(av)
	aw = d + av
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+160)))
	hv = *(*float64)(unsafe.Add(a, uint32(aw)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gf
	Fn10157(m, b+4880, b+416, 368, 4123968)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bJ
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	Fn9870(m, b+2448, b+400, b+384, b+368)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aa
X:
	if bH == 0 {
		goto w
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gc
	dp = Fn10003(m, b+432)
	a = m.M
	if dp == 0 {
		goto w
	}
	goto v
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(ax)
	ay = d + ax
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+160)))
	hw = *(*float64)(unsafe.Add(a, uint32(ay)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bL
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gm
	Fn9870(m, b+4880, b+336, b+320, b+304)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gp
	goto Z
Y:
	if bK == 0 {
		goto y
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gj
	ds = Fn10003(m, b+352)
	a = m.M
	if ds == 0 {
		goto y
	}
	goto x
ab:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gR
	goto c
N:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	goto c
}
func Fn7261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cY, b, cZ, c0, aG, c, e, c1, f, S, c2, aH, aI, aJ, c3, c4 int32
	var c5, aK, g, c6, h, T, c7, aL, aM, aN, c8, c9, da, db, aO, i int32
	var dc, j, U, dd, aP, aQ, aR, de, df, aS, k, dg, l, V, dh, aT int32
	var aU, aV, di, dj, aW, n, dk, o, W, dl, aX, aY, aZ, dm, dn, a0 int32
	var p, do, q, X, dp, a1, a2, a3, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, a4, r, dB, s, Y, dC, a5, a6, a7, dD, dE, a8, t int32
	var dF, u, Z, dG, a9, ba, bb, dH, dI, bc, v, dJ, w, aa, dK, bd int32
	var be, bf, dL, dM, dN, dO, dP, dQ, dR, dS, dT, bg, x, dU, y, ab int32
	var dV, bh, bi, bj, dW, dX, bk, z, dY, A, ac, dZ, bl, bm, bn, d0 int32
	var d1, bo, B, d2, C, ad, d3, bp, bq, br, d4, d5, bs, D, d6, E int32
	var ae, d7, bt, bu, bv, d8, d9, ea, bw, F, eb, G, af, ec, bx, by int32
	var bz, ed, ee, ef, eg, eh, ei, ej, ek, el, bA, H, em, I, ag, en int32
	var bB, bC, bD, eo, ep, bE, J, eq, K, ah, er, bF, bG, bH, es, et int32
	var bI, L, eu, N, ai, ev, bJ, bK, bL, ew, ex, bM, O, ey, P, aj int32
	var ez, bN, bO, bP, eA, eB, bQ, Q, eC, R, ak, eD, bR, bS, bT, eE int32
	var eF, eG, eH int32
	var d, eI, eJ, eK, eL, eM, eN, bU, bV, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, al, am, bW, bX, e2, e3, e4, e5, bY int64
	var e6, e7, e8, e9, fa, fb, fc, fd, an, ao, bZ, b0, fe, ff, fg, fh int64
	var fi, fj, fk, fl, ap, aq, b1, b2, fm, fn, fo, fp, fq, fr, b3, b4 int64
	var fs, ft, fu, fv, fw, fx, fy, fz, b5, b6, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, b7, fO, fP, fQ, fR, ar, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, as, at, b8, b9, f1, f2, f3, f4, f5 int64
	var f6, ca, cb, f7, f8, f9, ga, gb, gc, gd, ge, cc, cd, gf, gg, ce int64
	var cf, gh, gi, gj, gk, gl, gm, au, gn, gp, gq, gr, gs, cg, gt, gu int64
	var gv, gw, gx, ch, gy, gz, gA, gB, gC, gD, gE, gF, av, aw, ci, cj int64
	var gG, gH, gI, gJ, gK, gL, ck, cl, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var ax, ay, cm, cn, gU, gV, gW, gX, gY, gZ, g0, g1, co, cp, g2, g3 int64
	var cq, cr, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, az, aA, cs, ct int64
	var he, hf, cu, cv, hg, hh, cw, cx, cy, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, aB, hs, ht, hu, hv, hw, hx, hy, hz, hA, aC, aD, cz int64
	var cA, hB, hC, hD, hE, hF, hG, cB, cC, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, aE, aF, cD, cE, hP, hQ, hR, hS, hT, hU, cF, cG, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, cH, cI, h3, h4, cJ, cK, h5, h6, h7, h8, h9 int64
	var ia, cL int64
	var ib, ic, id, ie, cM, cN, ig, ih, ii, ij, ik, il, im, in, io, cO float64
	var cP, cQ, cR, ip, iq, ir, is, it, iu, cS, cT, iv, cU, cV, iw, ix float64
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, cW, cX, iI, iJ, iK, iL float64
	var iM, iN, iO, iP, iQ, iR float64
	cY = m.G0
	b = cY - 3840
	m.G0 = b
	if 33030144 <= uint32(b+1792) {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cZ-(b+1792)) < 131073 {
		goto i
	}
	Fn8678(m, b+1792)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eJ
	aG = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ib = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto G
	}
	e = aG
H:
	if e == 0 {
		f = aG
		goto I
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = c1
I:
	if f == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[83])))
	if int32(uint32(S)>>16) != f {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aH = c + c2
	aI = S & 65535
	aJ = aI << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eL
	ic = *(*float64)(unsafe.Add(a, uint32(aH+aJ+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ic
J:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bU
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eP
	Fn10157(m, b+1728, b+1504, 127936, 3934248)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eS
	Fn9870(m, b+1680, b+1488, b+1472, b+1456)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eX
	aK = 0
	id = *(*float64)(unsafe.Add(a, uint32(l2)))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eY == 7 {
		goto K
	}
	g = aK
L:
	if g == 0 {
		h = aK
		goto M
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = c6
M:
	if h == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[84])))
	if int32(uint32(T)>>16) != h {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aL = c + c7
	aM = T & 65535
	aN = aM << 3
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eZ
	ie = *(*float64)(unsafe.Add(a, uint32(aL+aN+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ie
N:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = al
	bW = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bW
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = am
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bW
	Fn9870(m, b+1680, b+1424, b+1408, b+1392)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e5
	Fn10157(m, b+1776, b+1376, 111704, 3934392)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(bY+-1) {
		goto O
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto l
	}
b:
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ga
	bc = 0
	it = *(*float64)(unsafe.Add(a, uint32(l2)))
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gb == 7 {
		goto P
	}
	v = bc
Q:
	if v == 0 {
		w = bc
		goto R
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dJ
R:
	if w == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[85])))
	if int32(uint32(aa)>>16) != w {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bd = c + dK
	be = aa & 65535
	bf = be << 3
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gc
	iu = *(*float64)(unsafe.Add(a, uint32(bd+bf+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iu
S:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cc
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gg
	Fn10157(m, b+1680, b+864, 135176, 3935256)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cf
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gj
	Fn9870(m, b+1680, b+848, b+832, b+816)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gm
	Fn10157(m, b+1680, b+800, 158320, 3935328)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = au
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gn
	if 1 < uint64(au+-1) {
		goto T
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto n
	}
e:
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g9
	bw = 0
	iE = *(*float64)(unsafe.Add(a, uint32(l2)))
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ha == 7 {
		goto U
	}
	F = bw
V:
	if F == 0 {
		G = bw
		goto W
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eb
W:
	if G == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[86])))
	if int32(uint32(af)>>16) != G {
		goto o
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bx = c + ec
	by = af & 65535
	bz = by << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hb
	iF = *(*float64)(unsafe.Add(a, uint32(bx+bz+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iF
X:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = az
	cs = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cs
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	Fn9870(m, b+1680, b+448, b+432, b+416)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cu == 0 {
		goto Y
	}
	if cu != 7 {
		goto p
	}
	iG = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(iG) != 0 {
		goto p
	}
Y:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cv
Z:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if cy == 0 {
		goto c
	}
	if cy != 7 {
		goto aa
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.I32_trunc_sat_f64_u(iH) == 0 {
		goto c
	}
aa:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hj
	eg = Fn10129(m, b+384, 103440, 22)
	a = m.M
	if eg != 0 {
		goto d
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hl
	eh = Fn10129(m, b+368, 103408, 22)
	a = m.M
	if eh != 0 {
		goto d
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hn
	ei = Fn10129(m, b+352, 100120, 15)
	a = m.M
	if ei != 0 {
		goto d
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hp
	ej = Fn10129(m, b+336, 103600, 18)
	a = m.M
	if ej == 0 {
		goto c
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hr
	Fn10157(m, b+1680, b+320, 139872, 3935976)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aB
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hs
	if 1 < uint64(aB+-1) {
		goto ab
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto d
	}
c:
	bE = 0
	iK = *(*float64)(unsafe.Add(a, uint32(l2)))
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hD == 7 {
		goto ac
	}
	J = bE
ad:
	if J == 0 {
		K = bE
		goto ae
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eq
ae:
	if K == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[87])))
	if int32(uint32(ah)>>16) != K {
		goto q
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bF = c + er
	bG = ah & 65535
	bH = bG << 3
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hE
	iL = *(*float64)(unsafe.Add(a, uint32(bF+bH+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iL
af:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cB
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hI
	Fn9881(m, b+1680, b+208, b+192)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hK
	bI = 0
	iM = *(*float64)(unsafe.Add(a, uint32(l2)))
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hL == 7 {
		goto ag
	}
	L = bI
ah:
	if L == 0 {
		N = bI
		goto ai
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eu
ai:
	if N == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[88])))
	if int32(uint32(ai)>>16) != N {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bJ = c + ev
	bK = ai & 65535
	bL = bK << 3
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hM
	iN = *(*float64)(unsafe.Add(a, uint32(bJ+bL+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iN
aj:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aE
	cD = 4687716697732284416
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	Fn9870(m, b+1680, b+160, b+144, b+128)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
ak:
	bM = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l2)))
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hR == 7 {
		goto al
	}
	O = bM
am:
	if O == 0 {
		P = bM
		goto an
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = ey
an:
	if P == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[89])))
	if int32(uint32(aj)>>16) != P {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bN = c + ez
	bO = aj & 65535
	bP = bO << 3
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hS
	iP = *(*float64)(unsafe.Add(a, uint32(bN+bP+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iP
ao:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hW
	Fn9881(m, b+1680, b+96, b+80)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hY
	bQ = 0
	iQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hZ == 7 {
		goto ap
	}
	Q = bQ
aq:
	if Q == 0 {
		R = bQ
		goto ar
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = eC
ar:
	if R == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[90])))
	if int32(uint32(ak)>>16) != R {
		goto t
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bR = c + eD
	bS = ak & 65535
	bT = bS << 3
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h0
	iR = *(*float64)(unsafe.Add(a, uint32(bR+bT+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iR
as:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cH
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h4
	Fn10157(m, b+1680, b+48, 127960, 3936408)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cK
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h7
	Fn9870(m, b+1680, b+32, b+16, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eH == 0 {
		goto at
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ia
au:
	m.G0 = b + 3840
	return
a:
	return
G:
	e = base.I32_trunc_sat_f64_u(ib)
	goto H
j:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eN
	Fn9162(m, b+1680, b+1520, 443768, 3934176)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto J
K:
	g = base.I32_trunc_sat_f64_u(id)
	goto L
k:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e1
	Fn9162(m, b+1680, b+1440, 444056, 3934320)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto N
l:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e9
	aO = 0
	ig = *(*float64)(unsafe.Add(a, uint32(l2)))
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fa == 7 {
		goto av
	}
	i = aO
aw:
	if i == 0 {
		j = aO
		goto ax
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = dc
ax:
	if j == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[91])))
	if int32(uint32(U)>>16) != j {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aP = c + dd
	aQ = U & 65535
	aR = aQ << 3
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fb
	ih = *(*float64)(unsafe.Add(a, uint32(aP+aR+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ih
ay:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = an
	bZ = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ao
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bZ
	Fn9870(m, b+1680, b+1328, b+1312, b+1296)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fh
	aS = 0
	ii = *(*float64)(unsafe.Add(a, uint32(l2)))
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fi == 7 {
		goto az
	}
	k = aS
aA:
	if k == 0 {
		l = aS
		goto aB
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dg
aB:
	if l == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[92])))
	if int32(uint32(V)>>16) != l {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aT = c + dh
	aU = V & 65535
	aV = aU << 3
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fj
	ij = *(*float64)(unsafe.Add(a, uint32(aT+aV+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ij
aC:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ap
	b1 = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b1
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aq
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b1
	Fn9870(m, b+1680, b+1264, b+1248, b+1232)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aW = 0
	ik = *(*float64)(unsafe.Add(a, uint32(l2)))
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fo == 7 {
		goto aD
	}
	n = aW
aE:
	if n == 0 {
		o = aW
		goto aF
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dk
aF:
	if o == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[93])))
	if int32(uint32(W)>>16) != o {
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aX = c + dl
	aY = W & 65535
	aZ = aY << 3
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fp
	il = *(*float64)(unsafe.Add(a, uint32(aX+aZ+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = il
aG:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b3
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ft
	Fn9881(m, b+1680, b+1200, b+1184)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fv
	a0 = 0
	im = *(*float64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fw == 7 {
		goto aH
	}
	p = a0
aI:
	if p == 0 {
		q = a0
		goto aJ
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = do
aJ:
	if q == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[94])))
	if int32(uint32(X)>>16) != q {
		goto x
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a1 = c + dp
	a2 = X & 65535
	a3 = a2 << 3
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fx
	in = *(*float64)(unsafe.Add(a, uint32(a1+a3+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = in
aK:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b5
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fB
	Fn10157(m, b+1712, b+1152, 111704, 3934752)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fD
	Fn10157(m, b+1696, b+1136, 127912, 3934824)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fG
	Fn9870(m, b+1680, b+1120, b+1104, b+1088)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fL
	Fn10157(m, b+1760, b+1072, 135176, 3934896)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if dv != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	io = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	dw = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(io))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(dw)
aM:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(b7+-1) {
		goto aN
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		goto f
	}
g:
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fW
	a4 = 0
	ip = *(*float64)(unsafe.Add(a, uint32(l2)))
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fX == 7 {
		goto aO
	}
	r = a4
aP:
	if r == 0 {
		s = a4
		goto aQ
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dB
aQ:
	if s == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[95])))
	if int32(uint32(Y)>>16) != s {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	a5 = c + dC
	a6 = Y & 65535
	a7 = a6 << 3
	fY = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fY
	iq = *(*float64)(unsafe.Add(a, uint32(a5+a7+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iq
aR:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = as
	b8 = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b8
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = at
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b8
	Fn9870(m, b+1680, b+976, b+960, b+944)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a8 = 0
	ir = *(*float64)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f3 == 7 {
		goto aS
	}
	t = a8
aT:
	if t == 0 {
		u = a8
		goto aU
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dF
aU:
	if u == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[96])))
	if int32(uint32(Z)>>16) != u {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	a9 = c + dG
	ba = Z & 65535
	bb = ba << 3
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f4
	is = *(*float64)(unsafe.Add(a, uint32(a9+bb+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = is
aV:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ca
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f8
	Fn9881(m, b+1680, b+912, b+896)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
O:
	if bY == 0 {
		goto b
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e7
	db = Fn10003(m, b+1360)
	a = m.M
	if db == 0 {
		goto b
	}
	goto l
av:
	i = base.I32_trunc_sat_f64_u(ig)
	goto aw
u:
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fd
	Fn9162(m, b+1680, b+1344, 444072, 3934464)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ay
az:
	k = base.I32_trunc_sat_f64_u(ii)
	goto aA
v:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fl
	Fn9162(m, b+1680, b+1280, 444056, 3934536)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aC
aD:
	n = base.I32_trunc_sat_f64_u(ik)
	goto aE
w:
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fr
	Fn9162(m, b+1680, b+1216, 444040, 3934608)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aG
aH:
	p = base.I32_trunc_sat_f64_u(im)
	goto aI
x:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fz
	Fn9162(m, b+1680, b+1168, 443768, 3934680)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aK
aL:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fN
	Fn9872(m, b+1744, b+1056)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aM
f:
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fR
	Fn10157(m, b+1680, b+1024, 158320, 3934968)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ar
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fS
	if 1 < uint64(ar+-1) {
		goto aW
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto g
	}
	goto b
aN:
	if b7 == 0 {
		goto f
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fP
	dy = Fn10003(m, b+1040)
	a = m.M
	if dy != 0 {
		goto g
	}
	goto f
aW:
	if ar == 0 {
		goto b
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fU
	dA = Fn10003(m, b+1008)
	a = m.M
	if dA == 0 {
		goto b
	}
	goto g
aO:
	r = base.I32_trunc_sat_f64_u(ip)
	goto aP
y:
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f0
	Fn9162(m, b+1680, b+992, 444056, 3935040)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aR
aS:
	t = base.I32_trunc_sat_f64_u(ir)
	goto aT
z:
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f6
	Fn9162(m, b+1680, b+928, 444040, 3935112)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aV
P:
	v = base.I32_trunc_sat_f64_u(it)
	goto Q
m:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ge
	Fn9162(m, b+1680, b+880, 444120, 3935184)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto S
n:
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gs
	Fn10157(m, b+1680, b+768, 135176, 3935400)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cg
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gt
	if base.I32_wrap_i64(cg) != 72 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	iv = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	dR = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iv))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(dR)
aY:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(ch+-1) {
		goto aZ
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto A
	}
h:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gP
	bo = 0
	iA = *(*float64)(unsafe.Add(a, uint32(l2)))
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gQ == 7 {
		goto a0
	}
	B = bo
a1:
	if B == 0 {
		C = bo
		goto a2
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = d2
a2:
	if C == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[97])))
	if int32(uint32(ad)>>16) != C {
		goto B
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bp = c + d3
	bq = ad & 65535
	br = bq << 3
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gR
	iB = *(*float64)(unsafe.Add(a, uint32(bp+br+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iB
a3:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ax
	cm = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cm
	Fn9870(m, b+1680, b+592, b+576, b+560)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gX
	bs = 0
	iC = *(*float64)(unsafe.Add(a, uint32(l2)))
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gY == 7 {
		goto a4
	}
	D = bs
a5:
	if D == 0 {
		E = bs
		goto a6
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = d6
a6:
	if E == 0 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[98])))
	if int32(uint32(ae)>>16) != E {
		goto C
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bt = c + d7
	bu = ae & 65535
	bv = bu << 3
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gZ
	iD = *(*float64)(unsafe.Add(a, uint32(bt+bv+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iD
a7:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = co
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g3
	Fn10157(m, b+1680, b+528, 158320, 3935760)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cr
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g6
	Fn9870(m, b+1680, b+512, b+496, b+480)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto e
T:
	if au == 0 {
		goto e
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gq
	dP = Fn10003(m, b+784)
	a = m.M
	if dP == 0 {
		goto e
	}
	goto n
aX:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gv
	Fn9872(m, b+1680, b+752)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gx
	goto aY
A:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gB
	bg = 0
	iw = *(*float64)(unsafe.Add(a, uint32(l2)))
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gC == 7 {
		goto a8
	}
	x = bg
a9:
	if x == 0 {
		y = bg
		goto ba
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dU
ba:
	if y == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[99])))
	if int32(uint32(ab)>>16) != y {
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bh = c + dV
	bi = ab & 65535
	bj = bi << 3
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gD
	ix = *(*float64)(unsafe.Add(a, uint32(bh+bj+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ix
bb:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = av
	ci = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ci
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aw
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ci
	Fn9870(m, b+1680, b+704, b+688, b+672)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bk = 0
	iy = *(*float64)(unsafe.Add(a, uint32(l2)))
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gI == 7 {
		goto bc
	}
	z = bk
bd:
	if z == 0 {
		A = bk
		goto be
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dY
be:
	if A == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[100])))
	if int32(uint32(ac)>>16) != A {
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bl = c + dZ
	bm = ac & 65535
	bn = bm << 3
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gJ
	iz = *(*float64)(unsafe.Add(a, uint32(bl+bn+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iz
bf:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ck
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gN
	Fn9881(m, b+1680, b+640, b+624)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto h
aZ:
	if ch == 0 {
		goto h
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gz
	dT = Fn10003(m, b+736)
	a = m.M
	if dT == 0 {
		goto h
	}
	goto A
a8:
	x = base.I32_trunc_sat_f64_u(iw)
	goto a9
D:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gF
	Fn9162(m, b+1680, b+720, 444056, 3935472)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto bb
bc:
	z = base.I32_trunc_sat_f64_u(iy)
	goto bd
E:
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gL
	Fn9162(m, b+1680, b+656, 444040, 3935544)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto bf
a0:
	B = base.I32_trunc_sat_f64_u(iA)
	goto a1
B:
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gT
	Fn9162(m, b+1680, b+608, 241168, 3935616)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto a3
a4:
	D = base.I32_trunc_sat_f64_u(iC)
	goto a5
C:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g1
	Fn9162(m, b+1680, b+544, 443768, 3935688)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto a7
U:
	F = base.I32_trunc_sat_f64_u(iE)
	goto V
o:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hd
	Fn9162(m, b+1680, b+464, 444056, 3935832)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto X
p:
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hh
	Fn10157(m, b+1680, b+400, 97528, 3935904)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cw
	goto Z
d:
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hw
	bA = 0
	iI = *(*float64)(unsafe.Add(a, uint32(l2)))
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hx == 7 {
		goto bg
	}
	H = bA
bh:
	if H == 0 {
		I = bA
		goto bi
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = em
bi:
	if I == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[101])))
	if int32(uint32(ag)>>16) != I {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bB = c + en
	bC = ag & 65535
	bD = bC << 3
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hy
	iJ = *(*float64)(unsafe.Add(a, uint32(bB+bD+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iJ
bj:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aC
	cz = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cz
	Fn9870(m, b+1680, b+272, b+256, b+240)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto ak
ab:
	if aB == 0 {
		goto c
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hu
	el = Fn10003(m, b+304)
	a = m.M
	if el == 0 {
		goto c
	}
	goto d
bg:
	H = base.I32_trunc_sat_f64_u(iI)
	goto bh
F:
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hA
	Fn9162(m, b+1680, b+288, 444056, 3936048)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto bj
ac:
	J = base.I32_trunc_sat_f64_u(iK)
	goto ad
q:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hG
	Fn9162(m, b+1680, b+224, 444040, 3936120)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto af
ag:
	L = base.I32_trunc_sat_f64_u(iM)
	goto ah
r:
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hO
	Fn9162(m, b+1680, b+176, 241168, 3936192)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto aj
al:
	O = base.I32_trunc_sat_f64_u(iO)
	goto am
s:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hU
	Fn9162(m, b+1680, b+112, 444040, 3936264)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto ao
ap:
	Q = base.I32_trunc_sat_f64_u(iQ)
	goto aq
t:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h2
	Fn9162(m, b+1680, b+64, 443768, 3936336)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto as
at:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
	goto au
}
func Fn8196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, bt, b, ax, S, s, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ay, bu, bv, bw, bx, az, g, h, e, i, f, j int32
	var k, l, n, d, o, p, q, r, ah, u, aA, by, bz, bA, bB, bC int32
	var aB, aC, bD, bE, aD, ai, aj, G, aE, bF, bG, aF, bH, aG, bI, aH int32
	var aI, H, bJ, ak, B, F, aJ, al, bK, bL, bM, aK, bN, bO, bP, bQ int32
	var v, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, am, C, J, aL, an int32
	var b1, b2, b3, aM, b4, b5, b6, b7, b8, b9, aN, ca, cb, I, K, cc int32
	var z, aO, cd, ce, cf, cg, ch, ci, cj, L, N, ck, cl, cm, cn, aP int32
	var aQ, ao, aR, aS, co, ap, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var aq, aT, c, cI, aU, aV, cJ, cK, aW, cL, ar, aX, aY, cM, cN, O float64
	var aZ, cO, cP, cQ, cR, a0, a1, P, cS, a2, Q, cT, a3, cU float64
	var as, x, cV, a4, A, cW, cX, a5, a6, cY, cZ, c0, c1, a7, y, D int64
	var c2, at, c3, c4, c5, au, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, a8, do, dp, dq, dr, ds, dt, du int64
	var dv, a9, ba, bb, bc, dw, dx, dy, dz, dA, bd, be, dB, dC, dD, dE int64
	var dF, dG, dH, R, dI, dJ, E, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, bf, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, bg, bh int64
	var bi, bj, em, av, en, eo, bk, bl, bm, bn, ep, aw, bo, bp, eq, er int64
	var es, et, bq, br, eu, bs, ev, t, ew, ex, ey, ez, eA, eB, eC int64
	_, _, _, _, _, _, _, _ = bC, bE, bF, bJ, bZ, b7, b9, cG
	w = 0
	bt = m.G0
	b = bt - 3296
	m.G0 = b
	ax = -1
	S = w
	s = w
	aq = float64(0)
	T = w
	U = w
	V = w
	W = w
	X = w
	Y = w
	Z = w
	aa = w
	ab = w
	ac = w
	ad = w
	ae = w
	af = w
	ag = w
	as = 0
	ay = w
G:
	if ax == 1 {
		goto H
	}
	if 33030144 <= uint32(b+1120) {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bu-(b+1120)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = ag
	Fn8678(m, b+1120)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		t = as
		goto a
	}
h:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = x
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	az = bw
	aT = float64(0)
	g = b + 888
	h = b + 3216
	e = b + 1080
	i = b + 856
	f = b + 1096
	j = b + 952
	k = b + 936
	l = b + 968
	n = b + 1112
	d = bx
	o = b + 3184
	p = b + 3200
	q = b + 984
	r = l2 + 8
	a4 = cV
I:
	ah = az
	u = S
	c = aT
	A = a4
	aA = ay
i:
	switch ah {
	case 0:
		goto J
	default:
	}
	if aA != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(r)))
	y = a7 & 4294967295
	H = base.I32_wrap_i64(a7)
	bJ = base.B2i32(H != 72)
	if H != 72 {
		goto L
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	B = base.I32_trunc_sat_f64_u(c)
	F = u
M:
	if 2147483646 < uint32(B) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(B)) != 0 {
		goto k
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = base.I32_trunc_sat_f64_u(cJ)
	al = d + aJ
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bK) <= uint32(B) {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(bL) <= uint32(B) {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	D = *(*int64)(unsafe.Add(a, uint32(d+bM+B<<3)))
	if D == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(D) {
		goto N
	}
	ar = base.F64_reinterpret_i64(D)
	au = 1
l:
	*(*int64)(unsafe.Add(a, uint32(f))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ar
	v = F
e:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR != 9 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dn
	Fn8778(m, b+880, b+296)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(g)))
	if 1 < uint64(a8+-1) {
		goto P
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dt
	Fn8800(m, b+864, b+200, b+184)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		t = y
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dv
Q:
	dA = *(*int64)(unsafe.Add(a, uint32(e)))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	O = cM
	R = dA
R:
	*(*float64)(unsafe.Add(a, uint32(b)+3208)) = O
	*(*int64)(unsafe.Add(a, uint32(h))) = R
	if 1 < uint64(R+-1) {
		goto S
	}
	aZ = float64(0)
	if base.F64_gt(O, aZ)|base.F64_lt(O, aZ) == 1 {
		goto o
	}
p:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = b0 + -1
	ah = 0
	u = v
	c = base.F64_add(c, float64(1))
	A = y
	goto i
q:
	m.G0 = b + 3296
	return
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto q
c:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = cH + -1
	goto q
s:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eA
	goto c
T:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ey
	goto s
a:
	cn = int32(m.ExcTag)
	ew = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cn == 0 {
		goto U
	}
	m.ExcPending = 1
V:
	return
H:
	az = 1
	aT = aq
	g = T
	h = U
	e = V
	i = W
	f = X
	j = Y
	k = Z
	l = aa
	n = ab
	d = ac
	o = ad
	p = ae
	q = af
	r = ag
	a4 = as
	goto I
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = br
	eu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eu
	if base.I32_wrap_i64(br) != 0 {
		goto s
	}
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	ev = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ev
	Fn9424(m, b+816, b+56, C)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		t = y
		goto a
	}
	goto T
f:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bq
	goto d
t:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	Fn9120(m, b+752, 2)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ef
	Fn10157(m, b+1024, b+616, 376, 4535808)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		t = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ej
	Fn9306(m, b+736, b+600, b+584)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		t = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = el
	L = b + 568
	bg = *(*int64)(unsafe.Add(a, uint32(L)+8))
	bh = bg + -1
	if 3 < uint64(bh) {
		goto u
	}
	switch base.I32_wrap_i64(bh) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto X
	}
	bi = *(*int64)(unsafe.Add(a, uint32(L)))
	if 18444492273895866367 < uint64(bi) {
		goto Y
	}
	bj = bi
Z:
	av = bj
v:
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	en = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eo
	N = b + 552
	bk = *(*int64)(unsafe.Add(a, uint32(N)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto w
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto aa
	}
	bm = *(*int64)(unsafe.Add(a, uint32(N)))
	if 18444492273895866367 < uint64(bm) {
		goto ab
	}
	bn = bm
ac:
	aw = bn
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	Fn9895(m, b+720, b+536, b+520, b+504, 2, b+704)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		t = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	es = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = et
	Fn10015(m, b+488)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		t = A
		goto a
	}
	goto t
J:
	if base.I32_wrap_i64(A) != 72 {
		goto ad
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cI))))
	aV = base.F64_convert_i32_u(by)
ae:
	if base.F64_lt(c, aV) == 0 {
		goto r
	}
af:
	bC = 0
	aB = *(*int32)(unsafe.Add(a, _consts[102]))
	aC = aB + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = aC
	bD = *(*int32)(unsafe.Add(a, _consts[103]))
	if aB < bD {
		aG = aC
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	bE = 0
	aD = *(*int32)(unsafe.Add(a, _consts[102]))
	ai = *(*int32)(unsafe.Add(a, _consts[103]))
	if aD <= ai {
		aE = ai
		goto ag
	}
	aj = ai
ah:
	if aj != 0 {
		goto ai
	}
	G = 8
aj:
	if G < aD {
		aj = G
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = G
	aE = G
ag:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[104]))
	aF = Fn8674(m, bG, aE*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = aF
	if aF != 0 {
		goto ak
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	bA = Fn10149(m, b+24, b+8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		t = A
		goto a
	}
	if bA != -1 {
		goto r
	}
	goto af
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	Fn9872(m, b+976, b+40)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		t = A
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(q)))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = aU
	*(*int64)(unsafe.Add(a, uint32(p))) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+3176)) = c
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = a6
	if a5 != a6 {
		goto al
	}
	aV = aU
	goto ae
y:
	bI = *(*int32)(unsafe.Add(a, _consts[104]))
	aH = bI + aG*164 + -164
	aI = b + 700
	if aI == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	ah = 1
	aA = 0
	goto i
ak:
	bH = *(*int32)(unsafe.Add(a, _consts[102]))
	aG = bH
	goto y
ai:
	G = aj << 1
	goto aj
am:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto W
K:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = b8 + -1
	b9 = 8
	dW = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dW
	dX = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dX
	aN = d + l1
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+192)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dY
	cP = *(*float64)(unsafe.Add(a, uint32(aN)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dZ = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dZ
	d0 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d0
	Fn10157(m, b+784, b+680, 392, 4535664)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		t = A
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(e))) = d1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d3
	Fn10157(m, b+1056, b+664, 97064, 4535736)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		t = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d5
	I = b + 768
	K = b + 648
	cc = m.G0
	z = cc - 48
	m.G0 = z
	aO = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aO == 6 {
		goto an
	}
	if aO != 33 {
		goto ao
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = d7
	Fn8721(m, z+32, z+16)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z))) = d9
	Fn8779(m, I, z)
	a = m.M
A:
	m.G0 = z + 48
	bf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(bf+-1) {
		goto ap
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto g
	}
	goto z
L:
	if H&-129 != 67 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dd
	Fn9060(m, b+912, b+440, b+424)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		t = y
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = df
	v = u
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	if base.F64_gt(c, float64(0)) != 0 {
		goto ar
	}
	ak = 0
as:
	B = ak
	F = ak
	goto M
ar:
	ak = -1
	goto as
k:
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c9
	Fn9878(m, b+1088, b+408, b+392)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		t = y
		goto a
	}
	v = F
	goto e
b:
	*(*int64)(unsafe.Add(a, uint32(k))) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	Fn9424(m, b+944, b+376, B)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		t = y
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(j)))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ar = cL
	au = c5
	goto l
N:
	if D&4398046511104 == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	aK = b + 960
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
	c2 = *(*int64)(unsafe.Add(a, uint32(l)))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aW = cK
	at = c2
au:
	if base.I32_wrap_i64(at) != 0 {
		ar = aW
		au = at
		goto l
	}
	goto b
at:
	aW = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	at = int64(uint64(D)>>43) & 255
	goto au
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dj
	Fn9878(m, b+896, b+472, b+456)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		t = y
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dl
	v = u
	goto e
O:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	Fn10157(m, b+992, b+360, 97168, 6258624)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		t = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dG
	Fn9870(m, b+848, b+344, b+328, b+312)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		t = y
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(i)))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	O = cN
	R = dH
	goto R
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	Fn10157(m, b+1040, b+264, 97168, 4535592)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		t = y
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dz
	Fn9870(m, b+1072, b+248, b+232, b+216)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		t = y
		goto a
	}
	goto Q
P:
	if a8 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	do = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dp
	bS = Fn10003(m, b+280)
	a = m.M
	if bS != 0 {
		goto m
	}
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c
	if H != 72 {
		goto av
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto B
	}
	C = base.I32_trunc_sat_f64_u(c)
	J = s
aw:
	if 2147483646 < uint32(C) {
		goto C
	}
	if base.F64_ne(c, base.F64_convert_i32_u(C)) != 0 {
		goto C
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = base.I32_trunc_sat_f64_u(cO)
	an = d + aL
	b1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(b1) <= uint32(C) {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(b2) <= uint32(C) {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	E = *(*int64)(unsafe.Add(a, uint32(d+b3+C<<3)))
	if E == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(E) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = E
	goto d
S:
	if R == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dJ
	bY = Fn10003(m, b+168)
	a = m.M
	if bY != 0 {
		goto o
	}
	goto p
av:
	if H&-129 != 67 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	Fn9060(m, b+1056, b+120, b+104)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		t = y
		goto a
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	if base.F64_gt(c, float64(0)) != 0 {
		goto az
	}
	am = 0
aA:
	C = am
	J = am
	goto aw
az:
	am = -1
	goto aA
C:
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	Fn9878(m, b+1056, b+88, b+72)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		t = y
		goto a
	}
	goto c
ax:
	if E&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+3224)) = J
		*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
		aM = b + 832
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto d
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dV
	Fn9878(m, b+1056, b+152, b+136)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		t = y
		goto a
	}
	goto c
an:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = *(*float64)(unsafe.Add(a, uint32(K)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+base.I32_trunc_sat_f64_u(cR))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[107]))))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(int32(uint32(cf)>>4) & 1)
	goto A
ao:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	Fn10017(m, 42, 243456)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		t = A
		goto a
	}
	goto t
ap:
	if bf == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3280)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3284)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3292)) = r
	ea = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eb
	cg = Fn10003(m, b+632)
	a = m.M
	if cg != 0 {
		goto z
	}
	goto g
D:
	av = bg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(a2)) | -2251799813685248
	goto v
u:
	cS = *(*float64)(unsafe.Add(a, uint32(L)))
	a2 = cS
	goto D
X:
	P = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_ge(P, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		a2 = P
		goto D
	}
aB:
	em = Fn9997(m, P)
	a = m.M
	av = em
	goto v
Y:
	bj = 9221120237041090560
	goto Z
E:
	aw = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(a3)) | -2251799813685248
	goto x
w:
	cT = *(*float64)(unsafe.Add(a, uint32(N)))
	a3 = cT
	goto E
aa:
	Q = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_ge(Q, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		a3 = Q
		goto E
	}
aC:
	ep = Fn9997(m, Q)
	a = m.M
	aw = ep
	goto x
ab:
	bn = 9221120237041090560
	goto ac
U:
	aP = int32(ew)
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = b + 700
	aS = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if aS == 0 {
		goto F
	}
	if aR == 0 {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(ao)))
	if co == aR {
		goto aD
	}
	ap = 0
aE:
	if ap != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(b)+3292))
		cq = *(*int32)(unsafe.Add(a, uint32(b)+3288))
		cr = *(*int32)(unsafe.Add(a, uint32(b)+3284))
		cs = *(*int32)(unsafe.Add(a, uint32(b)+3280))
		ct = *(*int32)(unsafe.Add(a, uint32(b)+3276))
		cu = *(*int32)(unsafe.Add(a, uint32(b)+3272))
		cv = *(*int32)(unsafe.Add(a, uint32(b)+3268))
		cw = *(*int32)(unsafe.Add(a, uint32(b)+3264))
		cx = *(*int32)(unsafe.Add(a, uint32(b)+3260))
		cy = *(*int32)(unsafe.Add(a, uint32(b)+3256))
		cz = *(*int32)(unsafe.Add(a, uint32(b)+3252))
		cA = *(*int32)(unsafe.Add(a, uint32(b)+3248))
		cB = *(*int32)(unsafe.Add(a, uint32(b)+3244))
		cC = *(*int32)(unsafe.Add(a, uint32(b)+3240))
		cU = *(*float64)(unsafe.Add(a, uint32(b)+3232))
		cD = *(*int32)(unsafe.Add(a, uint32(b)+3228))
		cE = *(*int32)(unsafe.Add(a, uint32(b)+3224))
		ax = ap
		S = cD
		s = cE
		aq = cU
		T = cC
		U = cB
		V = cA
		W = cz
		X = cy
		Y = cx
		Z = cw
		aa = cv
		ab = cu
		ac = ct
		ad = cs
		ae = cr
		af = cq
		ag = cp
		as = t
		ay = aQ
		goto G
	}
	Fn66(m, ao, aQ)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ap = aS
	goto aE
}
func Fn9305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aN, K, bM, bN, fH, fI, L, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, bO, fU, fV, ac, fW, fX, fY, bP, fZ, f0, f1, f2, bQ int64
	var s, bR, f3, f4, f5, f6, f7, bS, f8, f9, ga, aO, gb, gc, gd, ge int64
	var bT, bU, gf, gg, gh, gi, bV, bW, bX, bY, gj, gk, bZ, b0, b1, b2 int64
	var gl, gm, b3, b4, b5, b6, gn, gp, gq, gr, gs, gt, b7, b8, gu, gv int64
	var b9, gw, gx, aP, gy, ca, cb, cc, gz, gA, cd, ce, gB, gC, cf, gD int64
	var gE, cg, ch, ci, cj, ck, cl, gF, gG, gH, cm, cn, co, cp, gI, gJ int64
	var cq, cr, cs, gK, gL, gM, ct, cu, cv, cw, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, gY, o, gZ, cx, g0, g1, g2, g3, cy, cz, g4 int64
	var g5, cA, g6, g7, g8, cB, cC, t, cD, g9, ha, cE, hb, hc, hd, cF int64
	var cG, he, hf, hg, hh, cH, cI, cJ, cK, hi, hj, cL, cM, cN, cO, hk int64
	var hl, cP, cQ, cR, cS, hm, hn, ho, hp, cT, hq, hr, aQ, hs, ht, hu int64
	var hv, hw, aR, hx, hy, hz, N, cU, hA, hB, cV, hC, hD, ad, cW, cX int64
	var hE, hF, hG, cY, cZ, c0, hH, hI, hJ, c1, c2, c3, hK, hL, hM, c4 int64
	var c5, c6, hN, hO, hP, hQ, hR int64
	var hS, b, u, hT, c7, hU, e, hV, hW, hX, hY, ae, x, hZ, af, ag int32
	var c8, c9, da, O, aS, db, dc, aT, aU, dd, de, df, h0, aV, aW, dg int32
	var dh, di, P, h1, dj, y, l, dk, aX, h2, h3, h4, h5, dl, ah, dm int32
	var dn, h6, do, ai, h7, aj, ak, dp, Q, dq, dr, R, aY, h8, aZ, a0 int32
	var h9, ds, dt, ia, ib, ic, id, ie, ig, ih, al, ii, ij, ik, il, im int32
	var in, a1, du, a2, io, ip, iq, ir, is, it, a3, a4, dv, dw, dx, iu int32
	var iv, iw, ix, iy, f, iz, iA, dy, dz, a5, dA, z, am, a6, dB, dC int32
	var dD, dE, a7, dF, S, a8, dG, dH, dI, dJ, an, a9, T, dK, dL, dM int32
	var ba, bb, dN, dO, dP, dQ, dR, bc, ao, dS, dT, iB, dU, ap, bd, iC int32
	var dV, be, dW, dX, U, dY, dZ, p, d0, g, A, aq, iD, bf, V, d1 int32
	var d2, d3, d4, ar, d5, iE, iF, d6, d7, W, bg, iG, d8, iH, d9, ea int32
	var iI, eb, as, iJ, bh, bi, at, ec, ed, iK, au, bj, av, iL, ee, X int32
	var ef, eg, iM, eh, ei, iN, ej, bk, iO, iP, ek, bl, el, em, Y, en int32
	var iQ, iR, bm, bn, bo, iS, eo, iT, B, iU, ep, eq, er, iV, iW, iX int32
	var aw, bp, iY, iZ, es, et, eu, ev, ew, ex, C, i0, bq, br, i1, ey int32
	var D, bs, ez, eA, ax, ay, bt, i2, eB, az, bu, E, i3, i4, i5, i6 int32
	var i7, Z, eC, aA, bv, i8, eD, eE, eF, eG, i9, bw, eH, eI, eJ, eK int32
	var eL, eM, eN, ja, eO, eP, eQ, bx, jb, aB, eR, jc, eS, eT, jd, eU int32
	var n, eV, eW, by, aC, F, je, jf, jg, jh, bz, bA, eX, eY, eZ, e0 int32
	var G, ji, jj, jk, e1, jl, jm, jn, jo, jp, jq, h, jr, e2, bB, e3 int32
	var js, e4, i, e5, aD, jt, bC, bD, e6, e7, e8, e9, ju, jv, fa, fb int32
	var jw, fc, jx, jy, fd, fe, jz, ff, fg, jA, fh, fi, jB, bE, j, fj int32
	var bF, jC, bG, jD, aE, fk, aF, fl, jE, fm, fn, bH, aG, jF, jG, jH int32
	var aH, jI, bI, fo, jJ, jK, jL, jM, fp, fq, jN, fr, fs, jO, jP, jQ int32
	var ft, jR, jS, fu, fv, jT, jU, jV, fw, jW int32
	var jX, aI, jY, aJ, d, jZ, v, aK, H, k, j0, fx, aL, j1, aM, q float64
	var bJ, I, fy, fz, fA, fB, fC, j2, fD, aa, j3, fE, r, j4, ab, J float64
	var w, bK, j5, fF, j6, fG, j7, j8, j9, bL float64
	_, _ = im, jq
	c = 0
	hS = m.G0
	b = hS - 2032
	m.G0 = b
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
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == c {
		goto s
	}
	jX = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(jX)
	if aN != 7 {
		goto Z
	}
	if u == 0 {
		goto s
	}
Z:
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(K) != 7 {
		aJ = aI
		L = K
		goto t
	}
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		aJ = aI
		L = K
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = K
	bM = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bN
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fH
	Fn9293(m, b+1984, b+1424, b+1408)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	aJ = jY
	L = fI
t:
	c7 = base.I32_wrap_i64(L)
	if c7 != 5 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aJ
u:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fO
	e = base.I32_wrap_i64(aN)
	if e != 33 {
		goto ab
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fS
	Fn8789(m, l0, b+16, b)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
d:
	m.G0 = b + 2032
	return
e:
	gR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gS
	Fn9295(m, b+2016, b+992)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l1))) = gU
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if iA != 7 {
		w = float64(0)
		goto ac
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gY
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if dz == 5 {
		p = dy
		goto v
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	a5 = base.I32_trunc_sat_f64_u(j3)
	dA = 2147483647
	if uint32(a5) < uint32(dA) {
		goto ad
	}
	z = dA
ae:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, uint32(am+a5)))
	if dz != 67 {
		goto af
	}
	dB = 1
	dC = a6 << (uint(dB) % 32)
	if dB <= dC {
		goto ag
	}
	U = 374761393
m:
	dY = (int32(uint32(U)>>15) ^ U) * -2048144777
	dZ = (int32(uint32(dY)>>13) ^ dY) * -1028477379
	p = int32(uint32(dZ)>>16) ^ dZ
v:
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	d0 = base.I32_trunc_sat_f64_u(fE)
	if d0 == 0 {
		n = dy
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	r = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	A = g + d0
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if aq != 0 {
		goto ah
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gZ
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = fE
	iD = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = iD * 20
	V = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = bf + V
	if base.I32_wrap_i64(o) != 5 {
		goto ai
	}
	if bf < 1 {
		goto b
	}
	d2 = base.I32_trunc_sat_f64_u(r)
	d3 = 2147483647
	if uint32(d2) < uint32(d3) {
		goto aj
	}
	d4 = d3
ak:
	ar = V
al:
	d5 = g + ar
	iE = *(*int32)(unsafe.Add(a, uint32(d5+4)))
	if iE != d4 {
		goto am
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(d5+18))))
	if iF&255 == 5 {
		B = ar
		goto f
	}
am:
	d6 = ar + 20
	if d6 < d1 {
		ar = d6
		goto al
	}
b:
	n = 0
c:
	w = base.F64_convert_i32_s(n)
ac:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto w
	}
	by = base.I32_trunc_sat_f64_s(w)
an:
	if by != 0 {
		goto ao
	}
	if f == -1 {
		goto ap
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aC + base.I32_trunc_sat_f64_u(aa)
	je = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(je) <= uint32(f) {
		goto x
	}
	jf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(jf) <= uint32(f) {
		goto x
	}
	jg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g8 = *(*int64)(unsafe.Add(a, uint32(aC+jg+f<<3)))
	if g8 != 0 {
		goto aq
	}
x:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	goto d
y:
	aa = fA
	f = -1
	goto e
s:
	Fn10017(m, 42, 4224)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = aJ
	if c7&-129 == 67 {
		fJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
		*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fJ
		fK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
		*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fK
		goto u
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fM
	Fn9072(m, b+2000, b+1392)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto u
ab:
	if 11 < uint32(e+-80) {
		goto ar
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if fT&4294967167 == 67 {
		goto as
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bO
at:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ac
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fW
	if base.I32_wrap_i64(ac) != 1 {
		goto au
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ac
	if ac == 1 {
		v = d
		goto av
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fY
	Fn9067(m, b+2016, b+336)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	v = jZ
av:
	if base.F64_gt(v, float64(0)) == 0 {
		goto z
	}
	if base.F64_le(v, float64(2.147483647e+09)) == 0 {
		goto z
	}
	if base.F64_eq(v, base.F64_trunc(v)) != 0 {
		goto aw
	}
z:
	if base.F64_ne(base.F64_sub(v, base.F64_trunc(v)), float64(0)) != 0 {
		goto A
	}
aw:
	aK = float64(0)
	hY = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ae + u
	hZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	af = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+(hZ-af)+-4)))
	if ag < hY {
		k = aK
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if -1 < c8 {
		aU = c8
		goto B
	}
	if 83 <= uint32(e) {
		goto ax
	}
	O = 1
n:
	aS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if -1 < aS {
		goto ay
	}
	if ag < af {
		k = aK
		goto i
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ag-af), base.F64_convert_i32_u(O)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aT = base.I32_trunc_sat_f64_s(H)
az:
	if aT < 0 {
		k = aK
		goto i
	}
	aU = aT
B:
	k = base.F64_convert_i32_u(aU)
i:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto D
	}
	df = base.I32_trunc_sat_f64_s(k)
aA:
	if base.F64_ge(d, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(d, base.F64_convert_i32_s(df)) != 0 {
		goto aB
	}
A:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto d
E:
	if e == 36 {
		goto F
	}
	if e == 195 {
		goto F
	}
	if e != 67 {
		goto y
	}
F:
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*int32)(unsafe.Add(a, uint32(a1+u)))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aP
	a2 = Fn9209(m, b+1296)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if a2 == -1 {
		goto aC
	}
	if a2 < du {
		goto aD
	}
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ca
j:
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1880)))
	if ci != 0 {
		goto aE
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.I32_trunc_sat_f64_u(j2) == 0 {
		goto y
	}
aE:
	it = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	a3 = Fn10049(m, it, 7)
	a = m.M
	a4 = a1 + a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 281474976841728
	dv = a3 + 16
	dw = 2147483647
	if uint32(dv) < uint32(dw) {
		goto aF
	}
	dx = dw
aG:
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dx
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(a3)
	cj = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cj
	ck = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cl
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cj
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gH
	Fn9183(m, b+2016, b+1184, b+1168, b+1152, 344506837)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	cm = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cn
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = co
	cp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cp
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gJ
	Fn9183(m, b+2016, b+1136, b+1120, b+1104, 1217607948)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if ci != 1 {
		goto aH
	}
	fD = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = fD
	cq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cq
	cr = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cq
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gM
	Fn9183(m, b+2016, b+1088, b+1072, b+1056, -2091850227)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ct = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cu
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cv
	cw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cw
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gO
	Fn9183(m, b+2016, b+1040, b+1024, b+1008, 378559351)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gQ
	goto d
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 72
	fz = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = fz
	fA = fz
	goto E
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 72
	I = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = I
	if e != 72 {
		fA = I
		goto E
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gt
	al = Fn9209(m, b+1376)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if base.I32_wrap_i64(b7) != 195 {
		aa = I
		f = al
		goto e
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fy
	ij = *(*int32)(unsafe.Add(a, _consts[0]))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+base.I32_trunc_sat_f64_u(fy))))
	if ik != 6 {
		aa = I
		f = al
		goto e
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b8
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gv
	b9 = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b8
	il = Fn10130(m, b+1360, b+1344)
	a = m.M
	if il == 0 {
		aa = I
		f = al
		goto e
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gx
	im = Fn9235(m, b+1328)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	aa = I
	f = al
	goto e
as:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fV
	Fn8938(m, b+2016, b+1312)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto at
aB:
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	aV = Fn10049(m, h0, 7)
	a = m.M
	aW = ae + aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 281474976841728
	dg = aV + 16
	dh = 2147483647
	if uint32(dg) < uint32(dh) {
		goto aJ
	}
	di = dh
aK:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(aV)
	P = e & 255
	if 80 < P {
		goto aL
	}
	if P == 67 {
		goto G
	}
	if P != 72 {
		goto H
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto I
	}
	y = base.I32_trunc_sat_f64_u(d)
aM:
	if 2147483646 < uint32(y) {
		goto J
	}
	if base.F64_ne(d, base.F64_convert_i32_u(y)) != 0 {
		goto J
	}
	l = b + 2016
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = dk + u
	h2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(h2) <= uint32(y) {
		goto aN
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(y) < uint32(h3) {
		goto aO
	}
aN:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l))) = bQ
g:
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = j0
o:
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bT
	bU = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bU
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gi
	Fn9183(m, b+2016, b+208, b+192, b+176, 344506837)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	bV = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bV
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bW
	bX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bX
	bY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gk
	Fn9183(m, b+2016, b+160, b+144, b+128, 1217607948)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	bZ = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b0
	b1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b1
	b2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gm
	Fn9183(m, b+2016, b+112, b+96, b+80, -2091850227)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	b3 = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b4
	b5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = b5
	b6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gp
	Fn9183(m, b+2016, b+64, b+48, b+32, 378559351)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gr
	goto d
ax:
	if !(85 <= uint32(e)) {
		O = 2
		goto n
	}
	if !(87 <= uint32(e)) {
		O = 4
		goto n
	}
	if e == 90 {
		goto aP
	}
	c9 = 8
aQ:
	if e == 89 {
		goto aR
	}
	da = c9
aS:
	O = da
	goto n
aP:
	c9 = 4
	goto aQ
aR:
	da = 2
	goto aS
C:
	if base.F64_lt(H, float64(0)) != 0 {
		goto aT
	}
	db = 2147483647
aU:
	if base.F64_ne(H, H) != 0 {
		goto aV
	}
	dc = db
aW:
	aT = dc
	goto az
ay:
	if aS*O+af <= ag {
		aU = aS
		goto B
	}
	k = aK
	goto i
aT:
	db = -2147483648
	goto aU
aV:
	dc = 0
	goto aW
D:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aX
	}
	dd = 2147483647
aY:
	if base.F64_ne(k, k) != 0 {
		goto aZ
	}
	de = dd
a0:
	df = de
	goto aA
aX:
	dd = -2147483648
	goto aY
aZ:
	de = 0
	goto a0
aJ:
	di = dg
	goto aK
H:
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ge
	Fn9290(m, b+1904, b+240, b+224)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto o
a1:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto K
	}
	ah = base.I32_trunc_sat_f64_u(d)
a2:
	fx = float64(0)
	bS = 0
	if base.F64_ne(d, base.F64_convert_i32_u(ah)) != 0 {
		bJ = fx
		aO = bS
		goto L
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if dm != -1 {
		dt = dm
		goto a3
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f9
	dn = b + 320
	aL = float64(0)
	h6 = 0
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	j1 = *(*float64)(unsafe.Add(a, uint32(dn)))
	ai = do + base.I32_trunc_sat_f64_u(j1)
	h7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(do+(h7-aj)+-4)))
	if ak < h6 {
		q = aL
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if -1 < dp {
		a0 = dp
		goto M
	}
	ga = *(*int64)(unsafe.Add(a, uint32(dn)+8))
	Q = base.I32_wrap_i64(ga)
	if 83 <= Q {
		goto a4
	}
	R = 1
p:
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < aY {
		goto a5
	}
	if ak < aj {
		q = aL
		goto k
	}
	aM = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(R)))
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto N
	}
	aZ = base.I32_trunc_sat_f64_s(aM)
a6:
	if aZ < 0 {
		q = aL
		goto k
	}
	a0 = aZ
M:
	q = base.F64_convert_i32_u(a0)
k:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto O
	}
	ds = base.I32_trunc_sat_f64_s(q)
a7:
	dt = ds
a3:
	if uint32(dt) <= uint32(ah) {
		bJ = fx
		aO = bS
		goto L
	}
	ia = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ia+ah)+4)))
	bJ = base.F64_convert_i32_u(ib)
	aO = 1
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bJ
	goto o
I:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a8
	}
	dj = 0
a9:
	y = dj
	goto aM
G:
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f2
	Fn9060(m, b+1904, b+304, b+288)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto o
aL:
	if P == 81 {
		goto a1
	}
	if P != 195 {
		goto H
	}
	goto G
a8:
	dj = -1
	goto a9
J:
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f6
	Fn9290(m, b+2016, b+272, b+256)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto g
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	s = *(*int64)(unsafe.Add(a, uint32(dk+h4+y<<3)))
	if s == 0 {
		bR = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bR
		*(*int64)(unsafe.Add(a, uint32(l))) = bR
		goto g
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = s
		goto g
	}
	if s&4398046511104 != 0 {
		Fn9998(m, l, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
K:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ba
	}
	dl = 0
bb:
	ah = dl
	goto a2
ba:
	dl = -1
	goto bb
a4:
	if !(85 <= uint32(Q)) {
		R = 2
		goto p
	}
	if !(87 <= uint32(Q)) {
		R = 4
		goto p
	}
	if Q == 90 {
		goto bc
	}
	dq = 8
bd:
	if Q == 89 {
		goto be
	}
	dr = dq
bf:
	R = dr
	goto p
bc:
	dq = 4
	goto bd
be:
	dr = 2
	goto bf
N:
	h8 = Fn10005(m, aM)
	a = m.M
	aZ = h8
	goto a6
a5:
	if aY*R+aj <= ak {
		a0 = aY
		goto M
	}
	q = aL
	goto k
O:
	h9 = Fn10005(m, q)
	a = m.M
	ds = h9
	goto a7
aC:
	if base.I32_wrap_i64(aP) != 195 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fB
	ir = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(fB))))
	if ir != 6 {
		goto q
	}
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cf
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gE
	cg = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cf
	is = Fn10130(m, b+1216, b+1200)
	a = m.M
	if is == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_s(du)
	goto j
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(u)
	fC = base.F64_convert_i32_s(a2)
	if e != 195 {
		goto bg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = fC
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cc
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gA
	Fn9060(m, b+1872, b+1248, b+1232)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto j
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = fC
	cd = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cd
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ce
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ce
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gC
	Fn9060(m, b+1872, b+1280, b+1264)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto j
q:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ch
	goto j
aF:
	dx = dv
	goto aG
aH:
	fD = float64(1)
	goto aI
ad:
	z = a5
	goto ae
af:
	bc = z + a6
	if a6 < 4 {
		ap = z
		bd = 374761393
		goto bh
	}
	ao = z
	dS = 374761393
bi:
	dT = ao + 4
	iB = *(*int32)(unsafe.Add(a, uint32(am+4+ao)))
	dU = base.I32_rotl(iB*-1028477379+dS, int32(17)) * 668265263
	if ao+8 <= bc {
		ao = dT
		dS = dU
		goto bi
	}
	ap = dT
	bd = dU
bh:
	if bc == ap {
		be = bd
		goto bj
	}
	iC = *(*int32)(unsafe.Add(a, uint32(am+ap)+4))
	dV = -1
	be = base.I32_rotl(iC&int32(int64(dV<<(uint((bc-ap)<<3)%32))^int64(dV))*-1028477379+bd, int32(17)) * 668265263
bj:
	dW = (int32(uint32(be)>>15) ^ be) * -2048144777
	dX = (int32(uint32(dW)>>13) ^ dW) * -1028477379
	p = int32(uint32(dX)>>16) ^ dX
	goto v
ag:
	dD = dC + z
	dE = 0
	a7 = dE
	dF = dE
	S = z + 2
	a8 = 374761393
bk:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(am+S+2))))
	dH = int32(int64(dG&255<<(uint(a7)%32)) | int64(dF))
	dI = a7 + 8
	if dI != 32 {
		an = dI
		a9 = dH
		T = a8
		goto bl
	}
	dJ = 0
	an = dJ
	a9 = dJ
	T = base.I32_rotl(dH*-1028477379+a8, int32(17)) * 668265263
bl:
	dK = int32(uint32(dG) >> 8)
	if dK == 0 {
		ba = an
		bb = a9
		goto bm
	}
	dL = int32(int64(dK<<(uint(an)%32)) | int64(a9))
	dM = an + 8
	if dM == 32 {
		goto bn
	}
	ba = dM
	bb = dL
bm:
	if dD <= S {
		goto bo
	}
	dP = ba
	dQ = bb
	dR = T
bp:
	a7 = dP
	dF = dQ
	S = S + 2
	a8 = dR
	goto bk
bo:
	if ba == 0 {
		U = T
		goto m
	}
	U = base.I32_rotl(bb*-1028477379+T, int32(17)) * 668265263
	goto m
bn:
	dN = base.I32_rotl(dL*-1028477379+T, int32(17)) * 668265263
	dO = 0
	if S < dD {
		dP = dO
		dQ = dO
		dR = dN
		goto bp
	}
	U = dN
	goto m
ah:
	if base.I32_wrap_i64(o) != 5 {
		goto bq
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if er == 0 {
		goto b
	}
	iV = 0
	iW = *(*int32)(unsafe.Add(a, _consts[109]))
	iX = *(*int32)(unsafe.Add(a, uint32(g+iW+aq*24)+8))
	aw = iX + g + 17
	bp = iV
br:
	iY = *(*int32)(unsafe.Add(a, uint32(aw+-5)))
	if iY != base.I32_trunc_sat_f64_u(r) {
		goto bs
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if iZ&255 == 5 {
		goto bt
	}
bs:
	es = bp + 1
	if er == es {
		goto b
	}
	aw = aw + 12
	bp = es
	goto br
f:
	if B == 0 {
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	J = base.F64_add(base.F64_div(base.F64_convert_i32_s(B-iU), float64(20)), float64(1))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto P
	}
	n = base.I32_trunc_sat_f64_s(J)
	goto c
ai:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if d7&8 != 0 {
		goto bu
	}
	if bf < 1 {
		goto b
	}
	W = V
bv:
	bg = g + W
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if iG != p {
		goto bw
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	if d8 == base.I32_trunc_sat_f64_u(r) {
		B = W
		goto f
	}
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(bg+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(d8)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cx
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g1
	iH = Fn10130(m, b+896, b+880)
	a = m.M
	if iH != 0 {
		B = W
		goto f
	}
bw:
	d9 = W + 20
	if d9 < d1 {
		W = d9
		goto bv
	}
	goto b
aj:
	d4 = d2
	goto ak
bu:
	if d7&32 == 0 {
		goto bx
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g3
	ea = b + 2016
	iI = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	j4 = *(*float64)(unsafe.Add(a, uint32(b+944)))
	as = eb + base.I32_trunc_sat_f64_u(j4)
	iJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bh = eb + iJ
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+19)))
	at = bi & 31
	ec = *(*int32)(unsafe.Add(a, uint32(as)))
	ed = int32(1) << (uint(bi) % 32)
	if ed < 16 {
		au = iI
		goto Q
	}
	if 15 < uint32(at) {
		goto by
	}
	ab = base.F64_convert_i32_u(int32(5) << (uint(at) % 32))
bz:
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto R
	}
	au = base.I32_trunc_sat_f64_s(ab)
Q:
	bj = int32(int64(bh) + int64(int32(20)<<(uint(bi)%32)))
	if au == 0 {
		goto bA
	}
	base.MemoryFill(m, bj, int32(0), au)
bA:
	if ec < 1 {
		goto bB
	}
	av = 0
bC:
	iL = *(*int32)(unsafe.Add(a, uint32(bh+av*20)))
	ee = iL
bD:
	X = ee & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if ed < 32769 {
		goto bE
	}
	ef = 2
	eg = bj + int32(uint32(X)>>(uint(ef)%32))*20 + X<<(uint(ef)%32)&12
	iM = *(*int32)(unsafe.Add(a, uint32(eg)))
	if iM != 0 {
		goto S
	}
	eh = av + 1
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	bk = eh
bF:
	if bk != ec {
		av = bk
		goto bC
	}
bB:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(ea))) = cy
	*(*int64)(unsafe.Add(a, uint32(ea)+8)) = cy
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	iP = iO & 223
	*(*uint8)(unsafe.Add(a, uint32(as)+4)) = uint8(iP)
bx:
	ek = g + V
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+19)))
	el = int32(int64(ek) + int64(int32(20)<<(uint(bl)%32)))
	em = p
bG:
	Y = em & int32(int64(int32(2)<<(uint(bl)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bl)%32) < 32769 {
		goto bH
	}
	en = 2
	iQ = *(*int32)(unsafe.Add(a, uint32(el+int32(uint32(Y)>>(uint(en)%32))*20+Y<<(uint(en)%32)&12)))
	bm = iQ
bI:
	if bm == 0 {
		goto b
	}
	bn = V + -20 + bm*20
	bo = g + bn
	iS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if iS != p {
		goto bJ
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if eo == base.I32_trunc_sat_f64_u(r) {
		B = bn
		goto f
	}
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(eo)
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cz
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g5
	iT = Fn10130(m, b+928, b+912)
	a = m.M
	if iT != 0 {
		B = bn
		goto f
	}
bJ:
	em = Y + 1
	goto bG
R:
	iK = Fn10005(m, ab)
	a = m.M
	au = iK
	goto Q
by:
	ab = base.F64_convert_i32_s(int32(10) << (uint(at) % 32))
	goto bz
bK:
	ej = av + 1
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(ej)
	bk = ej
	goto bF
S:
	ee = X + 1
	goto bD
bE:
	ei = bj + X>>3*20 + X<<1&14
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	if iN == 0 {
		goto bK
	}
	goto S
bH:
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(el+Y>>3*20+Y<<1&14))))
	bm = iR
	goto bI
P:
	if base.F64_lt(J, float64(0)) != 0 {
		goto bL
	}
	ep = 2147483647
bM:
	if base.F64_ne(J, J) != 0 {
		goto bN
	}
	eq = ep
bO:
	n = eq
	goto c
bL:
	ep = -2147483648
	goto bM
bN:
	eq = 0
	goto bO
bt:
	n = bp + 1
	goto c
bq:
	if aq == 1 {
		goto b
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[109]))
	ev = aq * 24
	ew = eu + ev
	ex = g + ew
	C = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+6)))
	if 11 < uint32(C) {
		goto bP
	}
	if C == 0 {
		n = et
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	bq = g + i0 + 8
	br = 0
bQ:
	i1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if i1 == p {
		goto bR
	}
	ey = br + 1
	if C == ey {
		goto b
	}
	bq = bq + 12
	br = ey
	goto bQ
T:
	jc = *(*int32)(unsafe.Add(a, uint32(g+eR+ev)+8))
	eS = g + jc + aB*12
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if eT != base.I32_trunc_sat_f64_u(r) {
		goto bS
	}
	n = aB
	goto c
bR:
	aB = br + 1
	eR = eu
	goto T
bP:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = D + ew
	ez = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	ax = 32
bT:
	ay = ax << 1
	if ax < C<<1 {
		ax = ay
		goto bT
	}
	bt = ax + -1
	if ez != 0 {
		eH = ez
		goto bU
	}
	if uint32(ay) < 8193 {
		goto bV
	}
	i2 = Fn10019(m, ay, 0)
	a = m.M
	Z = i2
r:
	eC = 2147483647
	if uint32(Z) < uint32(eC) {
		goto bW
	}
	aA = eC
bX:
	if C < 1 {
		goto bY
	}
	bv = 0
bZ:
	i8 = *(*int32)(unsafe.Add(a, uint32(D+eA+8+bv*12)))
	eD = i8
b0:
	eE = eD & bt
	eF = 1
	eG = D + aA + eE<<(uint(eF)%32)
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if i9 != 0 {
		eD = eE + eF
		goto b0
	}
	bw = bv + 1
	*(*uint16)(unsafe.Add(a, uint32(eG))) = uint16(bw)
	if bw < C {
		bv = bw
		goto bZ
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = aA
	eH = aA
bU:
	eI = D + eH
	eJ = p & bt
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(eI+eJ<<1))))
	if eK == 0 {
		goto U
	}
	eL = eK
	eM = eJ
b1:
	eN = eL & 65535
	ja = *(*int32)(unsafe.Add(a, uint32(D+eA+-4+eN*12)))
	if ja == p {
		goto b2
	}
	eO = 1
	eP = (eM + eO) & bt
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(eI+eP<<(uint(eO)%32)))))
	if eQ == 0 {
		goto U
	}
	eL = eQ
	eM = eP
	goto b1
V:
	if bx == 0 {
		n = et
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, _consts[109]))
	aB = bx
	eR = jb
	goto T
bV:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>3))+uint32(_consts[110]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(eB<<1)+uint32(_consts[78]))))
	bu = eB * 12
	E = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[79])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80])))
	if uint32(i3) <= uint32(E) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[79]))) = E + az
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[81]))
	i6 = 254
	*(*uint8)(unsafe.Add(a, uint32(i5+int32(uint32(E)>>4)))) = uint8(i6)
	if az == i4 {
		Z = E
		goto r
	}
	base.MemoryFill(m, D+E, int32(0), az)
	Z = E
	goto r
b3:
	i7 = Fn10019(m, az, 0)
	a = m.M
	Z = i7
	goto r
bW:
	aA = Z
	goto bX
U:
	bx = 0
	goto V
b2:
	bx = eN
	goto V
bS:
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(eS+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(eT)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cA
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g7
	jd = Fn10130(m, b+976, b+960)
	a = m.M
	if jd != 0 {
		goto b4
	}
	eU = 0
b5:
	n = eU
	goto c
b4:
	eU = aB
	goto b5
w:
	if base.F64_lt(w, float64(0)) != 0 {
		goto b6
	}
	eV = 2147483647
b7:
	if base.F64_ne(w, w) != 0 {
		goto b8
	}
	eW = eV
b9:
	by = eW
	goto an
b6:
	eV = -2147483648
	goto b7
b8:
	eW = 0
	goto b9
ao:
	jq = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	jr = *(*int32)(unsafe.Add(a, _consts[109]))
	j5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	e2 = h + base.I32_trunc_sat_f64_u(j5)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(e2)+6)))
	if bB != 0 {
		goto ca
	}
	e3 = e2 + 12
cb:
	js = *(*int32)(unsafe.Add(a, uint32(e3)))
	if bB != 0 {
		goto cc
	}
	e4 = 20
cd:
	i = by + -1
	e5 = 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h+js+e4*i+e5))))
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	bC = Fn10049(m, jt, 7)
	a = m.M
	bD = h + bC
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bD))) = 281474976841728
	e6 = bC + e5
	e7 = 2147483647
	if uint32(e6) < uint32(e7) {
		goto ce
	}
	e8 = e7
cf:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = e8
	hq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(bC)
	hr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hr
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if aD&1 == 0 {
		goto cg
	}
	e9 = h + base.I32_trunc_sat_f64_u(fF)
	ju = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(e9)+6)))
	if jv != 0 {
		goto ch
	}
	fa = i*20 + 8
ci:
	fb = *(*int32)(unsafe.Add(a, uint32(h+fa+ju)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(fb)
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 195
	if fb != 0 {
		goto cj
	}
	aQ = 0
ck:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aQ
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hu
	Fn9183(m, b+2016, b+864, b+848, b+832, -1892672149)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hw
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	fc = h + base.I32_trunc_sat_f64_u(j6)
	jx = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(fc)+6)))
	if jy != 0 {
		goto cl
	}
	fd = i*20 + 8
cm:
	fe = *(*int32)(unsafe.Add(a, uint32(h+fd+jx)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(fe)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 195
	if fe != 0 {
		goto cn
	}
	aR = 0
co:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aR
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aR
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hz
	Fn9183(m, b+2016, b+816, b+800, b+784, 1512546099)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
cp:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(aD)>>2) & 1)
	c1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c1
	c2 = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c3
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c1
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hM
	Fn9183(m, b+2016, b+656, b+640, b+624, -2091850227)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	fw = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(aD)>>(uint(fw)%32)) & fw)
	c4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c4
	c5 = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c5
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c4
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hP
	Fn9183(m, b+2016, b+608, b+592, b+576, 378559351)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hR
	goto d
ap:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto d
aq:
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	bz = Fn10049(m, jh, 7)
	a = m.M
	bA = aC + bz
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bA))) = 281474976841728
	eX = bz + 16
	eY = 2147483647
	if uint32(eX) < uint32(eY) {
		goto cq
	}
	eZ = eY
cr:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(bz)
	bK = base.F64_convert_i32_s(f)
	if -1 < f {
		G = f
		goto cs
	}
	if base.F64_gt(bK, float64(0)) != 0 {
		goto ct
	}
	e0 = 0
cu:
	G = e0
cs:
	if 2147483646 < uint32(G) {
		goto W
	}
	if base.F64_ne(bK, base.F64_convert_i32_u(G)) != 0 {
		goto W
	}
	ji = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ji) <= uint32(G) {
		goto cv
	}
	jj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(G) < uint32(jj) {
		goto cw
	}
cv:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cC
l:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ha
cx:
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cF
	cG = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cG
	he = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cF
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hh
	Fn9183(m, b+2016, b+528, b+512, b+496, 344506837)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	cH = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cH
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cI
	cJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cJ
	cK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cK
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hj
	Fn9183(m, b+2016, b+480, b+464, b+448, 1217607948)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	cL = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cM
	cN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cN
	cO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hl
	Fn9183(m, b+2016, b+432, b+416, b+400, -2091850227)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	cP = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cP
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cQ
	cR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cR
	cS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cS
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hn
	Fn9183(m, b+2016, b+384, b+368, b+352, 378559351)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hp
	goto d
cq:
	eZ = eX
	goto cr
ct:
	e0 = -1
	goto cu
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bK
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cE
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cE
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hd
	Fn9290(m, b+1920, b+560, b+544)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto cx
cw:
	jk = *(*int32)(unsafe.Add(a, uint32(F)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aC+jk+G<<3)))
	if t == 0 {
		cD = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cD
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cD
		goto l
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = t
		goto l
	}
	if t&4398046511104 != 0 {
		e1 = b + 2016
		*(*int64)(unsafe.Add(a, uint32(e1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
ca:
	e3 = h + jr + bB*24 + 8
	goto cb
cc:
	e4 = 12
	goto cd
ce:
	e8 = e6
	goto cf
cg:
	ff = h + base.I32_trunc_sat_f64_u(fF)
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(ff)+6)))
	if jA != 0 {
		goto cy
	}
	fh = h + fg + i*20
	fG = *(*float64)(unsafe.Add(a, uint32(fh)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(fh)+17)))
	if N != 58 {
		bL = fG
		ad = N
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = N
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cU
	fi = b + 2016
	jB = m.G0
	bE = jB - 16
	m.G0 = bE
	j7 = *(*float64)(unsafe.Add(a, uint32(b+768)))
	j = base.I32_trunc_sat_f64_u(j7)
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = j
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = fj + j
	jC = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fj+jC)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if jD != 0 {
		goto h
	}
	if bG != 0 {
		goto cz
	}
	aE = 195
cA:
	fk = *(*int32)(unsafe.Add(a, uint32(bF)))
	aF = fk << (uint(bG) % 32)
	fl = int32(int64(aF) + int64(int32(4)))
	if uint32(fl) < 8193 {
		goto cB
	}
	jE = Fn10019(m, fl, aE)
	a = m.M
	aH = jE
Y:
	jI = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	fo = bI + aH
	*(*int32)(unsafe.Add(a, uint32(fo))) = fk
	if aF == jI {
		goto cC
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bI+j)+4))
	base.MemoryCopy(m, fo+4, bI+jJ+12, aF)
cC:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jL+j)+8)) = aH
	if j == jK {
		goto h
	}
	jM = 0
	fp = *(*int32)(unsafe.Add(a, _consts[111]))
	if fp == jM {
		goto h
	}
	fq = int32(uint32(j) >> 4)
	if uint32(j) < uint32(fp) {
		goto cD
	}
	jN = *(*int32)(unsafe.Add(a, _consts[112]))
	fr = int32(uint32(j) >> 5)
	fs = jN + fr&134217472 + fr&224
	hA = *(*int64)(unsafe.Add(a, uint32(fs)))
	hB = *(*int64)(unsafe.Add(a, uint32(fs)+16))
	if hA&(int64(1)<<(uint(base.I64_extend_i32_u(fq))%64))&(hB^-1) == 0 {
		goto cE
	}
cD:
	jO = *(*int32)(unsafe.Add(a, _consts[113]))
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(jO+int32(uint32(j)>>9)))) = uint8(jP)
cE:
	jQ = *(*int32)(unsafe.Add(a, _consts[81]))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(jQ+fq))))
	if ft == 58 {
		goto h
	}
	if ft == 246 {
		goto h
	}
	Fn10053(m, j, 58)
	a = m.M
h:
	if bG != 0 {
		goto cF
	}
	cV = 195
cG:
	*(*int64)(unsafe.Add(a, uint32(fi)+8)) = cV
	jR = *(*int32)(unsafe.Add(a, _consts[0]))
	jS = *(*int32)(unsafe.Add(a, uint32(jR+j)+8))
	*(*float64)(unsafe.Add(a, uint32(fi))) = base.F64_convert_i32_u(jS)
	m.G0 = bE + 16
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bL = j8
	ad = hC
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ad
	cW = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cX
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hG
	Fn9183(m, b+2016, b+752, b+736, b+720, 344506837)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(aD)>>3) & 1)
	cY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cY
	cZ = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cY
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hJ
	Fn9183(m, b+2016, b+704, b+688, b+672, 1217607948)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto cp
ch:
	fa = i<<3 + i&-8 + 8
	goto ci
cj:
	aQ = 6
	goto ck
cl:
	fd = i<<3 + i&-8 + 8
	goto cm
cn:
	aR = 6
	goto co
cy:
	fu = h + fg
	fv = i << 3
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(fu+i+fv&-64))))
	j9 = *(*float64)(unsafe.Add(a, uint32(fu+fv+i&-8+8)))
	bL = j9
	ad = hD
	goto X
cz:
	aE = 67
	goto cA
cB:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aF)+int64(int32(11))))>>3))+uint32(_consts[110]))))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(fm<<1)+uint32(_consts[78]))))
	bH = fm * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[79])))
	jF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[80])))
	if !(uint32(jF) <= uint32(aG)) {
		*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[79]))) = aG + fn
		jG = *(*int32)(unsafe.Add(a, _consts[81]))
		*(*uint8)(unsafe.Add(a, uint32(jG+int32(uint32(aG)>>4)))) = uint8(aE)
		aH = aG
		goto Y
	}
	jH = Fn10019(m, fn, aE)
	a = m.M
	aH = jH
	goto Y
cF:
	cV = 67
	goto cG
}
