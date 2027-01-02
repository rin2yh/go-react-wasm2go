package p132

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p131"
	"unsafe"
)

func Fn1872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var ca, a, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, X, d, Y int32
	var r, cm, h, Z, F, aa, f, ab, cn, co, ac, cp, G, cq, cr, cs int32
	var ad, ct, cu, cv, cw, cx, ae, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, af, cM, t, u, ag, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, H, c6, c7 int32
	var c8, c9, da, v, db, ah, ai, o, aj, dc, dd, de, df, s, dg, ak int32
	var I, e, al, dh, di, am, dj, J, dk, dl, dm, an, dn, do, dp, g int32
	var dq, dr, ds, dt, du, dv, dw, dx, w, x, ao, ap, dy, dz, dA, dB int32
	var dC int32
	var c, aq, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, ar, dT, dU, as, at, au, av, dV, dW, aw, ax, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, ay, d7, az, aA, aB, d8, d9, aC, aD int64
	var i, ea, eb, ec, ed, j, aE, aF, ee, ef, eg, eh, ei, aG, aH, k int64
	var aI, aJ, ej, aK, ek, el, em, K, L, aL, en, aM, aN, p, aO, aP int64
	var aQ, aR, eo, ep, aS, q, aT, aU, aV, aW, eq, er, aX, y, es, aY int64
	var aZ, N, O, z, et, eu, ev, ew, ex, ey, a0, ez, eA, a1, a2, eB int64
	var eC, P, a3, eD, eE, a4, a5, eF, eG, Q, eH, eI, eJ, a6, a7, eK int64
	var eL, eM, eN, eO, eP, a8, eQ, eR, eS, a9, eT, eU, ba, eV, eW, bb int64
	var eX, bc, bd, eY, eZ, be, bf, e0, e1, e2, e3, A, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, bg, bh, fg, fh, bi, bj, fi, fj int64
	var bk, bl, bm, B, fk, bn, bo, R, S, fl, fm, fn, fo, bp, bq, br int64
	var bs, fp, fq, bt, fr, bu, bv, fs, ft, fu, fv, fw, fx, bw, bx, fy int64
	var fz, by, bz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, fO, fP, bA, bB, T, fQ, fR, fS, fT, fU, bC, fV, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, bD, bE, f4, bF, f5, U, bG, bH, bI, f6, f7 int64
	var f8, f9, l, ga, gb, gc, gd, n, bJ, bK, ge, gf, gg, gh, gi, bL int64
	var bM, gj, bN, gk, C, bO, gl, gm, V, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, bP, gx, D, gy, gz, E, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, bQ, gK, bR, bS, bT, bU, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var bV, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, bW, g1, g2, bX, bY, g3, bZ, g4, g5, g6, b0, b1, b2 float64
	var b3, b4, b5, g7, g8, g9, ha, hb, W, hc, hd, he, hf, b6, b7, hg float64
	var hh, b8, b9, hi, hj float64
	ca = m.G0
	a = ca - 4656
	m.G0 = a
	if 33030144 <= uint32(a+2608) {
		goto s
	}
	cb = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cb-(a+2608)) < 131073 {
		goto s
	}
	Fn8678(m, a+2608)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
s:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	aq = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if aq == c {
		goto t
	}
	if aq != 7 {
		goto H
	}
	gY = *(*float64)(unsafe.Add(b, uint32(l5)))
	if base.I32_trunc_sat_f64_u(gY) == 0 {
		goto t
	}
H:
	dD = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dE
	Fn10157(m, a+2576, a+1744, 455032, 4464528)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dI
	Fn10157(m, a+2544, a+1728, 317152, 4464600)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dM
	Fn10157(m, a+2512, a+1712, 125304, 4464672)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dQ
	Fn10157(m, a+2480, a+1696, 479936, 4464744)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = dS
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if ar == 0 {
		goto u
	}
	if ar != 7 {
		goto I
	}
	gZ = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.I32_trunc_sat_f64_u(gZ) == 0 {
		goto u
	}
I:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dU
	Fn10157(m, a+2192, a+1680, 484640, 4464816)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = as
	au = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if au == 0 {
		goto J
	}
	if au != 7 {
		goto v
	}
	g0 = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	if base.I32_trunc_sat_f64_u(g0) != 0 {
		goto v
	}
