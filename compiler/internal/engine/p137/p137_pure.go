package p137

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p136"
	"unsafe"
)

func Fn415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bN, a, bO, bP, j, d, bQ, N, bR, O, P, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, w, b3, b4, b5, b6, b7, Q, b8, o, l int32
	var R, b9, ca, cb, cc, cd, ce, cf, S, T, x, p, cg, ch, ci, cj int32
	var f, U, ck, q, y, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, z, cB, cC, cD, cE, V, W, A, r, cF, cG int32
	var cH, cI, g, X, cJ, s, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, t, cV, Y, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9 int32
	var c, Z, aa, da, db, ab, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, ac, ad, ae, af, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD, ag, ah, ai, aj, dE, dF, dG, dH, dI, ak int64
	var al, dJ, dK, dL, dM, dN, dO, dP, dQ, am, dR, dS, an, dT, dU, dV int64
	var dW, B, dX, ao, dY, dZ, ap, aq, ar, as, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, at, d8, au, av, d9, ea, eb, ec, u, aw, ax, ay, az, ed int64
	var ee, ef, eg, aA, aB, eh, ei, aC, ej, ek, el, em, aD, en, aE, aF int64
	var aG, v, aH, aI, aJ, aK, aL, eo, ep, aM, aN, eq, er, es, et, eu int64
	var ev, aO, aP, ew, ex, aQ, ey, C, D, aR, aS, ez, eA, eB, eC, eD int64
	var eE, eF, eG, aT, aU, aV, aW, eH, eI, eJ, eK, aX, aY, eL, eM, eN int64
	var eO, k, aZ, eP, E, eQ, eR, eS, a0, eT, a1, a2, a3, eU, a4, a5 int64
	var eV, eW, eX, eY, a6, eZ, a7, a8, e0, e1, e2, e3, e4, e5, a9, ba int64
	var e6, e7, bb, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var h, bc, fl, F, G, bd, be, fm, fn, fo, fp, bf, fq, H, I, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, bg, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, fK, bh, bi, bj, fL, fM, fN, fO, fP, bk, bl, bm, bn int64
	var bo, bp, fQ, fR, bq, fS, fT, br, fU, fV, bs, fW, J, K, fX, fY int64
	var fZ, f0, bt, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, bu, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, bv, bw, bx, gm, gn, gp, gq int64
	var gr, gs, gt, by, bz, L, gu, gv, bA int64
	var e, bB, gw, gx, bC, gy, gz, bD, gA, gB, gC, bE, bF, bG, bH, bI float64
	var gD, gE, gF, bJ, bK, gG, gH, n, gI, bL, bM, gJ, gK, gL, gM, gN float64
	var i, gO, gP, gQ, gR, gS, gT, gU float64
	bN = m.G0
	a = bN - 4864
	m.G0 = a
	if 33030144 <= uint32(a+2800) {
		goto f
	}
	bO = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bO-(a+2800)) < 131073 {
		goto f
	}
	Fn8678(m, a+2800)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	d = j + l1
	bB = *(*float64)(unsafe.Add(b, uint32(d)+8))
	Z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = Z
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = bB
	if Z != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_add(bB, float64(1))
	N = 1
t:
	if N == 0 {
		goto g
	}
	dd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if dd != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 1
	gw = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	gx = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_add(gw, gx)
	O = 1
u:
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	bC = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = base.I64_extend_i32_u(P) & 255
	if O == 0 {
		goto h
	}
	if P&255 != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	gy = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_add(bC, gy)
v:
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	if dp&4294967167 != 67 {
		goto w
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = dr
x:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = 0
	Fn10143(m, a+2688, 3, a+2400)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = e
	af = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	gz = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = af
	du = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = du
	Fn9067(m, a+2640, a+1632)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	bV = *(*int32)(unsafe.Add(b, uint32(a)+2648))
	if bV != 4 {
		goto y
	}
	Fn9010(m, a+2624, 1, float64(0), bD)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
z:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dy
	Fn9877(m, a+2720, a+1616, a+1600)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	if dz&4294967167 != 67 {
		goto A
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = dB
B:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = 4689176161979203584
	Fn10143(m, a+2608, 3, a+2352)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	aj = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	gA = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aj
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dG
	Fn9878(m, a+2592, a+1568, a+1552)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	dH = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = dH
	gB = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = gB
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if dI != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	gC = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_add(gC, float64(1))
D:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dQ
	Fn9878(m, a+2320, a+1504, a+1488)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if 1 < uint64(am+-1) {
		goto E
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	bF = float64(0)
	w = base.F64_gt(bE, bF) | base.F64_lt(bE, bF) ^ 1
i:
	an = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	if 1 < uint64(an+-1) {
		goto F
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	bs = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	gS = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bs
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fW
	Fn10157(m, a+4848, a+144, 315640, 3659352)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f0
	Fn9870(m, a+4848, a+128, a+112, a+96)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bt
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = f1
	if bt&4294967167 != 67 {
		goto G
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = f3
H:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = f7
	c3 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if c3 != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 1
	gT = *(*float64)(unsafe.Add(b, uint32(l2)))
	c4 = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(gT))))
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(c4)
J:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 0
	bu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = bu
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if gc != bu {
		goto K
	}
	gU = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	if base.F64_gt(gU, float64(0)) != 0 {
		goto l
	}
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 0
M:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	if gp&4294967167 != 67 {
		goto N
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gr
m:
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bz
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = 4676634170280116224
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gv
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = L
	bA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = L
	Fn10143(m, l0, 5, a+1760)
	b = m.M
O:
	m.G0 = a + 4864
	return
a:
	return
s:
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aa
	da = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = db
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aa
	Fn9558(m, a+2736, a+1744, a+1728)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	N = base.B2i32(dc == 1)
	goto t
g:
	de = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dh
	Fn9558(m, a+2784, a+1712, a+1696)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	O = base.B2i32(di == 1)
	goto u
h:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dm
	Fn9558(m, a+4848, a+1680, a+1664)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = do
	goto v
w:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dt
	Fn9072(m, a+4848, a+1648)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto x
y:
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_neg(bD)
	goto z
A:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dD
	Fn9072(m, a+4848, a+1584)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto B
C:
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ak
	al = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = al
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = al
	Fn9558(m, a+4848, a+1536, a+1520)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dM
	goto D
E:
	if base.B2i32(am == 0) != 0 {
		w = 1
		goto i
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dS
	b2 = Fn10003(m, a+1472)
	b = m.M
	w = base.B2i32(b2 == 0)
	goto i
j:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dW
	Fn8719(m, a+4848, a+1440)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bI = float64(0)
	gD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if base.F64_eq(gD, bI) != 0 {
		i = bI
		h = 195
		goto b
	}
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = B
	dX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = dX
	if B == 0 {
		goto n
	}
	if B != 7 {
		goto P
	}
	gE = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	if base.I32_trunc_sat_f64_u(gE) == 0 {
		goto n
	}
P:
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ao
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dZ
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ao
	Fn9878(m, a+2752, a+1424, a+1408)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if base.I32_wrap_i64(aq) != 4 {
		goto Q
	}
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ar
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = as
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = as
	Fn9070(m, a+4848, 1, a+1376, a+1360)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = d3
R:
	b8 = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	o = Fn10049(m, b8, 72)
	b = m.M
	l = j + o
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = o + 16
	R = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = R
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = d7
	Fn10109(m, o, R, a+1344)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l))) = 2
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(o)
	at = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = at
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = d8
	Fn8761(m, a+2704, a+1328)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = au
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = av
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = au
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ec
	Fn9874(m, a+2672, a+1312, a+1296, a+1280)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = u
	aw = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = u
	ax = 4689176299418157056
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = u
	Fn9329(m, a+2656, a+1264, a+1248)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ay
	az = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ay
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eg
	Fn9898(m, a+2576, a+1232, a+1216, a+1200)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aA
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aA
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ei
	Fn9878(m, a+2768, a+1184, a+1168)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if 1 < uint64(aC+-1) {
		goto S
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto c
	}
o:
	el = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = em
	cf = 5
	S = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	T = int32(*(*uint16)(unsafe.Add(b, uint32(S<<1)+uint32(_consts[6]))))
	x = S * 12
	p = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[7])))
	cg = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[8])))
	if uint32(cg) <= uint32(p) {
		goto T
	}
	*(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[7]))) = p + T
	ch = *(*int32)(unsafe.Add(b, _consts[9]))
	ci = 72
	*(*uint8)(unsafe.Add(b, uint32(ch+int32(uint32(p)>>4)))) = uint8(ci)
	f = p
U:
	U = 0
	ck = *(*int32)(unsafe.Add(b, _consts[0]))
	q = ck + f
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = U
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = cf
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = f + 16
	*(*int32)(unsafe.Add(b, uint32(q))) = U
	y = j + f
	*(*int64)(unsafe.Add(b, uint32(y)+16)) = -536561674038448
	*(*int32)(unsafe.Add(b, uint32(y))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	aD = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	gG = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aD
	en = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = en
	Fn10157(m, a+4848, a+1136, 315640, 3658704)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aE
	aG = 4689176711735017472
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aG
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = v
	aH = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = v
	Fn9329(m, a+4848, a+1120, a+1104)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aJ
	aK = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aL
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aI
	Fn9898(m, a+4848, a+1088, a+1072, a+1056)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = aN
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aM
	Fn9870(m, a+2144, a+1040, a+1024, a+1008)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ev
	Fn10112(m, f, 1, a+992)
	b = m.M
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aO
	aP = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aO
	Fn10112(m, f, 2, a+976)
	b = m.M
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ex
	Fn10112(m, f, 3, a+960)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = e
	aQ = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	gH = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aQ
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ey
	Fn10157(m, a+4848, a+944, 315656, 3658776)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = D
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aR
	aS = 4683509416488599552
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = C
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eA
	Fn9870(m, a+2528, a+928, a+912, a+896)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eE
	Fn9911(m, a+2096, a+880, a+864)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eG
	Fn10112(m, f, 4, a+848)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(f)
	cs = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if cs == 0 {
		goto V
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aT
	Fn10157(m, a+2464, a+832, 97264, 3658848)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aV
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aV
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eK
	Fn9870(m, a+2496, a+816, a+800, a+784)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
W:
	k = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	n = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	if w == 0 {
		i = n
		h = k
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	aZ = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	gI = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = gI
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aZ
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = eP
	Fn10157(m, a+4848, a+736, 392, 3658920)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = E
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = eQ
	if 1 < uint64(E+-1) {
		goto X
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto p
	}
	i = n
	h = k
b:
	cE = 4
	V = int32(*(*uint8)(unsafe.Add(b, _consts[10])))
	W = int32(*(*uint16)(unsafe.Add(b, uint32(V<<1)+uint32(_consts[6]))))
	A = V * 12
	r = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[7])))
	cF = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[8])))
	if uint32(cF) <= uint32(r) {
		goto Y
	}
	*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[7]))) = r + W
	cG = *(*int32)(unsafe.Add(b, _consts[9]))
	cH = 72
	*(*uint8)(unsafe.Add(b, uint32(cG+int32(uint32(r)>>4)))) = uint8(cH)
	g = r
Z:
	X = 0
	cJ = *(*int32)(unsafe.Add(b, _consts[0]))
	s = cJ + g
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = X
	*(*int32)(unsafe.Add(b, uint32(s)+8)) = cE
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = g + 16
	*(*int32)(unsafe.Add(b, uint32(s))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	gO = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bc
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fl
	Fn10157(m, a+4848, a+496, 315656, 3659136)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = G
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bd
	be = 4683493473569996800
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fn
	Fn9870(m, a+2016, a+480, a+464, a+448)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fp
	Fn10112(m, g, 0, a+432)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = e
	bf = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	gP = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bf
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fq
	Fn10157(m, a+4848, a+416, 315640, 3659208)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fu
	Fn9870(m, a+1984, a+400, a+384, a+368)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fw
	Fn10112(m, g, 1, a+352)
	b = m.M
	cO = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cO != 72 {
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	gQ = *(*float64)(unsafe.Add(b, uint32(l2)))
	cP = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(gQ))))
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(cP)
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 0
	bg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = bg
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if fB != bg {
		goto ac
	}
	gR = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	if base.F64_gt(gR, float64(0)) != 0 {
		goto q
	}
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 0
ae:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fO
	Fn10112(m, g, 2, a+272)
	b = m.M
	if h&-129 != 67 {
		goto af
	}
	t = -32
ag:
	cV = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[11])))
	if cV != base.I32_trunc_sat_f64_u(i) {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[12]))) = 0
ah:
	Y = t + 4
	if Y != 0 {
		t = Y
		goto ag
	}
af:
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fP
	Fn10112(m, g, 3, a+256)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(g)
	cW = *(*int32)(unsafe.Add(b, uint32(j+g)+12))
	if cW == 0 {
		goto ai
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bk
	Fn10157(m, a+2480, a+240, 97264, 3659280)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bm
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bo
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fR
	Fn9870(m, a+2512, a+224, a+208, a+192)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aj:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fV
	goto O
F:
	if an == 0 {
		goto k
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dU
	b3 = Fn10003(m, a+1456)
	b = m.M
	if b3 == 0 {
		goto k
	}
	goto j
n:
	Fn10017(m, 42, 97192)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if aq == 1 {
		Q = a + 2752
		goto ak
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d5
	Fn9067(m, a+4848, a+1392)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Q = a + 4848
ak:
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	gF = *(*float64)(unsafe.Add(b, uint32(Q)))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_add(gF, float64(-1))
	goto R
c:
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4607182418800017408
	goto o
S:
	if aC == 0 {
		goto c
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ek
	ce = Fn10003(m, a+1152)
	b = m.M
	if ce != 0 {
		goto o
	}
	goto c
T:
	cj = Fn10019(m, T, 72)
	b = m.M
	f = cj
	goto U
V:
	aX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aY
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aY
	Fn9192(m, a+4848, a+768, a+752)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = eO
	goto W
p:
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = e
	a0 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	gJ = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a0
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eT
	Fn10157(m, a+4848, a+704, 392, 3658992)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = a2
	a3 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	gK = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a3
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eU
	Fn10157(m, a+4848, a+688, 392, 3659064)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = a5
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a4
	Fn9870(m, a+4848, a+672, a+656, a+640)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a6
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eZ
	z = base.I32_wrap_i64(a6)
	if z < 6 {
		goto d
	}
	gL = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gL) == 0) != 0 {
		goto d
	}
	if z|128 == 195 {
		goto d
	}
	a7 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a8
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a8
	Fn9293(m, a+4848, a+624, a+608)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = e3
al:
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a9
	ba = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a9
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = e7
	Fn9233(m, a+2544, a+592, a+576)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if k&4294967167 != 67 {
		goto am
	}
	if bb&4294967167 != 67 {
		goto e
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fb
	Fn10122(m, a+4848, a+528, a+512)
	b = m.M
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = fd
r:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	gN = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	i = gN
	h = fk
	goto b
X:
	if E == 0 {
		i = n
		h = k
		goto b
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eS
	cx = Fn10003(m, a+720)
	b = m.M
	if cx == 0 {
		i = n
		h = k
		goto b
	}
	goto p
d:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = e5
	goto al
e:
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fh
	Fn9559(m, a+4848, a+560, a+544)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = fj
	goto r
am:
	if k != 1 {
		goto e
	}
	if bb != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 1
	gM = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_add(n, gM)
	goto r
Y:
	cI = Fn10019(m, W, 72)
	b = m.M
	g = cI
	goto Z
aa:
	fx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fy
	Fn9872(m, a+4848, a+336)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fA
	goto ab
q:
	fG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if fG&4294967167 != 67 {
		goto an
	}
	fH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fI
ao:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 0
	Fn10143(m, a+4848, 3, a+1936)
	b = m.M
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fM
	goto ae
ac:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fF
	cR = Fn10149(m, a+320, a+304)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 1 {
		goto ad
	}
	goto q
an:
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fK
	Fn9072(m, a+4848, a+288)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto ao
ai:
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bq
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fT
	br = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bq
	Fn9192(m, a+2512, a+176, a+160)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto aj
G:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f5
	Fn9072(m, a+4848, a+80)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto H
I:
	f8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f9
	Fn9872(m, a+4848, a+64)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = gb
	goto J
l:
	gh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if gh&4294967167 != 67 {
		goto ap
	}
	gi = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gj
aq:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = 0
	Fn10143(m, a+4848, 3, a+1840)
	b = m.M
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gn
	goto M
K:
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gg
	c6 = Fn10149(m, a+48, a+32)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 1 {
		goto L
	}
	goto l
ap:
	gk = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gl
	Fn9072(m, a+4848, a+16)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aq
N:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a))) = gt
	Fn9072(m, a+4848, a)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cx, b, cy, cz, d, i, e, cA, cB, cC, cD, O, cE, cF, as, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, at, P, f, au int32
	var cT, cU, av, cV, Q, cW, cX, cY, aw, cZ, c0, c1, C, c2, ax, R int32
	var S, T, c3, c4, c5, D, U, ay, az, c6, aA, c7, c8, V, W, X int32
	var aB, aC, aD, aE, c9, aF, aG, Y, E, da, db, dc, dd, l, aH, de int32
	var F, aI, w, df, dg, dh, aJ, di, dj, dk, dl, aK, dm, dn, do, dp int32
	var dq, dr, ds, aL, dt, du, dv, aM, aN, j, aO, dw, dx, dy, x, dz int32
	var dA, dB, dC, dD, dE, aP, dF, dG, aQ, dH, dI, aR, dJ, Z, aa, aS int32
	var ab, g, aT, dK, dL, aU, dM, dN, dO, dP, aV, dQ, dR, dS, dT, aW int32
	var dU, ac, ad, aX, ae, h, aY, dV, dW, aZ, dX, dY, dZ, d0, a0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, G, a1, eb, H, a2 int32
	var c, a3, a4, ec, ed, ee, ef, eg, eh, a5, ei, ej, ek, el, em, en int64
	var a6, a7, y, a8, a9, ba, bb, z, bc, bd, be, bf, bg, eo, ep, bh int64
	var bi, eq, er, es, et, eu, bj, ev, ew, bk, ex, ey, bl, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, bm, eJ, bn, bo, eK, eL, eM, eN, n int64
	var eO, eP, eQ, eR, o, bp, bq, eS, eT, eU, eV, eW, br, eX, eY, eZ int64
	var e0, bs, e1, e2, e3, p, e4, e5, A, e6, e7, e8, e9, fa, fb, bt int64
	var q, bu, bv, fc, bw, fd, fe, ff, af, ag, r, bx, by, fg, bz, fh int64
	var ah, ai, fi, fj, fk, fl, fm, fn, bA, fo, fp, bB, bC, bD, bE, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, I, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bF, fT, fU int64
	var fV, bG, bH, fW, bI, fX, J, K, bJ, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, bK, f9, ga, gb, gc, gd, ge, gf, aj, gg, gh, gi int64
	var gj, gk, bL, bM, bN, gl, bO, bP, gm, gn, gp, gq, s, gr, gs, gt int64
	var gu, t, bQ, bR, gv, gw, gx, gy, gz, gA, gB, bS, bT, bU, gC, bV int64
	var bW, gD, gE, bX, bY, u, gF, gG, gH, gI, v, bZ, b0, gJ, gK, gL int64
	var gM, gN, b1, b2, gO, gP, gQ, gR, b3, b4, gS, gT, gU, gV, b5, b6 int64
	var gW, b7, gX, gY, gZ, ak, al, b8, b9, g0, ca, g1, am, an int64
	var g2, g3, g4, ao, g5, g6, g7, cb, cc, g8, g9, cd, ce, ha, cf, cg float64
	var hb, ap, ch, ci, cj, hc, hd, he, L, ck, cl, cm, cn, hf, hg, aq float64
	var ar, co, cp, hh, hi, k, N, cq, cr, B, cs, ct, cu, cv, cw float64
	_ = d3
	cx = m.G0
	b = cx - 4096
	m.G0 = b
	if 33030144 <= uint32(b+2032) {
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cy-(b+2032)) < 131073 {
		goto z
	}
	Fn8678(m, b+2032)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
z:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn10114(m, l1, 7)
	a = m.M
	e = d + i
	g2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = g2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(a3)
	if uint32(base.I32_wrap_i64(a3)) < 3 {
		goto K
	}
	Fn10056(m, i)
	a = m.M
K:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 0 {
		goto A
	}
	if a4 != 7 {
		goto L
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(g3) == 0 {
		goto A
	}
L:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ed
	Fn10157(m, b+2000, b+1312, 473088, 4287048)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eh
	Fn10157(m, b+1984, b+1296, 473064, 4287120)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = g4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(a5)
	if uint32(base.I32_wrap_i64(a5)) < 3 {
		goto M
	}
	Fn10056(m, i)
	a = m.M
M:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ei
	el = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = en
	Fn1017(m, b+4080, cC, b+1280, b+1264, b+1248)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	O = base.I32_wrap_i64(a6)
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = ao
	if uint32(O) < 3 {
		goto N
	}
	Fn10056(m, i)
	a = m.M
N:
	a7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a7
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = y
	a8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = y
	a9 = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = y
	Fn9121(m, b+1968, b+1232, b+1216, b+1200)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = g5
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ba)
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto O
	}
	Fn10056(m, i)
	a = m.M
O:
	bb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bb
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = z
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = z
	bd = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = z
	Fn9121(m, b+1952, b+1184, b+1168, b+1152)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = g6
	be = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(be)
	if uint32(base.I32_wrap_i64(be)) < 3 {
		goto P
	}
	Fn10056(m, i)
	a = m.M
P:
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	cG = Fn10113(m, as+3941, i)
	a = m.M
	cH = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(cG)
	Fn10056(m, i)
	a = m.M
	cI = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 0
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bf
	bg = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bg
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eo
	Fn9900(m, b+1936, b+1136, b+1120)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if bh == 0 {
		goto B
	}
	if bh != 7 {
		goto Q
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(g7) == 0 {
		goto B
	}
Q:
	cK = Fn10113(m, as+3943, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(cK)
	bi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bi
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = es
	Fn9892(m, b+4080, b+1104, b+1088)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eu
	Fn8778(m, b+1584, b+1072)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(bj+-1) {
		goto R
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto C
	}
D:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eG
	Fn9539(m, b+4080, b+976)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eI
S:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bm
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eJ
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bn
	bo = bm & 4294967295
	if bo == 72 {
		goto T
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eL
	Fn9115(m, b+1904, b+960)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eN
	Fn10116(m, b+944)
	a = m.M
T:
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	at = base.I32_trunc_sat_f64_u(g8)
	P = d + at
	f = 0
c:
	if bo != 72 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if au <= f {
		goto d
	}
	if uint32(au) <= uint32(f) {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cT) <= uint32(f) {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cU+f<<3)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = n
f:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bH
	fW = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fW
	if base.I32_wrap_i64(bH) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(at)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fX
	Fn9424(m, b+1872, b+480, f)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
W:
	x = f + 1
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = K
	Fn10157(m, b+4080, b+464, 471728, 4295688)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bJ
	fY = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fY
	switch base.I32_wrap_i64(bJ) + -11 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f6
	Fn10157(m, b+4080, b+416, 293344, 4295760)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f8
E:
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 0
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bK
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if f9 != bK {
		goto Z
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aP = base.F64_gt(he, float64(0))
aa:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gf
	Fn10157(m, b+4080, b+368, 473592, 4295832)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aj
	gg = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gg
	if aP != 0 {
		goto ab
	}
	L = float64(0)
ac:
	if 1 < uint64(aj+-1) {
		goto ad
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	cl = float64(0)
	aQ = base.F64_gt(ck, cl) | base.F64_lt(ck, cl) ^ 1
ae:
	if aQ != 0 {
		goto af
	}
	cm = float64(1)
ag:
	cn = cm
ah:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gk
	Fn10157(m, b+4080, b+336, 471712, 4295904)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	Fn9920(m, b+4080, b+320)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bN
	gl = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gl
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bO
	aR = 0
	bP = bN & 4294967295
	if bP == 72 {
		Z = aR
		goto ai
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gn
	Fn9115(m, b+1824, b+304)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gq
	Fn10116(m, b+288)
	a = m.M
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	Z = base.I32_trunc_sat_f64_u(hf)
ai:
	aa = d + Z
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aS = base.I32_trunc_sat_f64_u(hg)
	ab = d + aS
	g = aR
	aq = L
	ar = cn
aj:
	if bP != 72 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aT <= g {
		goto h
	}
	if uint32(aT) <= uint32(g) {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(dK) <= uint32(g) {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+dL+g<<3)))
	if s == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(s) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = s
j:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b9
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g0
	if base.I32_wrap_i64(b9) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(aS)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g1
	Fn9424(m, b+1776, b+16, g)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
am:
	H = g + 1
k:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	a2 = Fn10129(m, b, 6328, 7)
	a = m.M
	if a2 != 0 {
		goto an
	}
	cv = aq
ao:
	if a2 != 0 {
		goto ap
	}
	cw = float64(1)
aq:
	g = H
	aq = cv
	ar = cw
	goto aj
a:
	return
B:
	Fn10017(m, 42, 97192)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96968)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bk
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ey
	bl = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bk
	Fn9303(m, b+1920, b+1040, b+1024, 614003005)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eC
	Fn9881(m, b+4080, b+1008, b+992)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eE
	goto S
R:
	if bj == 0 {
		goto D
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ew
	cM = Fn10003(m, b+1056)
	a = m.M
	if cM == 0 {
		goto D
	}
	goto C
e:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bG
	goto f
d:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if eU != 0 {
		goto ar
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.I32_trunc_sat_f64_u(ha) == 0 {
		goto as
	}
ar:
	Fn10117(m)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eW
	Fn9116(m, b+4080, b+896)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
as:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(br+-1) {
		goto at
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto F
	}
b:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	cj = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = ao
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = base.I64_extend_i32_u(aM) & 255
	aN = 3
	Fn9120(m, l0, aN)
	a = m.M
	hc = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = d + base.I32_trunc_sat_f64_u(hc)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ao
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = cj
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(O)
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = hd
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(fS)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if aO != 0 {
		goto au
	}
	dw = Fn10115(m, 473760)
	a = m.M
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(dw)
	fT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	Fn9394(m, b+4080, b+512, 2290704, b+496)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
av:
	m.G0 = b + 4096
	return
U:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eP
	Fn9207(m, b+4080, b+928)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eR
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	Q = d + base.I32_trunc_sat_f64_u(g9)
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cW) < 3 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cX) <= 2 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cY)+16))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = o
m:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(bq+-1) {
		goto ax
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		x = f
		goto g
	}
	goto d
V:
	if n&4398046511104 != 0 {
		av = b + 4080
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
l:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bp
	goto m
aw:
	if o&4398046511104 != 0 {
		aw = b + 1536
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
ax:
	if bq == 0 {
		x = f
		goto g
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eT
	cZ = Fn10003(m, b+912)
	a = m.M
	if cZ == 0 {
		x = f
		goto g
	}
	goto d
F:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e0
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	C = d + base.I32_trunc_sat_f64_u(hb)
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	R = ax
	S = c2
	T = ax
ay:
	if R != T {
		goto az
	}
	D = S
	U = R
aA:
	ay = d + U
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az <= D {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aA = D << 3
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(d+c7)+4))
	V = d + (c8 + aA)
	W = d + (c6 + aA)
	X = D
aB:
	p = *(*int64)(unsafe.Add(a, uint32(W)))
	if p != -1 {
		goto aC
	}
	aB = 8
	aC = X + 1
	if az == aC {
		goto b
	}
	V = V + aB
	W = W + aB
	X = aC
	goto aB
at:
	if br == 0 {
		goto b
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eY
	c1 = Fn10003(m, b+880)
	a = m.M
	if c1 == 0 {
		goto b
	}
	goto F
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_s(T)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bs
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bs
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e3
	c3 = Fn8894(m, b+864, b+848, S)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	D = c3
	U = c5
	goto aA
aC:
	if 18444492273895866367 < uint64(p) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = p
G:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e5
	A = *(*int64)(unsafe.Add(a, uint32(V)))
	if 18444492273895866367 < uint64(A) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = A
H:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
	c9 = 2
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[6]))))
	Y = aF * 12
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	da = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	if uint32(da) <= uint32(E) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7]))) = E + aG
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	dc = 72
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(E)>>4)))) = uint8(dc)
	l = E
aH:
	aH = 0
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	F = de + l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e9
	aI = 0
	Fn10109(m, l, aI, b+832)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fb
	Fn10109(m, l, 1, b+816)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 72
	ap = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = ap
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bt
	w = d + l
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if df == aI {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dg == 0 {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dh)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = q
o:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bv
	fc = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fc
	if base.I32_wrap_i64(bv) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = ap
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bw
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fd
	Fn9424(m, b+4080, b+800, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ff
aJ:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = af
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(dj) < 2 {
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(dk) <= 1 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+dl)+8))
	if r == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(r) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = r