J:
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = av
K:
	ck = *(*int32)(unsafe.Add(b, uint32(a)+2584))
	if ck == 0 {
		goto L
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = d4
	Fn9166(m, a+2192, a+1616, 440944, a+1600, 4464960, 1)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = d6
	X = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	Y = Fn10106(m, X, 2)
	b = m.M
	r = d + Y
	*(*int32)(unsafe.Add(b, uint32(r))) = X
	bW = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = bW
	ay = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ay
	d7 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = d7
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = az
	aA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aA
	aB = ay & 4294967295
	if aB == aA {
		goto M
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = d9
	Fn9115(m, a+2192, a+1584)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aC
	Fn10116(m, a+1568)
	b = m.M
M:
	h = d + l1
	g1 = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	Z = base.I32_trunc_sat_f64_u(g1)
	F = d + Z
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	f = 0
w:
	if aB != 72 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(b, uint32(F)))
	if ab <= f {
		goto e
	}
	if uint32(ab) <= uint32(f) {
		goto f
	}
	cn = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(cn) <= uint32(f) {
		goto f
	}
	co = *(*int32)(unsafe.Add(b, uint32(F)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+co+f<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = i
g:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bE
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = f4
	if base.I32_wrap_i64(bE) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(Z)
	bF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bF
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f5
	Fn9424(m, a+2432, a+400, f)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
P:
	s = f + 1
h:
	U = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = U
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = U
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bH
	bI = U & 4294967295
	if bI == 72 {
		goto Q
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f7
	Fn9115(m, a+2416, a+384)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f9
	Fn10116(m, a+368)
	b = m.M
Q:
	he = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	ak = base.I32_trunc_sat_f64_u(he)
	I = d + ak
	e = 0
b:
	if bI != 72 {
		goto R
	}
	al = *(*int32)(unsafe.Add(b, uint32(I)))
	if al <= e {
		goto i
	}
	if uint32(al) <= uint32(e) {
		goto j
	}
	dh = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(dh) <= uint32(e) {
		goto j
	}
	di = *(*int32)(unsafe.Add(b, uint32(I)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+di+e<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = l
k:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bM
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gj
	if base.I32_wrap_i64(bM) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(ak)
	bN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bN
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gk
	Fn9424(m, a+2368, a+304, e)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
T:
	g = e + 1
l:
	C = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = C
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = C
	if C == 0 {
		goto x
	}
	if C != 7 {
		goto U
	}
	hh = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.I32_trunc_sat_f64_u(hh) == 0 {
		goto x
	}
U:
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gm
	Fn10157(m, a+2192, a+288, 484976, 4465032)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = V
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gn
	if 1 < uint64(V+-1) {
		goto V
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) != 1 {
		e = g
		goto b
	}
W:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = gw
	hi = *(*float64)(unsafe.Add(b, uint32(h)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = hi
	bP = int64(*(*uint8)(unsafe.Add(b, uint32(h)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bP
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gx
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = D
	Fn9881(m, a+2272, a+256, a+240)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gz
	Fn10157(m, a+2256, a+224, 6328, 4465104)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = E
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gJ
	Fn9924(m, a+2352, a+208, a+192, a+176, a+160, a+144, a+128)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bQ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gK
	if base.I32_wrap_i64(bQ) != 0 {
		goto X
	}
	hj = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.I32_trunc_sat_f64_u(hj) == 0 {
		e = g
		goto b
	}
X:
	dv = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if dv == 0 {
		goto Y
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bS
	bT = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bT
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bU
	Fn9303(m, a+2304, a+112, a+96, -378767545)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gQ
	Fn9870(m, a+2336, a+80, a+64, a+48)
	b = m.M
	dx = m.ExcPending
	if dx == 0 {
		e = g
		goto b
	}
a:
	return
t:
	Fn10017(m, 42, 96968)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96968)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dW
	Fn10157(m, a+2192, a+1664, 521744, 4464888)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aw
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dY
	Fn9881(m, a+2192, a+1648, a+1632)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = d0
	goto K
L:
	Fn10017(m, 42, 96824)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10017(m, 42, 96968)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bD
	goto g
e:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if eg != 0 {
		goto aa
	}
	g3 = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	if base.I32_trunc_sat_f64_u(g3) == 0 {
		goto ab
	}
aa:
	Fn10117(m)
	b = m.M
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ei
	Fn9116(m, a+2192, a+1520)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
ab:
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aG
	cv = *(*int32)(unsafe.Add(b, uint32(r)))
	switch cv {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aS
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = q
	aT = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aT
	aU = 4692861999833415680
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = q
	aW = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = q
	Fn9118(m, a+1920, a+480, a+464, a+448, a+432)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = er
	Fn10015(m, a+416)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eb
	Fn9207(m, a+2192, a+1552)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ed
	g2 = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	G = d + base.I32_trunc_sat_f64_u(g2)
	cq = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(cq) < 3 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(cr) <= 2 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(b, uint32(G)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+cs)+16))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto ae
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = j
n:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if 1 < uint64(aF+-1) {
		goto af
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		s = f
		goto h
	}
	goto e
O:
	if i&4398046511104 != 0 {
		ac = a + 2192
		*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
m:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aE
	goto n
ae:
	if j&4398046511104 != 0 {
		ad = a + 2160
		*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
af:
	if aF == 0 {
		s = f
		goto h
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ef
	ct = Fn10003(m, a+1536)
	b = m.M
	if ct == 0 {
		s = f
		goto h
	}
	goto e
y:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if a0 == 0 {
		goto z
	}
	if a0 != 7 {
		goto ag
	}
	g5 = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	if base.I32_trunc_sat_f64_u(g5) == 0 {
		goto z
	}
ag:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = eA
	Fn10157(m, a+2192, a+1264, 125304, 4465320)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = a1
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eC
	Fn10157(m, a+2192, a+1248, 438480, 4465392)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = P
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = a3
	if P != 0 {
		goto A
	}
	g6 = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	if base.I32_trunc_sat_f64_u(g6) != 0 {
		goto A
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eE
	Fn10157(m, a+2192, a+1232, 97256, 4465464)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = a4
A:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eG
	Fn10157(m, a+2192, a+1216, 441840, 4465536)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = Q
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = eH
	if 1 < uint64(Q+-1) {
		goto ah
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto B
	}
C:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if 1 < uint64(a9+-1) {
		goto ai
	}
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto D
	}
c:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fh
	Fn10157(m, a+2192, a+912, 452960, 4465968)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bi
	cY = Fn10129(m, a+896, 509032, 6)
	b = m.M
	if cY != 0 {
		goto aj
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fj
	Fn10157(m, a+2192, a+880, 452960, 4466040)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bk
	c0 = Fn10129(m, a+864, 509048, 4)
	b = m.M
	if c0 == 0 {
		goto ak
	}
aj:
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(l1)
	bm = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	g8 = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bm
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = B
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fk
	Fn9881(m, a+2192, a+848, a+832)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bn
	Fn10157(m, a+2192, a+816, 521888, 4466112)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = R
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fo
	Fn9870(m, a+2192, a+800, a+784, a+768)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bp
	Fn10157(m, a+2192, a+752, 521632, 4466184)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = br
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fq
	Fn9881(m, a+2192, a+736, a+720)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bt
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fr
	H = base.I32_wrap_i64(bt)
	if H < 6 {
		goto o
	}
	g9 = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g9) == 0) != 0 {
		goto o
	}
	if H|128 == 195 {
		goto o
	}
	bu = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bu
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bv
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bv
	Fn9293(m, a+2192, a+704, a+688)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fv
al:
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bw
	bx = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bw
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fz
	Fn9233(m, a+2320, a+672, a+656)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if bz&4294967167 != 67 {
		goto am
	}
	if by&4294967167 != 67 {
		goto p
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fD
	Fn10122(m, a+2192, a+608, a+592)
	b = m.M
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = fF
E:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fN
ak:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fP
	Fn10157(m, a+2192, a+576, 452960, 4466256)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bA
	da = Fn10129(m, a+560, 509032, 6)
	b = m.M
	if da == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 0
an:
	W = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	T = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if T&-129 != 67 {
		goto ao
	}
	v = -32
ap:
	db = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[3])))
	if db != base.I32_trunc_sat_f64_u(W) {
		goto aq
	}
	*(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[4]))) = 0
aq:
	ah = v + 4
	if ah != 0 {
		v = ah
		goto ap
	}
ao:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = W
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fR
	ai = 2
	Fn9120(m, a+2192, ai)
	b = m.M
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = fT
	hc = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	o = d + base.I32_trunc_sat_f64_u(hc)
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(T)
	*(*float64)(unsafe.Add(b, uint32(o)+24)) = W
	hd = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	*(*float64)(unsafe.Add(b, uint32(o)+32)) = hd
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*uint8)(unsafe.Add(b, uint32(o)+17)) = uint8(fU)
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[5])))
	if aj != 0 {
		goto ar
	}
	dc = Fn10115(m, 537320)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_u(dc)
	bC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bC
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fX
	Fn9394(m, a+2192, a+544, 2327352, a+528)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
as:
	de = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if de == 0 {
		goto at
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f1
	Fn10004(m, l0, a+512, a+496)
	b = m.M
au:
	m.G0 = a + 4656
	return
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(l1)
	aX = int64(*(*uint8)(unsafe.Add(b, uint32(h)+32)))
	g4 = *(*float64)(unsafe.Add(b, uint32(h)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aX
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = y
	es = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = es
	Fn9881(m, a+2192, a+1392, a+1376)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aY
	Fn10157(m, a+2192, a+1360, 6328, 4465176)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = O
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = N
	et = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ey
	Fn9933(m, a+2240, a+1344, a+1328, a+1312, a+1296, a+1280)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto y
ad:
	cw = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if cw != 0 {
		goto av
	}
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aH
d:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aJ
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ej
	if base.I32_wrap_i64(aJ) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = bW
	aK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aK
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ek
	Fn9424(m, a+2192, a+1504, 0)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = em
aw:
	K = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = K
	Fn10157(m, a+2192, a+1488, 54560, 4465248)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aL
	en = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 2
	aM = aL & 4294967295
	if aM == 6 {
		goto ax
	}
	bZ = float64(0)
ay:
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = bZ
	if aM != 6 {
		goto y
	}
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aN
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = p
	aO = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aO
	aP = 4692860350565974016
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = p
	aR = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = p
	Fn9118(m, a+2000, a+1472, a+1456, a+1440, a+1424)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ep
	Fn10015(m, a+1408)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	cx = *(*int32)(unsafe.Add(b, uint32(r)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cx)))
	if k == 0 {
		aI = 0
		*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aI
		*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aI
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(b, uint32(a)+2200)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+2192)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		ae = a + 2192
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
ax:
	bZ = float64(1)
	goto ay
z:
	Fn10017(m, 42, 96968)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	af = a + 2192
	Fn9120(m, af, 2)
	b = m.M
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = a6
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eL
	Fn10157(m, af, a+1184, 97256, 4465608)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = eN
	t = Fn10049(m, aa, 72)
	b = m.M
	u = d + t
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = t + 16
	ag = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = ag
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eP
	Fn10109(m, t, ag, a+1168)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(t)
	a8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = a8
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eS
	Fn9309(m, a+2208, a+1152, a+1136)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto c
ah:
	if Q == 0 {
		goto C
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eJ
	cL = Fn10003(m, a+1200)
	b = m.M
	if cL == 0 {
		goto C
	}
	goto B
D:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if 1 < uint64(ba+-1) {
		goto az
	}
	b4 = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto F
	}
G:
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ff
	Fn10157(m, a+2192, a+928, 97256, 4465896)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bg
	goto c
ai:
	if a9 == 0 {
		goto c
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eU
	cP = Fn10003(m, a+1120)
	b = m.M
	if cP == 0 {
		goto c
	}
	goto D
F:
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(l1)
	bb = int64(*(*uint8)(unsafe.Add(b, uint32(h)+48)))
	g7 = *(*float64)(unsafe.Add(b, uint32(h)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bb
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eX
	Fn10157(m, a+2192, a+1088, 6328, 4465680)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bc
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eZ
	Fn10157(m, a+2192, a+1072, 521744, 4465752)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = be
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = e1
	Fn9881(m, a+2400, a+1056, a+1040)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e3
	Fn10157(m, a+2384, a+1024, 440912, 4465824)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = A
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fb
	Fn9933(m, a+2192, a+1008, a+992, a+976, a+960, a+944)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = fd
	goto c
az:
	if ba == 0 {
		goto G
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eW
	cQ = Fn10003(m, a+1104)
	b = m.M
	if cQ == 0 {
		goto G
	}
	goto F
o:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fx
	goto al
p:
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fJ
	Fn9559(m, a+2192, a+640, a+624)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = fL
	goto E
am:
	if bz != 1 {
		goto p
	}
	if by != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = 1
	ha = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	hb = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_add(ha, hb)
	goto E
ar:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(aj)
	goto as
at:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f3
	goto au
j:
	bL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bL
	goto k
i:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if gg != 0 {
		goto aA
	}
	hg = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	if base.I32_trunc_sat_f64_u(hg) == 0 {
		f = s
		goto w
	}
aA:
	Fn10117(m)
	b = m.M
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gi
	Fn9116(m, a+2192, a+320)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f = s
	goto w
R:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gb
	Fn9207(m, a+2192, a+352)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gd
	hf = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	J = d + base.I32_trunc_sat_f64_u(hf)
	dk = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(dk) < 3 {
		goto q
	}
	dl = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(dl) <= 2 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(b, uint32(J)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+dm)+16))
	if n == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(n) {
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = n
r:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	if 1 < uint64(bK+-1) {
		goto aC
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != 1 {
		g = e
		goto l
	}
	goto i
S:
	if l&4398046511104 != 0 {
		am = a + 2192
		*(*int64)(unsafe.Add(b, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
q:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bJ
	goto r
aB:
	if n&4398046511104 != 0 {
		an = a + 2128
		*(*int64)(unsafe.Add(b, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto r
aC:
	if bK == 0 {
		g = e
		goto l
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gf
	dn = Fn10003(m, a+336)
	b = m.M
	if dn == 0 {
		g = e
		goto l
	}
	goto i
x:
	goto Z
V:
	if V == 0 {
		e = g
		goto b
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gq
	dr = Fn10003(m, a+272)
	b = m.M
	if dr == 0 {
		e = g
		goto b
	}
	goto W
Y:
	w = Fn10049(m, aa, 72)
	b = m.M
	x = d + w
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = 2
	ao = 16
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = w + ao
	ap = 0
	*(*int32)(unsafe.Add(b, uint32(x))) = ap
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gS
	Fn10109(m, w, ap, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(x))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(w)
	bV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bV
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a))) = gV
	Fn9301(m, a+2192, a+ao, a)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gX
	e = g
	goto b
}
func Fn3023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bV, b, bW, bX, bY, bZ, b0, S, b1, b2, T, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, U, V, ce, W, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, X, cq, cr, cs, Y, ct, cu, cv, cw, cx, cy int32
	var cz, cA, Z, cB, cC, cD, aa, ab, cE, i, cF, cG, cH, cI, cJ, cK int32
	var ac, cL, cM, cN, cO, ad, cP, cQ, cR, cS, cT, cU, cV, ae, cW, cX int32
	var d, cY, cZ, c0, c1, c2, c3, af, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, F, de, df, dg, ag, ah, G, H, ai, I, j, h, dh, di int32
	var dj, dk, aj, J, dl, ak, dm, dn, do, dp, dq, al, dr, ds, dt int32
	var c, du, dv, am, dw, dx, dy, dz, k, dA, dB, dC, dD, dE, an, ao int64
	var dF, dG, dH, dI, l, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, ap int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var aq, ar, d9, ea, eb, ec, as, n, ed, ee, ef, eg, eh, o, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, at, au, ew, ex int64
	var ey, ez, av, eA, eB, aw, ax, eC, eD, ay, az, eE, eF, eG, eH, eI int64
	var eJ, aA, aB, eK, aC, p, eL, eM, eN, eO, eP, aD, eQ, eR, aE, q int64
	var eS, eT, eU, aF, eV, eW, aG, e, aH, aI, aJ, aK, eX, eY, eZ, e0 int64
	var aL, aM, aN, e1, aO, e2, e3, aP, r, e4, aQ, e5, e6, e7, e8, e9 int64
	var aR, s, fa, fb, fc, fd, fe, aS, t, ff, fg, fh, aT, fi, fj, aU int64
	var u, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, aV, aW, v, fu, fv int64
	var fw, fx, fy, aX, fz, aY, f, aZ, a0, a1, a2, fA, fB, a3, w, fC int64
	var fD, fE, fF, fG, fH, fI, a4, g, a5, a6, a7, a8, fJ, fK, fL, fM int64
	var a9, x, fN, fO, fP, fQ, fR, fS, fT, ba, y, fU, fV, fW, bb, bc int64
	var z, fX, fY, bd, A, fZ, f0, f1, be, f2, f3, bf, B, f4, f5, f6 int64
	var f7, f8, bg, f9, bh, C, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, bi, bj, gs, gt, bk, bl, gu, gv, bm int64
	var bn, bo, bp, bq, K, L, br, bs, gw, gx, gy, gz, gA, gB, bt, gC int64
	var gD, N, D, bu, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, bv, bw int64
	var O, P, bx, by, gO, gP, gQ, gR, gS, gT, gU, gV, bz, gW, gX, bA int64
	var gY, gZ, g0, bB, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, bC, E, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, bD int64
	var bE, bF, ht, hu, bG, bH, hv, hw, hx, bI, bJ, hy, bK, bL, hz, bM float64
	var bN, hA, bO, bP, hB, Q, hC, hD, bQ, bR, hE, hF, hG, hH, hI, hJ float64
	var hK, R, hL, hM, hN, bS, bT, hO, hP, hQ, hR, hS, hT, hU, bU, hV float64
	bV = m.G0
	b = bV - 5440
	m.G0 = b
	if 33030144 <= uint32(b+3392) {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bW-(b+3392)) < 131073 {
		goto i
	}
	Fn8678(m, b+3392)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dv
	Fn10157(m, b+3376, b+2416, 317088, 3664896)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(am+-1) {
		goto x
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto j
	}
c:
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ev
	Fn10157(m, b+3360, b+2000, 317072, 3665040)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = au
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ez
	Fn9870(m, b+3248, b+1984, b+1968, b+1952)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if av == 0 {
		goto k
	}
	if av != 7 {
		goto y
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	if base.I32_trunc_sat_f64_u(hw) == 0 {
		goto k
	}
y:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eB
	Fn10157(m, b+3136, b+1936, 317016, 3665112)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aw
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eD
	Fn10157(m, b+3136, b+1920, 130592, 3665184)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ay
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eF
	Fn10157(m, b+3296, b+1904, 45288, 3665256)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eJ
	Fn10157(m, b+3136, b+1888, 97528, 3665328)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aA
	co = Fn10129(m, b+1872, 2856, 6)
	a = m.M
	if co == 0 {
		goto z
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eK&4294967167 != 67 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(l1)
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	X = cp + l1
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(X)+32)))
	hx = *(*float64)(unsafe.Add(a, uint32(X)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aC
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = p
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eN
	Fn9870(m, b+3136, b+1856, b+1840, b+1824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eP
A:
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aD+-1) {
		goto B
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l4)))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto l
	}
d:
	aG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aG
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	aH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aH
	aI = 4689201450746642432
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	aK = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e
	Fn9118(m, b+3008, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eY
	Fn10015(m, b+1664)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dz
	Fn8719(m, b+3136, b+2384)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_eq(ht, float64(0)) != 0 {
		goto C
	}
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = k
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dA
	if k == 0 {
		goto m
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	S = base.I32_trunc_sat_f64_u(hu)
	if k != 7 {
		goto D
	}
	if S == 0 {
		goto m
	}
D:
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	b2 = Fn10113(m, b1+2535, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(b2)
	T = base.I32_wrap_i64(k)
	if T == 81 {
		goto E
	}
	if T != 72 {
		goto F
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+S)+12))
	if b5 == b3 {
		goto G
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dE
	Fn10157(m, b+3280, b+2176, 97256, 3664968)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ao
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dF
	Fn9870(m, b+3312, b+2160, b+2144, b+2128)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
H:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dQ
n:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l4))) = er
	goto c
x:
	if am == 0 {
		goto c
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dx
	bZ = Fn10003(m, b+2400)
	a = m.M
	if bZ == 0 {
		goto c
	}
	goto j
o:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ep
	goto n
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = o
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = o
	Fn9106(m, b+3136, b+2224, b+2208, b+2192)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = en
	goto o
m:
	Fn10017(m, 42, 97192)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	U = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	V = base.B2i32(2 < uint32(U&-5)) & base.B2i32(U&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(V)
	if V == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(l1)
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	W = ce + l1
	as = int64(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	hv = *(*float64)(unsafe.Add(a, uint32(W)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = as
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = n
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ef
	Fn9870(m, b+3136, b+2368, b+2352, b+2336)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eh
	goto c
F:
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d8
	Fn10157(m, b+3168, b+2064, 97256, 6211680)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ar
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d9
	Fn9870(m, b+3328, b+2048, b+2032, b+2016)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto n
E:
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dS
	Fn8778(m, b+3104, b+2320)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(ap+-1) {
		goto I
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto p
	}
	goto f
G:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = l
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = l
	Fn8733(m, b+3136, b+2112, b+2096, b+2080)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dO
	goto H
p:
	dV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dY
	Fn10157(m, b+3152, b+2288, 97256, 6211608)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d1
	Fn9870(m, b+3264, b+2272, b+2256, b+2240)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto o
I:
	if ap == 0 {
		goto f
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dU
	b9 = Fn10003(m, b+2304)
	a = m.M
	if b9 == 0 {
		goto f
	}
	goto p
b:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bg
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = f9
	if base.I32_wrap_i64(bg) != 0 {
		goto q
	}
	hP = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	if base.I32_trunc_sat_f64_u(hP) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(l1)
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	af = c3 + l1
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(af)+144)))
	hQ = *(*float64)(unsafe.Add(a, uint32(af)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hQ
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gg
	Fn9933(m, b+3136, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gm
	Fn3024(m, b+3136, b+112, b+96, b+80)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
J:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	m.G0 = b + 5440
	return
r:
	fL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fM
	Fn8719(m, b+3136, b+1408)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_eq(hJ, float64(0)) != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(l1)
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = cV + l1
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+80)))
	hK = *(*float64)(unsafe.Add(a, uint32(ae)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a9
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = x
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9870(m, b+3136, b+1184, b+1168, b+1152)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fR
	goto b
L:
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = g
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a5
	a6 = 4689202412819316736
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	a8 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9118(m, b+2640, b+64, b+48, b+32, b+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b))) = fK
	Fn10015(m, b)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96968)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e0
	Fn10157(m, b+3136, b+1648, 97528, 3665400)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aL
	cy = Fn10129(m, b+1632, 220888, 9)
	a = m.M
	if cy == 0 {
		goto M
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aN
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = e1
	if base.I32_wrap_i64(aN) != 0 {
		goto s
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if base.I32_trunc_sat_f64_u(hz) != 0 {
		goto s
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aO+-1) {
		goto N
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l4)))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto g
	}
	goto r
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(l1)
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = cs + l1
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+48)))
	hy = *(*float64)(unsafe.Add(a, uint32(Y)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hy
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = q
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eU
	Fn9870(m, b+3040, b+1792, b+1776, b+1760)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(aF+-1) {
		goto O
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto d
	}
	goto b
B:
	if aD == 0 {
		goto d
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eR
	cr = Fn10003(m, b+1808)
	a = m.M
	if cr == 0 {
		goto d
	}
	goto l
O:
	if aF == 0 {
		goto d
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eW
	cu = Fn10003(m, b+1744)
	a = m.M
	if cu != 0 {
		goto b
	}
	goto d
M:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fq
	Fn10157(m, b+3344, b+1104, 97528, 3665472)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fs
	cJ = Fn10129(m, b+1088, 132904, 5)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aV = ft & 4294967167
	if cJ == 0 {
		goto P
	}
	if aV != 67 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(l1)
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = cK + l1
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+112)))
	hF = *(*float64)(unsafe.Add(a, uint32(ac)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aW
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = v
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fw
	Fn9870(m, b+3136, b+1072, b+1056, b+1040)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fy
Q:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aX
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fz
	if base.I32_wrap_i64(aX) != 0 {
		goto b
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.I32_trunc_sat_f64_u(hG) != 0 {
		goto b
	}
	aY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aY
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = f
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aZ
	a0 = 4689202000502456320
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = f
	a2 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	Fn9118(m, b+2736, b+1024, b+1008, b+992, b+976)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fB
	Fn10015(m, b+960)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aQ+-1) {
		goto R
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l4)))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto t
	}
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(l1)
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = cA + l1
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+64)))
	hA = *(*float64)(unsafe.Add(a, uint32(Z)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = hA
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e4
	Fn9881(m, l4, b+1136, b+1120)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
N:
	if aO == 0 {
		goto g
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e3
	cz = Fn10003(m, b+1424)
	a = m.M
	if cz != 0 {
		goto r
	}
	goto g
t:
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e8
	Fn8719(m, b+3136, b+1600)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_ne(hB, float64(0)) != 0 {
		goto b
	}
	Q = base.F64_convert_i32_u(l1)
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e9&4294967167 != 67 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = Q
	ab = aa + l1
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+112)))
	hC = *(*float64)(unsafe.Add(a, uint32(ab)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aR
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fc
	Fn9870(m, b+3136, b+1584, b+1568, b+1552)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fe
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = Q
	i = aa + l1
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(i)+128)))
	hD = *(*float64)(unsafe.Add(a, uint32(i)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = hD
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = t
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fh
	Fn9870(m, b+2800, b+1536, b+1520, b+1504)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(aT+-1) {
		goto T
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) != 1 {
		goto h
	}
	goto b
R:
	if aQ == 0 {
		goto b
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e6
	cC = Fn10003(m, b+1616)
	a = m.M
	if cC == 0 {
		goto b
	}
	goto t
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = Q
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	hE = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aU
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = u
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fm
	Fn9870(m, b+3136, b+1472, b+1456, b+1440)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fo
	goto b
T:
	if aT == 0 {
		goto h
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fj
	cG = Fn10003(m, b+1488)
	a = m.M
	if cG != 0 {
		goto b
	}
	goto h
P:
	if aV != 67 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(l1)
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = cO + l1
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+112)))
	hH = *(*float64)(unsafe.Add(a, uint32(ad)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a3
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fE
	Fn9870(m, b+3136, b+944, b+928, b+912)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fG
U:
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fI
	Fn8719(m, b+3136, b+896)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_ne(hI, float64(0)) != 0 {
		goto L
	}
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	R = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = R
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	d = cX + l1
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if fS&4294967167 != 67 {
		goto V
	}
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = fT
	hL = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = hL
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = R
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	hM = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ba
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ba
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = y
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fW
	Fn9870(m, b+3136, b+1280, b+1264, b+1248)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bc
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = z
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bb
	Fn9870(m, l4, b+1232, b+1216, b+1200)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
V:
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	hN = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = hN
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = A
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f1
	Fn9870(m, b+2864, b+1392, b+1376, b+1360)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if 1 < uint64(be+-1) {
		goto W
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto b
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = R
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	hO = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bf
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = B
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f6
	Fn9870(m, b+3136, b+1328, b+1312, b+1296)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = f8
	goto b
W:
	if be == 0 {
		goto u
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f3
	c1 = Fn10003(m, b+1344)
	a = m.M
	if c1 != 0 {
		goto b
	}
	goto u
v:
	Fn10017(m, 42, 97192)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gr
	Fn9878(m, b+3136, b+880, b+864)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	Fn9880(m, b+3184, b+848)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gt
	Fn10157(m, b+3136, b+832, 97528, 3666336)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bk
	c9 = Fn10129(m, b+816, 220888, 9)
	a = m.M
	if c9 != 0 {
		goto X
	}
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gv
	Fn10157(m, b+3136, b+800, 97528, 3666408)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bm
	db = Fn10129(m, b+784, 132904, 5)
	a = m.M
	if db == 0 {
		goto Y
	}
X:
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bo == 0 {
		goto Z
	}
	if bo != 7 {
		goto w
	}
	hR = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(hR) != 0 {
		goto w
	}
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+3192))
	if dc != 72 {
		goto aa
	}
	dd = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	hS = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	de = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(hS))+12))
	if de == dd {
		goto ab
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	Fn10157(m, b+3136, b+544, 262536, 3666480)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = K
	br = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = br
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	Fn9876(m, b+3136, b+528, b+512, b+496, b+480)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gB
ac:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = gN
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(l1)
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	al = dq + l1
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(al)+144)))
	hV = *(*float64)(unsafe.Add(a, uint32(al)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = hV
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hm
	Fn9933(m, b+3136, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hs
	Fn9873(m, b+3136, b+240, b+224, b+208)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto J
Y:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hf
	Fn3024(m, b+3136, b+368, b+352, b+336)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto e
w:
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gV
	Fn8719(m, b+3136, b+768)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	hT = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_eq(hT, float64(0)) != 0 {
		goto ad
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if bz == 0 {
		goto v
	}
	if bz != 7 {
		goto ae
	}
	hU = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.I32_trunc_sat_f64_u(hU) == 0 {
		goto v
	}
ae:
	aj = 0
	J = Fn10106(m, aj, 3)
	a = m.M
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gX
	Fn10109(m, J, aj, b+704)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = J + dl
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = 4607182418800017408
	bU = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = bU
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g0
	Fn9212(m, b+3136, b+688, b+672)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bU
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g3
	Fn9912(m, b+3136, b+656, b+640)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto e
aa:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	Fn10157(m, b+3136, b+624, 262536, 6211752)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = O
	bx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bx
	Fn9876(m, b+3136, b+608, b+592, b+576, b+560)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = gT
	goto e
ab:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ah = 72
	G = Fn10049(m, ag, ah)
	a = m.M
	H = F + G
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bt
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + ai
	I = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = Fn10049(m, ag, ah)
	a = m.M
	h = F + j
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + ai
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gD
	Fn10109(m, j, I, b+464)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(G)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = D
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gJ
	Fn8740(m, b+3136, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gL
	goto ac
ad:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g9
	Fn3024(m, b+3136, b+752, b+736, b+720)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var cg, a, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, Z, d int32
	var aa, ab, ct, cu, cv, cw, cx, cy, cz, cA, cB, r, s, ac, ad, cC int32
	var ae, t, cD, u, L, cE, af, ag, ah, cF, cG, cH, cI, cJ, ai, cK int32
	var cL, cM, aj, cN, cO, cP, v, w, N, cQ, cR, cS, ak, cT, cU, cV int32
	var al, cW, cX, cY, x, y, O, cZ, am, i, an, z, c0, A, P, c1 int32
	var ao, ap, aq, c2, B, c3, c4, c5, C, c6, ar, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var as, D, ds, E, Q, dt, at, au, av, du, dv, dw, dx int32
	var c, aw, ax, dy, dz, dA, dB, dC, dD, dE, dF, ay, dG, dH, dI, dJ int64
	var az, aA, dK, dL, aB, dM, dN, dO, dP, dQ, dR, dS, dT, aC, f, aD int64
	var aE, aF, aG, dU, dV, F, dW, dX, aH, aI, dY, dZ, aJ, d0, d1, aK int64
	var aL, aM, aN, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, aO int64
	var ee, ef, eg, eh, ei, aP, aQ, ej, ek, el, em, en, eo, ep, eq, aR int64
	var aS, er, es, aT, et, eu, ev, ew, aU, aV, ex, ey, ez, eA, eB, G int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, H int64
	var eR, eS, eT, eU, eV, eW, aW, eX, eY, eZ, e0, e1, e2, e3, aX, aY int64
	var aZ, a0, e4, e5, e6, a1, a2, I, e7, e8, a3, a4, e9, fa, fb, fc int64
	var fd, fe, a5, ff, fg, fh, a6, a7, J, fi, fj, fk, fl, fm, fn, a8 int64
	var fo, fp, fq, fr, fs, a9, j, k, ft, fu, fv, fw, ba, bb, bc, fx int64
	var K, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, R, fI, fJ, fK, bd int64
	var fL, be, fM, fN, fO, bf, fP, fQ, bg, bh, bi, bj, fR, fS, fT, fU int64
	var bk, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, bl, bm, bn int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, bo, gi, S, bp, bq int64
	var br, bs, gj, T, bt, bu, bv, gk, U, bw, bx, by, gl, V, bz, gm int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, bA, bB, bC, bD, bE, bF, bG int64
	var gx, W, bH, bI, bJ, bK, gy, X, bL, bM, bN, bO, gz, Y, bP, gA int64
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, bQ, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, bR, g, bS, bT, bU, bV, hs, ht int64
	var hu, bW, bX, bY, bZ, b0, b1, hv, hw, b2, b3, hx, hy, hz, hA, hB float64
	var b4, hC, b5, e, hD, hE, b6, hF, b7, hG, b8, b9, ca, cb, l, n float64
	var cc, cd, hH, hI, h, o, p, q, ce, cf, hJ, hK float64
	cg = m.G0
	a = cg - 4736
	m.G0 = a
	if 33030144 <= uint32(a+2688) {
		goto m
	}
	ch = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ch-(a+2688)) < 131073 {
		goto m
	}
	Fn8678(m, a+2688)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
m:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aw
	ax = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ax
	dy = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ax
	Fn9900(m, a+2672, a+1808, a+1792)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dB
	Fn10157(m, a+2640, a+1776, 214592, 4124112)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dF
	Fn8719(m, a+2320, a+1760)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	hu = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if base.F64_ne(hu, float64(0)) != 0 {
		goto M
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	if 1 < uint64(ay+-1) {
		goto N
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto n
	}
o:
	bR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bR
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = g
	bS = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bS
	bT = 4691651300092280832
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bT
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = g
	bV = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	Fn9118(m, a+2224, a+144, a+128, a+112, a+96)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ht
	Fn10015(m, a+80)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = a + 4736
	return
c:
	Z = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	aa = Fn10106(m, Z, 2)
	b = m.M
	ab = d + aa
	*(*int32)(unsafe.Add(b, uint32(ab))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4683467085290930176
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = F
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(aa)
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dX
	Fn10157(m, a+2320, a+1632, 107328, 4124256)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aH
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dZ
	Fn9881(m, a+2128, a+1616, a+1600)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	if 1 < uint64(aJ+-1) {
		goto O
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto p
	}
q:
	aP = 4691651987287048192
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aQ
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aQ
	Fn10122(m, a+2320, a+1408, a+1392)
	b = m.M
	el = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = em
	ae = 0
	hv = *(*float64)(unsafe.Add(b, uint32(l3)))
	en = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if en == 7 {
		goto P
	}
	t = ae
Q:
	if t == 0 {
		u = ae
		goto R
	}
	cD = int32(*(*uint16)(unsafe.Add(b, uint32(d+t)+6)))
	u = cD
R:
	if u == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(b, uint32(d+u<<2&28)+uint32(_consts[7])))
	if int32(uint32(L)>>16) != u {
		goto r
	}
	cE = *(*int32)(unsafe.Add(b, uint32(d+t)+12))
	af = d + cE
	ag = L & 65535
	ah = ag << 3
	eo = int64(*(*uint8)(unsafe.Add(b, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = eo
	hw = *(*float64)(unsafe.Add(b, uint32(af+ah+L&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = hw
S:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aR
	er = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = es
	Fn9881(m, a+2064, a+1360, a+1344)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(aT+-1) {
		goto T
	}
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto s
	}
t:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 4683840094610653184
	hA = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	cR = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hA))+12))
	if cR == 0 {
		goto U
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aX
	Fn10157(m, a+2320, a+1072, 111680, 4124760)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = a0
	ak = d + l1
	e4 = int64(*(*uint8)(unsafe.Add(b, uint32(ak)+64)))
	hB = *(*float64)(unsafe.Add(b, uint32(ak)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = hB
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = e6
	Fn10157(m, a+2320, a+1056, 214592, 4124832)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = a2
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = I
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a2
	Fn9870(m, a+2320, a+1040, a+1024, a+1008)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = a4
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a3
	Fn9870(m, a+2320, a+992, a+976, a+960)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = fe
	a5 = -2251799813685248
	b4 = float64(133880)
V:
	j = a5
	e = b4
	k = 1715238139330560
	i = 0
d:
	an = 0
	hD = *(*float64)(unsafe.Add(b, uint32(l3)))
	ft = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if ft == 7 {
		goto W
	}
	z = an
X:
	if z == 0 {
		A = an
		goto Y
	}
	c0 = int32(*(*uint16)(unsafe.Add(b, uint32(d+z)+6)))
	A = c0
Y:
	if A == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(b, uint32(d+A<<2&28)+uint32(_consts[8])))
	if int32(uint32(P)>>16) != A {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(d+z)+12))
	ao = d + c1
	ap = P & 65535
	aq = ap << 3
	fu = int64(*(*uint8)(unsafe.Add(b, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = fu
	hE = *(*float64)(unsafe.Add(b, uint32(ao+aq+P&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = hE
Z:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bb
	b6 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = b6
	B = d + l1
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(B)+80)))
	hF = *(*float64)(unsafe.Add(b, uint32(B)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = hF
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bc
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fx
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fz
	Fn9870(m, a+2320, a+816, a+800, a+784)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = fB
	c4 = *(*int32)(unsafe.Add(b, uint32(a)+2568))
	if c4 == 0 {
		goto aa
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fF
	Fn9166(m, a+2320, a+768, 127048, a+752, 4125048, 1)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fH
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	R = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if R&-129 != 67 {
		goto ab
	}
	C = -32
ac:
	c6 = *(*int32)(unsafe.Add(b, uint32(C)+uint32(_consts[3])))
	if c6 != base.I32_trunc_sat_f64_u(b7) {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(C)+uint32(_consts[4]))) = 0
ad:
	ar = C + 4
	if ar != 0 {
		C = ar
		goto ac
	}
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = R
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = b7
	fI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fK
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = R
	Fn9900(m, a+2400, a+736, a+720)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = b6
	bd = int64(*(*uint8)(unsafe.Add(b, uint32(B)+96)))
	hG = *(*float64)(unsafe.Add(b, uint32(B)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bd
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fL
	Fn10157(m, a+2320, a+704, 460344, 4125120)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = be
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fM
	if base.I32_wrap_i64(be) != 6 {
		goto ae
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fO
	Fn8778(m, a+1936, a+544)
	b = m.M
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if 1 < uint64(bf+-1) {
		goto af
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto v
	}
w:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = gL
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if 1 < uint64(bQ+-1) {
		goto ag
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto x
	}
y:
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gX
	Fn10157(m, a+2448, a+304, 214592, 4125480)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gZ
ah:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hb
	Fn9924(m, a+2320, a+288, a+272, a+256, a+240, a+224, a+208)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = hd
ai:
	he = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hf
aj:
	as = 0
	hJ = *(*float64)(unsafe.Add(b, uint32(l3)))
	hg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if hg == 7 {
		goto ak
	}
	D = as
al:
	if D == 0 {
		E = as
		goto am
	}
	ds = int32(*(*uint16)(unsafe.Add(b, uint32(d+D)+6)))
	E = ds
am:
	if E == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d+E<<2&28)+uint32(_consts[9])))
	if int32(uint32(Q)>>16) != E {
		goto z
	}
	dt = *(*int32)(unsafe.Add(b, uint32(d+D)+12))
	at = d + dt
	au = Q & 65535
	av = au << 3
	hh = int64(*(*uint8)(unsafe.Add(b, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = hh
	hK = *(*float64)(unsafe.Add(b, uint32(at+av+Q&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = hK
an:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hl
	dv = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dv == 0 {
		goto ao
	}
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hp
	Fn10004(m, l0, a+176, a+160)
	b = m.M
	goto b
M:
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aC
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = f
	aD = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aD
	aE = 4691650338019606528
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aE
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = f
	aG = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	Fn9118(m, a+2304, a+64, a+48, a+32, a+16)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a))) = dV
	Fn10015(m, a)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dJ
	Fn10157(m, a+2320, a+1728, 98624, 4124184)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = az
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dL
	Fn9881(m, a+2144, a+1712, a+1696)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	if 1 < uint64(aB+-1) {
		goto ap
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto A
	}
	goto c
N:
	if ay == 0 {
		goto o
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dH
	cm = Fn10003(m, a+1744)
	b = m.M
	if cm == 0 {
		goto o
	}
	goto n
A:
	cq = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cq == 0 {
		goto aq
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dR
	Fn10004(m, l0, a+1664, a+1648)
	b = m.M
	goto b
ap:
	if aB == 0 {
		goto c
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dN
	cp = Fn10003(m, a+1680)
	b = m.M
	if cp == 0 {
		goto c
	}
	goto A
aq:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dT
	goto b
p:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 0
	cw = *(*int32)(unsafe.Add(b, uint32(ab)+12))
	if cw == 0 {
		goto ar
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aL
	aM = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aN
	Fn9303(m, a+2528, a+1568, a+1552, -378767545)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d3
	Fn10157(m, a+2512, a+1536, 214592, 4124328)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = d9
	Fn9870(m, a+2560, a+1520, a+1504, a+1488)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	j = -536561674227640
	e = float64(0)
	k = 8796093022208
	i = 1
	goto d
O:
	if aJ == 0 {
		goto q
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d1
	cv = Fn10003(m, a+1584)
	b = m.M
	if cv == 0 {
		goto q
	}
	goto p
ar:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eb
	Fn10157(m, a+2544, a+1472, 214592, 4124400)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	r = Fn10049(m, cB, 72)
	b = m.M
	s = d + r
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = r + 16
	ac = 0
	*(*int32)(unsafe.Add(b, uint32(s))) = ac
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ed
	Fn10109(m, r, ac, a+1456)
	b = m.M
	ad = 1
	*(*int32)(unsafe.Add(b, uint32(s))) = ad
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(r)
	aO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aO
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eg
	Fn9301(m, a+2320, a+1440, a+1424)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ei
	j = -536561674227640
	e = float64(0)
	k = 8796093022208
	i = ad
	goto d
P:
	t = base.I32_trunc_sat_f64_u(hv)
	goto Q
r:
	ep = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = eq
	Fn9162(m, a+2320, a+1376, 103912, 4124472)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto S
B:
	j = a9
	e = b5
	k = 1715238139330560
	i = am
	goto d
U:
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(l1)
	al = d + l1
	ff = int64(*(*uint8)(unsafe.Add(b, uint32(al)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ff
	hC = *(*float64)(unsafe.Add(b, uint32(al)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = hC
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fh
	Fn10157(m, a+2320, a+944, 214592, 4124904)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = a7
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = J
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = a7
	Fn9870(m, a+2320, a+928, a+912, a+896)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fl
	cY = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	x = Fn10049(m, cY, 72)
	b = m.M
	y = d + x
	*(*int64)(unsafe.Add(b, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = x + 16
	O = 0
	*(*int32)(unsafe.Add(b, uint32(y))) = O
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fn
	Fn10109(m, x, O, a+880)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(y))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(x)
	a8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a8
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fq
	Fn9301(m, a+2320, a+864, a+848)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = fs
	a9 = -2251799813685248
	b5 = float64(133880)
	am = O
	goto B
s:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 4684092157651320832
	hx = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	cI = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hx))+12))
	if cI == 0 {
		goto as
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aU
	Fn10157(m, a+2496, a+1312, 111680, 4124544)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(l1)
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ey
	ai = d + l1
	ez = int64(*(*uint8)(unsafe.Add(b, uint32(ai)+48)))
	hy = *(*float64)(unsafe.Add(b, uint32(ai)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = hy
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ez
	Fn10157(m, a+2432, a+1296, 214592, 4124616)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = G
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eF
	Fn9870(m, a+2416, a+1280, a+1264, a+1248)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eL
	Fn9870(m, a+2320, a+1232, a+1216, a+1200)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = eN
	a5 = -2251799813685248
	b4 = float64(141216)
	goto V
T:
	if aT == 0 {
		goto t
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eu
	cH = Fn10003(m, a+1328)
	b = m.M
	if cH == 0 {
		goto t
	}
	goto s
as:
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(l1)
	aj = d + l1
	eO = int64(*(*uint8)(unsafe.Add(b, uint32(aj)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = eO
	hz = *(*float64)(unsafe.Add(b, uint32(aj)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = hz
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eQ
	Fn10157(m, a+2480, a+1184, 214592, 4124688)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = H
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eU
	Fn9870(m, a+2464, a+1168, a+1152, a+1136)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	v = Fn10049(m, cP, 72)
	b = m.M
	w = d + v
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = v + 16
	N = 0
	*(*int32)(unsafe.Add(b, uint32(w))) = N
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eW
	Fn10109(m, v, N, a+1120)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(w))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(v)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eZ
	Fn9301(m, a+2320, a+1104, a+1088)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = e1
	a9 = -2251799813685248
	b5 = float64(141216)
	am = N
	goto B
W:
	z = base.I32_trunc_sat_f64_u(hD)
	goto X
u:
	fv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fw
	Fn9162(m, a+2320, a+832, 214592, 4124976)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto Z
C:
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bC
	o = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	bE = bD + -1
	if 3 < uint64(bE) {
		goto e
	}
	switch base.I32_wrap_i64(bE) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto at
	}
	bF = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bF) {
		goto au
	}
	bG = bF
av:
	W = bG
D:
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = W
	p = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	bI = bH + -1
	if 3 < uint64(bI) {
		goto f
	}
	switch base.I32_wrap_i64(bI) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aw
	}
	bJ = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bJ) {
		goto ax
	}
	bK = bJ
ay:
	X = bK
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = X
	q = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	bM = bL + -1
	if 3 < uint64(bM) {
		goto g
	}
	switch base.I32_wrap_i64(bM) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto az
	}
	bN = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bN) {
		goto aA
	}
	bO = bN
aB:
	Y = bO
F:
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Y
	if i == 0 {
		goto aC
	}
	bP = base.I64_reinterpret_f64(e)
aD:
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bP
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gF
	Fn9895(m, a+2320, a+416, a+400, a+384, 5, a+1880)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = gH
	goto ai
h:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gw
	Fn10157(m, a+2320, a+432, 214592, 4125336)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bA
	goto C
G:
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bp
	bq = bm + -1
	if 3 < uint64(bq) {
		goto i
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aE
	}
	br = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(br) {
		goto aF
	}
	bs = br
aG:
	T = bs
H:
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = T
	bt = bl + -1
	if 3 < uint64(bt) {
		goto j
	}
	switch base.I32_wrap_i64(bt) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aH
	}
	bu = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bu) {
		goto aI
	}
	bv = bu
aJ:
	U = bv
I:
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = U
	bw = S + -1
	if 3 < uint64(bw) {
		goto k
	}
	switch base.I32_wrap_i64(bw) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aK
	}
	bx = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bx) {
		goto aL
	}
	by = bx
aM:
	V = by
J:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = V
	if i == 0 {
		goto aN
	}
	bz = base.I64_reinterpret_f64(e)
aO:
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bz
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gs
	Fn9895(m, a+2320, a+592, a+576, a+560, 5, a+1824)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = gu
	goto aj
l:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gh
	Fn10157(m, a+2320, a+608, 214592, 6233784)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bo
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gi
	hI = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	S = bo
	h = hI
	goto G
aa:
	Fn10017(m, 42, 96824)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f6
	Fn10157(m, a+2368, a+688, 96720, 6233640)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	l = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	n = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if 1 < uint64(bn+-1) {
		goto aP
	}
	cc = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto K
	}
	goto l
v:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bg
	Fn10157(m, a+2320, a+512, 96720, 4125192)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bi
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fU
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if 1 < uint64(bk+-1) {
		goto aQ
	}
	ca = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto L
	}
	goto h
af:
	if bf == 0 {
		goto w
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fQ
	c9 = Fn10003(m, a+528)
	b = m.M
	if c9 == 0 {
		goto w
	}
	goto v
L:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fY
	Fn10157(m, a+2384, a+480, 214592, 4125264)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f2
	Fn9878(m, a+2320, a+464, a+448)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = f4
	goto C
aQ:
	if bk == 0 {
		goto h
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fW
	db = Fn10003(m, a+496)
	b = m.M
	if db == 0 {
		goto h
	}
	goto L
K:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ga
	Fn10157(m, a+2352, a+656, 214592, 6233712)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ge
	Fn9878(m, a+2320, a+640, a+624)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	hH = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	S = gf
	h = hH
	goto G
aP:
	if bn == 0 {
		goto l
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f8
	df = Fn10003(m, a+672)
	b = m.M
	if df == 0 {
		goto l
	}
	goto K
i:
	T = bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto H
aE:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
aR:
	gj = Fn9997(m, n)
	b = m.M
	T = gj
	goto H
aF:
	bs = 9221120237041090560
	goto aG
j:
	U = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto I
aH:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto j
	}
aS:
	gk = Fn9997(m, l)
	b = m.M
	U = gk
	goto I
aI:
	bv = 9221120237041090560
	goto aJ
k:
	V = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto J
aK:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto k
	}
aT:
	gl = Fn9997(m, h)
	b = m.M
	V = gl
	goto J
aL:
	by = 9221120237041090560
	goto aM
aN:
	bz = k | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto aO
e:
	W = bD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto D
at:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto e
	}
aU:
	gx = Fn9997(m, o)
	b = m.M
	W = gx
	goto D
au:
	bG = 9221120237041090560
	goto av
f:
	X = bH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto E
aw:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto f
	}
aV:
	gy = Fn9997(m, p)
	b = m.M
	X = gy
	goto E
ax:
	bK = 9221120237041090560
	goto ay
g:
	Y = bL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto F
az:
	if base.F64_ge(q, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto g
	}
aW:
	gz = Fn9997(m, q)
	b = m.M
	Y = gz
	goto F
aA:
	bO = 9221120237041090560
	goto aB
aC:
	bP = k | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto aD
x:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gP
	Fn10157(m, a+2448, a+352, 214592, 4125408)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gT
	Fn9878(m, a+2320, a+336, a+320)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gV
	goto ah
ag:
	if bQ == 0 {
		goto y
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gN
	dn = Fn10003(m, a+368)
	b = m.M
	if dn == 0 {
		goto y
	}
	goto x
ak:
	D = base.I32_trunc_sat_f64_u(hJ)
	goto al
z:
	hi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hj
	Fn9162(m, a+2320, a+192, 214592, 4125552)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto an
ao:
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(l0))) = hr
	goto b
}
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, b, aP, aQ, F, d, i, aR, G, aS, aT, aU, aV, aW, aX, H int32
	var aY, aZ, I, a0, a1, J, a2, a3, K, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, L, N, bJ, w, x, j, bK, y, k, bL, bM, bN, O, P int32
	var bO, bP, bQ, bR, bS, bT, bU, Q, R, bV, bW, z, l, bX, bY, bZ int32
	var A, S, B, T, b0, b1, b2, b3, b4, b5, U, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, V, C, cn, co int32
	var cp, cq, cr, cs, ct, W, h, cu, X, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg int32
	var c, dh, di, Y, dj, dk, dl, Z, aa, dm, dn, do, dp, e, f, g int64
	var n, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, ab, ac, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, ad, ae, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, af, fw, fx, fy, o, fz, fA, p, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, ag, fL, fM, fN, ah, fO, fP int64
	var fQ, fR, fS, fT, fU, ai, aj, fV, fW, fX, fY, fZ, f0, ak, al, f1 int64
	var f2, am, f3, f4, f5, an, f6, f7, f8, q, f9, ga, gb, gc, gd, ge int64
	var gf, gg, gh, gi, ao, ap, aq, ar, gj, gk, gl, gm, gn, gp, gq, gr int64
	var r, gs, gt, gu, gv, gw, gx, as, gy, gz, gA, at, au, av, aw, gB int64
	var gC, gD, gE, gF, gG, gH, gI, s, gJ, gK, gL, gM, gN, gO, ax, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, ay, az int64
	var g4, g5, g6, g7, g8, g9, aA, aB, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, aC, hk, hl, hm, aD, hn, ho, hp, aE, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, aF, aG, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, aH, aI, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, aJ int64
	var aK, hW, hX, hY, hZ, h0, h1, aL int64
	var h2, t, D, u, h3, E, h4, v, aM, aN, h5 float64
	aO = m.G0
	b = aO - 4992
	m.G0 = b
	if 33030144 <= uint32(b+2944) {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+2944)) < 131073 {
		goto b
	}
	Fn8678(m, b+2944)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c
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
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = di
	F = 2
	Fn9120(m, b+2912, F)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	i = d + base.I32_trunc_sat_f64_u(h2)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aR)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if G != 0 {
		goto c
	}
	aS = Fn10115(m, 126512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(aS)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Y
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dl
	Fn9394(m, b+2432, b+2016, 2103576, b+2000)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = Z
	aa = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aa
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = Z
	do = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dp
	Fn9304(m, b+2432, b+1984, b+1968, b+1952)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if g == 0 {
		goto e
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = n
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = n
	Fn9166(m, b+2816, b+1936, 127008, b+1920, 2697288, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto f
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dv
	Fn9166(m, b+2800, b+1904, 126984, b+1888, 2697360, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	H = base.B2i32(g != 0)
	if H == 0 {
		goto g
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dz
	Fn9166(m, b+2784, b+1872, 126952, b+1856, 2697432, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dD
	Fn9166(m, b+2768, b+1840, 126912, b+1824, 2697504, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	I = base.B2i32(g != 0)
	if I == 0 {
		goto i
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dH
	Fn9166(m, b+2752, b+1808, 126880, b+1792, 2697576, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if I == 0 {
		goto j
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dL
	Fn9166(m, b+2736, b+1776, 126864, b+1760, 2697648, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	J = base.B2i32(g != 0)
	if J == 0 {
		goto k
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dP
	Fn9166(m, b+2720, b+1744, 126832, b+1728, 2697720, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if J == 0 {
		goto l
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dT
	Fn9166(m, b+2704, b+1712, 126800, b+1696, 2697792, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	K = base.B2i32(g != 0)
	if K == 0 {
		goto m
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dX
	Fn9166(m, b+2688, b+1680, 126776, b+1664, 2697864, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if K == 0 {
		goto n
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d1
	Fn9166(m, b+2672, b+1648, 126752, b+1632, 2697936, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d5
	Fn9166(m, b+2656, b+1616, 126736, b+1600, 2698008, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+2840))
	if a7 == 0 {
		goto p
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d9
	Fn9166(m, b+2640, b+1584, 126712, b+1568, 2698080, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if a9 == 0 {
		goto q
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ed
	Fn9166(m, b+2624, b+1552, 126680, b+1536, 2698152, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if bb == 0 {
		goto r
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eh
	Fn9166(m, b+2608, b+1520, 126648, b+1504, 2698224, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if bd == 0 {
		goto s
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = el
	Fn9166(m, b+2592, b+1488, 126616, b+1472, 2698296, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if bf == 0 {
		goto t
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ep
	Fn9166(m, b+2576, b+1456, 126584, b+1440, 2698368, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if bh == 0 {
		goto u
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = et
	Fn9166(m, b+2560, b+1424, 126560, b+1408, 2698440, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bj == 0 {
		goto v
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ex
	Fn9166(m, b+2432, b+1392, 126536, b+1376, 2698512, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ez
	bl = Fn10115(m, 127072)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bm == 0 {
		goto w
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eD
	Fn9166(m, b+2896, b+1360, 126616, b+1344, 2698584, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eF
	bo = Fn10115(m, 127128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bp == 0 {
		goto x
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eJ
	Fn9166(m, b+2432, b+1328, 126776, b+1312, 2698656, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eN
	br = Fn10115(m, 127176)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(br)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bs == 0 {
		goto y
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eR
	Fn9166(m, b+2432, b+1296, 126752, b+1280, 2698728, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eV
	bu = Fn10115(m, 127280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bv == 0 {
		goto z
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eZ
	Fn9166(m, b+2432, b+1264, 126864, b+1248, 2698800, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e3
	bx = Fn10115(m, 127344)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if by == 0 {
		goto A
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e7
	Fn9166(m, b+2432, b+1232, 126712, b+1216, 2698872, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ab
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e9
	bA = Fn10115(m, 127400)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bB == 0 {
		goto B
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fd
	Fn9166(m, b+2432, b+1200, 126536, b+1184, 2698944, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fh
	bD = Fn10115(m, 127464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bE == 0 {
		goto C
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fl
	Fn9166(m, b+2432, b+1168, 126912, b+1152, 2699016, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ad
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fn
	bG = Fn10115(m, 127544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bH == 0 {
		goto D
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fr
	Fn9166(m, b+2432, b+1136, 126800, b+1120, 2699088, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fv
	L = 0
	N = Fn10106(m, L, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+N))) = L
	t = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = t
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = af
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fy
	Fn9212(m, b+2432, b+1104, b+1088)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	x = Fn10049(m, w, 72)
	a = m.M
	j = d + x
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -536561674230792
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(x)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fA
	Fn9301(m, b+2432, b+1072, b+1056)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	y = Fn10049(m, w, 72)
	a = m.M
	k = d + y
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -536561674230784
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(y)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = p
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fC
	Fn9301(m, b+2432, b+1040, b+1024)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = t
	bM = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bM == 0 {
		goto E
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fG
	Fn9166(m, b+2432, b+1008, 126832, b+992, 2699160, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fK
	O = 0
	P = Fn10106(m, O, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+P))) = O
	D = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = D
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fN
	Fn9212(m, b+2432, b+976, b+960)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = D
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fQ
	Fn9212(m, b+2432, b+944, b+928)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = D
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bQ == 0 {
		goto F
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fU
	Fn9166(m, b+2432, b+912, 126952, b+896, 2699232, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ai
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fW
	bS = Fn10115(m, 127672)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bT == 0 {
		goto G
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f0
	Fn9166(m, b+2432, b+880, 126680, b+864, 2699304, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ak
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = f2
	Q = Fn10106(m, 0, 4)
	a = m.M
	R = d + Q
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = -536561674348336
	u = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = u
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f5
	Fn9212(m, b+2432, b+848, b+832)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = u
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f8
	Fn9212(m, b+2432, b+816, b+800)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	z = Fn10049(m, w, 72)
	a = m.M
	l = d + z
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = -536561674226912
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(z)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ga
	Fn9301(m, b+2432, b+784, b+768)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = u
	bY = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if bY == 0 {
		goto H
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ge
	Fn9166(m, b+2432, b+752, 126984, b+736, 2699376, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gi
	A = 0
	S = Fn10106(m, A, 4)
	a = m.M
	B = d + S
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = -536561674226896
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = -536561674226904
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	b0 = Fn10113(m, T+376, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(b0)
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	b1 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h3))+12))
	if b1 == A {
		goto I
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ap
	aq = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	Fn9303(m, b+2864, b+720, b+704, -2005222134)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gp
	Fn9870(m, b+2432, b+688, b+672, b+656)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gr
J:
	E = base.F64_convert_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = E
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gA
	Fn9212(m, b+2432, b+592, b+576)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	U = 0
	b6 = Fn10113(m, T+377, U)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(b6)
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h4))+12))
	if b7 == U {
		goto K
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = au
	av = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	Fn9303(m, b+2832, b+560, b+544, -2005222134)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gG
	Fn9870(m, b+2432, b+528, b+512, b+496)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gI
L:
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = E
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gR
	Fn9212(m, b+2432, b+432, b+416)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = E
	cc = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if cc == 0 {
		goto M
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gV
	Fn9166(m, b+2432, b+400, 127008, b+384, 2699448, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gZ
	ce = Fn10115(m, 127808)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if cf == 0 {
		goto N
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g3
	Fn9166(m, b+2432, b+368, 126880, b+352, 2699520, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ay
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = g5
	ch = Fn10115(m, 127848)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if ci == 0 {
		goto O
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g9
	Fn9166(m, b+2432, b+336, 126648, b+320, 2699592, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aA
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hb
	ck = Fn10115(m, 127888)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if cl == 0 {
		goto P
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hf
	Fn9166(m, b+2432, b+304, 126584, b+288, 2699664, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hj
	V = Fn10106(m, 0, 5)
	a = m.M
	C = d + V
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = -536561674230936
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = -536561674230752
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	v = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = v
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hm
	Fn9212(m, b+2432, b+272, b+256)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = v
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hp
	Fn9212(m, b+2432, b+240, b+224)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = v
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hs
	Fn9212(m, b+2432, b+208, b+192)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = v
	cq = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if cq == 0 {
		goto Q
	}
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	Fn9166(m, b+2432, b+176, 126560, b+160, 2699736, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hA
	cs = Fn10115(m, 127976)
	a = m.M
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aF
	aM = base.F64_convert_i32_u(cs)
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = aM
	ct = Fn10115(m, 128048)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aF
	aN = base.F64_convert_i32_u(ct)
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = aN
	W = 2
	Fn9120(m, b+2880, W)
	a = m.M
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	h = d + base.I32_trunc_sat_f64_u(h5)
	cu = 18504
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cu)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aN
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aM
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if X != 0 {
		goto R
	}
	cv = Fn10115(m, 128120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(cv)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hD
	Fn9394(m, b+2432, b+144, 2103648, b+128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
S:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if cx == 0 {
		goto T
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hH
	Fn9166(m, b+2432, b+112, 126736, b+96, 2699808, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hL
	aH = 4683544600860688384
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn8806(m, b+2432, b+80)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hN
	cA = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if cA == 0 {
		goto U
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hR
	Fn9166(m, b+2432, b+64, 128152, b+48, 2699880, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hV
	aJ = 4683548449151385600
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn8806(m, b+2432, b+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hX
	cD = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if cD == 0 {
		goto V
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b))) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h1
	Fn9166(m, b+2432, b+16, 128208, b, 2699952, 1)
	a = m.M
	cE = m.ExcPending
	if cE == 0 {
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
		*(*int64)(unsafe.Add(a, uint32(l0))) = aL
		m.G0 = b + 4992
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(G)
	goto d
V:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10017(m, 42, 96824)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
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
H:
	Fn10017(m, 42, 96824)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 96824)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = r
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	Fn8733(m, b+2432, b+640, b+624, b+608)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gx
	goto J
K:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = s
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	Fn8733(m, b+2432, b+480, b+464, b+448)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gO
	goto L
R:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(X)
	goto S
}
func Fn7350(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c5, b, c6, c7, aM, c, e, c8, f, U, c9, aN, aO, aP, da, db int32
	var aQ, g, dc, h, V, dd, aR, aS, aT, de, df, dg, dh, aU, i, di int32
	var j, W, dj, aV, aW, aX, dk, dl, dm, dn, do, aY, k, dp, l, X int32
	var dq, aZ, a0, a1, dr, ds, dt, a2, n, du, o, Y, dv, a3, a4, a5 int32
	var dw, dx, dy, dz, dA, a6, p, dB, q, Z, dC, a7, a8, a9, dD, dE int32
	var ba, r, dF, s, aa, dG, bb, bc, bd, dH, dI, be, t, dJ, u, ab int32
	var dK, bf, bg, bh, dL, dM, dN, dO, bi, v, dP, w, ac, dQ, bj, bk int32
	var bl, dR, dS, dT, dU, bm, x, dV, y, ad, dW, bn, bo, bp, dX, dY int32
	var dZ, d0, bq, z, d1, A, ae, d2, br, bs, bt, d3, d4, d5, bu, B int32
	var d6, C, af, d7, bv, bw, bx, d8, d9, ea, eb, ec, ed, ee, ef, by int32
	var D, eg, E, ag, eh, bz, bA, bB, ei, ej, ek, el, bC, F, em, G int32
	var ah, en, bD, bE, bF, eo, ep, eq, er, es, bG, H, et, I, ai, eu int32
	var bH, bI, bJ, ev, ew, ex, ey, bK, J, ez, K, aj, eA, bL, bM, bN int32
	var eB, eC, eD, eE, eF, bO, L, eG, N, ak, eH, bP, bQ, bR, eI, eJ int32
	var eK, eL, bS, O, eM, P, al, eN, bT, bU, bV, eO, eP, bW, Q, eQ int32
	var R, am, eR, bX, bY, bZ, eS, eT, b0, S, eU, T, an, eV, b1, b2 int32
	var b3, eW, eX, eY, eZ int32
	var d, e0, e1, e2, e3, b4, b5, e4, e5, e6, e7, e8, e9, fa, fb, ao int64
	var ap, b6, b7, fc, fd, b8, b9, fe, ff, ca, fg, fh, fi, fj, fk, fl int64
	var fm, fn, cb, cc, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var aq, ar, cd, ce, fA, fB, fC, fD, fE, fF, fG, fH, as, at, cf, cg int64
	var fI, fJ, ch, fK, fL, ci, cj, fM, fN, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, au, av, ck, cl, fW, fX, fY, fZ, f0, f1, cm, cn, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, co, cp, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, gp, gq, aw, ax, cq, cr, gr, gs, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, ay, az, cs, ct, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, aA, aB, cu, cv, gZ, g0, cw, g1, g2, g3, g4, g5, g6, cx, cy int64
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int64
	var aC, aD, cz, cA, hn, ho, cB, cC, hp, hq, cD, hr, hs, ht, hu, hv int64
	var hw, hx, hy, cE, cF, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, aE, aF, cG, cH, hP, hQ, hR, hS, hT, hU, hV int64
	var hW, aG, aH, cI, cJ, hX, hY, cK, hZ, h0, cL, cM, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, cN, cO, ib, ic, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, ip, cP, cQ, iq, ir, is, it, iu, iv, aI, aJ int64
	var cR, cS, iw, ix, iy, iz, iA, iB, aK, aL, cT, cU, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, cV, cW, iK, iL, iM, iN, iO, iP, cX, cY, iQ, iR float64
	var iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, cZ, c0, i2, i3, i4, i5 float64
	var c1, c2, i6, i7, i8, i9, ja, jb, c3, c4, jc, jd, je, jf, jg, jh float64
	var ji, jj float64
	c5 = m.G0
	b = c5 - 4144
	m.G0 = b
	if 33030144 <= uint32(b+2096) {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c6-(b+2096)) < 131073 {
		goto d
	}
	Fn8678(m, b+2096)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
d:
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
	aM = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	iG = *(*float64)(unsafe.Add(a, uint32(l1)))
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e0 == 7 {
		goto H
	}
	e = aM
I:
	if e == 0 {
		f = aM
		goto J
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = c8
J:
	if f == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(U)>>16) != f {
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aN = c + c9
	aO = U & 65535
	aP = aO << 3
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e1
	iH = *(*float64)(unsafe.Add(a, uint32(aN+aP+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iH
K:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b4
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e5
	Fn9881(m, b+2080, b+1584, b+1568)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e7
	aQ = 0
	iI = *(*float64)(unsafe.Add(a, uint32(l1)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e8 == 7 {
		goto L
	}
	g = aQ
M:
	if g == 0 {
		h = aQ
		goto N
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = dc
N:
	if h == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[13])))
	if int32(uint32(V)>>16) != h {
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aR = c + dd
	aS = V & 65535
	aT = aS << 3
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e9
	iJ = *(*float64)(unsafe.Add(a, uint32(aR+aT+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iJ
O:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ao
	b6 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b6
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ap
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b6
	Fn9870(m, b+1952, b+1536, b+1520, b+1504)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b8
	b9 = 4632655904192331776
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b9
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b9
	Fn9906(m, b+1920, b+1488, b+1472)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(ca+-1) {
		goto P
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto g
	}
h:
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fD
	a2 = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l1)))
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fE == 7 {
		goto Q
	}
	n = a2
R:
	if n == 0 {
		o = a2
		goto S
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = du
S:
	if o == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[14])))
	if int32(uint32(Y)>>16) != o {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	a3 = c + dv
	a4 = Y & 65535
	a5 = a4 << 3
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fF
	iP = *(*float64)(unsafe.Add(a, uint32(a3+a5+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iP
T:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = as
	cf = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cf
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = as
	fI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fI
	Fn9870(m, b+1872, b+1280, b+1264, b+1248)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(ch+-1) {
		goto U
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto j
	}
b:
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fR
	a6 = 0
	iQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fS == 7 {
		goto V
	}
	p = a6
W:
	if p == 0 {
		q = a6
		goto X
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dB
X:
	if q == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[15])))
	if int32(uint32(Z)>>16) != q {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a7 = c + dC
	a8 = Z & 65535
	a9 = a8 << 3
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fT
	iR = *(*float64)(unsafe.Add(a, uint32(a7+a9+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iR
Y:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = au
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ck
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = av
	fW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ck
	Fn9870(m, b+1952, b+1168, b+1152, b+1136)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ba = 0
	iS = *(*float64)(unsafe.Add(a, uint32(l1)))
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fY == 7 {
		goto Z
	}
	r = ba
aa:
	if r == 0 {
		s = ba
		goto ab
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dF
ab:
	if s == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[16])))
	if int32(uint32(aa)>>16) != s {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bb = c + dG
	bc = aa & 65535
	bd = bc << 3
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fZ
	iT = *(*float64)(unsafe.Add(a, uint32(bb+bd+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iT
ac:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cm
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f3
	Fn9881(m, b+2000, b+1104, b+1088)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f5
	be = 0
	iU = *(*float64)(unsafe.Add(a, uint32(l1)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f6 == 7 {
		goto ad
	}
	t = be
ae:
	if t == 0 {
		u = be
		goto af
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dJ
af:
	if u == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[17])))
	if int32(uint32(ab)>>16) != u {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bf = c + dK
	bg = ab & 65535
	bh = bg << 3
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f7
	iV = *(*float64)(unsafe.Add(a, uint32(bf+bh+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iV
ag:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = co
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gb
	Fn9881(m, b+1952, b+1056, b+1040)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gd
	dN = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if dN == 0 {
		goto ah
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gh
	Fn9166(m, b+1952, b+1024, 368, b+1008, 3508296, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gl
	bi = 0
	iW = *(*float64)(unsafe.Add(a, uint32(l1)))
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gm == 7 {
		goto ai
	}
	v = bi
aj:
	if v == 0 {
		w = bi
		goto ak
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dP
ak:
	if w == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[18])))
	if int32(uint32(ac)>>16) != w {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bj = c + dQ
	bk = ac & 65535
	bl = bk << 3
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gn
	iX = *(*float64)(unsafe.Add(a, uint32(bj+bl+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iX
al:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aw
	cq = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cq
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aw
	gr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gr
	Fn9870(m, b+1984, b+976, b+960, b+944)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if dT == 0 {
		goto am
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gw
	Fn9166(m, b+1968, b+928, 177168, b+912, 3508440, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gA
	bm = 0
	iY = *(*float64)(unsafe.Add(a, uint32(l1)))
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gB == 7 {
		goto an
	}
	x = bm
ao:
	if x == 0 {
		y = bm
		goto ap
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dV
ap:
	if y == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[19])))
	if int32(uint32(ad)>>16) != y {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bn = c + dW
	bo = ad & 65535
	bp = bo << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gC
	iZ = *(*float64)(unsafe.Add(a, uint32(bn+bp+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iZ
aq:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ay
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cs
	ct = 4682320844418973696
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = az
	gF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cs
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gI
	Fn9876(m, b+1952, b+880, b+864, b+848, b+832)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gK
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if dZ == 0 {
		goto ar
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gO
	Fn9166(m, b+1952, b+816, 172984, b+800, 3508584, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gU
	bq = 0
	i0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	gV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gV == 7 {
		goto as
	}
	z = bq
at:
	if z == 0 {
		A = bq
		goto au
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = d1
au:
	if A == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[20])))
	if int32(uint32(ae)>>16) != A {
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	br = c + d2
	bs = ae & 65535
	bt = bs << 3
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gW
	i1 = *(*float64)(unsafe.Add(a, uint32(br+bt+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = i1
av:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aA
	cu = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cu
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	gZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gZ
	Fn9870(m, b+1776, b+768, b+752, b+736)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(cw+-1) {
		goto aw
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
ax:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if ee == 0 {
		goto ay
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = he
	Fn9166(m, b+1952, b+656, 173568, b+640, 3508800, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hi
	by = 0
	i4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	hj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hj == 7 {
		goto az
	}
	D = by
aA:
	if D == 0 {
		E = by
		goto aB
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = eg
aB:
	if E == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[21])))
	if int32(uint32(ag)>>16) != E {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bz = c + eh
	bA = ag & 65535
	bB = bA << 3
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hk
	i5 = *(*float64)(unsafe.Add(a, uint32(bz+bB+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = i5
aC:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aC
	cz = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	hn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	Fn9870(m, b+1952, b+608, b+592, b+576)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cB
	cC = 4632655904192331776
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cC
	hp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cC
	Fn9906(m, b+1728, b+560, b+544)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(cD+-1) {
		goto aD
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto t
	}
u:
	hR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hS
	bK = 0
	ja = *(*float64)(unsafe.Add(a, uint32(l1)))
	hT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hT == 7 {
		goto aE
	}
	J = bK
aF:
	if J == 0 {
		K = bK
		goto aG
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = ez
aG:
	if K == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[22])))
	if int32(uint32(aj)>>16) != K {
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bL = c + eA
	bM = aj & 65535
	bN = bM << 3
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hU
	jb = *(*float64)(unsafe.Add(a, uint32(bL+bN+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = jb
aH:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aG
	cI = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cI
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	hX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hX
	Fn9870(m, b+1680, b+352, b+336, b+320)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(cK+-1) {
		goto aI
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto w
	}
c:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h6
	bO = 0
	jc = *(*float64)(unsafe.Add(a, uint32(l1)))
	h7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h7 == 7 {
		goto aJ
	}
	L = bO
aK:
	if L == 0 {
		N = bO
		goto aL
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eG
aL:
	if N == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[23])))
	if int32(uint32(ak)>>16) != N {
		goto x
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bP = c + eH
	bQ = ak & 65535
	bR = bQ << 3
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = h8
	jd = *(*float64)(unsafe.Add(a, uint32(bP+bR+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = jd
aM:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	ib = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ic
	Fn9881(m, b+1952, b+240, b+224)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ie
	eK = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if eK == 0 {
		goto aN
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ij
	Fn9166(m, b+1952, b+208, 127912, b+192, 3509448, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = il
	bS = 0
	je = *(*float64)(unsafe.Add(a, uint32(l1)))
	im = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if im == 7 {
		goto aO
	}
	O = bS
aP:
	if O == 0 {
		P = bS
		goto aQ
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = eM
aQ:
	if P == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[24])))
	if int32(uint32(al)>>16) != P {
		goto y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bT = c + eN
	bU = al & 65535
	bV = bU << 3
	in = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = in
	jf = *(*float64)(unsafe.Add(a, uint32(bT+bV+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = jf
aR:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
	iq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ir
	Fn9881(m, b+1952, b+160, b+144)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bW = 0
	jg = *(*float64)(unsafe.Add(a, uint32(l1)))
	is = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if is == 7 {
		goto aS
	}
	Q = bW
aT:
	if Q == 0 {
		R = bW
		goto aU
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = eQ
aU:
	if R == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[25])))
	if int32(uint32(am)>>16) != R {
		goto z
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bX = c + eR
	bY = am & 65535
	bZ = bY << 3
	it = int64(*(*uint8)(unsafe.Add(a, uint32(bX+bY+bZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = it
	jh = *(*float64)(unsafe.Add(a, uint32(bX+bZ+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = jh
aV:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aI
	cR = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cR
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	iw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	Fn9870(m, b+1952, b+112, b+96, b+80)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	b0 = 0
	ji = *(*float64)(unsafe.Add(a, uint32(l1)))
	iy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iy == 7 {
		goto aW
	}
	S = b0
aX:
	if S == 0 {
		T = b0
		goto aY
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = eU
aY:
	if T == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[26])))
	if int32(uint32(an)>>16) != T {
		goto A
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	b1 = c + eV
	b2 = an & 65535
	b3 = b2 << 3
	iz = int64(*(*uint8)(unsafe.Add(a, uint32(b1+b2+b3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iz
	jj = *(*float64)(unsafe.Add(a, uint32(b1+b3+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = jj
B:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aL
	cT = 4682245527872471040
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	iC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iF
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	eX = m.ExcPending
	if eX == 0 {
		m.G0 = b + 4144
		return
	}
a:
	return
H:
	e = base.I32_trunc_sat_f64_u(iG)
	goto I
e:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e3
	Fn9162(m, b+1952, b+1600, 244960, 3507504)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto K
L:
	g = base.I32_trunc_sat_f64_u(iI)
	goto M
f:
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fb
	Fn9162(m, b+1952, b+1552, 268080, 3507576)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto O
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn10017(m, 42, 96824)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fj
	aU = 0
	iK = *(*float64)(unsafe.Add(a, uint32(l1)))
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fk == 7 {
		goto a0
	}
	i = aU
a1:
	if i == 0 {
		j = aU
		goto a2
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = di
a2:
	if j == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(W)>>16) != j {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aV = c + dj
	aW = W & 65535
	aX = aW << 3
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fl
	iL = *(*float64)(unsafe.Add(a, uint32(aV+aX+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iL
a3:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cb
	Fn10157(m, b+2032, b+1424, 3152, 3507720)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if dm == 0 {
		goto a4
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fr
	Fn9166(m, b+2016, b+1408, 153848, b+1392, 3507792, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ft
	Fn9907(m, b+1952, b+1376)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fv
	aY = 0
	iM = *(*float64)(unsafe.Add(a, uint32(l1)))
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fw == 7 {
		goto a5
	}
	k = aY
a6:
	if k == 0 {
		l = aY
		goto a7
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dp
a7:
	if l == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[28])))
	if int32(uint32(X)>>16) != l {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aZ = c + dq
	a0 = X & 65535
	a1 = a0 << 3
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fx
	iN = *(*float64)(unsafe.Add(a, uint32(aZ+a1+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iN
a8:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aq
	cd = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cd
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ar
	fA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cd
	Fn9870(m, b+1952, b+1344, b+1328, b+1312)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
P:
	if ca == 0 {
		goto h
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fh
	dh = Fn10003(m, b+1456)
	a = m.M
	if dh == 0 {
		goto h
	}
	goto g
a0:
	i = base.I32_trunc_sat_f64_u(iK)
	goto a1
C:
	fm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fn
	Fn9162(m, b+1952, b+1440, 245536, 3507648)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a3
a4:
	Fn10017(m, 42, 96824)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	k = base.I32_trunc_sat_f64_u(iM)
	goto a6
D:
	fy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fz
	Fn9162(m, b+1952, b+1360, 267928, 3507864)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a8
Q:
	n = base.I32_trunc_sat_f64_u(iO)
	goto R
i:
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fH
	Fn9162(m, b+1952, b+1296, 267904, 3507936)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto T
j:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if dz == 0 {
		goto aZ
	}
	ci = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ci
	cj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cj
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cj
	Fn9166(m, b+1952, b+1216, 153848, b+1200, 3508008, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fP
	goto b
U:
	if ch == 0 {
		goto b
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fL
	dy = Fn10003(m, b+1232)
	a = m.M
	if dy == 0 {
		goto b
	}
	goto j
V:
	p = base.I32_trunc_sat_f64_u(iQ)
	goto W
k:
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fV
	Fn9162(m, b+1952, b+1184, 268080, 3508080)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto Y
Z:
	r = base.I32_trunc_sat_f64_u(iS)
	goto aa
l:
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f1
	Fn9162(m, b+1952, b+1120, 244960, 3508152)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto ac
ad:
	t = base.I32_trunc_sat_f64_u(iU)
	goto ae
m:
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f9
	Fn9162(m, b+1952, b+1072, 305848, 3508224)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto ag
ai:
	v = base.I32_trunc_sat_f64_u(iW)
	goto aj
n:
	gp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gq
	Fn9162(m, b+1952, b+992, 306608, 3508368)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto al
an:
	x = base.I32_trunc_sat_f64_u(iY)
	goto ao
o:
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gE
	Fn9162(m, b+1952, b+896, 245008, 3508512)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto aq
as:
	z = base.I32_trunc_sat_f64_u(i0)
	goto at
p:
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gY
	Fn9162(m, b+1952, b+784, 267904, 3508656)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto av
q:
	bu = 0
	i2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g3 == 7 {
		goto a9
	}
	B = bu
ba:
	if B == 0 {
		C = bu
		goto bb
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = d6
bb:
	if C == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[29])))
	if int32(uint32(af)>>16) != C {
		goto E
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bv = c + d7
	bw = af & 65535
	bx = bw << 3
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g4
	i3 = *(*float64)(unsafe.Add(a, uint32(bv+bx+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = i3
bc:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	g7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g8
	Fn9881(m, b+1952, b+688, b+672)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ha
	goto ax
aw:
	if cw == 0 {
		goto r
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g2
	d5 = Fn10003(m, b+720)
	a = m.M
	if d5 == 0 {
		goto r
	}
	goto q
a9:
	B = base.I32_trunc_sat_f64_u(i2)
	goto ba
E:
	g5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g6
	Fn9162(m, b+1952, b+704, 306640, 3508728)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto bc
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn10017(m, 42, 96824)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn10017(m, 42, 96824)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	D = base.I32_trunc_sat_f64_u(i4)
	goto aA
s:
	hl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hm
	Fn9162(m, b+1952, b+624, 268080, 3508872)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto aC
t:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hu
	bC = 0
	i6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hv == 7 {
		goto bf
	}
	F = bC
bg:
	if F == 0 {
		G = bC
		goto bh
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = em
bh:
	if G == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[30])))
	if int32(uint32(ah)>>16) != G {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bD = c + en
	bE = ah & 65535
	bF = bE << 3
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hw
	i7 = *(*float64)(unsafe.Add(a, uint32(bD+bF+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = i7
bi:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cE
	Fn10157(m, b+1952, b+496, 3152, 3509016)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hA
	eq = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if eq == 0 {
		goto be
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hE
	Fn9166(m, b+1952, b+480, 128088, b+464, 3509088, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hI
	Fn9907(m, b+1952, b+448)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hK
	bG = 0
	i8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hL == 7 {
		goto bj
	}
	H = bG
bk:
	if H == 0 {
		I = bG
		goto bl
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = et
bl:
	if I == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[31])))
	if int32(uint32(ai)>>16) != I {
		goto G
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bH = c + eu
	bI = ai & 65535
	bJ = bI << 3
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hM
	i9 = *(*float64)(unsafe.Add(a, uint32(bH+bJ+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = i9
bm:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aE
	cG = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cG
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	hP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cG
	Fn9870(m, b+1952, b+416, b+400, b+384)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto c
aD:
	if cD == 0 {
		goto u
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hs
	el = Fn10003(m, b+528)
	a = m.M
	if el == 0 {
		goto u
	}
	goto t
bf:
	F = base.I32_trunc_sat_f64_u(i6)
	goto bg
F:
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hy
	Fn9162(m, b+1952, b+512, 245536, 3508944)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto bi
bj:
	H = base.I32_trunc_sat_f64_u(i8)
	goto bk
G:
	hN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hO
	Fn9162(m, b+1952, b+432, 268080, 3509160)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto bm
aE:
	J = base.I32_trunc_sat_f64_u(ja)
	goto aF
v:
	hV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hW
	Fn9162(m, b+1952, b+368, 264544, 3509232)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aH
w:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if eE == 0 {
		goto bd
	}
	cL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cL
	cM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cM
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cM
	Fn9166(m, b+1952, b+288, 128088, b+272, 3509304, 1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = h4
	goto c
aI:
	if cK == 0 {
		goto c
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h0
	eD = Fn10003(m, b+304)
	a = m.M
	if eD == 0 {
		goto c
	}
	goto w
aJ:
	L = base.I32_trunc_sat_f64_u(jc)
	goto aK
x:
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ia
	Fn9162(m, b+1952, b+256, 306656, 3509376)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto aM
aO:
	O = base.I32_trunc_sat_f64_u(je)
	goto aP
y:
	io = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ip
	Fn9162(m, b+1952, b+176, 268064, 3509520)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aR
aS:
	Q = base.I32_trunc_sat_f64_u(jg)
	goto aT
z:
	iu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iv
	Fn9162(m, b+1952, b+128, 268080, 3509592)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto aV
aW:
	S = base.I32_trunc_sat_f64_u(ji)
	goto aX
A:
	iA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iB
	Fn9162(m, b+1952, b+64, 245008, 3509664)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto B
	goto B
}
func Fn7904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bN, b, bO, bP, bQ, k, c, f, bR, bS, bT, W, bU, bV, X, bW int32
	var Y, l, bX, n, F, bY, Z, aa, ab, bZ, b0, ac, b1, ad, o, b2 int32
	var p, G, b3, ae, af, ag, b4, b5, b6, b7, b8, b9, ca, cb, ah, q int32
	var cc, r, H, cd, ai, aj, ak, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, al, s, cu, t, I, cv, am, an, ao int32
	var cw, cx, cy, cz, cA, cB, cC, cD, ap, u, cE, v, J, cF, aq, ar int32
	var as, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, at, cQ, K, L, au int32
	var N, O, av, e, aw, cR, cS, ax, cT, cU, cV, cW, ay, cX, cY, az int32
	var w, cZ, x, P, c0, aA, aB, aC, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, y, dc, z, Q, dd, aD, aE, aF, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, R, S, aG, ds, dt, du, dv int32
	var dw, A, T, dx, aH, aI, aJ, dy, dz, dA, dB, dC, aK, B, dD, C int32
	var U, dE, aL, aM, aN, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var d, dO, dP, aO, dQ, dR, aP, dS, dT, dU, dV, aQ, dW, dX, aR, dY int64
	var dZ, d0, d1, d2, d3, aS, aT, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, aU, aV, eA, eB, eC, eD, aW, aX, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, aY, aZ, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, a0, a1, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, a2, a3, fw, fx, fy, fz, a4 int64
	var a5, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, a6, a7, fK, fL, fM int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, a8 int64
	var a9, f2, f3, f4, f5, ba, bb, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	var gf, bc, bd, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, be, gr, gs int64
	var bf, gt, gu, bg, bh, gv, bi, gw, gx, gy, gz, gA, g, gB, gC, gD int64
	var gE, h, bj, bk, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, bl int64
	var bm, gQ, gR, gS, gT, gU, gV, bn, bo, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, bp, bq, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, br int64
	var bs, hg, bt, hh, bu, bv, hi, hj, hk, hl, hm, bw, bx, hn, ho, hp int64
	var hq, hr, hs, by, ht, hu, bz, i, bA, bB, bC, bD, hv, V, hw, hx int64
	var hy, hz, hA, hB, bE, bF, hC, hD, D, hE, hF, hG, hH, hI, hJ, hK int64
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, bG, bH, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, E, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int64
	var ie, bI, bJ, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, bK int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, bL, bM float64
	var iU, iV, iW, j, iX, iY, iZ, i0, i1 float64
	bN = m.G0
	b = bN - 4480
	m.G0 = b
	if 33030144 <= uint32(b+2432) {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bO-(b+2432)) < 131073 {
		goto k
	}
	Fn8678(m, b+2432)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dP
	Fn10157(m, b+2416, b+1992, 139696, 5928072)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if k|128 != 195 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	f = c + base.I32_trunc_sat_f64_u(iG)
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bR + -17 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 4:
		goto A
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i
	dm = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = bA + -1
	if 3 < uint64(bB) {
		goto d
	}
	switch base.I32_wrap_i64(bB) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto B
	}
	bC = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bC) {
		goto C
	}
	bD = bC
D:
	V = bD
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = V
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hB
	Fn9927(m, b+2112, 2, dm+7352, b+296, l1, b+280, b+264, 1, b+2024)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	Fn9115(m, b+2368, b+248)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hD
	Fn10116(m, b+232)
	a = m.M
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hF
	dp = Fn9956(m, b+216, b+200, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		goto E
	}
	dr = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	iX = *(*float64)(unsafe.Add(a, uint32(l2)))
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hG == 7 {
		goto F
	}
	S = dr
G:
	aG = R + S
H:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hI
	Fn9957(m, b+2336, b+184)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hK
	dt = Fn9958(m, b+168)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		goto I
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hM
	Fn9477(m, b+2112, b+152)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hO
I:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hS
	if S != 0 {
		goto J
	}
	A = 0
K:
	if A == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(R+5930880+A<<2&28)))
	if int32(uint32(T)>>16) != A {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = R + dx
	aI = T & 65535
	aJ = aI << 3
	hT = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hT
	iY = *(*float64)(unsafe.Add(a, uint32(aH+aJ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iY
L:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h3
	Fn9933(m, b+2112, b+120, b+104, b+88, b+72, b+56)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h5
	dA = Fn9956(m, b+40, b+24, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		goto H
	}
E:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if h6 != 0 {
		goto M
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(iZ) == 0 {
		goto b
	}
M:
	Fn10117(m)
	a = m.M
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h8
	Fn9116(m, b+2112, b+8)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
b:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	m.G0 = b + 4480
	return
a:
	return
N:
	Fn10017(m, 42, 96824)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ia
	aK = 0
	i0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ib == 7 {
		goto P
	}
	B = aK
Q:
	if B == 0 {
		C = aK
		goto R
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dD
R:
	if C == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[32])))
	if int32(uint32(U)>>16) != C {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aL = c + dE
	aM = U & 65535
	aN = aM << 3
	ic = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ic
	i1 = *(*float64)(unsafe.Add(a, uint32(aL+aN+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = i1
o:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bI
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ij
	Fn10157(m, b+2320, b+472, 3152, 5928216)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = io
	is = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = it
	Fn9933(m, b+2400, b+456, b+440, b+424, b+408, b+392)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iv
	Fn10157(m, b+2384, b+376, 139696, 5928288)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ix
	dJ = Fn10129(m, b+360, 872440, 7)
	a = m.M
	if dJ == 0 {
		goto b
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iB
	Fn10157(m, b+2352, b+344, 3152, 5928360)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if dL == 0 {
		goto N
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iF
	Fn9166(m, b+2336, b+328, 3152, b+312, 5928432, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
S:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = by
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hu
	bz = 4693597023356583936
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	dl = Fn10130(m, b+520, b+504)
	a = m.M
	if dl != 0 {
		goto O
	}
	goto c
T:
	Fn10017(m, 42, 96824)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn10017(m, 42, 96824)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = be
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gs
	bf = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = be
	cO = Fn10130(m, b+952, b+936)
	a = m.M
	if cO == 0 {
		goto c
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gu
	Fn10157(m, b+2384, b+920, 622176, 5930304)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bh
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gv
	at = 0
	bi = bh & 4294967295
	if bi == 72 {
		K = at
		goto Z
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gx
	Fn9115(m, b+2352, b+904)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gz
	Fn10116(m, b+888)
	a = m.M
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	K = base.I32_trunc_sat_f64_u(iR)
Z:
	L = c + K
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	au = base.I32_trunc_sat_f64_u(iS)
	N = c + au
	iT = *(*float64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gA == 7 {
		goto aa
	}
	O = 0
ab:
	av = c + O
	e = at
ac:
	if bi != 72 {
		goto ad
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if aw <= e {
		goto e
	}
	if uint32(aw) <= uint32(e) {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cR) <= uint32(e) {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+cS+e<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g
g:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bs
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hg
	if base.I32_wrap_i64(bs) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(au)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bt
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hh
	Fn9424(m, b+2224, b+616, e)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
af:
	y = e + 1
h:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bu
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hj
	if O != 0 {
		goto ag
	}
	z = 0
ah:
	if z == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+5930376+z<<2&28)))
	if int32(uint32(Q)>>16) != z {
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aD = c + dd
	aE = Q & 65535
	aF = aE << 3
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hk
	iW = *(*float64)(unsafe.Add(a, uint32(aD+aF+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iW
ai:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hn
	hr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hs
	Fn9876(m, b+2112, b+584, b+568, b+552, b+536)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	e = y
	goto ac
q:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a0
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e3
	Fn10157(m, b+2320, b+1928, 97168, 5929296)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e8
	fc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fd
	Fn9933(m, b+2272, b+1912, b+1896, b+1880, b+1864, b+1848)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ff
	Fn10157(m, b+2384, b+1832, 139696, 5929368)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fh
	cq = Fn10129(m, b+1816, 872440, 7)
	a = m.M
	if cq == 0 {
		goto aj
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fl
	Fn10157(m, b+2352, b+1800, 3152, 5929440)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if cs == 0 {
		goto V
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fp
	Fn9166(m, b+2336, b+1784, 97168, b+1768, 5929512, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
aj:
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fr
	al = 0
	iN = *(*float64)(unsafe.Add(a, uint32(l2)))
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fs == 7 {
		goto ak
	}
	s = al
al:
	if s == 0 {
		t = al
		goto am
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cu
am:
	if t == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[33])))
	if int32(uint32(I)>>16) != t {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	am = c + cv
	an = I & 65535
	ao = an << 3
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ft
	iO = *(*float64)(unsafe.Add(a, uint32(am+ao+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iO
an:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a2
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fz
	Fn10157(m, b+2112, b+1736, 127032, 5929656)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a5
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a5
	fG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fH
	Fn9933(m, b+2256, b+1720, b+1704, b+1688, b+1672, b+1656)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fJ
	Fn10157(m, b+2112, b+1640, 139696, 5929728)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a6
	cA = Fn10129(m, b+1624, 872440, 7)
	a = m.M
	if cA == 0 {
		goto ao
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fN
	Fn10157(m, b+2112, b+1608, 3152, 5929800)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fP
	cC = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if cC == 0 {
		goto W
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fT
	Fn9166(m, b+2112, b+1592, 127032, b+1576, 5929872, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fV
ao:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fX
	ap = 0
	iP = *(*float64)(unsafe.Add(a, uint32(l2)))
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fY == 7 {
		goto ap
	}
	u = ap
aq:
	if u == 0 {
		v = ap
		goto ar
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cE
ar:
	if v == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[34])))
	if int32(uint32(J)>>16) != v {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aq = c + cF
	ar = J & 65535
	as = ar << 3
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fZ
	iQ = *(*float64)(unsafe.Add(a, uint32(aq+as+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iQ
as:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a8
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f5
	Fn10157(m, b+2112, b+1544, 127056, 5930016)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bb
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bb
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gd
	Fn9933(m, b+2240, b+1528, b+1512, b+1496, b+1480, b+1464)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gf
	Fn10157(m, b+2112, b+1448, 139696, 5930088)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bc
	cK = Fn10129(m, b+1432, 872440, 7)
	a = m.M
	if cK == 0 {
		goto b
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gj
	Fn10157(m, b+2112, b+1416, 3152, 5930160)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gl
	cM = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if cM == 0 {
		goto X
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gq
	Fn9166(m, b+2112, b+1400, 127056, b+1384, 5930232, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
t:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eZ
	Fn9162(m, b+2112, b+1944, 872568, 5929224)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto q
u:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aS
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d7
	Fn10157(m, b+2320, b+1320, 127160, 5928576)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ec
	eg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eh
	Fn9933(m, b+2304, b+1304, b+1288, b+1272, b+1256, b+1240)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ej
	Fn10157(m, b+2384, b+1224, 139696, 5928648)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = el
	b8 = Fn10129(m, b+1208, 872440, 7)
	a = m.M
	if b8 == 0 {
		goto at
	}
	em = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ep
	Fn10157(m, b+2352, b+1192, 3152, 5928720)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if ca == 0 {
		goto T
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = et
	Fn9166(m, b+2336, b+1176, 127160, b+1160, 5928792, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
at:
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ev
	ah = 0
	iL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ew == 7 {
		goto au
	}
	q = ah
av:
	if q == 0 {
		r = ah
		goto aw
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cc
aw:
	if r == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[35])))
	if int32(uint32(H)>>16) != r {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ai = c + cd
	aj = H & 65535
	ak = aj << 3
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ex
	iM = *(*float64)(unsafe.Add(a, uint32(ai+ak+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iM
ax:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aU
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eD
	Fn10157(m, b+2112, b+1128, 131176, 5928936)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aX
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aX
	eK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eL
	Fn9933(m, b+2288, b+1112, b+1096, b+1080, b+1064, b+1048)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eN
	Fn10157(m, b+2112, b+1032, 139696, 5929008)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aY
	ci = Fn10129(m, b+1016, 872440, 7)
	a = m.M
	if ci == 0 {
		goto b
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eR
	Fn10157(m, b+2112, b+1000, 3152, 5929080)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eT
	ck = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if ck == 0 {
		goto U
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	Fn9166(m, b+2112, b+984, 131176, b+968, 5929152, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
w:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d3
	Fn9162(m, b+2112, b+1336, 872568, 5928504)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto u
A:
	if k != 195 {
		goto ay
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ac = bZ
az:
	if ac != 67 {
		goto c
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aQ
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dX
	aR = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aQ
	b1 = Fn10130(m, b+1976, b+1960)
	a = m.M
	if b1 == 0 {
		goto c
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dZ
	ad = 0
	iJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d0 == 7 {
		goto aA
	}
	o = ad
aB:
	if o == 0 {
		p = ad
		goto aC
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = b2
aC:
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[36])))
	if int32(uint32(G)>>16) != p {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ae = c + b3
	af = G & 65535
	ag = af << 3
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d1
	iK = *(*float64)(unsafe.Add(a, uint32(ae+ag+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iK
	goto q
y:
	if k != 195 {
		goto aD
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	X = bU
aE:
	if X != 76 {
		goto c
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aO
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dR
	aP = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aO
	bW = Fn10130(m, b+1368, b+1352)
	a = m.M
	if bW == 0 {
		goto c
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dT
	Y = 0
	iH = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == 7 {
		goto aF
	}
	l = Y
aG:
	if l == 0 {
		n = Y
		goto aH
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bX
aH:
	if n == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[37])))
	if int32(uint32(F)>>16) != n {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Z = c + bY
	aa = F & 65535
	ab = aa << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dV
	iI = *(*float64)(unsafe.Add(a, uint32(Z+ab+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iI
	goto u
z:
	if k != 195 {
		goto aI
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	W = bS
aJ:
	switch W&65535 + -79 {
	case 0:
		goto S
	default:
		goto c
	case 4:
		goto Y
	}
aI:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	W = bT
	goto aJ
aD:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	X = bV
	goto aE
aF:
	l = base.I32_trunc_sat_f64_u(iH)
	goto aG
ay:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ac = b0
	goto az
aA:
	o = base.I32_trunc_sat_f64_u(iJ)
	goto aB
au:
	q = base.I32_trunc_sat_f64_u(iL)
	goto av
v:
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ez
	Fn9162(m, b+2112, b+1144, 872568, 5928864)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ax
ak:
	s = base.I32_trunc_sat_f64_u(iN)
	goto al
r:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fv
	Fn9162(m, b+2112, b+1752, 872568, 5929584)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto an
ap:
	u = base.I32_trunc_sat_f64_u(iP)
	goto aq
s:
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f1
	Fn9162(m, b+2112, b+1560, 872568, 5929944)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto as
aa:
	O = base.I32_trunc_sat_f64_u(iT)
	goto ab
f:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = br
	goto g
e:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if gH != 0 {
		goto aK
	}
	if K == 0 {
		goto aL
	}
aK:
	Fn10117(m)
	a = m.M
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gJ
	Fn9116(m, b+2112, b+840)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aL:
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gL
	az = 0
	iU = *(*float64)(unsafe.Add(a, uint32(l2)))
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gM == 7 {
		goto aM
	}
	w = az
aN:
	if w == 0 {
		x = az
		goto aO
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cZ
aO:
	if x == 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[38])))
	if int32(uint32(P)>>16) != x {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aA = c + c0
	aB = P & 65535
	aC = aB << 3
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gN
	iV = *(*float64)(unsafe.Add(a, uint32(aA+aC+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iV
aP:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bl
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gR
	Fn10157(m, b+2336, b+808, 111736, 5930520)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gV
	Fn10157(m, b+2112, b+792, 3152, 5930592)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bo
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g3
	Fn9933(m, b+2192, b+776, b+760, b+744, b+728, b+712)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g5
	Fn10157(m, b+2112, b+696, 139696, 5930664)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bp
	c6 = Fn10129(m, b+680, 872440, 7)
	a = m.M
	if c6 == 0 {
		goto b
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g9
	Fn10157(m, b+2112, b+664, 3152, 5930736)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hb
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if c8 == 0 {
		goto aQ
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hf
	Fn9166(m, b+2112, b+648, 3152, b+632, 5930808, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
ad:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gC
	Fn9207(m, b+2112, b+872)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gE
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cU) < 3 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(cV) <= 2 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+cW)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = h
j:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(bk+-1) {
		goto aS
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		y = e
		goto h
	}
	goto e
ae:
	if g&4398046511104 != 0 {
		ax = b + 2112
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
i:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bj
	goto j
aR:
	if h&4398046511104 != 0 {
		ay = b + 2080
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
aS:
	if bk == 0 {
		y = e
		goto h
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gG
	cX = Fn10003(m, b+856)
	a = m.M
	if cX == 0 {
		y = e
		goto h
	}
	goto e
aM:
	w = base.I32_trunc_sat_f64_u(iU)
	goto aN
x:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gP
	Fn9162(m, b+2112, b+824, 872568, 5930448)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aP
aQ:
	Fn10017(m, 42, 96824)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(av)+6)))
	z = dc
	goto ah
p:
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hm
	Fn9162(m, b+2112, b+600, 872064, 5930376)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ai
d:
	V = bA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
aT:
	hv = Fn9997(m, j)
	a = m.M
	V = hv
	goto l
C:
	bD = 9221120237041090560
	goto D
F:
	S = base.I32_trunc_sat_f64_u(iX)
	goto G
J:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+6)))
	A = dw
	goto K
m:
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hV
	Fn9162(m, b+2112, b+136, 871976, 5930880)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto L
P:
	B = base.I32_trunc_sat_f64_u(i0)
	goto Q
n:
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ie
	Fn9162(m, b+2112, b+488, 872568, 5928144)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn9656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cf, b, cg, ch, ci, cj, ck, cl, cm, cn, aB, co, aC, cp, cq, cr int32
	var aD, d, aE, cs, D, ct, cu, cv, cw, cx, aF, l, aG, R, cy, cz int32
	var cA, cB, cC, cD, cE, cF, aH, aI, S, cG, cH, cI, cJ, cK, cL, E int32
	var cM, cN, cO, cP, cQ, aJ, n, aK, T, cR, cS, cT, cU, cV, cW, cX int32
	var aL, aM, U, cY, cZ, c0, c1, c2, c3, aN, V, c4, c5, aO, aP, o int32
	var aQ, W, c6, c7, c8, c9, da, db, dc, aR, aS, X, dd, de, df, dg int32
	var dh, di, aT, dj, dk, dl, dm, dn, aU, aV, Y, F, do, dp, dq, dr int32
	var y, aW, ds, G, dt, du, dv, dw, aX, aY, Z, H, dx, dy, dz, dA int32
	var z, aZ, dB, I, a0, a1, a2, p, a3, aa, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, a4, dR, a5, ab, dS, dT, dU int32
	var dV, dW, dX, dY, ac, dZ, a6, J, d0, d1, d2, a7, K, a8, a9, ad int32
	var d3, d4, C, ba, bb, d5, d6, d7, bc, bd, be, bf, bg, d8, bh, bi int32
	var d9, ea, eb, ec, ed, ee, ef, eg int32
	var c, eh, ei, ej, ek, el, em, en, eo, ep, eq, ae, er, es, et, eu int64
	var ev, ew, ex, ey, ez, A, bj, bk, bl, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, q, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, bm, af, e3, bn, e4, e5, bo, B, L int64
	var e6, e7, e8, e9, fa, fb, fc, r, fd, ag, bp, fe, ff, ah, bq, br int64
	var fg, fh, fi, fj, bs, bt, fk, fl, fm, fn, fo, fp, bu, g, fq, fr int64
	var fs, ai, ft, fu, fv, fw, fx, s, fy, aj, bv, fz, fA, ak, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, t, fR int64
	var fS, al, bw, fT, bx, by, fU, fV, bz, bA, fW, fX, fY, N, bB, bC int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, u, f7, am, bD, f8, f9, an, ga int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, v, gt, ao, bE, gu, bF, bG, gv, gw, bH, bI, gx, gy, gz, O int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var gQ, gR, gS, i, w, gT, ap, bJ, gU, gV, aq, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, ar, he, hf int64
	var hg, bK, P, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, bL, bM, hB, bN, bO, bP, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, bQ, hR, hS, hT int64
	var hU, hV, hW, bR, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8 int64
	var h9, bS, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int64
	var ip, as, iq, ir, is, it, iu, iv, bT, bU, iw, ix, iy, iz, iA, iB int64
	var iC, iD, iE, iF, iG, iH int64
	var bV, bW, j, iI, iJ, iK, iL, iM, iN, e, iO, iP, bX, iQ, at, bY float64
	var f, h, iR, iS, au, iT, iU, iV, bZ, iW, av, iX, iY, iZ, b0, i0 float64
	var Q, b1, b2, b3, i1, i2, b4, i3, aw, i4, i5, b5, i6, ax, i7, i8 float64
	var b6, k, i9, ja, b7, jb, ay, b8, jc, jd, je, b9, ca, jf, cb, cc float64
	var jg, jh, ji, jj, x, jk, jl, cd, az, ce, jm, jn, aA float64
	_, _, _ = cs, ct, cM
	cf = m.G0
	b = cf - 6496
	m.G0 = b
	if 33030144 <= uint32(b+2304) {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cg-(b+2304)) < 131073 {
		goto w
	}
	Fn8678(m, b+2304)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
w:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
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
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ek
	Fn9804(m, b+2288, b+1792, b+1776)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = em
	Fn10157(m, b+2256, b+1760, 1140968, 6347624)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eq
	Fn10157(m, b+4448, b+1744, 1197216, 6347696)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ae
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = er
	if 1 < uint64(ae+-1) {
		goto ad
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto x
	}
y:
	aB = 0
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = Fn10106(m, aB, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co+aC))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aC)
ae:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ez
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = A
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = A
	bk = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = A
	Fn9870(m, l0, b+1680, b+1664, b+1648)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cq == 0 {
		goto af
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eD
	Fn9166(m, b+4448, b+1632, 1196728, b+1616, 6347840, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eF
	aD = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = Fn10106(m, aD, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aE))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(aE)
	cs = base.B2i32(33030144 <= uint32(b+4448))
	j = float64(0)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ct = base.B2i32(D != 72)
	if D != 72 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	iI = *(*float64)(unsafe.Add(a, uint32(l4)))
	cu = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iI))))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(cu)
ai:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if eK != 1 {
		goto z
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if eL != 1 {
		goto z
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if base.F64_lt(iJ, iK) != 0 {
		goto A
	}
aj:
	iw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iB
	Fn9741(m, b+4448, b+1552, b+1536)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iD
	ee = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if ee == 0 {
		goto ak
	}
	iE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iH
	Fn9166(m, b+4448, b+1520, 1140968, b+1504, 6347912, 1)
	a = m.M
	ef = m.ExcPending
	if ef == 0 {
		m.G0 = b + 6496
		return
	}
a:
	return
x:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ev
	Fn10157(m, b+2208, b+1712, 1197216, 6347768)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ex
	Fn9805(m, b+2224, b+1696)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto ae
ad:
	if ae == 0 {
		goto y
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = et
	cl = Fn10003(m, b+1728)
	a = m.M
	if cl == 0 {
		goto y
	}
	goto x
af:
	Fn10017(m, 42, 1103040)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn10017(m, 42, 1103040)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eH
	Fn9872(m, b+4448, b+1600)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eJ
	goto ai
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = j
	if D != 72 {
		goto am
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto B
	}
	l = base.I32_trunc_sat_f64_u(j)
an:
	if 2147483646 < uint32(l) {
		goto C
	}
	if base.F64_ne(j, base.F64_convert_i32_u(l)) != 0 {
		goto C
	}
	iL = *(*float64)(unsafe.Add(a, uint32(l4)))
	aG = base.I32_trunc_sat_f64_u(iL)
	R = d + aG
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cy) <= uint32(l) {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cz) <= uint32(l) {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+cA+l<<3)))
	if q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(q) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = q
m:
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = af
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e3
	if base.I32_wrap_i64(af) != 0 {
		bo = af
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aG)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bn
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e4
	Fn9424(m, b+2160, b+1392, l)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	bo = e5
ap:
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	B = bo
	e = iN
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = L
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = B
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fc
	Fn9876(m, b+2144, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if aH != 72 {
		goto ar
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aI = base.I32_trunc_sat_f64_u(iO)
	S = d + aI
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if cG == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if cH == 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+cI)))
	if r == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(r) {
		goto as
	}
	ah = 1
	at = base.F64_reinterpret_i64(r)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = at
E:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fp
	bu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
	bY = float64(0)
	f = bY
	g = bu
	h = bY
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = f
	E = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	cM = base.B2i32(E != 72)
	if E != 72 {
		goto au
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cN = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iR))))
	ai = 1
	au = base.F64_convert_i32_u(cN)
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = au
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if ft != 1 {
		goto F
	}
	if ai != 1 {
		goto F
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_lt(iT, au) != 0 {
		goto G
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = h
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 != 72 {
		goto ax
	}
	if B != 1 {
		goto n
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto H
	}
	p = base.I32_trunc_sat_f64_u(e)
ay:
	if 2147483646 < uint32(p) {
		goto I
	}
	if base.F64_ne(e, base.F64_convert_i32_u(p)) != 0 {
		goto I
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = base.I32_trunc_sat_f64_u(i9)
	aa = d + a3
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(dC) <= uint32(p) {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(dD) <= uint32(p) {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+dE+p<<3)))
	if w == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(w) {
		goto az
	}
	aq = 1
	ay = base.F64_reinterpret_i64(w)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ay
o:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ar
	he = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = he
	if ar&4294967167 == 67 {
		goto aA
	}
	bN = ar & 4294967295
aB:
	if base.I32_wrap_i64(bN) != 0 {
		goto K
	}
	je = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.I32_trunc_sat_f64_u(je) == 0 {
		goto c
	}
K:
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if bP != 1 {
		goto aC
	}
	if bO != 1 {
		goto d
	}
	if base.F64_ne(b9, ca) != 0 {
		goto d
	}
c:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(bQ+-1) {
		goto aD
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto L
	}
p:
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if base.I32_wrap_i64(B) != 1 {
		goto aE
	}
	ac = base.I32_wrap_i64(bR)
	if ac == 72 {
		goto aF
	}
	if ac == 81 {
		goto aG
	}
	if ac != 0 {
		goto aH
	}
	Fn10017(m, 42, 1103040)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eP
	cw = Fn10149(m, b+1584, b+1568)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != -1 {
		goto aj
	}
	goto A
l:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bm
	goto m
q:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	B = e2
	e = iM
	goto aq
am:
	if D&-129 != 67 {
		goto aI
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eX
	Fn9060(m, b+4448, b+1456, b+1440)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto q
B:
	if base.F64_gt(j, float64(0)) != 0 {
		goto aJ
	}
	aF = 0
aK:
	l = aF
	goto an
aJ:
	aF = -1
	goto aK
C:
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eT
	Fn9878(m, b+4448, b+1424, b+1408)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto q
ao:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto m
aI:
	eY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e1
	Fn9878(m, b+4448, b+1488, b+1472)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto q
ar:
	if aH&-129 != 67 {
		goto aL
	}
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bq
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = br
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = br
	Fn9060(m, b+4448, b+1280, b+1264)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fj
	goto E
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aI)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bp
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fe
	Fn9424(m, b+4448, b+1248, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ah = ff
	at = iQ
	goto D
as:
	if r&4398046511104 == 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	iP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ag = fd
	bX = iP
aN:
	if base.I32_wrap_i64(ag) != 0 {
		ah = ag
		at = bX
		goto D
	}
	goto e
aM:
	ag = int64(uint64(r)>>43) & 255
	bX = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aN
aL:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bt
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bt
	Fn9878(m, b+4448, b+1312, b+1296)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fn
	goto E
au:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fr
	Fn9872(m, b+4448, b+1232)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	iS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ai = fs
	au = iS
	goto av
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	if E != 72 {
		goto aO
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto M
	}
	n = base.I32_trunc_sat_f64_u(f)
aP:
	if 2147483646 < uint32(n) {
		goto N
	}
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		goto N
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aK = base.I32_trunc_sat_f64_u(iU)
	T = d + aK
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(cR) <= uint32(n) {
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(cS) <= uint32(n) {
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+cT+n<<3)))
	if s == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(s) {
		goto aQ
	}
	ak = 1
	av = base.F64_reinterpret_i64(s)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = av
r:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if aL != 72 {
		goto aR
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	aM = base.I32_trunc_sat_f64_u(iX)
	U = d + aM
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if cY == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cZ == 0 {
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+c0)))
	if t == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(t) {
		goto aS
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bC = fR
	b2 = base.F64_reinterpret_i64(t)
	b3 = iY
aT:
	if bC != 1 {
		i = g
		k = h
		goto b
	}
	if base.F64_eq(b2, b3) != 0 {
		goto i
	}
	i = g
	k = h
b:
	f = base.F64_add(f, float64(1))
	g = i
	h = k
	goto at
F:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fx
	cP = Fn10149(m, b+1216, b+1200)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != -1 {
		goto aw
	}
	goto G
aO:
	if E&-129 != 67 {
		goto aU
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fI
	Fn9060(m, b+4448, b+528, b+512)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fK
	goto r
M:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aV
	}
	aJ = 0
aW:
	n = aJ
	goto aP
aV:
	aJ = -1
	goto aW
N:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fE
	Fn9878(m, b+2096, b+496, b+480)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto r
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(aK)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bv
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fz
	Fn9424(m, b+4448, b+464, n)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ak = fA
	av = iW
	goto O
aQ:
	if s&4398046511104 == 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	iV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	aj = fy
	bZ = iV
aY:
	if base.I32_wrap_i64(aj) != 0 {
		ak = aj
		av = bZ
		goto O
	}
	goto g
aX:
	aj = int64(uint64(s)>>43) & 255
	bZ = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto aY
aU:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fO
	Fn9878(m, b+4448, b+560, b+544)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fQ
	goto r
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if aO != 72 {
		goto aZ
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto P
	}
	o = base.I32_trunc_sat_f64_u(f)
a0:
	if 2147483646 < uint32(o) {
		goto Q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(o)) != 0 {
		goto Q
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aQ = base.I32_trunc_sat_f64_u(i1)
	W = d + aQ
	c6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(c6) <= uint32(o) {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(c7) <= uint32(o) {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+c8+o<<3)))
	if u == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(u) {
		goto a1
	}
	an = 1
	aw = base.F64_reinterpret_i64(u)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = aw
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if aR != 72 {
		goto a2
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	aS = base.I32_trunc_sat_f64_u(i4)
	X = d + aS
	dd = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(dd) < 2 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(de) < 2 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+df)+8))
	if v == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(v) {
		goto a3
	}
	O = 1
	ax = base.F64_reinterpret_i64(v)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gA
	aT = 0
	dj = Fn10129(m, b+112, aT, aT)
	a = m.M
	if dj != 0 {
		goto a4
	}
	if 33030144 <= uint32(b+4448) {
		goto T
	}
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dk-(b+4448)) < 131073 {
		goto T
	}
	Fn8678(m, b+4448)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
T:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gE
	Fn9674(m, b+4432, b+48, b+32)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if gF != 1 {
		goto a5
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.F64_eq(i7, float64(-1)) != 0 {
		i = g
		k = h
		goto b
	}
a5:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gH
	dn = 2
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[45]))))
	Y = aU * 12
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46])))
	do = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[47])))
	if uint32(do) <= uint32(F) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46]))) = F + aV
	dp = *(*int32)(unsafe.Add(a, _consts[48]))
	dq = 72
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(F)>>4)))) = uint8(dq)
	y = F
a7:
	aW = 0
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ds + y
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gJ
	Fn10109(m, y, 0, b+16)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = gL
	Fn10109(m, y, 1, b)
	a = m.M
	b6 = base.F64_convert_i32_u(y)
a8:
	i = 72
	k = b6
	goto b
a9:
	aN = base.I32_wrap_i64(bB)
	V = base.I32_wrap_i64(N)
	if V&-129 != 67 {
		goto ba
	}
	if aN&-129 == 67 {
		goto bb
	}
ba:
	if V != aN {
		i = g
		k = h
		goto b
	}
	if V != 4 {
		goto bc
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f2
	c4 = Fn10146(m, b+368, b+352)
	a = m.M
	if c4 == 0 {
		goto i
	}
	i = g
	k = h
	goto b
U:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = N
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if N != 1 {
		goto a9
	}
	bC = bB
	b2 = Q
	b3 = b1
	goto aT
t:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	N = fY
	Q = i0
	goto U
aR:
	if aL&-129 != 67 {
		goto bd
	}
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = by
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	Fn9060(m, b+4448, b+416, b+400)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto t
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aM)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fT
	Fn9424(m, b+4448, b+384, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto t
aS:
	if t&4398046511104 == 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	al = fS
	b0 = iZ
bf:
	if base.I32_wrap_i64(al) != 0 {
		N = al
		Q = b0
		goto U
	}
	goto h
be:
	al = int64(uint64(t)>>43) & 255
	b0 = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto bf
bd:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bA
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	Fn9878(m, b+4448, b+448, b+432)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto t
bb:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f6
	c5 = Fn10130(m, b+336, b+320)
	a = m.M
	if c5 == 0 {
		i = g
		k = h
		goto b
	}
	goto i
bc:
	if base.I32_trunc_sat_f64_u(Q) == base.I32_trunc_sat_f64_u(b1) {
		goto i
	}
	i = g
	k = h
	goto b
aZ:
	if aO&-129 != 67 {
		goto bg
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gj
	Fn9060(m, b+4448, b+272, b+256)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gl
	goto s
P:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bh
	}
	aP = 0
bi:
	o = aP
	goto a0
bh:
	aP = -1
	goto bi
Q:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gd
	Fn9878(m, b+4448, b+240, b+224)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gf
	goto s
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(aQ)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f8
	Fn9424(m, b+4448, b+208, o)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	an = f9
	aw = i3
	goto R
a1:
	if u&4398046511104 == 0 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	am = f7
	b4 = i2
bk:
	if base.I32_wrap_i64(am) != 0 {
		an = am
		aw = b4
		goto R
	}
	goto j
bj:
	am = int64(uint64(u)>>43) & 255
	b4 = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto bk
bg:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gq
	Fn9878(m, b+4448, b+304, b+288)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gs
	goto s
u:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	O = gz
	ax = i6
	goto S
a2:
	if aR&-129 != 67 {
		goto bl
	}
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bG
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	Fn9060(m, b+4448, b+160, b+144)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto u
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(aS)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gu
	Fn9424(m, b+4448, b+128, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto u
a3:
	if v&4398046511104 == 0 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ao = gt
	b5 = i5
bn:
	if base.I32_wrap_i64(ao) != 0 {
		O = ao
		ax = b5
		goto S
	}
	goto k
bm:
	ao = int64(uint64(v)>>43) & 255
	b5 = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto bn
bl:
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bH
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bI
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	Fn9878(m, b+4448, b+192, b+176)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto u
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 4648137027911417856
	if 33030144 <= uint32(b+4448) {
		goto V
	}
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dt-(b+4448)) < 131073 {
		goto V
	}
	Fn8678(m, b+4448)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
V:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gP
	Fn9674(m, b+4432, b+96, b+80)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if gQ != 1 {
		goto bo
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.F64_eq(i8, float64(-1)) != 0 {
		i = g
		k = h
		goto b
	}
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4648137027911417856
	dw = 2
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[45]))))
	Z = aX * 12
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47])))
	if uint32(dx) <= uint32(H) {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46]))) = H + aY
	dy = *(*int32)(unsafe.Add(a, _consts[48]))
	dz = 72
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(H)>>4)))) = uint8(dz)
	z = H
bq:
	aZ = 0
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	I = dB + z
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gS
	Fn10109(m, z, 0, b+64)
	a = m.M
	a0 = d + z
	*(*int32)(unsafe.Add(a, uint32(a0))) = 2
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = -536561674354688
	b6 = base.F64_convert_i32_u(z)
	goto a8
a6:
	dr = Fn10019(m, aV, 72)
	a = m.M
	y = dr
	goto a7
bp:
	dA = Fn10019(m, aY, 72)
	a = m.M
	z = dA
	goto bq
n:
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hb
	Fn9878(m, b+4448, b+1152, b+1136)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hd
	goto o
ax:
	if a1&-129 != 67 {
		goto n
	}
	if B != 1 {
		goto n
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g5
	Fn9060(m, b+4448, b+1184, b+1168)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g7
	goto o
H:
	if base.F64_gt(e, float64(0)) != 0 {
		goto br
	}
	a2 = 0
bs:
	p = a2
	goto ay
br:
	a2 = -1
	goto bs
I:
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gZ
	Fn9878(m, b+4448, b+1120, b+1104)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g1
	goto o
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(a3)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bJ
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gU
	Fn9424(m, b+4448, b+1088, p)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	jb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	aq = gV
	ay = jb
	goto J
az:
	if w&4398046511104 == 0 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	ja = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ap = gT
	b7 = ja
bu:
	if base.I32_wrap_i64(ap) != 0 {
		aq = ap
		ay = b7
		goto J
	}
	goto f
bt:
	ap = int64(uint64(w)>>43) & 255
	b7 = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto bu
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = 4648137027911417856
	goto K
aA:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hg
	Fn9768(m, b+4448, b+1072)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if base.I32_wrap_i64(bK) != 7 {
		goto bw
	}
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto bx
	}
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = b8
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = P
	hh = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hh
	hi = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hi
	Fn9881(m, b+4432, b+1056, b+1040)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hk
	Fn10157(m, b+4416, b+1024, 1110400, 6337968)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ho
	Fn9878(m, b+4448, b+1008, b+992)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if dN != 0 {
		goto by
	}
	jc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if base.I32_trunc_sat_f64_u(jc) == 0 {
		goto W
	}
by:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hs
	Fn9878(m, b+4384, b+976, b+960)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if dP != 0 {
		goto bz
	}
	jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.I32_trunc_sat_f64_u(jd) == 0 {
		goto W
	}
bz:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hw
	Fn9878(m, b+4368, b+944, b+928)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = hy
W:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hA
bx:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bL
	a4 = 0
	dR = Fn10129(m, b+912, a4, a4)
	a = m.M
	if dR != 0 {
		goto bv
	}
	hB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2072)))
	bN = hB
	goto aB
d:
	if 33030144 <= uint32(b+4448) {
		goto X
	}
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dU-(b+4448)) < 131073 {
		goto X
	}
	Fn8678(m, b+4448)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
X:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hN
	Fn9674(m, b+4432, b+832, b+816)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if hO != 1 {
		goto bA
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.F64_eq(jf, float64(-1)) != 0 {
		goto c
	}
bA:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
	goto c
aC:
	a5 = base.I32_wrap_i64(bO)
	ab = base.I32_wrap_i64(bP)
	if ab&-129 != 67 {
		goto bB
	}
	if a5&-129 == 67 {
		goto bC
	}
bB:
	if ab != a5 {
		goto d
	}
	if ab != 4 {
		goto bD
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hF
	dS = Fn10146(m, b+896, b+880)
	a = m.M
	if dS != 0 {
		goto d
	}
	goto c
bC:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hJ
	dT = Fn10130(m, b+864, b+848)
	a = m.M
	if dT != 0 {
		goto c
	}
	goto d
bD:
	if base.I32_trunc_sat_f64_u(b9) != base.I32_trunc_sat_f64_u(ca) {
		goto d
	}
	goto c
L:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hW
	Fn9643(m, b+4448, b+784, b+768)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto p
aD:
	if bQ == 0 {
		goto p
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hS
	dX = Fn10003(m, b+800)
	a = m.M
	if dX == 0 {
		goto p
	}
	goto L
Y:
	j = base.F64_add(j, float64(1))
	goto ag
aE:
	if bR == 0 {
		goto al
	}
	iq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iv
	Fn9292(m, b+4448, b+752, b+736, b+720)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bT
	goto Y
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = aA
	goto Y
aH:
	ij = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = io
	Fn9292(m, b+4448, b+608, b+592, b+576)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	jn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	as = ip
	aA = jn
	goto v
aG:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if bS != 1 {
		goto bE
	}
	ji = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	x = ji
bF:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	K = base.I32_trunc_sat_f64_u(e)
bG:
	if base.F64_ne(e, base.F64_convert_i32_u(K)) != 0 {
		goto aa
	}
	jk = *(*float64)(unsafe.Add(a, uint32(l0)))
	a8 = d + base.I32_trunc_sat_f64_u(jk)
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != -1 {
		bg = a9
		goto bH
	}
	ie = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ig
	ad = b + 688
	d3 = 0
	d4 = m.G0
	C = d4 - 16
	m.G0 = C
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	jl = *(*float64)(unsafe.Add(a, uint32(ad)))
	bb = ba + base.I32_trunc_sat_f64_u(jl)
	d5 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5-d6+ba)))
	if d7&2147483647 == 2147483646 {
		bf = d3
		goto bI
	}
	ih = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(C))) = ii
	bc = Fn9061(m, C)
	a = m.M
	bd = 0
	if bd < bc {
		goto bJ
	}
	be = bd
bK:
	bf = be
bI:
	m.G0 = C + 16
	bg = bf
bH:
	if uint32(bg) <= uint32(K) {
		goto aa
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bL
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bM:
	*(*uint8)(unsafe.Add(a, uint32(d+d8+K)+4)) = uint8(bi)
aa:
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	as = bS
	aA = jm
	goto v
aF:
	jg = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	J = base.I32_trunc_sat_f64_u(e)
bN:
	if 2147483646 < uint32(J) {
		goto ac
	}
	if base.F64_ne(e, base.F64_convert_i32_u(J)) != 0 {
		goto ac
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hY
	Fn10112(m, base.I32_trunc_sat_f64_u(jg), J, b+624)
	a = m.M
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h0
bO:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	jh = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	as = h9
	aA = jh
	goto v
ab:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bP
	}
	a6 = 0
bQ:
	J = a6
	goto bN
bP:
	a6 = -1
	goto bQ
ac:
	h1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h6
	Fn9292(m, b+4448, b+672, b+656, b+640)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h8
	goto bO
bE:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if d1 != 1 {
		goto bR
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ib
bS:
	jj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	x = jj
	goto bF
bR:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = id
	Fn9062(m, b+4448, b+704)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto bS
Z:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bT
	}
	a7 = 0
bU:
	K = a7
	goto bG
bT:
	a7 = -1
	goto bU
bJ:
	be = bc
	goto bK
bL:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		bh = 0
		goto bV
	}
	cd = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cd)), x)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bW
	}
	ce = az
bX:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
bV:
	bi = bh
	goto bM
bW:
	ce = base.F64_add(az, cd)
	goto bX
ak:
	Fn10017(m, 42, 1103040)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, e, B, C, D, c, u, v, j, E, f, F, G, H, k, I int32
	var g, J, K, L, l, w, x, N, b, O, h, y, P, n, o, d int32
	var Q, R, S, p, T, q, z int32
	var U, r, V, W, X, s, Y, Z, aa, t, ab, ac int64
	var i, ad float64
	_, _ = L, P
	if l0 == 0 {
		goto e
	}
	if l0 < 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	e = A + int32(uint32(l0)>>5)&67108832
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	r = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if U&r == 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[62]))
	if C == B {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if V&r == 0 {
		goto a
	}
h:
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W | r
a:
	if l1 < 5 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l0 + 104
	u = D
	v = l1 + -4
i:
	j = *(*int32)(unsafe.Add(a, uint32(u+c)))
	if j < 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	f = E + int32(uint32(j)>>5)&67108832
	X = *(*int64)(unsafe.Add(a, uint32(f)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(j)>>4))) % 64)
	if X&s == 0 {
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[62]))
	if G == F {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if Y&s == 0 {
		goto b
	}
j:
	Z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Z | s
b:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(H+c+4)))
	if k < 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	g = I + int32(uint32(k)>>5)&67108832
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	t = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(k)>>4))) % 64)
	if aa&t == 0 {
		goto c
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[62]))
	if K == J {
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if ab&t == 0 {
		goto c
	}
k:
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ac | t
c:
	L = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	w = l + c
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(x) < uint32(N) {
		q = l
		goto f
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(w+13))))
	if uint32(b) < 3 {
		q = l
		goto f
	}
	i = base.F64_convert_i32_u(x)
	O = *(*int32)(unsafe.Add(a, _consts[64]))
	if O != 0 {
		goto l
	}
	Fn10067(m, i, b)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	q = T
f:
	z = v + -1
	if z != 0 {
		c = c + 24
		u = q
		v = z
		goto i
	}
e:
	return
l:
	h = base.I32_trunc_sat_f64_s(i)
	if h != 0 {
		goto m
	}
	if b != 4 {
		goto d
	}
m:
	y = *(*int32)(unsafe.Add(a, _consts[63]))
	if b&-129 != 67 {
		goto n
	}
	if uint32(h) < uint32(y) {
		goto d
	}
n:
	if h < 1 {
		goto o
	}
	if !(uint32(h) < uint32(y)) {
	}
o:
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	if o != 16 {
		goto p
	}
	d = n << 4
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = b
	ad = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, _consts[65])) = (n + 1) & 15
	Fn10067(m, ad, R)
	a = m.M
	goto g
d:
	goto g
p:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = o + 1
	p = (n + o) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67]))) = S
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68]))) = b
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[69]))) = i
	goto d
}