q:
	by = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = by
	fg = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fg
	if base.I32_wrap_i64(by) != 0 {
		goto aL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ap
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bz
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fh
	Fn9424(m, b+1808, b+784, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
aL:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ah
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ai
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fn
	Fn8778(m, b+1376, b+768)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(bA+-1) {
		goto aM
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto I
	}
J:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fz
	Fn8757(m, b+4080, b+656, b+640)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fB
aN:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = I
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fJ
	Fn9933(m, b+1728, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if ds == 0 {
		goto aD
	}
	aL = 1
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fN
	Fn9166(m, b+4080, b+544, 446648, b+528, 4296192, aL)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fP
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	R = du
	S = X + aL
	T = U
	goto ay
aE:
	if p&4398046511104 != 0 {
		aD = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto G
aF:
	if A&4398046511104 != 0 {
		aE = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto H
aG:
	dd = Fn10019(m, aG, 72)
	a = m.M
	l = dd
	goto aH
n:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bu
	goto o
aI:
	if q&4398046511104 != 0 {
		aJ = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
p:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bx
	goto q
aK:
	if r&4398046511104 != 0 {
		aK = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
I:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bC
	bD = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bE
	Fn9303(m, b+1712, b+736, b+720, -1892672149)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fv
	Fn9870(m, b+1744, b+704, b+688, b+672)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aN
aM:
	if bA == 0 {
		goto J
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fp
	dn = Fn10003(m, b+752)
	a = m.M
	if dn == 0 {
		goto J
	}
	goto I
au:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aO)
	goto av
X:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f2
	Fn8796(m, b+4080, b+448)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f4
	goto E
Y:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f0
	Fn8760(m, b+1840, b+432)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto E
Z:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gd
	dD = Fn10149(m, b+400, b+384)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aP = base.B2i32(dD == 1)
	goto aa
ab:
	L = float64(1)
	goto ac
ad:
	if aj == 0 {
		cn = L
		goto ah
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gi
	dG = Fn10003(m, b+352)
	a = m.M
	aQ = base.B2i32(dG == 0)
	goto ae
af:
	cm = L
	goto ag
i:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = b8
	goto j
h:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if gx != 0 {
		goto aO
	}
	if Z == 0 {
		goto aP
	}
aO:
	Fn10117(m)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gz
	Fn9116(m, b+4080, b+240)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
aP:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gB
	Fn10157(m, b+4080, b+224, 473552, 4295976)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bS
	Fn9920(m, b+4080, b+208)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bU
	gC = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gC
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bV
	aW = 0
	bW = bU & 4294967295
	if bW == 72 {
		ac = aW
		goto aQ
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gE
	Fn9115(m, b+4080, b+192)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	Fn10116(m, b+176)
	a = m.M
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	ac = base.I32_trunc_sat_f64_u(hh)
aQ:
	ad = d + ac
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aX = base.I32_trunc_sat_f64_u(hi)
	ae = d + aX
	h = aW
	k = aq
	N = ar
aR:
	if bW != 72 {
		goto aS
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aY <= h {
		goto r
	}
	if uint32(aY) <= uint32(h) {
		goto s
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dV) <= uint32(h) {
		goto s
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+dW+h<<3)))
	if u == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(u) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = u
t:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b6
	gW = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gW
	if base.I32_wrap_i64(b6) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(aX)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gX
	Fn9424(m, b+4080, b+48, h)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gZ
aU:
	G = h + 1
u:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	a1 = Fn10129(m, b+32, 6328, 7)
	a = m.M
	if a1 != 0 {
		goto aV
	}
	ct = k
aW:
	if a1 != 0 {
		goto aX
	}
	cu = float64(1)
aY:
	h = G
	k = ct
	N = cu
	goto aR
ak:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gs
	Fn9207(m, b+4080, b+272)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gu
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(dN) < 3 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(dO) <= 2 {
		goto v
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+dP)+16))
	if t == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(t) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = t
w:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(bR+-1) {
		goto a0
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) != 1 {
		H = g
		goto k
	}
	goto h
al:
	if s&4398046511104 != 0 {
		aU = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto j
v:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bQ
	goto w
aZ:
	if t&4398046511104 != 0 {
		aV = b + 1504
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto w
a0:
	if bR == 0 {
		H = g
		goto k
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gw
	dQ = Fn10003(m, b+256)
	a = m.M
	if dQ == 0 {
		H = g
		goto k
	}
	goto h
s:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = b5
	goto t
r:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if gL != 0 {
		goto a1
	}
	if ac == 0 {
		goto a2
	}
a1:
	Fn10117(m)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gN
	Fn9116(m, b+4080, b+128)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
a2:
	B = float64(0)
	d3 = base.B2i32(base.F64_gt(k, B)|base.F64_lt(k, B) != 1)
	if base.F64_gt(k, B)|base.F64_lt(k, B) != 1 {
		goto a3
	}
	cs = float64(0)
	if base.F64_gt(N, cs)|base.F64_lt(N, cs) == 1 {
		goto a4
	}
a3:
	if base.F64_gt(k, B)|base.F64_lt(k, B) != 1 {
		f = x
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if d4 == 0 {
		goto a5
	}
	b1 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b1
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b2
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	Fn9166(m, b+4080, b+80, 471824, b+64, 4296120, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gR
	f = x
	goto c
aS:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gG
	Fn9207(m, b+4080, b+160)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gI
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(dY) < 3 {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(dZ) <= 2 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+d0)+16))
	if v == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(v) {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = v
y:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(b0+-1) {
		goto a7
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) != 1 {
		G = h
		goto u
	}
	goto r
aT:
	if u&4398046511104 != 0 {
		aZ = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto t
x:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bZ
	goto y
a6:
	if v&4398046511104 != 0 {
		a0 = b + 1472
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto y
a7:
	if b0 == 0 {
		G = h
		goto u
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gK
	d1 = Fn10003(m, b+144)
	a = m.M
	if d1 == 0 {
		G = h
		goto u
	}
	goto r
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if d6 == 0 {
		goto a8
	}
	b3 = 4684929710633779200
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b4
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	Fn9166(m, b+4080, b+112, 471824, b+96, 4296048, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gV
	f = x
	goto c
a8:
	Fn10017(m, 42, 96824)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	ct = float64(1)
	goto aW
aX:
	cu = N
	goto aY
an:
	cv = float64(1)
	goto ao
ap:
	cw = ar
	goto aq
}
func Fn1853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bz, b, bA, bB, U, c, g, bC, h, z, bD, V, W, X, bE, bF int32
	var bG, bH, bI, Y, i, bJ, j, A, bK, Z, aa, ab, bL, bM, bN, ac int32
	var k, bO, l, B, bP, ad, ae, af, bQ, bR, bS, ag, ah, ai, aj, n int32
	var bT, o, C, bU, ak, al, am, bV, an, ao, bW, bX, ap, p, bY, q int32
	var D, bZ, aq, ar, as, b0, b1, b2, at, r, b3, s, E, b4, au, av int32
	var aw, b5, b6, b7, ax, ay, az, aA, t, b8, u, F, b9, aB, aC, aD int32
	var ca, aE, cb, cc, cd, ce, cf, cg, ch, ci, aF, v, cj, w, G, ck int32
	var aG, aH, aI, cl, aJ, aK, cm, cn, aL, x, co, y, H, cp, aM, aN int32
	var aO, cq, aP, cr int32
	var d, cs, ct, cu, cv, aQ, aR, cw, cx, cy, cz, aS, aT, cA, cB, aU int64
	var cC, cD, cE, cF, cG, cH, aV, aW, I, cI, cJ, cK, cL, cM, cN, J int64
	var cO, aX, aY, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aZ, a0 int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, a1, a2, K int64
	var dd, de, df, dg, dh, di, L, dj, a3, a4, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, a5, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var a6, a7, dF, dG, a8, dH, dI, a9, ba, dJ, dK, bb, dL, dM, bc, bd int64
	var dN, dO, be, dP, dQ, dR, dS, dT, dU, dV, bf, bg, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, N, bh, bi, ea, eb, ec int64
	var ed, ee int64
	var ef, eg, bj, bk, eh, ei, O, bl, ej, ek, el, e, bm, P, bn, Q float64
	var bo, em, en, eo, ep, eq, R, bp, er, es, et, f, bq, S, br, T float64
	var bs, eu, ev, ew, bt, bu, bv, bw, bx, by, ex, ey, ez, eA, eB float64
	bz = m.G0
	b = bz - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bA-(b+1168)) < 131073 {
		goto i
	}
	Fn8678(m, b+1168)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
i:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	U = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ef = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cs == 7 {
		goto u
	}
	g = U
v:
	if g == 0 {
		h = U
		goto w
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bC
w:
	if h == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[15])))
	if int32(uint32(z)>>16) != h {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	V = c + bD
	W = z & 65535
	X = W << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ct
	eg = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = eg
x:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aQ
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	Fn9881(m, b+1152, b+816, b+800)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cz
	Fn9907(m, b+3216, b+784)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aS
	aT = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aT
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aT
	Fn9906(m, b+1008, b+768, b+752)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aU+-1) {
		goto y
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto k
	}
d:
	ap = 0
	ep = *(*float64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 7 {
		goto z
	}
	p = ap
A:
	if p == 0 {
		q = ap
		goto B
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bY
B:
	if q == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[16])))
	if int32(uint32(D)>>16) != q {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aq = c + bZ
	ar = D & 65535
	as = ar << 3
	da = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = da
	eq = *(*float64)(unsafe.Add(a, uint32(aq+as+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = eq
C:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	Fn10157(m, b+3216, b+496, 261464, 3323472)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	K = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = R
	if 1 < uint64(K+-1) {
		goto D
	}
	bp = float64(0)
	if base.F64_gt(R, bp)|base.F64_lt(R, bp) != 1 {
		goto e
	}
c:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a6
	a7 = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a7
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	Fn9906(m, b+944, b+304, b+288)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(a8+-1) {
		goto E
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto f
	}
b:
	aL = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 7 {
		goto F
	}
	x = aL
G:
	if x == 0 {
		y = aL
		goto H
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = co
H:
	if y == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[17])))
	if int32(uint32(H)>>16) != y {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aM = c + cp
	aN = H & 65535
	aO = aN << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	aP = aM + aO + H&65528 + 8
	N = d6
I:
	eB = *(*float64)(unsafe.Add(a, uint32(aP)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = N
	bh = 4681774936895782912
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cr = m.ExcPending
	if cr == 0 {
		m.G0 = b + 3232
		return
	}
a:
	return
u:
	g = base.I32_trunc_sat_f64_u(ef)
	goto v
j:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cv
	Fn9162(m, b+3216, b+832, 244960, 3322968)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto x
k:
	Y = 0
	eh = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cE == 7 {
		goto J
	}
	i = Y
K:
	if i == 0 {
		j = Y
		goto L
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bJ
L:
	if j == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(A)>>16) != j {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Z = c + bK
	aa = A & 65535
	ab = aa << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cF
	ei = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ei
M:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	Fn10157(m, b+3216, b+704, 261512, 3323112)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	I = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = O
	if 1 < uint64(I+-1) {
		goto N
	}
	bl = float64(0)
	if base.F64_gt(O, bl)|base.F64_lt(O, bl) == 1 {
		goto d
	}
o:
	ac = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto O
	}
	k = ac
P:
	if k == 0 {
		l = ac
		goto Q
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bO
Q:
	if l == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[19])))
	if int32(uint32(B)>>16) != l {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ad = c + bP
	ae = B & 65535
	af = ae << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cL
	ek = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ek
R:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = J
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cO
	if base.I32_wrap_i64(J) != 4 {
		goto S
	}
	aX = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aY
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aY
	Fn9070(m, b+3216, 6, b+640, b+624)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	Q = el
T:
	bo = float64(0)
	if base.F64_gt(Q, bo)|base.F64_lt(Q, bo) != 0 {
		goto c
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cU
	aj = 0
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cV == 7 {
		goto U
	}
	n = aj
V:
	if n == 0 {
		o = aj
		goto W
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bT
W:
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[20])))
	if int32(uint32(C)>>16) != o {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ak = c + bU
	al = C & 65535
	am = al << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	an = ak + am + C&65528 + 8
	aZ = cW
X:
	en = *(*float64)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	ao = c + l1
	eo = *(*float64)(unsafe.Add(a, uint32(ao)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = en
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a0
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c0
	Fn10157(m, b+1056, b+592, 237224, 3323328)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c3
	Fn9876(m, b+3216, b+576, b+560, b+544, b+528)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto c
y:
	if aU == 0 {
		goto d
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cD
	bI = Fn10003(m, b+736)
	a = m.M
	if bI == 0 {
		goto d
	}
	goto k
J:
	i = base.I32_trunc_sat_f64_u(eh)
	goto K
n:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cH
	Fn9162(m, b+3216, b+720, 268120, 3323040)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto M
N:
	if I == 0 {
		goto o
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cJ
	bN = Fn10003(m, b+688)
	a = m.M
	if bN != 0 {
		goto d
	}
	goto o
O:
	k = base.I32_trunc_sat_f64_u(ej)
	goto P
p:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cN
	Fn9162(m, b+3216, b+672, 244056, 3323184)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto R
S:
	if J == 1 {
		ag = b + 1136
		goto Y
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cS
	Fn9067(m, b+3216, b+656)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ag = b + 3216
Y:
	e = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aa:
	Q = base.F64_convert_i32_u(ai & 16)
	goto T
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ah = 0
		goto ab
	}
	bm = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bm)), e)
	if base.F64_lt(P, float64(0)) != 0 {
		goto ac
	}
	bn = P
ad:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
ab:
	ai = ah
	goto aa
ac:
	bn = base.F64_add(P, bm)
	goto ad
U:
	n = base.I32_trunc_sat_f64_u(em)
	goto V
q:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cY
	Fn9162(m, b+3216, b+608, 245448, 3323256)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	an = b + 3216
	aZ = cZ
	goto X
z:
	p = base.I32_trunc_sat_f64_u(ep)
	goto A
l:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dc
	Fn9162(m, b+3216, b+512, 268120, 3323400)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto C
e:
	at = 0
	er = *(*float64)(unsafe.Add(a, uint32(l2)))
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if df == 7 {
		goto ae
	}
	r = at
af:
	if r == 0 {
		s = at
		goto ag
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b3
ag:
	if s == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[21])))
	if int32(uint32(E)>>16) != s {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	au = c + b4
	av = E & 65535
	aw = av << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dg
	es = *(*float64)(unsafe.Add(a, uint32(au+aw+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = es
ah:
	L = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = L
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dj
	if base.I32_wrap_i64(L) != 4 {
		goto ai
	}
	a3 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a4
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	Fn9070(m, b+3216, 6, b+432, b+416)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	T = et
aj:
	bs = float64(0)
	if base.F64_gt(T, bs)|base.F64_lt(T, bs) != 0 {
		goto c
	}
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dp
	aA = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dq == 7 {
		goto ak
	}
	t = aA
al:
	if t == 0 {
		u = aA
		goto am
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b8
am:
	if u == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[22])))
	if int32(uint32(F)>>16) != u {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aB = c + b9
	aC = F & 65535
	aD = aC << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dr
	ev = *(*float64)(unsafe.Add(a, uint32(aB+aD+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ev
an:
	du = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	aE = c + l1
	ew = *(*float64)(unsafe.Add(a, uint32(aE)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ew
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dw
	Fn10157(m, b+1024, b+384, 237792, 3323688)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	Fn9876(m, b+3216, b+368, b+352, b+336, b+320)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
D:
	if K == 0 {
		goto e
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = de
	b2 = Fn10003(m, b+480)
	a = m.M
	if b2 != 0 {
		goto c
	}
	goto e
ae:
	r = base.I32_trunc_sat_f64_u(er)
	goto af
r:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = di
	Fn9162(m, b+3216, b+464, 244056, 3323544)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ah
ai:
	if L == 1 {
		ax = b + 1120
		goto ao
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dn
	Fn9067(m, b+3216, b+448)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ax = b + 3216
ao:
	f = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aq:
	T = base.F64_convert_i32_u(az & 16)
	goto aj
ap:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ay = 0
		goto ar
	}
	bq = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bq)), f)
	if base.F64_lt(S, float64(0)) != 0 {
		goto as
	}
	br = S
at:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(br))
ar:
	az = ay
	goto aq
as:
	br = base.F64_add(S, bq)
	goto at
ak:
	t = base.I32_trunc_sat_f64_u(eu)
	goto al
s:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dt
	Fn9162(m, b+3216, b+400, 245448, 3323616)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto an
f:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	Fn9906(m, b+912, b+256, b+240)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(bb+-1) {
		goto au
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto g
	}
	goto b
E:
	if a8 == 0 {
		goto f
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dI
	ce = Fn10003(m, b+272)
	a = m.M
	if ce != 0 {
		goto b
	}
	goto f
g:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bc
	bd = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bd
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	Fn9906(m, b+880, b+208, b+192)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(be+-1) {
		goto av
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+880))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto h
	}
	goto b
au:
	if bb == 0 {
		goto g
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dM
	cg = Fn10003(m, b+224)
	a = m.M
	if cg != 0 {
		goto b
	}
	goto g
h:
	aF = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dR == 7 {
		goto aw
	}
	v = aF
ax:
	if v == 0 {
		w = aF
		goto ay
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cj
ay:
	if w == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[23])))
	if int32(uint32(G)>>16) != w {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aG = c + ck
	aH = G & 65535
	aI = aH << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	aJ = aG + aI + G&65528 + 8
	bf = dS
az:
	ey = *(*float64)(unsafe.Add(a, uint32(aJ)))
	aK = c + l1
	ez = *(*float64)(unsafe.Add(a, uint32(aK)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ey
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bg
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dW
	Fn10157(m, b+1088, b+144, 238136, 3323832)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dZ
	Fn9876(m, b+3216, b+128, b+112, b+96, b+80)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
av:
	if be == 0 {
		goto h
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dQ
	ci = Fn10003(m, b+176)
	a = m.M
	if ci != 0 {
		goto b
	}
	goto h
aw:
	v = base.I32_trunc_sat_f64_u(ex)
	goto ax
t:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dU
	Fn9162(m, b+3216, b+160, 245448, 3323760)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	aJ = b + 3216
	bf = dV
	goto az
F:
	x = base.I32_trunc_sat_f64_u(eA)
	goto G
m:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	Fn9162(m, b+3216, b+64, 245008, 3323904)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	aP = b + 3216
	N = d9
	goto I
}
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c9, b, da, db, dc, dd, de, df, dg, dh, di, dj, dk, R, dl, dm int32
	var S, dn, do, dp, dq, dr, ds, dt, du, dv, dw, T, dx, dy, U, dz int32
	var dA, dB, dC, dD, av, aw, ax, dE, ay, dF, q, r, s, t, u, dG int32
	var dH, dI, dJ, dK, az, aA, aB, dL, aC, dM, v, w, x, y, z, dN int32
	var dO, dP, dQ, dR, A, aD, dS, V, dT, dU, dV, dW, dX, dY, W, dZ int32
	var d0, d1, B, aE, d2, X, d3, d4, d5, d6, d7, d8, Y, d9, ea int32
	var c, eb, ec, ed, ee, ef, eg, aF, eh, ei, ej, ek, el, aG, aH, aI int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var aJ, eC, eD, aK, eE, eF, aL, aM, eG, eH, aN, eI, eJ, aO, eK, eL int64
	var aP, eM, eN, aQ, eO, eP, eQ, eR, aR, eS, eT, eU, eV, eW, aS, aT int64
	var aU, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aV, e7, e8, e9, fa int64
	var fb, fc, aW, aX, fd, fe, ff, fg, fh, fi, aY, aZ, fj, fk, a0, fl int64
	var a1, fm, fn, a2, fo, fp, a3, fq, fr, a4, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, a5, fB, fC, fD, fE, fF, a6, a7, C, a8, a9, ba, bb int64
	var fG, Z, fH, fI, bc, bd, be, bf, fJ, aa, fK, fL, bg, bh, bi, bj int64
	var fM, ab, fN, fO, bk, bl, bm, bn, fP, ac, fQ, fR, bo, bp, bq, br int64
	var fS, ad, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, bs, gd, ge, gf, gg, gh, bt, bu, D, bv int64
	var bw, bx, by, gi, ae, gj, gk, bz, bA, bB, bC, gl, af, gm, gn, bD int64
	var bE, bF, bG, gp, ag, gq, gr, bH, bI, bJ, bK, gs, ah, gt, gu, bL int64
	var bM, bN, bO, gv, ai, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bP, gS, bQ, bR, gT int64
	var gU, gV, gW, gX, gY, bS, bT, gZ, g0, g1, g2, bU, g3, g4, g5, g6 int64
	var g7, E, bV, bW, bX, bY, g8, aj, bZ, b0, b1, b2, g9, ak, b3, b4 int64
	var b5, b6, ha, al, b7, b8, b9, ca, hb, am, cb, cc, cd, ce, hc, an int64
	var cf, cg, ch, ci, hd, ao, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, hp, cj, hq, hr, ck, hs, ht, cl, hu, hv, cm, hw, hx, hy, hz int64
	var hA, cn, hB, co, hC, hD, cp, hE, hF, cq, hG, hH, cr, cs, hI, hJ int64
	var hK, F, ct, cu, cv, cw, hL, ap, cx, cy, cz, cA, hM, aq, cB, cC int64
	var cD, cE, hN, ar, cF, cG, cH, cI, hO, as, cJ, cK, cL, cM, hP, at int64
	var cN, cO, cP, cQ, hQ, au, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, cR, h3, h4, cS, h5, h6, cT, h7, h8, cU int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, cV, ik, G, il, cW, H float64
	var im, cX, I, in, cY, J, io, cZ, K, ip, c0, iq, ir, c1, is, L float64
	var it, c2, N, iu, c3, O, iv, c4, P, iw, c5, Q, ix, c6, iy, iz float64
	var c7, iA, iB, iC, d, e, f, g, h, i, iD, iE, iF, c8, iG, iH float64
	var iI, j, k, l, n, o, p, iJ, iK, iL float64
	c9 = m.G0
	b = c9 - 4512
	m.G0 = b
	if 33030144 <= uint32(b+2464) {
		goto w
	}
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(da-(b+2464)) < 131073 {
		goto w
	}
	Fn8678(m, b+2464)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
w:
	c = 0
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
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ec
	Fn9896(m, b+2448, b+1616)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ee
	dd = Fn10129(m, b+1600, 585656, 15)
	a = m.M
	if dd != 0 {
		goto aA
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eg
	de = Fn10129(m, b+1584, 585680, 18)
	a = m.M
	if de == 0 {
		goto aB
	}
aA:
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if aF == 1 {
		aG = aF
		goto aC
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ei
	Fn9067(m, b+2256, b+1568)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ek
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	aG = el
aC:
	if base.I32_wrap_i64(aG) != 4 {
		goto aD
	}
	aH = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aI
	Fn9085(m, b+2240, b+1552)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ep
	Fn9070(m, b+2256, 0, b+1536, b+1520)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l5))) = er
aE:
	es = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ev
	Fn10157(m, b+2400, b+1504, 585704, 4504272)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if ew != 1 {
		goto x
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if ex != 1 {
		goto x
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_gt(ia, ib) != 0 {
		goto y
	}
aF:
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = d1 + l1
	c8 = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = c8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(aE) & 255
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if hw != 1 {
		goto z
	}
	if aE&255 != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(c8, iG)
c:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hF
aG:
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cq
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hH
	cr = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cq
	Fn9233(m, b+2368, b+1392, b+1376)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	iI = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = iI
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cs
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hI
	Fn10157(m, b+2320, b+1360, 585416, 4504344)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hK
	Fn10157(m, b+2256, b+1344, 585720, 4504416)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = F
	j = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	cu = ct + -1
	if 3 < uint64(cu) {
		goto d
	}
	switch base.I32_wrap_i64(cu) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aH
	}
	cv = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cv) {
		goto aI
	}
	cw = cv
aJ:
	ap = cw
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ap
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto e
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aK
	}
	cz = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cz) {
		goto aL
	}
	cA = cz
aM:
	aq = cA
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aq
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cC = cB + -1
	if 3 < uint64(cC) {
		goto f
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aN
	}
	cD = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cD) {
		goto aO
	}
	cE = cD
aP:
	ar = cE
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ar
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cG = cF + -1
	if 3 < uint64(cG) {
		goto g
	}
	switch base.I32_wrap_i64(cG) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aQ
	}
	cH = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cH) {
		goto aR
	}
	cI = cH
aS:
	as = cI
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = as
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cK = cJ + -1
	if 3 < uint64(cK) {
		goto h
	}
	switch base.I32_wrap_i64(cK) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aT
	}
	cL = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cL) {
		goto aU
	}
	cM = cL
aV:
	at = cM
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = at
	p = *(*float64)(unsafe.Add(a, uint32(l7)))
	cN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cO = cN + -1
	if 3 < uint64(cO) {
		goto i
	}
	switch base.I32_wrap_i64(cO) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aW
	}
	cP = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cP) {
		goto aX
	}
	cQ = cP
aY:
	au = cQ
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = au
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hW
	Fn9895(m, b+2304, b+1328, b+1312, b+1296, 6, b+2048)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if hX != 1 {
		goto G
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if hY != 1 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_add(iJ, iK)
j:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = h6
H:
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cT
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h8
	cU = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cT
	Fn9233(m, l0, b+1216, b+1200)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
b:
	m.G0 = b + 4512
	return
a:
	return
aB:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eP
	dp = Fn10129(m, b+1056, 585736, 16)
	a = m.M
	if dp != 0 {
		goto aZ
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eR
	dq = Fn10129(m, b+1040, 585760, 19)
	a = m.M
	if dq == 0 {
		goto a0
	}
aZ:
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if aR == 1 {
		aS = aR
		goto a1
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eT
	Fn9067(m, b+2256, b+1024)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eV
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	aS = eW
a1:
	if base.I32_wrap_i64(aS) != 4 {
		goto a2
	}
	aT = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aU
	Fn9085(m, b+2000, b+1008)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e0
	Fn9070(m, b+2256, 0, b+992, b+976)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l5))) = e2
a3:
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e6
	Fn10157(m, b+2256, b+960, 585704, 4504488)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aV
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if e8 != 1 {
		goto I
	}
	if aV != 1 {
		goto I
	}
	ig = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	ih = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_gt(ig, ih) != 0 {
		goto J
	}
a4:
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	A = dR + l1
	c7 = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = c7
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(aD) & 255
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if gN != 1 {
		goto K
	}
	if aD&255 != 1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(c7, iA)
k:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gY
a5:
	bS = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bT
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bT
	Fn9233(m, b+2256, b+848, b+832)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = g2
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	iC = *(*float64)(unsafe.Add(a, uint32(A)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = iC
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(A)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g3
	Fn10157(m, b+2256, b+816, 585440, 4504560)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g7
	Fn10157(m, b+2256, b+800, 585720, 4504632)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = E
	d = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	bW = bV + -1
	if 3 < uint64(bW) {
		goto l
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a6
	}
	bX = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bX) {
		goto a7
	}
	bY = bX
a8:
	aj = bY
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aj
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto m
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a9
	}
	b1 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(b1) {
		goto ba
	}
	b2 = b1
bb:
	ak = b2
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ak
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b4 = b3 + -1
	if 3 < uint64(b4) {
		goto n
	}
	switch base.I32_wrap_i64(b4) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bc
	}
	b5 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(b5) {
		goto bd
	}
	b6 = b5
be:
	al = b6
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = al
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b8 = b7 + -1
	if 3 < uint64(b8) {
		goto o
	}
	switch base.I32_wrap_i64(b8) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bf
	}
	b9 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(b9) {
		goto bg
	}
	ca = b9
bh:
	am = ca
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = am
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	cb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cc = cb + -1
	if 3 < uint64(cc) {
		goto p
	}
	switch base.I32_wrap_i64(cc) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bi
	}
	cd = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cd) {
		goto bj
	}
	ce = cd
bk:
	an = ce
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = an
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	cf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cg = cf + -1
	if 3 < uint64(cg) {
		goto q
	}
	switch base.I32_wrap_i64(cg) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bl
	}
	ch = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ch) {
		goto bm
	}
	ci = ch
bn:
	ao = ci
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ao
	he = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hj
	Fn9895(m, b+2304, b+784, b+768, b+752, 6, b+1808)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if hk != 1 {
		goto R
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if hl != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_add(iD, iE)
r:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ht
bo:
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cl
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hv
	cm = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	Fn9233(m, l0, b+672, b+656)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
aD:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	h9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(h9, float64(1))
	goto aE
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if R < 6 {
		goto s
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(R == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ic) == 0) != 0 {
		goto s
	}
	if R|128 == 195 {
		goto s
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aJ
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eD
	aK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aJ
	Fn9293(m, b+2384, b+1184, b+1168)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
bp:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aL
	aM = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aL
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eH
	Fn9233(m, b+2368, b+1152, b+1136)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if S < 6 {
		goto t
	}
	id = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(id) == 0) != 0 {
		goto t
	}
	if S|128 == 195 {
		goto t
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eJ
	aO = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aN
	Fn9293(m, b+2352, b+1120, b+1104)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
bq:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aP
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eN
	aQ = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aP
	Fn9233(m, l0, b+1088, b+1072)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
x:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eB
	dj = Fn10149(m, b+1488, b+1472)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 1 {
		goto aF
	}
	goto y
s:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eF
	goto bp
t:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eL
	goto bq
a0:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ft
	dB = Fn10129(m, b+512, 585784, 14)
	a = m.M
	if dB != 0 {
		goto br
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	dC = Fn10129(m, b+496, 585808, 17)
	a = m.M
	if dC == 0 {
		goto bs
	}
br:
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	av = dD + l1
	cV = *(*float64)(unsafe.Add(a, uint32(av)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = cV
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(aw) & 255
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if fw != 1 {
		goto S
	}
	ax = 1
	if aw&255 != ax {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(cV, ik)
	ay = ax
bt:
	fC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fF
	Fn10157(m, b+2256, b+448, 585720, 4504704)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a7
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	q = b + 432
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto T
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto bu
	}
	ba = *(*int64)(unsafe.Add(a, uint32(q)))
	if 18444492273895866367 < uint64(ba) {
		goto bv
	}
	bb = ba
bw:
	Z = bb
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Z
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fI
	r = b + 416
	bc = *(*int64)(unsafe.Add(a, uint32(r)+8))
	bd = bc + -1
	if 3 < uint64(bd) {
		goto V
	}
	switch base.I32_wrap_i64(bd) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto bx
	}
	be = *(*int64)(unsafe.Add(a, uint32(r)))
	if 18444492273895866367 < uint64(be) {
		goto by
	}
	bf = be
bz:
	aa = bf
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aa
	fK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fL
	s = b + 400
	bg = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bh = bg + -1
	if 3 < uint64(bh) {
		goto X
	}
	switch base.I32_wrap_i64(bh) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto bA
	}
	bi = *(*int64)(unsafe.Add(a, uint32(s)))
	if 18444492273895866367 < uint64(bi) {
		goto bB
	}
	bj = bi
bC:
	ab = bj
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ab
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fO
	t = b + 384
	bk = *(*int64)(unsafe.Add(a, uint32(t)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto Z
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto bD
	}
	bm = *(*int64)(unsafe.Add(a, uint32(t)))
	if 18444492273895866367 < uint64(bm) {
		goto bE
	}
	bn = bm
bF:
	ac = bn
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ac
	fQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fR
	u = b + 368
	bo = *(*int64)(unsafe.Add(a, uint32(u)+8))
	bp = bo + -1
	if 3 < uint64(bp) {
		goto ab
	}
	switch base.I32_wrap_i64(bp) {
	default:
	case 1, 2:
		goto ab
	case 3:
		goto bG
	}
	bq = *(*int64)(unsafe.Add(a, uint32(u)))
	if 18444492273895866367 < uint64(bq) {
		goto bH
	}
	br = bq
bI:
	ad = br
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ad
	fT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fY
	Fn9895(m, b+2352, b+352, b+336, b+320, 5, b+1704)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if ay == 0 {
		goto ad
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if fZ != 1 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(iq, ir)
	goto b
a2:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	ie = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(ie, float64(1))
	goto a3
J:
	T = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if T < 6 {
		goto u
	}
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ii) == 0) != 0 {
		goto u
	}
	if T|128 == 195 {
		goto u
	}
	aW = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aX
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aX
	Fn9293(m, b+2256, b+640, b+624)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fg
bJ:
	aY = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fk
	Fn9233(m, b+2256, b+608, b+592)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a0
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fl
	U = base.I32_wrap_i64(a0)
	if U < 6 {
		goto v
	}
	ij = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ij) == 0) != 0 {
		goto v
	}
	if U|128 == 195 {
		goto v
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a1
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fn
	a2 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	Fn9293(m, b+2352, b+576, b+560)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
bK:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a3
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fr
	a4 = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	Fn9233(m, l0, b+544, b+528)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto b
I:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fc
	dv = Fn10149(m, b+944, b+928)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 1 {
		goto a4
	}
	goto J
u:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fi
	goto bJ
v:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fp
	goto bK
bs:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f5
	dI = Fn10129(m, b+272, 585832, 16)
	a = m.M
	if dI != 0 {
		goto bL
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f7
	dJ = Fn10129(m, b+256, 585856, 19)
	a = m.M
	if dJ == 0 {
		goto bM
	}
bL:
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	az = dK + l1
	c1 = *(*float64)(unsafe.Add(a, uint32(az)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = c1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(aA) & 255
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if f8 != 1 {
		goto ae
	}
	aB = 1
	if aA&255 != aB {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	is = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(c1, is)
	aC = aB
bN:
	ge = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gh
	Fn10157(m, b+2256, b+208, 585720, 4504776)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bu
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	v = b + 192
	bv = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bw = bv + -1
	if 3 < uint64(bw) {
		goto af
	}
	switch base.I32_wrap_i64(bw) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto bO
	}
	bx = *(*int64)(unsafe.Add(a, uint32(v)))
	if 18444492273895866367 < uint64(bx) {
		goto bP
	}
	by = bx
bQ:
	ae = by
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ae
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gk
	w = b + 176
	bz = *(*int64)(unsafe.Add(a, uint32(w)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto ah
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto bR
	}
	bB = *(*int64)(unsafe.Add(a, uint32(w)))
	if 18444492273895866367 < uint64(bB) {
		goto bS
	}
	bC = bB
bT:
	af = bC
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = af
	gm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gn
	x = b + 160
	bD = *(*int64)(unsafe.Add(a, uint32(x)+8))
	bE = bD + -1
	if 3 < uint64(bE) {
		goto aj
	}
	switch base.I32_wrap_i64(bE) {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto bU
	}
	bF = *(*int64)(unsafe.Add(a, uint32(x)))
	if 18444492273895866367 < uint64(bF) {
		goto bV
	}
	bG = bF
bW:
	ag = bG
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ag
	gq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gr
	y = b + 144
	bH = *(*int64)(unsafe.Add(a, uint32(y)+8))
	bI = bH + -1
	if 3 < uint64(bI) {
		goto al
	}
	switch base.I32_wrap_i64(bI) {
	default:
	case 1, 2:
		goto al
	case 3:
		goto bX
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(y)))
	if 18444492273895866367 < uint64(bJ) {
		goto bY
	}
	bK = bJ
bZ:
	ah = bK
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ah
	gt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gu
	z = b + 128
	bL = *(*int64)(unsafe.Add(a, uint32(z)+8))
	bM = bL + -1
	if 3 < uint64(bM) {
		goto an
	}
	switch base.I32_wrap_i64(bM) {
	default:
	case 1, 2:
		goto an
	case 3:
		goto b0
	}
	bN = *(*int64)(unsafe.Add(a, uint32(z)))
	if 18444492273895866367 < uint64(bN) {
		goto b1
	}
	bO = bN
b2:
	ai = bO
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ai
	gw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gB
	Fn9895(m, b+2352, b+112, b+96, b+80, 5, b+1632)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if aC == 0 {
		goto ap
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if gC != 1 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(iy, iz)
	goto b
S:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fA
	Fn9558(m, b+2256, b+480, b+464)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a5
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fB
	ay = base.B2i32(a5 == 1)
	goto bt
aq:
	Z = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cW)) | -2251799813685248
	goto U
T:
	il = *(*float64)(unsafe.Add(a, uint32(q)))
	cW = il
	goto aq
bu:
	G = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_ge(G, float64(0)) == 0 {
		goto b3
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		cW = G
		goto aq
	}
b3:
	fG = Fn9997(m, G)
	a = m.M
	Z = fG
	goto U
bv:
	bb = 9221120237041090560
	goto bw
ar:
	aa = bc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cX)) | -2251799813685248
	goto W
V:
	im = *(*float64)(unsafe.Add(a, uint32(r)))
	cX = im
	goto ar
bx:
	H = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_ge(H, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		cX = H
		goto ar
	}
b4:
	fJ = Fn9997(m, H)
	a = m.M
	aa = fJ
	goto W
by:
	bf = 9221120237041090560
	goto bz
as:
	ab = bg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cY)) | -2251799813685248
	goto Y
X:
	in = *(*float64)(unsafe.Add(a, uint32(s)))
	cY = in
	goto as
bA:
	I = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_ge(I, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		cY = I
		goto as
	}
b5:
	fM = Fn9997(m, I)
	a = m.M
	ab = fM
	goto Y
bB:
	bj = 9221120237041090560
	goto bC
at:
	ac = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cZ)) | -2251799813685248
	goto aa
Z:
	io = *(*float64)(unsafe.Add(a, uint32(t)))
	cZ = io
	goto at
bD:
	J = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_ge(J, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		cZ = J
		goto at
	}
b6:
	fP = Fn9997(m, J)
	a = m.M
	ac = fP
	goto aa
bE:
	bn = 9221120237041090560
	goto bF
au:
	ad = bo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c0)) | -2251799813685248
	goto ac
ab:
	ip = *(*float64)(unsafe.Add(a, uint32(u)))
	c0 = ip
	goto au
bG:
	K = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_ge(K, float64(0)) == 0 {
		goto b7
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		c0 = K
		goto au
	}
b7:
	fS = Fn9997(m, K)
	a = m.M
	ad = fS
	goto ac
bH:
	br = 9221120237041090560
	goto bI
ad:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f3
	Fn9558(m, l0, b+304, b+288)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
bM:
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gI
	Fn10157(m, b+2432, b+32, 585880, 4504848)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gM
	Fn9881(m, l0, b+16, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
ae:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gc
	Fn9558(m, b+2256, b+240, b+224)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bs
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gd
	aC = base.B2i32(bs == 1)
	goto bN
av:
	ae = bv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c2)) | -2251799813685248
	goto ag
af:
	it = *(*float64)(unsafe.Add(a, uint32(v)))
	c2 = it
	goto av
bO:
	L = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_ge(L, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		c2 = L
		goto av
	}
b8:
	gi = Fn9997(m, L)
	a = m.M
	ae = gi
	goto ag
bP:
	by = 9221120237041090560
	goto bQ
aw:
	af = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c3)) | -2251799813685248
	goto ai
ah:
	iu = *(*float64)(unsafe.Add(a, uint32(w)))
	c3 = iu
	goto aw
bR:
	N = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_ge(N, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		c3 = N
		goto aw
	}
b9:
	gl = Fn9997(m, N)
	a = m.M
	af = gl
	goto ai
bS:
	bC = 9221120237041090560
	goto bT
ax:
	ag = bD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c4)) | -2251799813685248
	goto ak
aj:
	iv = *(*float64)(unsafe.Add(a, uint32(x)))
	c4 = iv
	goto ax
bU:
	O = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_ge(O, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		c4 = O
		goto ax
	}
ca:
	gp = Fn9997(m, O)
	a = m.M
	ag = gp
	goto ak
bV:
	bG = 9221120237041090560
	goto bW
ay:
	ah = bH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c5)) | -2251799813685248
	goto am
al:
	iw = *(*float64)(unsafe.Add(a, uint32(y)))
	c5 = iw
	goto ay
bX:
	P = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_ge(P, float64(0)) == 0 {
		goto cb
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		c5 = P
		goto ay
	}
cb:
	gs = Fn9997(m, P)
	a = m.M
	ah = gs
	goto am
bY:
	bK = 9221120237041090560
	goto bZ
az:
	ai = bL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c6)) | -2251799813685248
	goto ao
an:
	ix = *(*float64)(unsafe.Add(a, uint32(z)))
	c6 = ix
	goto az
b0:
	Q = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_ge(Q, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		c6 = Q
		goto az
	}
cc:
	gv = Fn9997(m, Q)
	a = m.M
	ai = gv
	goto ao
b1:
	bO = 9221120237041090560
	goto b2
ap:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	Fn9558(m, l0, b+64, b+48)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
K:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gR
	Fn9558(m, b+2256, b+912, b+896)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bP
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gS
	V = base.I32_wrap_i64(bP)
	if V < 6 {
		goto k
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iB) == 0) != 0 {
		goto k
	}
	if V|128 == 195 {
		goto k
	}
	bQ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bR
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bR
	Fn9293(m, b+2256, b+880, b+864)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gW
	goto a5
l:
	aj = bV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto L
a6:
	if base.F64_ge(d, float64(0)) == 0 {
		goto cd
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto l
	}
cd:
	g8 = Fn9997(m, d)
	a = m.M
	aj = g8
	goto L
a7:
	bY = 9221120237041090560
	goto a8
m:
	ak = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto M
a9:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto m
	}
ce:
	g9 = Fn9997(m, e)
	a = m.M
	ak = g9
	goto M
ba:
	b2 = 9221120237041090560
	goto bb
n:
	al = b3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto N
bc:
	if base.F64_ge(f, float64(0)) == 0 {
		goto cf
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto n
	}
cf:
	ha = Fn9997(m, f)
	a = m.M
	al = ha
	goto N
bd:
	b6 = 9221120237041090560
	goto be
o:
	am = b7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto O
bf:
	if base.F64_ge(g, float64(0)) == 0 {
		goto cg
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto o
	}
cg:
	hb = Fn9997(m, g)
	a = m.M
	am = hb
	goto O
bg:
	ca = 9221120237041090560
	goto bh
p:
	an = cb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto P
bi:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ch
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto p
	}
ch:
	hc = Fn9997(m, h)
	a = m.M
	an = hc
	goto P
bj:
	ce = 9221120237041090560
	goto bk
q:
	ao = cf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto Q
bl:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto q
	}
ci:
	hd = Fn9997(m, i)
	a = m.M
	ao = hd
	goto Q
bm:
	ci = 9221120237041090560
	goto bn
R:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hp
	Fn9558(m, b+2288, b+736, b+720)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if W < 6 {
		goto r
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iF) == 0) != 0 {
		goto r
	}
	if W|128 == 195 {
		goto r
	}
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cj
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hr
	ck = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	Fn9293(m, b+2272, b+704, b+688)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto bo
z:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hA
	Fn9558(m, b+2256, b+1456, b+1440)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cn
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hB
	X = base.I32_wrap_i64(cn)
	if X < 6 {
		goto c
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iH) == 0) != 0 {
		goto c
	}
	if X|128 == 195 {
		goto c
	}
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = co
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hD
	cp = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = co
	Fn9293(m, b+2384, b+1424, b+1408)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aG
d:
	ap = ct<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto A
aH:
	if base.F64_ge(j, float64(0)) == 0 {
		goto cj
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
cj:
	hL = Fn9997(m, j)
	a = m.M
	ap = hL
	goto A
aI:
	cw = 9221120237041090560
	goto aJ
e:
	aq = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto B
aK:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ck
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ck:
	hM = Fn9997(m, k)
	a = m.M
	aq = hM
	goto B
aL:
	cA = 9221120237041090560
	goto aM
f:
	ar = cB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto C
aN:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
cl:
	hN = Fn9997(m, l)
	a = m.M
	ar = hN
	goto C
aO:
	cE = 9221120237041090560
	goto aP
g:
	as = cF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto D
aQ:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
cm:
	hO = Fn9997(m, n)
	a = m.M
	as = hO
	goto D
aR:
	cI = 9221120237041090560
	goto aS
h:
	at = cJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto E
aT:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cn
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
cn:
	hP = Fn9997(m, o)
	a = m.M
	at = hP
	goto E
aU:
	cM = 9221120237041090560
	goto aV
i:
	au = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto F
aW:
	if base.F64_ge(p, float64(0)) == 0 {
		goto co
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto i
	}
co:
	hQ = Fn9997(m, p)
	a = m.M
	au = hQ
	goto F
aX:
	cQ = 9221120237041090560
	goto aY
G:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h2
	Fn9558(m, b+2288, b+1280, b+1264)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if Y < 6 {
		goto j
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iL) == 0) != 0 {
		goto j
	}
	if Y|128 == 195 {
		goto j
	}
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cR
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h4
	cS = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cR
	Fn9293(m, b+2272, b+1248, b+1232)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto H
	goto H
}
func Fn6103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var bE, a, bF, bG, d, i, f, bH, bI, bJ, bK, bL, bM, z, bN, bO int32
	var A, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, B, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, C, D, j, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, k int32
	var l, E, cv, cw, cx, cy, cz, cA, cB, n, o, F, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, G, cR, cS, cT, p int32
	var q, H, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, I, c6 int32
	var r, s, J, c7, c8, c9, da, db, dc int32
	var c, K, L, dd, de, df, dg, dh, di, dj, dk, N, dl, dm, dn, do int64
	var g, O, P, Q, R, S, dp, dq, dr, ds, t, dt, du, dv, dw, dx int64
	var dy, dz, dA, T, dB, dC, U, V, W, X, dD, dE, dF, dG, Y, Z int64
	var aa, ab, dH, dI, dJ, dK, u, dL, dM, dN, dO, dP, dQ, ac, ad, ae int64
	var af, dR, dS, dT, dU, ag, e, dV, dW, dX, ah, ai, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aj, ak, ec, ed, ee, ef int64
	var eg, eh, ei, ej, al, ek, el, am, an, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ao, ap, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, aq, ar, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, v, eW, eX, eY, eZ, e0, as, at, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, au, fl, fm int64
	var fn, fo, fp, av, aw, ax, ay, fq, fr, fs, ft, az, aA, fu, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, aB, fG, fH, fI, fJ, fK, fL int64
	var fM, w, fN, fO, fP, fQ, fR, x, aC, fS, fT, aD, aE, aF, fU, fV int64
	var fW, fX, aG, fY, fZ, f0, y, f1, f2, f3, aH, aI, aJ, aK, h, aL int64
	var aM, aN, aO, f4, aP, aQ, aR, aS, aT, f5, f6, f7, f8, f9, ga, gb int64
	var aU, aV, aW, gc, gd, aX, ge, gf, gg, gh, gi, gj, gk, aY, aZ, a0 int64
	var a1, gl, gm, a2, a3, gn, gp, gq, gr, gs, a4, a5, a6, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, a7, a8, gD, gE, gF, gG, gH, a9, ba int64
	var bb, gI, gJ, gK, gL, bc, gM, gN, gO, gP, gQ, bd, be, bf, bg, bh int64
	var bi, bj, bk, gR, gS, gT, gU, bl, bm, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4 int64
	var g5, g6, bn, bo, g7, bp, bq, br, g8, bs, bt, bu, bv, g9, bw, bx float64
	var ha, by, bz, hb, bA, bB, bC, bD, hc float64
	bE = m.G0
	a = bE - 4768
	m.G0 = a
	if 33030144 <= uint32(a+2704) {
		goto i
	}
	bF = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bF-(a+2704)) < 131073 {
		goto i
	}
	Fn8678(m, a+2704)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	i = Fn10114(m, l2, 2)
	b = m.M
	f = d + i
	g5 = *(*float64)(unsafe.Add(b, uint32(l5)))
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = g5
	K = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto w
	}
	Fn10056(m, i)
	b = m.M
w:
	g6 = *(*float64)(unsafe.Add(b, uint32(l6)))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = g6
	L = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+32)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto x
	}
	Fn10056(m, i)
	b = m.M
x:
	dd = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = de
	Fn10157(m, a+2688, a+1968, 125304, 5434296)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dg
	bI = Fn10129(m, a+1952, 710520, 13)
	b = m.M
	if bI == 0 {
		goto c
	}
	dh = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = di
	Fn10157(m, a+2672, a+1936, 262976, 5434368)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dk
	Fn6096(m, a+4752, a+1920)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if 1 < uint64(N+-1) {
		goto y
	}
	bn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto j
	}
c:
	C = 0
	D = Fn10106(m, C, 2)
	b = m.M
	j = d + D
	*(*int32)(unsafe.Add(b, uint32(j))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(D)
	eU = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eV
	Fn10157(m, a+4752, a+1040, 710616, 5435808)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = v
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = eW
	if 1 < uint64(v+-1) {
		goto z
	}
	bu = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto k
	}
l:
	cw = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if cw == 0 {
		goto A
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aw
	ax = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ay
	Fn9303(m, a+4752, a+832, a+816, -378767545)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ft
	Fn10157(m, a+4752, a+800, 392, 5436096)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aA
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fx
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = az
	Fn9870(m, a+4752, a+784, a+768, a+752)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = fz
d:
	fL = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fM
	Fn10157(m, a+4752, a+672, 710640, 5436240)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = w
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = fN
	if 1 < uint64(w+-1) {
		goto B
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto m
	}
b:
	c8 = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if c8 == 0 {
		goto C
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = be
	bf = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bg
	Fn9303(m, a+4752, a+128, a+112, -2121884290)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bi
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bj
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bh
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gS
	Fn9870(m, a+4752, a+96, a+80, a+64)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = gU
D:
	dc = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if dc == 0 {
		goto E
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g2
	Fn10004(m, l0, a+16, a)
	b = m.M
e:
	m.G0 = a + 4768
	return
a:
	return
j:
	dn = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = do
	Fn10157(m, a+4752, a+1888, 262976, 5434440)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = g
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = O
	if g == 0 {
		goto n
	}
	g7 = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	z = base.I32_trunc_sat_f64_u(g7)
	if g != 7 {
		goto F
	}
	if z == 0 {
		goto n
	}
F:
	bN = *(*int32)(unsafe.Add(b, _consts[13]))
	bO = Fn10113(m, bN+7567, i)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(bO)
	A = base.I32_wrap_i64(g)
	if A == 81 {
		goto G
	}
	if A != 72 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(b, uint32(d+z)+12))
	if bP == 0 {
		goto I
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = P
	Fn10157(m, a+2576, a+1728, 97256, 5435232)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = R
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ds
	Fn9870(m, a+2608, a+1712, a+1696, a+1680)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
J:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = dy
o:
	ac = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ad
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ae
	af = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = af
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dS
	Fn8869(m, a+4752, a+1552, a+1536, a+1520)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = dU
	b1 = *(*int32)(unsafe.Add(b, _consts[26]))
	if b1 != 0 {
		br = float64(87744)
		goto K
	}
	b2 = Fn9340(m)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	br = base.F64_convert_i32_u(b2)
K:
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = br
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ag
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ag
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dX
	Fn9128(m, a+2656, a+1504, a+1488, a+1472, a+1456)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(a)+2664))
	if B == 81 {
		goto L
	}
	if B != 72 {
		goto M
	}
	g8 = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	b5 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(g8))+12))
	if b5 == 0 {
		goto N
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ah
	Fn10157(m, a+2592, a+1280, 97264, 5435376)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d1
	Fn10157(m, a+2560, a+1264, 710592, 5435448)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d7
	Fn9870(m, a+4752, a+1248, a+1232, a+1216)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = d9
O:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eh
p:
	ck = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if ck == 0 {
		goto P
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eR
	Fn10004(m, l0, a+1072, a+1056)
	b = m.M
	goto e
y:
	if N == 0 {
		goto c
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dm
	bL = Fn10003(m, a+1904)
	b = m.M
	if bL == 0 {
		goto c
	}
	goto j
q:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = dQ
	goto o
f:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = u
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = u
	Fn9106(m, a+2608, a+1776, a+1760, a+1744)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto q
n:
	Fn10017(m, 42, 97192)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = Y
	Fn10157(m, a+2528, a+1616, 97256, 6289584)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aa
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dK
	Fn9870(m, a+2624, a+1600, a+1584, a+1568)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto o
G:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dA
	Fn8778(m, a+2464, a+1872)
	b = m.M
	T = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if 1 < uint64(T+-1) {
		goto Q
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto r
	}
	goto f
I:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = t
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = t
	Fn8733(m, a+2608, a+1664, a+1648, a+1632)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto J
r:
	U = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = U
	Fn10157(m, a+2576, a+1840, 97256, 5435304)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = W
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dG
	Fn9870(m, a+2608, a+1824, a+1808, a+1792)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto q
Q:
	if T == 0 {
		goto f
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dC
	bT = Fn10003(m, a+1856)
	b = m.M
	if bT == 0 {
		goto f
	}
	goto r
s:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eN
	goto p
g:
	eG = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eH
	Fn10157(m, a+4752, a+1328, 710592, 5435736)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ar
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aq
	Fn9179(m, a+4752, a+1312, a+1296)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = eL
	goto s
M:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ao
	Fn10157(m, a+2512, a+1152, 97264, 6289656)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ez
	Fn10157(m, a+2496, a+1136, 710592, 6289728)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eF
	Fn9870(m, a+2640, a+1120, a+1104, a+1088)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto p
L:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ej
	Fn8778(m, a+2352, a+1440)
	b = m.M
	al = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	if 1 < uint64(al+-1) {
		goto R
	}
	bs = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto t
	}
	goto g
N:
	ea = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eb
	Fn10157(m, a+4752, a+1200, 710592, 5435520)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ak
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aj
	Fn9192(m, a+4752, a+1184, a+1168)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ef
	goto O
t:
	am = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = am
	Fn10157(m, a+2592, a+1408, 97264, 5435592)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ep
	Fn10157(m, a+2560, a+1392, 710592, 5435664)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ev
	Fn9870(m, a+4752, a+1376, a+1360, a+1344)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ex
	goto s
R:
	if al == 0 {
		goto g
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = el
	cb = Fn10003(m, a+1424)
	b = m.M
	if cb == 0 {
		goto g
	}
	goto t
P:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eT
	goto e
k:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = e0
	g9 = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	cn = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(g9))+12))
	if cn == 0 {
		goto S
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = as
	Fn10157(m, a+2624, a+1008, 111680, 5435880)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e4
	Fn10157(m, a+2592, a+992, 392, 5435952)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e6
	Fn6100(m, a+2576, a+976)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fc
	Fn9870(m, a+2656, a+960, a+944, a+928)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
z:
	if v == 0 {
		goto l
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eY
	cm = Fn10003(m, a+1024)
	b = m.M
	if cm == 0 {
		goto l
	}
	goto k
S:
	fd = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fe
	Fn10157(m, a+2640, a+912, 392, 5436024)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fg
	Fn6100(m, a+4752, a+896)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fi
	cu = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	k = Fn10049(m, cu, 72)
	b = m.M
	l = d + k
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = k + 16
	E = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = E
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fk
	Fn10109(m, k, E, a+880)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(k)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = au
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fn
	Fn9301(m, a+4752, a+864, a+848)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = fp
	goto d
A:
	fA = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fB
	Fn10157(m, a+4752, a+736, 392, 5436168)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = fD
	cB = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	n = Fn10049(m, cB, 72)
	b = m.M
	o = d + n
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = n + 16
	F = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = F
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fF
	Fn10109(m, n, F, a+720)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(n)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aB
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fI
	Fn9301(m, a+4752, a+704, a+688)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = fK
	goto d
m:
	fQ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fR
	Fn10157(m, a+4752, a+640, 430584, 5436312)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = x
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aC
	if base.I32_wrap_i64(x) != 0 {
		goto T
	}
	ha = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	if base.I32_trunc_sat_f64_u(ha) == 0 {
		goto b
	}
T:
	fS = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fT
	Fn10157(m, a+4752, a+624, 430584, 5436384)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aD
	Fn6096(m, a+4752, a+608)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if 1 < uint64(aF+-1) {
		goto U
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto u
	}
	goto b
B:
	if w == 0 {
		goto b
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fP
	cE = Fn10003(m, a+656)
	b = m.M
	if cE == 0 {
		goto b
	}
	goto m
u:
	fW = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fX
	Fn10157(m, a+4752, a+576, 430584, 5436456)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aG
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = fY
	if base.I32_wrap_i64(aG) != 72 {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 1
	hb = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	cK = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hb))))
	bA = base.F64_convert_i32_u(cK)
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = bA
	bC = bA
W:
	if base.F64_eq(bC, float64(1)) != 0 {
		goto v
	}
h:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = gk
	hc = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	cV = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hc))+12))
	if cV == 0 {
		goto X
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aY
	Fn10157(m, a+4752, a+496, 111680, 5436600)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = a0
	gl = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gm
	Fn10157(m, a+4752, a+480, 430584, 5436960)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = a3
	cY = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a3
	Fn6097(m, a+2576, cY, a+464)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if gn&4294967167 != 67 {
		goto Y
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = gq
Z:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4694351838089052160
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = 4683926956029247488
	Fn10143(m, a+2528, 3, a+2096)
	b = m.M
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gy
	Fn9870(m, a+4752, a+432, a+416, a+400)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = gA
	goto b
U:
	if aF == 0 {
		goto b
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fV
	cI = Fn10003(m, a+592)
	b = m.M
	if cI == 0 {
		goto b
	}
	goto u
v:
	f2 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = f3
	Fn10157(m, a+4752, a+544, 430584, 5436528)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aI
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aH
	Fn9878(m, a+4752, a+528, a+512)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_wrap_i64(h) != 1 {
		goto h
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	cO = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if cO == 0 {
		goto aa
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aM
	aN = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aO
	Fn9303(m, a+2608, a+288, a+272, -378767545)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = h
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f4
	Fn9072(m, a+2256, a+256)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4694351700650098688
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aQ
	G = a + 4752
	Fn10143(m, G, 3, a+2208)
	b = m.M
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aT
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f8
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aS
	Fn9870(m, G, a+240, a+224, a+208)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ga
	goto b
ab:
	if base.I32_wrap_i64(y) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(bB) != 1 {
		goto h
	}
	goto v
V:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f0
	Fn9872(m, a+4752, a+560)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = y
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = f1
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	if y != 1 {
		goto ab
	}
	bC = bB
	goto W
aa:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = h
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gb
	Fn9072(m, a+2256, a+192)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aV
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = 4694351700650098688
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aU
	Fn10143(m, a+2608, 3, a+2160)
	b = m.M
	cT = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	p = Fn10049(m, cT, 72)
	b = m.M
	q = d + p
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = p + 16
	H = 0
	*(*int32)(unsafe.Add(b, uint32(q))) = H
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gd
	Fn10109(m, p, H, a+176)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(q))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(p)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aX
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gg
	Fn9301(m, a+4752, a+160, a+144)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gi
	goto b
X:
	gB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gC
	Fn10157(m, a+4752, a+384, 430584, 5437032)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = a8
	c3 = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a8
	Fn6097(m, a+2624, c3, a+368)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if gD&4294967167 != 67 {
		goto ac
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = gF
ad:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 4694351838089052160
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = 4683926956029247488
	I = a + 4752
	Fn10143(m, I, 3, a+2048)
	b = m.M
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = gJ
	c6 = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	r = Fn10049(m, c6, 72)
	b = m.M
	s = d + r
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = r + 16
	J = 0
	*(*int32)(unsafe.Add(b, uint32(s))) = J
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gL
	Fn10109(m, r, J, a+336)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(s))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(r)
	bc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bc
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gO
	Fn9301(m, I, a+320, a+304)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = gQ
	goto b
Y:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gs
	Fn9072(m, a+4752, a+448)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto Z
ac:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gH
	Fn9072(m, a+4752, a+352)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ad
C:
	bl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bm
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bm
	Fn9192(m, a+4752, a+48, a+32)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = gY
	goto D
E:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(l0))) = g4
	goto e
}
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ce, b, cf, cg, ch, ci, cj, ck, cl, an, cm, cn, co, ao, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, ap, F, cJ, cK, aq, q, r, cL, s, G, cM, ar, as, at int32
	var cN, cO, cP, d, H, h, cQ, cR, cS, au, cT, cU, cV, av, t, cW int32
	var aw, cX, cY, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, ax, dh, di, dj, dk, dl, dm, ay, u, dn int32
	var v, I, do, az, aA, aB, dp, dq, dr, ds, aC, w, dt, x, J, du int32
	var aD, aE, aF, dv, dw, aG, y, dx, z, K, dy, aH, aI, aJ, dz, dA int32
	var dB int32
	var c, aK, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, L, dO int64
	var dP, dQ, aL, aM, dR, dS, i, N, aN, aO, aP, aQ, dT, dU, dV, dW int64
	var A, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aR, d7, d8, aS, aT int64
	var d9, ea, eb, ec, ed, ee, aU, aV, aW, aX, ef, eg, eh, ei, ej, ek int64
	var B, el, em, en, eo, ep, eq, er, es, O, et, eu, ev, ew, ex, aY int64
	var aZ, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, P, eI, a0, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, Q, R, eX, eY int64
	var eZ, e0, a1, f, a2, a3, e1, a4, e2, e3, e4, S, e5, e6, e7, e8 int64
	var e9, a5, a6, fa, fb, fc, fd, a7, fe, ff, fg, fh, fi, a8, fj, T int64
	var U, fk, fl, fm, fn, a9, fo, fp, fq, fr, ba, fs, ft, bb, bc, fu int64
	var fv, bd, fw, V, W, fx, fy, fz, fA, be, fB, fC, bf, bg, fD, fE int64
	var bh, fF, bi, bj, fG, fH, bk, fI, X, Y, bl, C, fJ, bm, bn, fK int64
	var Z, D, bo, bp, bq, br, bs, fL, aa, bt, bu, bv, fM, ab, bw, bx int64
	var by, fN, ac, bz, bA, bB, fO, ad, bC, bD, bE, fP, ae, bF, bG, bH int64
	var bI, fQ, af, fR, fS, fT, fU, fV, fW, bJ, g, bK, bL, fX, bM, fY int64
	var fZ, f0, ag, f1, f2, f3, bN, bO, ah, ai, f4, f5, f6, f7, f8, f9 int64
	var bP, bQ, ga, gb, gc, gd, ge, gf, gg, gh, bR, bS, bT, gi, gj, gk int64
	var gl, gm, gn, gp, bU, gq, gr, gs, gt, gu, gv, gw, gx, aj, ak, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, al, am, gI, gJ, gK, gL, bV int64
	var gM, gN, gO, bW, bX, bY, bZ, b0, b1, gP, gQ, gR, b2, b3, gS, E float64
	var gT, b4, b5, b6, b7, gU, b8, b9, gV, gW, gX, j, k, l, n, o float64
	var p, ca, cb, gY, gZ, cc, cd, g0, g1, g2, g3 float64
	ce = m.G0
	b = ce - 4128
	m.G0 = b
	if 33030144 <= uint32(b+2080) {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cf-(b+2080)) < 131073 {
		goto s
	}
	Fn8678(m, b+2080)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
s:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aK == c {
		goto t
	}
	if aK != 7 {
		goto Q
	}
	gM = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(gM) == 0 {
		goto t
	}
Q:
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dD
	Fn10157(m, b+2048, b+1472, 430200, 3692112)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dH
	Fn10157(m, b+2016, b+1456, 430136, 3692184)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dL
	Fn10157(m, b+1984, b+1440, 430152, 3692256)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dN
	L = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = L
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dO
	if L == 0 {
		goto u
	}
	if L != 7 {
		goto R
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(gN) == 0 {
		goto u
	}
R:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dQ
	Fn10157(m, b+1744, b+1424, 268120, 3692328)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aL
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dS
	Fn10157(m, b+1744, b+1408, 430584, 3692400)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = N
	if i == 0 {
		goto v
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	an = base.I32_trunc_sat_f64_u(gO)
	if i != 7 {
		goto S
	}
	if an == 0 {
		goto v
	}
S:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[13]))
	co = Fn10113(m, cn+2630, cm)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(co)
	ao = base.I32_wrap_i64(i)
	if ao == 81 {
		goto T
	}
	if ao != 72 {
		goto U
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+an)+12))
	if cr == cp {
		goto V
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aN
	Fn10157(m, b+1872, b+1248, 296120, 3692688)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aP
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dW
	Fn9870(m, b+1904, b+1232, b+1216, b+1200)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
W:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d4
w:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = O
	et = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = et
	if 1 < uint64(O+-1) {
		goto X
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto x
	}
b:
	cP = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	gR = *(*float64)(unsafe.Add(a, uint32(l3)))
	H = base.I32_trunc_sat_f64_u(gR)
	h = d + H
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cQ == cP {
		goto Y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cR != 0 {
		goto Z
	}
Y:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a1
d:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a3
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e1
	if base.I32_wrap_i64(a3) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(H)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a4
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e2
	Fn9424(m, b+1744, b+832, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e4
aa:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = S
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e5
	if 1 < uint64(S+-1) {
		goto ab
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) != 1 {
		goto g
	}
y:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fb
	av = 2
	Fn9120(m, b+1744, av)
	a = m.M
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fd
	gS = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	t = d + base.I32_trunc_sat_f64_u(gS)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4607182418800017408
	cW = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(cW)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if aw != 0 {
		goto ac
	}
	cX = Fn10115(m, 430592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(cX)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fg
	Fn9394(m, b+1744, b+784, 2253336, b+768)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
ad:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	E = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = E
	e = d + l1
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	gT = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a8
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fj
	Fn10157(m, b+1744, b+752, 105664, 3693048)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fn
	Fn9870(m, b+1648, b+736, b+720, b+704)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(a9+-1) {
		goto ae
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto z
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = E
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	gV = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fF
	Fn10157(m, b+1744, b+496, 430616, 3693264)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = E
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bi
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	gW = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fI
	Fn10157(m, b+1744, b+480, 429912, 3693336)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = X
	gX = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = gX
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bl
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	Fn9870(m, b+1744, b+464, b+448, b+432)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	j = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fK
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	l = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	Fn10157(m, b+1744, b+416, 430584, 3693408)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = D
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	n = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto h
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto af
	}
	br = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(br) {
		goto ag
	}
	bs = br
ah:
	aa = bs
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aa
	bt = bm + -1
	if 3 < uint64(bt) {
		goto i
	}
	switch base.I32_wrap_i64(bt) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ai
	}
	bu = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bu) {
		goto aj
	}
	bv = bu
ak:
	ab = bv
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ab
	bw = Z + -1
	if 3 < uint64(bw) {
		goto j
	}
	switch base.I32_wrap_i64(bw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto al
	}
	bx = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bx) {
		goto am
	}
	by = bx
an:
	ac = by
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ac
	bz = bn + -1
	if 3 < uint64(bz) {
		goto k
	}
	switch base.I32_wrap_i64(bz) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ao
	}
	bA = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bA) {
		goto ap
	}
	bB = bA
aq:
	ad = bB
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ad
	bC = bo + -1
	if 3 < uint64(bC) {
		goto l
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ar
	}
	bD = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bD) {
		goto as
	}
	bE = bD
at:
	ae = bE
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ae
	p = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto m
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto au
	}
	bH = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bH) {
		goto av
	}
	bI = bH
aw:
	af = bI
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = af
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fW
	Fn9895(m, b+1744, b+400, b+384, b+368, 6, b+1504)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if de == 0 {
		goto ax
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if df != 0 {
		goto ay
	}
ax:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bJ
e:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bL
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fX
	if base.I32_wrap_i64(bL) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(H)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bM
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fY
	Fn9424(m, b+1744, b+352, 0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f0
az:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ag
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f1
	if 1 < uint64(ag+-1) {
		goto aA
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) != 1 {
		goto n
	}
G:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bU+-1) {
		goto aB
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto H
	}
o:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	m.G0 = b + 4128
	return
a:
	return
I:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = es
	goto w
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = B
	el = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = B
	Fn9626(m, b+1744, b+1296, b+1280, b+1264)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eq
	goto I
v:
	Fn10017(m, 42, 97192)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96968)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96968)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aU
	Fn10157(m, b+1792, b+1136, 296120, 6213048)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aW
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ei
	Fn9870(m, b+1744, b+1120, b+1104, b+1088)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ek
	goto w
T:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d6
	Fn8778(m, b+1712, b+1392)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(aR+-1) {
		goto aC
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto J
	}
	goto p
V:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = A
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = A
	Fn8725(m, b+1744, b+1184, b+1168, b+1152)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d2
	goto W
J:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aS
	Fn10157(m, b+1776, b+1360, 296120, 6212976)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ee
	Fn9870(m, b+1856, b+1344, b+1328, b+1312)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto I
aC:
	if aR == 0 {
		goto p
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d8
	cv = Fn10003(m, b+1376)
	a = m.M
	if cv == 0 {
		goto p
	}
	goto J
x:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ex
	Fn10157(m, b+1744, b+1056, 217480, 3692760)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aY
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ez
	Fn9881(m, b+1840, b+1040, b+1024)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eD
	Fn9878(m, b+1744, b+1008, b+992)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eH
	Fn10157(m, b+1744, b+976, 183536, 3692832)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = P
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eI
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if a0 != 1 {
		goto aD
	}
	if P != 1 {
		goto b
	}
	if base.F64_eq(b0, b1) != 0 {
		goto f
	}
	goto b
X:
	if O == 0 {
		goto b
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ev
	cE = Fn10003(m, b+1072)
	a = m.M
	if cE == 0 {
		goto b
	}
	goto x
f:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eS
	aq = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	gP = *(*float64)(unsafe.Add(a, uint32(l2)))
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eT == 7 {
		goto aE
	}
	r = aq
aF:
	if r == 0 {
		s = aq
		goto aG
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+6)))
	s = cL
aG:
	if s == 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(q+s<<2&28)+uint32(_consts[28])))
	if int32(uint32(G)>>16) != s {
		goto K
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	ar = q + cM
	as = G & 65535
	at = as << 3
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eU
	gQ = *(*float64)(unsafe.Add(a, uint32(ar+at+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gQ
aH:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e0
	Fn9870(m, b+1744, b+880, b+864, b+848)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
aD:
	ap = base.I32_wrap_i64(P)
	F = base.I32_wrap_i64(a0)
	if F&-129 != 67 {
		goto aI
	}
	if ap&-129 == 67 {
		goto aJ
	}
aI:
	if F != ap {
		goto b
	}
	if F != 4 {
		goto aK
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eM
	cJ = Fn10146(m, b+960, b+944)
	a = m.M
	if cJ == 0 {
		goto f
	}
	goto b
aJ:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eQ
	cK = Fn10130(m, b+928, b+912)
	a = m.M
	if cK == 0 {
		goto b
	}
	goto f
aK:
	if base.I32_trunc_sat_f64_u(b0) == base.I32_trunc_sat_f64_u(b1) {
		goto f
	}
	goto b
aE:
	r = base.I32_trunc_sat_f64_u(gP)
	goto aF
K:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eW
	Fn9162(m, b+1744, b+896, 430400, 3692904)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aH
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+cS)))
	if f == 0 {
		a2 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a2
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a2
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		au = b + 1744
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
g:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e9
	Fn10157(m, b+1744, b+800, 142488, 3692976)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a5
	goto y
ab:
	if S == 0 {
		goto g
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e7
	cU = Fn10003(m, b+816)
	a = m.M
	if cU != 0 {
		goto y
	}
	goto g
ac:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aw)
	goto ad
z:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fr
	Fn10157(m, b+1888, b+672, 130528, 3693120)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(ba+-1) {
		goto aL
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto L
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = E
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	gU = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bd
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fw
	Fn10157(m, b+1744, b+608, 106192, 3693192)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fA
	Fn9870(m, b+1616, b+592, b+576, b+560)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(be+-1) {
		goto aM
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) != 1 {
		goto r
	}
	goto c
ae:
	if a9 == 0 {
		goto c
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fp
	c1 = Fn10003(m, b+688)
	a = m.M
	if c1 == 0 {
		goto c
	}
	goto z
L:
	bb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bb
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bc
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	Fn9166(m, b+1744, b+640, 130592, b+624, 2253408, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto q
aL:
	if ba == 0 {
		goto q
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ft
	c3 = Fn10003(m, b+656)
	a = m.M
	if c3 == 0 {
		goto q
	}
	goto L
r:
	bf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bf
	bg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bg
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	Fn9166(m, b+1744, b+528, 136208, b+512, 2253480, 1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto c
aM:
	if be == 0 {
		goto r
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fC
	c7 = Fn10003(m, b+544)
	a = m.M
	if c7 != 0 {
		goto c
	}
	goto r
h:
	aa = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto A
af:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
aN:
	fL = Fn9997(m, o)
	a = m.M
	aa = fL
	goto A
ag:
	bs = 9221120237041090560
	goto ah
i:
	ab = bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto B
ai:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
aO:
	fM = Fn9997(m, j)
	a = m.M
	ab = fM
	goto B
aj:
	bv = 9221120237041090560
	goto ak
j:
	ac = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto C
al:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto j
	}
aP:
	fN = Fn9997(m, l)
	a = m.M
	ac = fN
	goto C
am:
	by = 9221120237041090560
	goto an
k:
	ad = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto D
ao:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto k
	}
aQ:
	fO = Fn9997(m, k)
	a = m.M
	ad = fO
	goto D
ap:
	bB = 9221120237041090560
	goto aq
l:
	ae = bo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto E
ar:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto l
	}
aR:
	fP = Fn9997(m, n)
	a = m.M
	ae = fP
	goto E
as:
	bE = 9221120237041090560
	goto at
m:
	af = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto F
au:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto m
	}
aS:
	fQ = Fn9997(m, p)
	a = m.M
	af = fQ
	goto F
av:
	bI = 9221120237041090560
	goto aw
ay:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+dg)))
	if g == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bK
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bK
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		ax = b + 1744
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bN
	Fn10157(m, b+1744, b+320, 430632, 3693480)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f7
	Fn9870(m, b+1744, b+304, b+288, b+272)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f9
	Fn10157(m, b+1744, b+256, 430656, 3693552)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gd
	Fn9873(m, b+1744, b+240, b+224, b+208)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ay = 0
	gY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ge == 7 {
		goto aU
	}
	u = ay
aV:
	if u == 0 {
		v = ay
		goto aW
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = dn
aW:
	if v == 0 {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+v<<2&28)+uint32(_consts[29])))
	if int32(uint32(I)>>16) != v {
		goto M
	}
	do = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	az = d + do
	aA = I & 65535
	aB = aA << 3
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gf
	gZ = *(*float64)(unsafe.Add(a, uint32(az+aB+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gZ
aX:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bR
	Fn10157(m, b+1744, b+176, 183536, 3693696)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bT
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gi
	if base.I32_wrap_i64(bT) == 0 {
		goto aT
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gm
	Fn9166(m, b+1744, b+160, 368, b+144, 3693768, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gp
	goto G
aA:
	if ag == 0 {
		goto n
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f3
	di = Fn10003(m, b+336)
	a = m.M
	if di != 0 {
		goto G
	}
	goto n
aU:
	u = base.I32_trunc_sat_f64_u(gY)
	goto aV
M:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gh
	Fn9162(m, b+1744, b+192, 430200, 3693624)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aX
H:
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gt
	aC = 0
	g0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gu == 7 {
		goto aY
	}
	w = aC
aZ:
	if w == 0 {
		x = aC
		goto a0
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(d+w)+6)))
	x = dt
a0:
	if x == 0 {
		goto N
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+x<<2&28)+uint32(_consts[30])))
	if int32(uint32(J)>>16) != x {
		goto N
	}
	du = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	aD = d + du
	aE = J & 65535
	aF = aE << 3
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gv
	g1 = *(*float64)(unsafe.Add(a, uint32(aD+aF+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = g1
a1:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gB
	Fn9870(m, b+1744, b+96, b+80, b+64)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gD
	aG = 0
	g2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gE == 7 {
		goto a2
	}
	y = aG
a3:
	if y == 0 {
		z = aG
		goto a4
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(d+y)+6)))
	z = dx
a4:
	if z == 0 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+z<<2&28)+uint32(_consts[31])))
	if int32(uint32(K)>>16) != z {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d+y)+12))
	aH = d + dy
	aI = K & 65535
	aJ = aI << 3
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gF
	g3 = *(*float64)(unsafe.Add(a, uint32(aH+aJ+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = g3
P:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gL
	Fn9870(m, b+1744, b+32, b+16, b)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto o
aB:
	if bU == 0 {
		goto o
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gr
	ds = Fn10003(m, b+128)
	a = m.M
	if ds == 0 {
		goto o
	}
	goto H
aY:
	w = base.I32_trunc_sat_f64_u(g0)
	goto aZ
N:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gx
	Fn9162(m, b+1744, b+112, 430472, 3693840)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto a1
a2:
	y = base.I32_trunc_sat_f64_u(g2)
	goto a3
O:
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	Fn9162(m, b+1744, b+48, 430520, 3693912)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto P
	goto P
}
func Fn7776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ce, b, cf, cg, ch, an, c, f, ci, g, I, cj, ao, ap, aq, ck int32
	var cl, cm, cn, ar, h, co, i, J, cp, as, at, au, cq, cr, av, j int32
	var cs, k, K, ct, aw, ax, ay, cu, cv, cw, cx, az, l, cy, n, L int32
	var cz, aA, aB, aC, cA, cB, cC, cD, cE, cF, cG, cH, aD, o, cI, p int32
	var N, cJ, aE, aF, aG, cK, cL, aH, q, cM, r, O, cN, aI, aJ, aK int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aL, s, cZ, t, P int32
	var c0, aM, aN, aO, c1, c2, aP, u, c3, v, Q, c4, aQ, aR, aS, c5 int32
	var c6, e, c7, aT, c8, aU, c9, da, db, dc, dd, de, df, dg, dh, aV int32
	var aW, aX, aY, aZ, di, dj, dk, dl, dm, dn, do, dp, dq, a0, dr, ds int32
	var dt, a1, w, du, x, R, dv, a2, a3, a4, dw, dx, dy, dz, a5, y int32
	var dA, z, S, dB, a6, a7, a8, dC, dD, dE, dF, a9, A, dG, B, T int32
	var dH, ba, bb, bc, dI, dJ, bd, C, dK, D, U, dL, be, bf, bg, dM int32
	var dN, bh, E, dO, F, V, dP, bi, bj, bk, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, bl, G, dY, H, W, dZ, bm, bn, bo, d0, d1, d2, d3, d4 int32
	var d, d5, d6, d7, d8, d9, ea, eb, ec, bp, bq, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, br, bs, ep, eq, er, es, et, eu, bt int64
	var bu, ev, ew, bv, bw, ex, ey, bx, ez, eA, eB, eC, eD, eE, eF, eG int64
	var by, bz, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bA, eR, eS, bB int64
	var eT, eU, eV, eW, eX, eY, X, Y, bC, bD, eZ, e0, e1, e2, e3, e4 int64
	var bE, bF, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, Z, aa, bG, bH int64
	var fL, fM, fN, fO, fP, fQ, bI, bJ, fR, fS, ab, fT, fU, fV, fW, fX int64
	var bK, bL, fY, fZ, ac, bM, f0, f1, f2, f3, bN, f4, f5, bO, f6, f7 int64
	var f8, f9, ga, bP, bQ, bR, gb, gc, gd, ge, gf, gg, bS, gh, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, bT, gy, gz int64
	var gA, gB, gC, bU, bV, bW, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, ad, ae, bX, bY int64
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, af, ag, bZ, b0, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, ah, ai, hz, hA, hB, hC, hD, hE int64
	var hF, hG, b1, b2, hH, hI, hJ, hK, hL, hM, aj, ak, b3, b4, hN, hO int64
	var b5, b6, hP, hQ, hR, hS, hT, hU, hV, hW, b7, b8, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, al, am, b9, ca, ib, ic int64
	var id, ie int64
	var ig, ih, ii, ij, ik, il, cb, cc, im, in, io, ip, iq, ir, is, it float64
	var iu, iv, cd, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI float64
	var iJ, iK float64
	ce = m.G0
	b = ce - 4096
	m.G0 = b
	if 33030144 <= uint32(b+2032) {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cf-(b+2032)) < 131073 {
		goto b
	}
	Fn8678(m, b+2032)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d6
	Fn9907(m, b+4080, b+1616)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d8
	an = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ig = *(*float64)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d9 == 7 {
		goto y
	}
	f = an
z:
	if f == 0 {
		g = an
		goto A
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ci
A:
	if g == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[32])))
	if int32(uint32(I)>>16) != g {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ao = c + cj
	ap = I & 65535
	aq = ap << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ea
	ih = *(*float64)(unsafe.Add(a, uint32(ao+aq+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = ih
B:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bp
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ee
	Fn9881(m, b+1968, b+1584, b+1568)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if cm == 0 {
		goto C
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ei
	Fn9166(m, b+1952, b+1552, 111736, b+1536, 3121656, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ek
	ar = 0
	ii = *(*float64)(unsafe.Add(a, uint32(l1)))
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if el == 7 {
		goto D
	}
	h = ar
E:
	if h == 0 {
		i = ar
		goto F
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = co
F:
	if i == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(J)>>16) != i {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	as = c + cp
	at = J & 65535
	au = at << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = em
	ij = *(*float64)(unsafe.Add(a, uint32(as+au+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = ij
G:
	br = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = br
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eq
	Fn9881(m, b+1936, b+1504, b+1488)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	av = 0
	ik = *(*float64)(unsafe.Add(a, uint32(l1)))
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if er == 7 {
		goto H
	}
	j = av
I:
	if j == 0 {
		k = av
		goto J
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cs
J:
	if k == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[34])))
	if int32(uint32(K)>>16) != k {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aw = c + ct
	ax = K & 65535
	ay = ax << 3
	es = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = es
	il = *(*float64)(unsafe.Add(a, uint32(aw+ay+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = il
K:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bt
	ev = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ew
	Fn9881(m, b+1920, b+1456, b+1440)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bv
	bw = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bw
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bv
	Fn9906(m, b+1792, b+1424, b+1408)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(bx+-1) {
		goto L
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto f
	}
g:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if cG == 0 {
		goto M
	}
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bA
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eS
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bA
	Fn9166(m, b+2000, b+1296, 127936, b+1280, 3122016, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
N:
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eU
	aD = 0
	io = *(*float64)(unsafe.Add(a, uint32(l1)))
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eV == 7 {
		goto O
	}
	o = aD
P:
	if o == 0 {
		p = aD
		goto Q
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cI
Q:
	if p == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[35])))
	if int32(uint32(N)>>16) != p {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aE = c + cJ
	aF = N & 65535
	aG = aF << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = eW
	ip = *(*float64)(unsafe.Add(a, uint32(aE+aG+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = ip
R:
	X = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = X
	bC = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Y
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bC
	Fn9870(m, b+4080, b+1248, b+1232, b+1216)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aH = 0
	iq = *(*float64)(unsafe.Add(a, uint32(l1)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e1 == 7 {
		goto S
	}
	q = aH
T:
	if q == 0 {
		r = aH
		goto U
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cM
U:
	if r == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[36])))
	if int32(uint32(O)>>16) != r {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aI = c + cN
	aJ = O & 65535
	aK = aJ << 3
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = e2
	ir = *(*float64)(unsafe.Add(a, uint32(aI+aK+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = ir
V:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bE
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e6
	Fn9881(m, b+1904, b+1184, b+1168)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fa
	Fn10157(m, b+1984, b+1152, 135176, 3122232)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if cR == 0 {
		goto W
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fe
	Fn9166(m, b+4080, b+1136, 135176, b+1120, 3122304, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fk
	Fn10157(m, b+4080, b+1104, 158320, 3122376)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fm
	cU = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if cU == 0 {
		goto X
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fq
	Fn9166(m, b+4080, b+1088, 158320, b+1072, 3122448, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fw
	Fn10157(m, b+4080, b+1056, 250776, 3122520)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fy
	cX = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if cX == 0 {
		goto Y
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fC
	Fn9166(m, b+4080, b+1040, 111704, b+1024, 3122592, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fG
	aL = 0
	is = *(*float64)(unsafe.Add(a, uint32(l1)))
	fH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fH == 7 {
		goto Z
	}
	s = aL
aa:
	if s == 0 {
		t = aL
		goto ab
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cZ
ab:
	if t == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[37])))
	if int32(uint32(P)>>16) != t {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aM = c + c0
	aN = P & 65535
	aO = aN << 3
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fI
	it = *(*float64)(unsafe.Add(a, uint32(aM+aO+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = it
ac:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = Z
	bG = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bG
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aa
	fL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bG
	Fn9870(m, b+4080, b+992, b+976, b+960)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aP = 0
	iu = *(*float64)(unsafe.Add(a, uint32(l1)))
	fN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fN == 7 {
		goto ad
	}
	u = aP
ae:
	if u == 0 {
		v = aP
		goto af
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = c3
af:
	if v == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[38])))
	if int32(uint32(Q)>>16) != v {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aQ = c + c4
	aR = Q & 65535
	aS = aR << 3
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = fO
	iv = *(*float64)(unsafe.Add(a, uint32(aQ+aS+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = iv
ag:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bI
	fR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fS
	Fn9881(m, b+1888, b+928, b+912)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ab
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	e = base.I32_wrap_i64(fT)
	if uint32(e+-80) < 12 {
		goto l
	}
	if e == 195 {
		goto l
	}
	if e != 72 {
		goto ah
	}
l:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fV
	bN = ab
ai:
	if e != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	dd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cd))))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(dd)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 0
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bO
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if f6 != bO {
		goto al
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_le(ix, float64(0)) != 0 {
		goto m
	}
am:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bR
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	Fn9878(m, b+4080, b+800, b+784)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ge
	aV = 1
an:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gg
	aW = 0
	aX = aW
	aY = aW
	bS = bN
	aZ = aV
ao:
	di = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if di == 0 {
		goto ap
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gk
	Fn9166(m, b+4080, b+768, 127960, b+752, 3122808, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gp
	if aY == 0 {
		goto aq
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gr
	Fn9207(m, b+4080, b+656)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gt
	a0 = aX
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if dr == 0 {
		goto as
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gM
	Fn9166(m, b+4080, b+640, 135528, b+624, 3122880, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gO
	if (base.B2i32(bS != 0)|a0)&1 == 0 {
		goto at
	}
	Fn10117(m)
	a = m.M
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gQ
	Fn9116(m, b+4080, b+608)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
at:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gU
	a1 = 0
	iz = *(*float64)(unsafe.Add(a, uint32(l1)))
	gV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gV == 7 {
		goto au
	}
	w = a1
av:
	if w == 0 {
		x = a1
		goto aw
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = du
aw:
	if x == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[39])))
	if int32(uint32(R)>>16) != x {
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a2 = c + dv
	a3 = R & 65535
	a4 = a3 << 3
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = gW
	iA = *(*float64)(unsafe.Add(a, uint32(a2+a4+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = iA
ax:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ad
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bX
	bY = 4681838158814380032
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ae
	gZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g2
	Fn9876(m, b+4080, b+576, b+560, b+544, b+528)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g4
	dy = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if dy == 0 {
		goto ay
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g8
	Fn9166(m, b+1856, b+512, 127912, b+496, 3123024, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hc
	a5 = 0
	iB = *(*float64)(unsafe.Add(a, uint32(l1)))
	hd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hd == 7 {
		goto az
	}
	y = a5
aA:
	if y == 0 {
		z = a5
		goto aB
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dA
aB:
	if z == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[40])))
	if int32(uint32(S)>>16) != z {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a6 = c + dB
	a7 = S & 65535
	a8 = a7 << 3
	he = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = he
	iC = *(*float64)(unsafe.Add(a, uint32(a6+a8+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = iC
aC:
	af = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = af
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bZ
	b0 = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	hh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hk
	Fn9876(m, b+4080, b+464, b+448, b+432, b+416)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hm
	dE = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if dE == 0 {
		goto aD
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hq
	Fn9166(m, b+4080, b+400, 127912, b+384, 3123168, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hu
	a9 = 0
	iD = *(*float64)(unsafe.Add(a, uint32(l1)))
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hv == 7 {
		goto aE
	}
	A = a9
aF:
	if A == 0 {
		B = a9
		goto aG
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dG
aG:
	if B == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[41])))
	if int32(uint32(T)>>16) != B {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	ba = c + dH
	bb = T & 65535
	bc = bb << 3
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = hw
	iE = *(*float64)(unsafe.Add(a, uint32(ba+bc+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = iE
aH:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	hz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hC
	Fn9870(m, b+4080, b+352, b+336, b+320)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bd = 0
	iF = *(*float64)(unsafe.Add(a, uint32(l1)))
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hD == 7 {
		goto aI
	}
	C = bd
aJ:
	if C == 0 {
		D = bd
		goto aK
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dK
aK:
	if D == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[42])))
	if int32(uint32(U)>>16) != D {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	be = c + dL
	bf = U & 65535
	bg = bf << 3
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = hE
	iG = *(*float64)(unsafe.Add(a, uint32(be+bg+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = iG
aL:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	hH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hI
	Fn9881(m, b+4080, b+288, b+272)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bh = 0
	iH = *(*float64)(unsafe.Add(a, uint32(l1)))
	hJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hJ == 7 {
		goto aM
	}
	E = bh
aN:
	if E == 0 {
		F = bh
		goto aO
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dO
aO:
	if F == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[43])))
	if int32(uint32(V)>>16) != F {
		goto r
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bi = c + dP
	bj = V & 65535
	bk = bj << 3
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = hK
	iI = *(*float64)(unsafe.Add(a, uint32(bi+bk+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = iI
aP:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	Fn10157(m, b+4080, b+240, 261760, 3123456)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b3
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hO
	Fn10157(m, b+4080, b+224, 111736, 3123528)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	Fn10157(m, b+4080, b+208, 368, 3123600)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hS
	Fn10157(m, b+1840, b+192, 111736, 3123672)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hU
	Fn10157(m, b+1824, b+176, 128032, 3123744)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hW
	Fn10157(m, b+1808, b+160, 128016, 3123816)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b7
	b8 = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	Fn9933(m, b+4080, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h6
	bl = 0
	iJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	h7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h7 == 7 {
		goto aQ
	}
	G = bl
aR:
	if G == 0 {
		H = bl
		goto aS
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dY
aS:
	if H == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[44])))
	if int32(uint32(W)>>16) != H {
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bm = c + dZ
	bn = W & 65535
	bo = bn << 3
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = h8
	iK = *(*float64)(unsafe.Add(a, uint32(bm+bo+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = iK
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = am
	b9 = 4681616607221383168
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b9
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	ib = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ie
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d1 = m.ExcPending
	if d1 == 0 {
		m.G0 = b + 4096
		return
	}
a:
	return
y:
	f = base.I32_trunc_sat_f64_u(ig)
	goto z
c:
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ec
	Fn9162(m, b+4080, b+1600, 269720, 3121584)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto B
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 96824)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn10017(m, 42, 96824)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 96824)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	h = base.I32_trunc_sat_f64_u(ii)
	goto E
d:
	en = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eo
	Fn9162(m, b+4080, b+1520, 244960, 3121728)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto G
H:
	j = base.I32_trunc_sat_f64_u(ik)
	goto I
e:
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eu
	Fn9162(m, b+4080, b+1472, 244960, 3121800)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto K
f:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eC
	az = 0
	im = *(*float64)(unsafe.Add(a, uint32(l1)))
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eD == 7 {
		goto aU
	}
	l = az
aV:
	if l == 0 {
		n = az
		goto aW
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cy
aW:
	if n == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[45])))
	if int32(uint32(L)>>16) != n {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aA = c + cz
	aB = L & 65535
	aC = aB << 3
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = eE
	in = *(*float64)(unsafe.Add(a, uint32(aA+aC+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = in
aX:
	by = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = by
	eH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eI
	Fn9881(m, b+4080, b+1360, b+1344)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eK
	cC = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if cC == 0 {
		goto aT
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eO
	Fn9166(m, b+4080, b+1328, 127936, b+1312, 3121944, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eQ
	goto N
L:
	if bx == 0 {
		goto g
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eA
	cx = Fn10003(m, b+1392)
	a = m.M
	if cx == 0 {
		goto g
	}
	goto f
aU:
	l = base.I32_trunc_sat_f64_u(im)
	goto aV
u:
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eG
	Fn9162(m, b+4080, b+1376, 277256, 3121872)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto aX
O:
	o = base.I32_trunc_sat_f64_u(io)
	goto P
h:
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eY
	Fn9162(m, b+4080, b+1264, 268080, 3122088)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto R
S:
	q = base.I32_trunc_sat_f64_u(iq)
	goto T
i:
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e4
	Fn9162(m, b+4080, b+1200, 277296, 3122160)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto V
Z:
	s = base.I32_trunc_sat_f64_u(is)
	goto aa
j:
	fJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fK
	Fn9162(m, b+4080, b+1008, 268080, 3122664)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ac
ad:
	u = base.I32_trunc_sat_f64_u(iu)
	goto ae
k:
	fP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fQ
	Fn9162(m, b+4080, b+944, 277120, 3122736)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ag
ah:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fX
	Fn9115(m, b+4080, b+896)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bK
	Fn10116(m, b+880)
	a = m.M
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fZ
	iw = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	aT = base.I32_trunc_sat_f64_u(iw)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	bM = ac & 4294967295
	if bM != 0 {
		goto aY
	}
	if aT == 0 {
		bN = ac
		goto ai
	}
aY:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f1
	Fn9207(m, b+4080, b+864)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f3
	aU = 1
	aX = base.B2i32(bM == 0) | base.B2i32(aT != 0)
	aY = aU
	bS = ac
	aZ = aU
	goto ao
aj:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f5
	Fn9872(m, b+1872, b+848)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ak
m:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bP
	aV = 0
	goto an
al:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ga
	df = Fn10149(m, b+832, b+816)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if 1 < uint32(df) {
		goto am
	}
	goto m
v:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gI
	a0 = 0
	goto ar
w:
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bW
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	Fn9878(m, b+4080, b+688, b+672)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gG
	goto v
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if aZ == 0 {
		goto x
	}
	if e != 72 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	dl = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cd))))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(dl)
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4607182418800017408
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bT
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if gy != bT {
		goto a1
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_le(iy, float64(1)) == 0 {
		goto w
	}
x:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bU
	goto v
aZ:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gv
	Fn9872(m, b+4080, b+736)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gx
	goto a0
a1:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gC
	dn = Fn10149(m, b+720, b+704)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if 1 < uint32(dn) {
		goto w
	}
	goto x
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 42, 96824)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	w = base.I32_trunc_sat_f64_u(iz)
	goto av
n:
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gY
	Fn9162(m, b+4080, b+592, 245008, 3122952)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto ax
az:
	y = base.I32_trunc_sat_f64_u(iB)
	goto aA
o:
	hf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hg
	Fn9162(m, b+4080, b+480, 245008, 3123096)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aC
aE:
	A = base.I32_trunc_sat_f64_u(iD)
	goto aF
p:
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hy
	Fn9162(m, b+4080, b+368, 245744, 3123240)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aH
aI:
	C = base.I32_trunc_sat_f64_u(iF)
	goto aJ
q:
	hF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hG
	Fn9162(m, b+4080, b+304, 268064, 3123312)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aL
aM:
	E = base.I32_trunc_sat_f64_u(iH)
	goto aN
r:
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hM
	Fn9162(m, b+4080, b+256, 268120, 3123384)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aP
aQ:
	G = base.I32_trunc_sat_f64_u(iJ)
	goto aR
s:
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ia
	Fn9162(m, b+4080, b+64, 245008, 3123888)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cP, b, cQ, cR, cS, ap, cT, cU, aq, cV, d, ar, o, cW, p, K int32
	var cX, as, at, au, cY, cZ, av, q, c0, r, L, c1, aw, ax, ay, c2 int32
	var c3, c4, c5, az, s, c6, t, N, c7, aA, aB, aC, c8, c9, aD, u int32
	var da, v, O, db, aE, aF, aG, dc, dd, c, aH, w, de, x, P, df int32
	var aI, aJ, aK, dg, dh, di, dj, aL, y, dk, z, Q, dl, aM, aN, aO int32
	var dm, dn, do, dp, aP, A, dq, B, R, dr, aQ, aR, aS, ds, dt, aT int32
	var C, du, D, S, dv, aU, aV, aW, dw, dx, aX, E, dy, F, T, dz int32
	var aY, aZ, a0, dA, dB, dC, dD, a1, G, dE, H, U, dF, a2, a3, a4 int32
	var dG, dH, dI, a5, I, dJ, J, V, dK, a6, a7, a8, dL, dM, dN, a9 int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, ba, dZ, d0, d1, d2 int32
	var d3, d4, d5, bb, d6, d7, d8, d9, ea, eb, ec int32
	var e, ed, ee, bc, ef, eg, eh, ei, ej, ek, el, em, W, X, bd, be int64
	var en, eo, ep, eq, er, es, bf, bg, bh, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, bi, bj, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var Y, Z, bk, bl, eO, eP, eQ, eR, aa, eS, eT, eU, eV, eW, eX, eY int64
	var bm, bn, ab, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ac, ad, bo, bp, ff, fg, fh, fi, fj, fk, bq, br, fl int64
	var fm, fn, fo, ae, fp, fq, fr, fs, ft, fu, fv, fw, fx, bs, bt, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, bu, bv, bw, fK, fL int64
	var bx, fM, fN, by, fO, fP, fQ, fR, fS, fT, bz, bA, fU, fV, bB, bC int64
	var bD, bE, bF, fW, af, bG, bH, bI, fX, ag, bJ, bK, bL, fY, ah, bM int64
	var bN, bO, bP, fZ, ai, f0, f1, f2, f3, f4, f5, f6, f7, bQ, bR, f8 int64
	var f9, bS, bT, bU, bV, bW, ga, aj, bX, bY, bZ, gb, ak, b0, b1, b2 int64
	var gc, al, b3, b4, b5, b6, gd, am, ge, gf, gg, gh, gi, gj, gk, gl int64
	var gm, gn, gp, gq, b7, b8, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA int64
	var gB, gC, b9, gD, gE, ca, gF, gG, gH, gI, an, ao, cb, cc, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, cd, ce, cf, cg, gR, gS, gT, gU, gV, gW int64
	var gX, gY, ch, ci, gZ, g0, g1, g2, g3, g4, g5, g6, cj, g7, g8, ck int64
	var g9, ha, cl, hb, hc, cm, cn, co, cp, hd, he, hf, hg, hh, hi, hj int64
	var hk, cq, cr, hl, hm, hn, ho, hp, hq, cs, ct, hr, hs, ht, hu, hv int64
	var hw, cu int64
	var cv, cw, hx, hy, hz, hA, cx, cy, hB, hC, hD, hE, hF, cz, cA, hG float64
	var hH, cB, cC, hI, hJ, hK, hL, hM, cD, cE, hN, hO, hP, hQ, cF, cG float64
	var hR, cH, cI, f, g, h, i, j, k, l, n, hS, cJ, cK, cL, cM float64
	var hT, cN, cO float64
	cP = m.G0
	b = cP - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1936) {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cQ-(b+1936)) < 131073 {
		goto r
	}
	Fn8678(m, b+1936)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
r:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ee
	Fn10157(m, b+1920, b+1504, 135208, 3841080)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bc+-1) {
		goto Z
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		d = ap
		goto s
	}
	c = ap
c:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eJ
	aH = 0
	hE = *(*float64)(unsafe.Add(a, uint32(l3)))
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eK == 7 {
		goto aa
	}
	w = aH
ab:
	if w == 0 {
		x = aH
		goto ac
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = de
ac:
	if x == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[46])))
	if int32(uint32(P)>>16) != x {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aI = c + df
	aJ = P & 65535
	aK = aJ << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eL
	hF = *(*float64)(unsafe.Add(a, uint32(aI+aK+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hF
ad:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Y
	bk = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bk
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Z
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bk
	Fn9870(m, b+4000, b+1264, b+1248, b+1232)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eR
	Fn10157(m, b+4000, b+1216, 135192, 3841584)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aa
	eS = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eS
	if 1 < uint64(aa+-1) {
		goto ae
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto u
	}
d:
	aX = 0
	hL = *(*float64)(unsafe.Add(a, uint32(l3)))
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fh == 7 {
		goto af
	}
	E = aX
ag:
	if E == 0 {
		F = aX
		goto ah
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dy
ah:
	if F == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[47])))
	if int32(uint32(T)>>16) != F {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	aY = c + dz
	aZ = T & 65535
	a0 = aZ << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fi
	hM = *(*float64)(unsafe.Add(a, uint32(aY+a0+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hM
ai:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bq
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fm
	Fn9881(m, b+4000, b+1024, b+1008)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fo
	Fn10157(m, b+4000, b+992, 111736, 3842016)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ae
	fp = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fp
	if 1 < uint64(ae+-1) {
		goto aj
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto w
	}
e:
	a5 = 0
	hP = *(*float64)(unsafe.Add(a, uint32(l3)))
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fG == 7 {
		goto ak
	}
	I = a5
al:
	if I == 0 {
		J = a5
		goto am
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = dJ
am:
	if J == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[48])))
	if int32(uint32(V)>>16) != J {
		goto x
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	a6 = c + dK
	a7 = V & 65535
	a8 = a7 << 3
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fH
	hQ = *(*float64)(unsafe.Add(a, uint32(a6+a8+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hQ
an:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	Fn10157(m, b+1904, b+864, 440760, 3842304)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(bw+-1) {
		goto ao
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(l1)
	ba = c + l1
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b9
	hS = *(*float64)(unsafe.Add(a, uint32(ba)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = hS
	if b9 != 6 {
		goto ap
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gE
	Fn8778(m, b+1584, b+432)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(ca+-1) {
		goto aq
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto A
	}
B:
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ch
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ci
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g3
	Fn9876(m, b+1840, b+304, b+288, b+272, b+256)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
ar:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g6
f:
	cj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(cj+-1) {
		goto as
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l6)))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto C
	}
b:
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ec == 0 {
		goto at
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hw
au:
	m.G0 = b + 4016
	return
a:
	return
D:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gC
	goto f
g:
	gm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gq
	Fn10157(m, b+1808, b+640, 111736, 3842520)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	b7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b7
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b8
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gA
	Fn9924(m, b+1840, b+624, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto D
av:
	Fn10017(m, 42, 96824)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ei
	ar = 0
	hx = *(*float64)(unsafe.Add(a, uint32(l3)))
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ej == 7 {
		goto ax
	}
	o = ar
ay:
	if o == 0 {
		p = ar
		goto az
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = cW
az:
	if p == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[49])))
	if int32(uint32(K)>>16) != p {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	as = d + cX
	at = K & 65535
	au = at << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ek
	hy = *(*float64)(unsafe.Add(a, uint32(as+au+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hy
aA:
	W = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = W
	bd = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = X
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bd
	Fn9870(m, b+4000, b+1456, b+1440, b+1424)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	av = 0
	hz = *(*float64)(unsafe.Add(a, uint32(l3)))
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ep == 7 {
		goto aB
	}
	q = av
aC:
	if q == 0 {
		r = av
		goto aD
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = c0
aD:
	if r == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[50])))
	if int32(uint32(L)>>16) != r {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	aw = d + c1
	ax = L & 65535
	ay = ax << 3
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eq
	hA = *(*float64)(unsafe.Add(a, uint32(aw+ay+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hA
aE:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bf
	Fn10157(m, b+1888, b+1392, 445024, 3841296)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(bh+-1) {
		goto aF
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) != 1 {
		goto h
	}
G:
	aD = 0
	hC = *(*float64)(unsafe.Add(a, uint32(l3)))
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eC == 7 {
		goto aG
	}
	u = aD
aH:
	if u == 0 {
		v = aD
		goto aI
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = da
aI:
	if v == 0 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+v<<2&28)+uint32(_consts[51])))
	if int32(uint32(O)>>16) != v {
		goto H
	}
	db = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	aE = d + db
	aF = O & 65535
	aG = aF << 3
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eD
	hD = *(*float64)(unsafe.Add(a, uint32(aE+aG+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hD
aJ:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bi
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eH
	Fn9881(m, b+4000, b+1312, b+1296)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	c = d
	goto c
Z:
	if bc == 0 {
		cT = *(*int32)(unsafe.Add(a, _consts[0]))
		c = cT
		goto c
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eg
	cU = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = Fn10003(m, b+1488)
	a = m.M
	if cV == cU {
		c = aq
		goto c
	}
	d = aq
	goto s
ax:
	o = base.I32_trunc_sat_f64_u(hx)
	goto ay
E:
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = em
	Fn9162(m, b+4000, b+1472, 444072, 3841152)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto aA
aB:
	q = base.I32_trunc_sat_f64_u(hz)
	goto aC
F:
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = es
	Fn9162(m, b+4000, b+1408, 444352, 3841224)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aE
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c5 == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = 0
	az = 0
	hB = *(*float64)(unsafe.Add(a, uint32(l3)))
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ev == 7 {
		goto aK
	}
	s = az
aL:
	if s == 0 {
		t = az
		goto aM
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = c6
aM:
	if t == 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[52])))
	if int32(uint32(N)>>16) != t {
		goto I
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	aA = d + c7
	aB = N & 65535
	aC = aB << 3
	*(*int64)(unsafe.Add(a, uint32(aA+aC+N&65528)+8)) = 0
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))) = uint8(c8)
aN:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eB
	goto G
aF:
	if bh == 0 {
		goto h
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eu
	c4 = Fn10003(m, b+1376)
	a = m.M
	if c4 != 0 {
		goto G
	}
	goto h
aK:
	s = base.I32_trunc_sat_f64_u(hB)
	goto aL
I:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ez
	Fn9166(m, b+4000, b+1360, 445048, b+1344, 3841368, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aN
aG:
	u = base.I32_trunc_sat_f64_u(hC)
	goto aH
H:
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eF
	Fn9162(m, b+4000, b+1328, 444040, 3841440)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aJ
aa:
	w = base.I32_trunc_sat_f64_u(hE)
	goto ab
t:
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eN
	Fn9162(m, b+4000, b+1280, 444072, 3841512)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto ad
u:
	aL = 0
	hG = *(*float64)(unsafe.Add(a, uint32(l3)))
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eV == 7 {
		goto aO
	}
	y = aL
aP:
	if y == 0 {
		z = aL
		goto aQ
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dk
aQ:
	if z == 0 {
		goto J
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[53])))
	if int32(uint32(Q)>>16) != z {
		goto J
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aM = c + dl
	aN = Q & 65535
	aO = aN << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eW
	hH = *(*float64)(unsafe.Add(a, uint32(aM+aO+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hH
aR:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bm
	Fn10157(m, b+4000, b+1168, 445024, 3841728)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ab
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eZ
	if 1 < uint64(ab+-1) {
		goto aS
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) != 1 {
		goto i
	}
K:
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fa
	aT = 0
	hJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fb == 7 {
		goto aT
	}
	C = aT
aU:
	if C == 0 {
		D = aT
		goto aV
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = du
aV:
	if D == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[54])))
	if int32(uint32(S)>>16) != D {
		goto L
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aU = c + dv
	aV = S & 65535
	aW = aV << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fc
	hK = *(*float64)(unsafe.Add(a, uint32(aU+aW+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hK
aW:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ac
	bo = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bo
	Fn9870(m, b+4000, b+1088, b+1072, b+1056)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto d
ae:
	if aa == 0 {
		goto d
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eU
	dj = Fn10003(m, b+1200)
	a = m.M
	if dj == 0 {
		goto d
	}
	goto u
aO:
	y = base.I32_trunc_sat_f64_u(hG)
	goto aP
J:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eY
	Fn9162(m, b+4000, b+1184, 444352, 3841656)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aR
i:
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dp == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = 0
	aP = 0
	hI = *(*float64)(unsafe.Add(a, uint32(l3)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e2 == 7 {
		goto aX
	}
	A = aP
aY:
	if A == 0 {
		B = aP
		goto aZ
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dq
aZ:
	if B == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[55])))
	if int32(uint32(R)>>16) != B {
		goto M
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aQ = c + dr
	aR = R & 65535
	aS = aR << 3
	*(*int64)(unsafe.Add(a, uint32(aQ+aS+R&65528)+8)) = 0
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))) = uint8(ds)
a0:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e8
	goto K
aS:
	if ab == 0 {
		goto i
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e1
	do = Fn10003(m, b+1152)
	a = m.M
	if do != 0 {
		goto K
	}
	goto i
aX:
	A = base.I32_trunc_sat_f64_u(hI)
	goto aY
M:
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e6
	Fn9166(m, b+4000, b+1136, 445048, b+1120, 3841800, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto a0
aT:
	C = base.I32_trunc_sat_f64_u(hJ)
	goto aU
L:
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fe
	Fn9162(m, b+4000, b+1104, 444056, 3841872)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aW
af:
	E = base.I32_trunc_sat_f64_u(hL)
	goto ag
v:
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fk
	Fn9162(m, b+4000, b+1040, 444040, 3841944)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto ai
w:
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ft
	a1 = 0
	hN = *(*float64)(unsafe.Add(a, uint32(l3)))
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fu == 7 {
		goto a1
	}
	G = a1
a2:
	if G == 0 {
		H = a1
		goto a3
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dE
a3:
	if H == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[56])))
	if int32(uint32(U)>>16) != H {
		goto N
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	a2 = c + dF
	a3 = U & 65535
	a4 = a3 << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fv
	hO = *(*float64)(unsafe.Add(a, uint32(a2+a4+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = hO
a4:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bs
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fz
	Fn10157(m, b+1856, b+944, 111736, 3842160)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fC
	Fn9870(m, b+4000, b+928, b+912, b+896)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto e
aj:
	if ae == 0 {
		goto e
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fr
	dD = Fn10003(m, b+976)
	a = m.M
	if dD == 0 {
		goto e
	}
	goto w
a1:
	G = base.I32_trunc_sat_f64_u(hN)
	goto a2
N:
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fx
	Fn9162(m, b+4000, b+960, 443768, 3842088)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto a4
ak:
	I = base.I32_trunc_sat_f64_u(hP)
	goto al
x:
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fJ
	Fn9162(m, b+4000, b+880, 441472, 3842232)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto an
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(l1)
	a9 = c + l1
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bx
	hR = *(*float64)(unsafe.Add(a, uint32(a9)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = hR
	if bx != 6 {
		goto a5
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fN
	Fn8778(m, b+1728, b+752)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(by+-1) {
		goto a6
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) == 1 {
		goto O
	}
	goto g
ao:
	if bw == 0 {
		goto z
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fL
	dN = Fn10003(m, b+848)
	a = m.M
	if dN == 0 {
		goto z
	}
	goto y
a5:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f7
	Fn10157(m, b+1792, b+832, 96720, 6219600)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f9
	Fn10157(m, b+4000, b+816, 111736, 6219672)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	l = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	bU = bR + -1
	if 3 < uint64(bU) {
		goto j
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto a7
	}
	bV = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bV) {
		goto a8
	}
	bW = bV
a9:
	aj = bW
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aj
	bX = bQ + -1
	if 3 < uint64(bX) {
		goto k
	}
	switch base.I32_wrap_i64(bX) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ba
	}
	bY = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bY) {
		goto bb
	}
	bZ = bY
bc:
	ak = bZ
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ak
	b0 = bT + -1
	if 3 < uint64(b0) {
		goto l
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bd
	}
	b1 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(b1) {
		goto be
	}
	b2 = b1
bf:
	al = b2
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = al
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b4 = b3 + -1
	if 3 < uint64(b4) {
		goto m
	}
	switch base.I32_wrap_i64(b4) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bg
	}
	b5 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(b5) {
		goto bh
	}
	b6 = b5
bi:
	am = b6
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = am
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gj
	Fn9895(m, b+4000, b+800, b+784, b+768, 5, b+1600)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gl
	goto f
O:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fR
	Fn10157(m, b+1824, b+720, 96720, 3842376)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fT
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fV
	Fn10157(m, b+4000, b+704, 111736, 3842448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	h = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	bD = bA + -1
	if 3 < uint64(bD) {
		goto n
	}
	switch base.I32_wrap_i64(bD) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bj
	}
	bE = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bE) {
		goto bk
	}
	bF = bE
bl:
	af = bF
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = af
	bG = bz + -1
	if 3 < uint64(bG) {
		goto o
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bm
	}
	bH = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bH) {
		goto bn
	}
	bI = bH
bo:
	ag = bI
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ag
	bJ = bC + -1
	if 3 < uint64(bJ) {
		goto p
	}
	switch base.I32_wrap_i64(bJ) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bp
	}
	bK = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bK) {
		goto bq
	}
	bL = bK
br:
	ah = bL
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ah
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bN = bM + -1
	if 3 < uint64(bN) {
		goto q
	}
	switch base.I32_wrap_i64(bN) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bs
	}
	bO = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bO) {
		goto bt
	}
	bP = bO
bu:
	ai = bP
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ai
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f5
	Fn9895(m, b+1840, b+688, b+672, b+656, 5, b+1672)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto D
a6:
	if by == 0 {
		goto g
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fP
	dO = Fn10003(m, b+736)
	a = m.M
	if dO == 0 {
		goto g
	}
	goto O
n:
	af = bA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto T
bj:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bv
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto n
	}
bv:
	fW = Fn9997(m, f)
	a = m.M
	af = fW
	goto T
bk:
	bF = 9221120237041090560
	goto bl
o:
	ag = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto U
bm:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto o
	}
bw:
	fX = Fn9997(m, g)
	a = m.M
	ag = fX
	goto U
bn:
	bI = 9221120237041090560
	goto bo
p:
	ah = bC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto V
bp:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto p
	}
bx:
	fY = Fn9997(m, h)
	a = m.M
	ah = fY
	goto V
bq:
	bL = 9221120237041090560
	goto br
q:
	ai = bM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto W
bs:
	if base.F64_ge(i, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto q
	}
by:
	fZ = Fn9997(m, i)
	a = m.M
	ai = fZ
	goto W
bt:
	bP = 9221120237041090560
	goto bu
j:
	aj = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto P
a7:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bz
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto j
	}
bz:
	ga = Fn9997(m, k)
	a = m.M
	aj = ga
	goto P
a8:
	bW = 9221120237041090560
	goto a9
k:
	ak = bQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto Q
ba:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto k
	}
bA:
	gb = Fn9997(m, j)
	a = m.M
	ak = gb
	goto Q
bb:
	bZ = 9221120237041090560
	goto bc
l:
	al = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto R
bd:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bB
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto l
	}
bB:
	gc = Fn9997(m, l)
	a = m.M
	al = gc
	goto R
be:
	b2 = 9221120237041090560
	goto bf
m:
	am = b3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto S
bg:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto m
	}
bC:
	gd = Fn9997(m, n)
	a = m.M
	am = gd
	goto S
bh:
	b6 = 9221120237041090560
	goto bi
ap:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gQ
	Fn10157(m, b+4000, b+528, 96720, 6219744)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ce
	cf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cf
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cg
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cd
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	Fn9933(m, b+4000, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gY
	goto f
A:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gI
	Fn10157(m, b+4000, b+400, 96720, 3842592)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ao
	cb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cc
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	Fn9933(m, b+1840, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto ar
aq:
	if ca == 0 {
		goto B
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gG
	dZ = Fn10003(m, b+416)
	a = m.M
	if dZ == 0 {
		goto B
	}
	goto A
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(l1)
	bb = c + l1
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ck
	hT = *(*float64)(unsafe.Add(a, uint32(bb)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = hT
	if ck != 6 {
		goto bD
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ha
	Fn8778(m, b+1520, b+144)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(cl+-1) {
		goto bE
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto X
	}
Y:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hu
	Fn9870(m, b+1872, b+32, b+16, b)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto b
as:
	if cj == 0 {
		goto b
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g8
	d5 = Fn10003(m, b+240)
	a = m.M
	if d5 == 0 {
		goto b
	}
	goto C
bD:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hk
	Fn10157(m, b+4000, b+224, 96720, 6219816)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cr
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hq
	Fn9876(m, b+4000, b+208, b+192, b+176, b+160)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto b
X:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cm
	Fn10157(m, b+4000, b+112, 96720, 3842664)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hi
	Fn9876(m, b+1872, b+96, b+80, b+64, b+48)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
bE:
	if cl == 0 {
		goto Y
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hc
	d6 = Fn10003(m, b+128)
	a = m.M
	if d6 == 0 {
		goto Y
	}
	goto X
at:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto au
}
