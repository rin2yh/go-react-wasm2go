package p23

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p22"
	"math"
	"unsafe"
)

func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bV, a, bW, bX, bY, bZ, b0, n, e, b1, b2, i, d, b3, b4, b5 int32
	var D, b6, b7, b8, b9, ca, cb, E, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, F, cq, cr, cs, G, ct, cu, cv, cw, cx int32
	var H, cy, cz, cA, cB, I, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, u, J, j, K, v, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, o, c2, c3, c4, L, N, c5, c6, c7, c8, c9 int32
	var da, O, db, dc, dd, P, de, df, Q, dg, dh, di, dj, R, S, T int32
	var w, r, dk, dl, dm, p, q, U, dn, V, do, x, W, X, dp, dq int32
	var Y, dr, ds int32
	var c, dt, du, dv, dw, dx, dy, Z, aa, dz, dA, ab, ac, ad, dB, dC int64
	var dD, dE, dF, ae, dG, dH, dI, dJ, dK, af, dL, dM, ag, ah, dN, dO int64
	var ai, aj, dP, dQ, ak, al, am, dR, dS, an, dT, dU, ao, ap, dV, dW int64
	var aq, ar, dX, dY, as, at, dZ, d0, au, av, aw, d1, d2, d3, d4, ax int64
	var ay, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, az, aA, ef, eg, eh int64
	var ei, ej, aB, aC, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, aD, ey, ez, aE, aF, eA, eB, aG, aH, aI, eC, eD, aJ, aK int64
	var eE, eF, aL, eG, eH, aM, aN, aO, eI, eJ, aP, eK, eL, aQ, aR, aS int64
	var eM, eN, eO, eP, aT, aU, eQ, eR, aV, aW, eS, eT, aX, aY, eU, eV int64
	var eW, eX, eY, eZ, aZ, e0, e1, a0, a1, a2, e2, e3, a3, a4, e4, e5 int64
	var a5, e6, e7, a6, a7, a8, e8, e9, a9, fa, fb, ba, fc, bb, bc, fd int64
	var fe, ff, fg, fh, fi, fj, k, fk, fl, fm, fn, fo, fp, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, bd, be, fA, bf, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, bg, bh, fK, fL, fM, fN, y, bi, fO, fP, bj, bk int64
	var bl, bm, fQ, fR, fS, fT, fU, fV, bn, bo, fW, fX, bp, bq, fY, fZ int64
	var f0, f1, f2, f3, br, f4, f5, f6, bs, bt, f7, f8, bu, f9, ga, gb int64
	var gc, bv, bw, bx, gd, ge, by, bz, gf, gg, gh, gi, gj, gk, z, gl int64
	var bA, bB, gm, gn, gp, gq, gr, gs, bC, bD, bE, gt, gu, gv, gw, gx int64
	var gy, A, gz, gA, gB, gC, gD, gE, bF, gF, gG, gH, bG, bH, bI, bJ int64
	var bK, s, bL, g, bM, gI, gJ, gK, bN int64
	var t, gL, gM, gN, gO, l, bO, gP, bP, gQ, bQ, gR, bR, bS, gS, B float64
	var bT, gT, gU, gV, C, gW, gX, h, bU, f float64
	bV = m.G0
	a = bV - 4800
	m.G0 = a
	if 33030144 <= uint32(a+2736) {
		goto m
	}
	bW = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bW-(a+2736)) < 131073 {
		goto m
	}
	Fn935(m, a+2736)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
m:
	c = 0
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
	dt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = du
	Fn2643(m, a+2704, a+1936, 87856, 1379024)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dy
	Fn2643(m, a+4784, a+1920, 68448, 1379096)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = Z
	dz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dA
	Fn2643(m, a+4784, a+1904, 87976, 1379168)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 37
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = t
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	e = n + l1
	ad = int64(*(*uint8)(unsafe.Add(b, uint32(e)+688)))
	gL = *(*float64)(unsafe.Add(b, uint32(e)+680))
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ad
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ad
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dF
	Fn1716(m, a+4784, a+1888, a+1872, a+1856)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = t
	ae = int64(*(*uint8)(unsafe.Add(b, uint32(e)+704)))
	gM = *(*float64)(unsafe.Add(b, uint32(e)+696))
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ae
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ae
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dK
	Fn1716(m, a+4784, a+1840, a+1824, a+1808)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+2696))
	if i|128 != 195 {
		goto b
	}
	gN = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	d = n + base.I32_trunc_sat_f64_u(gN)
	b3 = *(*int32)(unsafe.Add(b, uint32(d)))
	switch b3 + -3 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	default:
	}
b:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fN
	Fn2643(m, a+4784, a+496, 69488, 1379888)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = y
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bi
	o = base.I32_wrap_i64(y)
	switch o + -1 {
	case 0, 3:
		goto n
	case 1, 2:
		goto c
	default:
	}
	if o == 195 {
		goto n
	}
	if o != 67 {
		goto c
	}
n:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fP
	Fn2643(m, a+4784, a+480, 92872, 1379960)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bj
	if uint32(o) < 6 {
		goto f
	}
	if o != 7 {
		goto E
	}
	gR = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	if base.I32_trunc_sat_f64_u(gR) == 0 {
		goto f
	}
E:
	if (o|128)&255 == 195 {
		goto f
	}
	bl = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bm
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bm
	Fn1158(m, a+4784, a+464, a+448)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = fT
F:
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bn
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bn
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fX
	Fn1199(m, a+2080, a+432, a+416)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	bS = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if bq != 1 {
		goto G
	}
	if bp != 1 {
		goto e
	}
	if base.F64_eq(bR, bS) != 0 {
		goto c
	}
e:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f3
	Fn2643(m, a+4784, a+368, 92992, 1380032)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = br
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = f4
	if base.I32_wrap_i64(br) != 2 {
		goto H
	}
	gS = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	if base.I32_trunc_sat_f64_u(gS) == 1 {
		goto c
	}
H:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f6
	Fn2643(m, a+4784, a+352, 92872, 1380104)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bs
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f8
	Fn57(m, a+4784, l1, a+336, a+320)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	if 1 < uint64(bu+-1) {
		goto I
	}
	B = float64(0)
	bT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if base.F64_gt(bT, B)|base.F64_lt(bT, B) == 1 {
		goto c
	}
	h = B
d:
	bF = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bF
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = h
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gF
	bU = float64(0)
	if base.F64_gt(h, bU)|base.F64_lt(h, bU) != 0 {
		goto J
	}
	R = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	S = 72
	T = int32(*(*uint16)(unsafe.Add(b, uint32(R<<1)+uint32(_consts[5]))))
	w = R * 12
	r = *(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[6])))
	dk = *(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[7])))
	if uint32(dk) <= uint32(r) {
		goto K
	}
	*(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[6]))) = r + T
	dl = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(dl+int32(uint32(r)>>4)))) = uint8(S)
	p = r
L:
	q = n + p
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = p + 16
	*(*int32)(unsafe.Add(b, uint32(q))) = 0
	gG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gH
	U = a + 64
	f = *(*float64)(unsafe.Add(b, uint32(U)))
	bG = *(*int64)(unsafe.Add(b, uint32(U)+8))
	bH = bG + -1
	if 3 < uint64(bH) {
		goto g
	}
	switch base.I32_wrap_i64(bH) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto M
	}
	bI = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bI) {
		goto N
	}
	bJ = bI
O:
	s = bJ
o:
	dp = 0
	dq = *(*int32)(unsafe.Add(b, _consts[3]))
	Y = dq + p
	*(*int32)(unsafe.Add(b, uint32(Y))) = 1
	if s == 0 {
		goto P
	}
	bL = s
Q:
	*(*int64)(unsafe.Add(b, uint32(Y+dp)+16)) = bL
	*(*int32)(unsafe.Add(b, uint32(q))) = 2
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = -2234207627640831
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(p)
	bM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	gI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	gJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bM
	gK = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a))) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gI
	Fn702(m, a+4784, l1, a+48, a+32, a+16, a)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
J:
	bN = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(b, uint32(l0))) = bN
	m.G0 = a + 4800
	return
a:
	return
p:
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = t
	goto b
R:
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bg
	bh = 4679409887384436736
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bg
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fL
	Fn289(m, a+4784, l1, a+784, a+768)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = 0
	l = float64(0)
S:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = fc
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bb
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1968)))
	bO = *(*float64)(unsafe.Add(b, uint32(e)+1960))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bc
	if bc != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	cO = *(*int32)(unsafe.Add(b, uint32(n+base.I32_trunc_sat_f64_u(bO))))
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(cO)
U:
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if ff != 1 {
		goto V
	}
	gP = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	if base.F64_lt(l, gP) != 0 {
		goto r
	}
	goto p
W:
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fb
	ba = 4681434088291172352
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a9
	cN = Fn2625(m, a+1072, a+1056)
	b = m.M
	if cN == 0 {
		goto b
	}
	goto q
h:
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = a7
	a8 = 4681447282430705664
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = e9
	Fn289(m, a+4784, l1, a+624, a+608)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
X:
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = a5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = e7
	a6 = 4681442884384194560
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a5
	cL = Fn2625(m, a+656, a+640)
	b = m.M
	if cL == 0 {
		goto b
	}
	goto h
Y:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = e1
	a0 = 4681441784872566784
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aZ
	cI = Fn2625(m, a+592, a+576)
	b = m.M
	if cI == 0 {
		goto b
	}
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = a1
	a2 = 4680876635895889920
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e3
	Fn289(m, a+4784, l1, a+560, a+544)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a3 = 4680886531500539904
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a4
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e5
	Fn289(m, a+4784, l1, a+528, a+512)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
D:
	if i != 195 {
		goto Z
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	I = cA
aa:
	if I != 116 {
		goto b
	}
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aP
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = eL
	aQ = 4681147115756322816
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aP
	cC = Fn2625(m, a+1792, a+1776)
	b = m.M
	if cC == 0 {
		goto b
	}
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aR
	aS = 4680915118802862080
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aR
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eN
	Fn289(m, a+4784, l1, a+1760, a+1744)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eP
	Fn2643(m, a+4784, a+1728, 4392, 1379672)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aT
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eR
	Fn2643(m, a+4784, a+1712, 93024, 1379744)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aV
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eT
	Fn2643(m, a+4784, a+1696, 69488, 1379816)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aY
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aY
	Fn754(m, a+4784, l1, a+1680, a+1664, a+1648, a+1632)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
C:
	if i != 195 {
		goto ab
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	H = cw
ac:
	if H != 100 {
		goto b
	}
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aL
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eH
	aM = 4681446182919077888
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aL
	cy = Fn2625(m, a+1616, a+1600)
	b = m.M
	if cy == 0 {
		goto b
	}
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aN
	aO = 4680879934430773248
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aN
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eJ
	Fn289(m, a+4784, l1, a+1584, a+1568)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
i:
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aH
	aI = 4679409887384436736
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aH
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eD
	Fn289(m, a+4784, l1, a+1456, a+1440)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aJ = 4681447282430705664
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aK
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eF
	Fn289(m, a+4784, l1, a+1424, a+1408)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
z:
	if i != 195 {
		goto ad
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	G = cr
ae:
	if G != 108 {
		goto b
	}
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aF
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eB
	aG = 4680792523256365056
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aF
	ct = Fn2625(m, a+1552, a+1536)
	b = m.M
	if ct == 0 {
		goto b
	}
	goto i
y:
	if i != 195 {
		goto af
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = co
ag:
	if F != 105 {
		goto b
	}
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aD
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ez
	aE = 4681429140488847360
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aD
	cq = Fn2625(m, a+1520, a+1504)
	b = m.M
	if cq != 0 {
		goto i
	}
	goto b
A:
	if i != 195 {
		goto ah
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = ca
ai:
	switch E&65535 + -97 {
	case 0:
		goto aj
	default:
		goto b
	case 4:
		goto ak
	case 8:
		goto al
	case 21:
		goto W
	}
B:
	if i != 195 {
		goto am
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = b4
an:
	switch D&65535 + -100 {
	case 0:
		goto Y
	default:
		goto b
	case 5:
		goto X
	case 11:
		goto ao
	case 15:
		goto ap
	}
am:
	b5 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = b5
	goto an
ap:
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ah
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dO
	ai = 4674738612233830400
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ah
	b7 = Fn2625(m, a+816, a+800)
	b = m.M
	if b7 != 0 {
		goto R
	}
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aj
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dQ
	ak = 4680882133454028800
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aj
	b8 = Fn2625(m, a+752, a+736)
	b = m.M
	if b8 == 0 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = al
	am = 4680915118802862080
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = al
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dS
	Fn289(m, a+4784, l1, a+720, a+704)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
ao:
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = af
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dM
	ag = 4665051914793123840
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = af
	b6 = Fn2625(m, a+688, a+672)
	b = m.M
	if b6 != 0 {
		goto h
	}
	goto b
ah:
	cb = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = cb
	goto ai
al:
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ar
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dY
	as = 4681436287314427904
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ar
	ce = Fn2625(m, a+1488, a+1472)
	b = m.M
	if ce != 0 {
		goto i
	}
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = at
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = d0
	au = 4674215244699009024
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = at
	cf = Fn2625(m, a+1392, a+1376)
	b = m.M
	if cf == 0 {
		goto b
	}
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = av
	aw = 4680915118802862080
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = av
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = d2
	Fn289(m, a+4784, l1, a+1360, a+1344)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = d4
	Fn2643(m, a+4784, a+1328, 4392, 1379240)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ax
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = d6
	Fn2643(m, a+2640, a+1312, 93024, 1379312)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ea
	Fn2643(m, a+2608, a+1296, 94136, 1379384)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ee
	Fn2643(m, a+4784, a+1280, 93072, 1379456)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = az
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = eg
	Fn2643(m, a+4784, a+1264, 68448, 1379528)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = eh
	gO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = gO
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ej
	Fn2643(m, a+2528, a+1248, 320, 1379600)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aB = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aB
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aC
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aC
	Fn752(m, a+4784, l1, a+1232, a+1216, a+1200, a+1184, a+1168, a+1152, a+1136, a+1120)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
aj:
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ap
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dW
	aq = 4681435187802800128
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ap
	cd = Fn2625(m, a+1104, a+1088)
	b = m.M
	if cd != 0 {
		goto q
	}
	goto b
ak:
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = an
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dU
	ao = 4681437386826055680
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = an
	cc = Fn2625(m, a+848, a+832)
	b = m.M
	if cc != 0 {
		goto h
	}
	goto b
af:
	cp = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = cp
	goto ag
ad:
	cs = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	G = cs
	goto ae
ab:
	cx = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = cx
	goto ac
Z:
	cB = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	I = cB
	goto aa
T:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fe
	Fn1721(m, a+2624, a+1040)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto U
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = t
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1968)))
	bP = *(*float64)(unsafe.Add(b, uint32(e)+1960))
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = base.I64_extend_i32_u(u)
	if u != 72 {
		goto aq
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto s
	}
	j = base.I32_trunc_sat_f64_u(l)
ar:
	if 2147483646 < uint32(j) {
		goto t
	}
	if base.F64_ne(l, base.F64_convert_i32_u(j)) != 0 {
		goto t
	}
	K = base.I32_trunc_sat_f64_u(bP)
	v = n + K
	cS = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(cS) <= uint32(j) {
		goto j
	}
	cT = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(cT) <= uint32(j) {
		goto j
	}
	cU = *(*int32)(unsafe.Add(b, uint32(v)+4))
	k = *(*int64)(unsafe.Add(b, uint32(n+cU+j<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = k
k:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = be
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = fA
	if base.I32_wrap_i64(be) != 0 {
		goto at
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(K)
	bf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bf
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fB
	Fn1614(m, a+2560, a+896, j)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
at:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fD
l:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fH
	Fn289(m, a+4784, l1, a+880, a+864)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fJ
	gQ = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	bQ = base.F64_add(gQ, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = bQ
	l = bQ
	goto S
V:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fj
	cQ = Fn2637(m, a+1024, a+1008)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != -1 {
		goto p
	}
	goto r
j:
	bd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = bd
	goto k
aq:
	if u&127 != 67 {
		goto au
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fr
	Fn1117(m, a+4784, a+960, a+944)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ft
	goto l
s:
	if base.F64_gt(l, float64(0)) != 0 {
		goto av
	}
	J = 0
aw:
	j = J
	goto ar
av:
	J = -1
	goto aw
t:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fn
	Fn1714(m, a+2576, a+928, a+912)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto l
as:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
au:
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fx
	Fn1714(m, a+4784, a+992, a+976)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fz
	goto l
ax:
	Fn2532(m, 42, 67560)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gc
	Fn2643(m, a+2656, a+288, 92616, 1380176)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if bv != 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 0
u:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gk
	Fn2643(m, a+4784, a+208, 92152, 1380248)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = z
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gl
	if z != 0 {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 0
v:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gs
	Fn2643(m, a+2592, a+160, 92824, 1380320)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	if bC != 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 0
w:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gy
	Fn2643(m, a+4784, a+112, 92584, 1380392)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = A
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gz
	C = float64(1)
	if A == 0 {
		h = C
		goto d
	}
	if A != 7 {
		goto aB
	}
	gW = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	if base.I32_trunc_sat_f64_u(gW) == 0 {
		h = C
		goto d
	}
aB:
	gA = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1984)))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = gA
	gX = *(*float64)(unsafe.Add(b, uint32(e)+1976))
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = gX
	di = *(*int32)(unsafe.Add(b, uint32(a)+2728))
	if di == 0 {
		goto ax
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gE
	Fn1562(m, a+4784, a+96, 93920, a+80, 1380464, 1)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	h = C
	goto d
f:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = fV
	goto F
G:
	L = base.I32_wrap_i64(bp)
	N = base.I32_wrap_i64(bq)
	if N&-129 != 67 {
		goto aC
	}
	if L&-129 == 67 {
		goto aD
	}
aC:
	if N != L {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bR) != base.I32_trunc_sat_f64_u(bS) {
		goto e
	}
	goto c
aD:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f1
	c5 = Fn2625(m, a+400, a+384)
	b = m.M
	if c5 != 0 {
		goto c
	}
	goto e
I:
	if bu == 0 {
		h = float64(0)
		goto d
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ga
	c9 = Fn2518(m, a+304)
	b = m.M
	if c9 != 0 {
		goto c
	}
	h = float64(0)
	goto d
ay:
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 2
	gT = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	O = base.B2i32(bv != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gT) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(O)
	if O != 1 {
		goto u
	}
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bw
	bx = 4680872237849378816
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bw
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ge
	Fn289(m, a+4784, l1, a+272, a+256)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	by = 4680879934430773248
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = by
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bz
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gg
	Fn289(m, a+4784, l1, a+240, a+224)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gi
	goto u
az:
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 2
	gU = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	P = base.B2i32(z != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gU) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(P)
	if P != 1 {
		goto v
	}
	bA = 4680884332477284352
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bB
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gn
	Fn289(m, a+4784, l1, a+192, a+176)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = gq
	goto v
aA:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 2
	gV = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	Q = base.B2i32(bC != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gV) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(Q)
	if Q != 1 {
		goto w
	}
	bD = 4681222982058639360
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bD
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bE
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gu
	Fn289(m, a+4784, l1, a+144, a+128)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gw
	goto w
K:
	dm = Fn2534(m, T, S)
	b = m.M
	p = dm
	goto L
g:
	s = bG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
M:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
aE:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aF:
	s = base.I64_extend_i32_u(X) | -2212217395085312
	goto o
N:
	bJ = 9221120237041090560
	goto O
x:
	dn = 0
	V = Fn2512(m, dn, 4)
	b = m.M
	do = *(*int32)(unsafe.Add(b, _consts[3]))
	x = V + do
	bK = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = bK
	*(*int32)(unsafe.Add(b, uint32(x))) = base.F64_lt(f, float64(0))
	if uint64(bK) < 4294967296 {
		goto aG
	}
	W = 2
aH:
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = W
	X = V
	goto aF
aG:
	W = 1
	goto aH
P:
	bL = -2243003720663040
	goto Q
}
func Fn75(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eU, b, eV, eW, eX, eY, aB, B, eZ, e0, ah, C, e1, h, bs, bt int32
	var e2, aC, ai, D, e3, i, bu, bv, e4, aD, aj, E, e5, j, bw, bx int32
	var e6, aE, ak, F, e7, k, by, bz, e8, aF, al, G, e9, l, bA, bB int32
	var fa, aG, am, H, fb, n, bC, bD, fc, aH, an, I, fd, o, bE, bF int32
	var fe, aI, ao, J, ff, p, bG, bH, fg, aJ, ap, K, fh, q, bI, bJ int32
	var fi, aK, aX, aY, fj, r, bK, bL, fk, fl, fm, fn, fo, bM, bN, bO int32
	var fp, bP, bQ, bR, fq, fr, fs, bS, ft, fu, fv, fw, fx, fy, bT, bU int32
	var bV, fz, bW, bX, bY, fA, bZ, b0, b1, fB, fC, fD, aq, L, fE, s int32
	var b2, b3, fF, aL, fG, fH, ar, N, fI, t, b4, b5, fJ, aM, fK, fL int32
	var fM, fN, fO, b6, b7, b8, fP, b9, ca, cb, fQ, fR, fS, fT, as, O int32
	var fU, u, cc, cd, fV, aN, fW, at, P, fX, v, ce, cf, fY, aO, fZ int32
	var au, Q, f0, w, cg, ch, f1, aP, f2, f3, f4, f5, f6, ci, cj, ck int32
	var f7, cl, cm, cn, f8, f9, ga, co, gb, gc, gd, cp, cq, cr, ge, cs int32
	var ct, cu, gf, gg, gh, av, R, gi, x, cv, cw, gj, aQ, gk, gl, gm int32
	var gn, gp, cx, cy, cz, gq, gr, gs, gt, gu, gv, aw, S, gw, y, cA int32
	var cB, gx, ax, gy, cC, gz, gA, gB, gC, gD, cD, cE, cF, gE, cG, cH int32
	var cI, gF, gG, gH, cJ, gI, gJ, gK, gL, cK, cL, cM, aZ, aR, gM, gN int32
	var gO, ay, aS, cN, gP, cO, gQ, a0, cP, cQ, gR, gS, cR, gT, gU, gV int32
	var gW, gX, cS, cT, cU, a1, aT, gY, gZ, g0, az, aU, cV, g1, cW, g2 int32
	var a2, cX, cY, g3, g4, cZ, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var c, he, hf, hg, hh, c0, a3, hi, hj, c1, c2, hk, hl, hm, hn, ho int64
	var a4, hp, hq, c3, c4, hr, hs, ht, hu, hv, a5, hw, hx, c5, c6, hy int64
	var hz, hA, hB, hC, a6, hD, hE, c7, c8, hF, hG, hH, hI, hJ, a7, hK int64
	var hL, c9, da, hM, hN, hO, hP, hQ, a8, hR, hS, db, dc, hT, hU, hV int64
	var hW, hX, a9, hY, hZ, dd, de, h0, h1, h2, h3, h4, ba, h5, h6, df int64
	var dg, h7, h8, h9, ia, ib, bb, ic, id, dh, di, ie, ig, ih, ii, ij int64
	var bc, ik, il, dj, dk, im, in, io, ip, iq, ir, is, it, iu, dl, iv int64
	var iw, ix, dm, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, dn int64
	var iK, iL, iM, iN, iO, iP, bd, iQ, iR, iS, iT, iU, do, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, dp, dq, i9, ja, dr int64
	var jb, jc, jd, je, jf, jg, jh, ji, jj, ds, dt, jk, jl, du, jm, jn int64
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, dv, jA, jB, jC int64
	var dw, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, dx, dy, jT, jU, dz, jV, jW, jX, jY, jZ, j0, j1, dA, dB, dC int64
	var dD, dE, j2, j3, j4, j5, j6, j7, j8, dF, dG, dH, dI, dJ, j9, ka int64
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, dK, kn, ko, kp int64
	var dL, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int64
	var kF, kG, kH, kI, dM, kJ, kK, kL, dN, kM, kN, kO, kP, kQ, kR, kS int64
	var kT, kU, kV, kW, kX, dO, dP, kY, kZ, dQ, k0, k1, k2, k3, k4, dR int64
	var dS, k5, k6, dT, dU, k7, k8, dV, dW, k9, la, lb, lc, ld, dX, le int64
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, dY, dZ, lr, ls int64
	var d0, lt, lu, lv, lw, lx, d1, ly, lz, lA, lB, lC, lD, d2, lE, lF int64
	var lG, d3, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, d4, lT int64
	var d5, d6, d7, d8, d9, ea, eb, aV, ec, z, ed, ee, ef, lU, d, lV int64
	var lW, lX, lY, eg, eh, ei, ej, ek, el, em, aW, en, A, eo, ep, eq int64
	var lZ, e, l4, l5, l6, l7, l8, l9 int64
	var aA, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo float64
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE float64
	var mF, mG, mH, mI, mJ, T, er, be, es, U, et, bf, eu, mK, V, ev float64
	var bg, ew, W, ex, bh, ey, X, ez, bi, eA, mL, mM, mN, mO, mP, mQ float64
	var mR, mS, Y, eB, bj, eC, Z, eD, bk, eE, mT, mU, mV, mW, mX, mY float64
	var mZ, m0, m1, m2, m3, m4, aa, eF, bl, eG, ab, eH, bm, eI, ac, eJ float64
	var bn, eK, ad, eL, bo, eM, m5, m6, m7, m8, ae, eN, bp, eO, m9, na float64
	var nb, nc, eP, nd, af, eQ, bq, eR, ag, eS, br, eT, ne, f, g float64
	_, _, _ = eZ, e0, fk
	eU = m.G0
	b = eU - 4736
	m.G0 = b
	if 33030144 <= uint32(b+2688) {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eV-(b+2688)) < 131073 {
		goto x
	}
	Fn935(m, b+2688)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
x:
	c = 0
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
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hf
	Fn591(m, b+2672, l1, b+1872)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hh
	Fn2643(m, b+2672, b+1856, 87784, 1369304)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if c0 != 1 {
		goto H
	}
	if base.F64_eq(aA, float64(1)) != 0 {
		goto y
	}
	if base.F64_eq(aA, float64(3)) != 0 {
		goto z
	}
	if base.F64_eq(aA, float64(26)) != 0 {
		goto c
	}
	if base.F64_ne(aA, float64(27)) != 0 {
		goto d
	}
c:
	l8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l9
	Fn107(m, b+2368, l1, b+224)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 4736
	return
a:
	return
I:
	Fn2532(m, 42, 67560)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2532(m, 42, 67560)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2532(m, 42, 67560)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2532(m, 42, 67560)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2532(m, 42, 67560)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gX = *(*int32)(unsafe.Add(a, _consts[3]))
	cS = 72
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<1)+uint32(_consts[5]))))
	a1 = cT * 12
	aT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	gY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7])))
	if uint32(gY) <= uint32(aT) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6]))) = aT + cU
	gZ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(aT)>>4)))) = uint8(cS)
	az = aT
P:
	aU = gX + az
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = az + 16
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	eg = 4644688959446712320
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eg
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eg
	cV = b + 1216
	g = *(*float64)(unsafe.Add(a, uint32(cV)))
	ei = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	ej = ei + -1
	if 3 < uint64(ej) {
		goto e
	}
	switch base.I32_wrap_i64(ej) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	ek = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ek) {
		goto R
	}
	el = ek
S:
	aW = el
A:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[3]))
	cZ = g4 + az
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 1
	if aW == 0 {
		goto T
	}
	en = aW
U:
	*(*int64)(unsafe.Add(a, uint32(cZ+g3)+16)) = en
	*(*int32)(unsafe.Add(a, uint32(aU))) = 1
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = A
	eo = 4644688959446712320
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = A
	ep = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ep
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(az)
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eq
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lZ
	Fn798(m, b+2640, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = l5
	Fn1015(m, b+2048, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l7
	Fn2530(m, b+1072)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2532(m, 42, 67560)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gL = *(*int32)(unsafe.Add(a, _consts[3]))
	cK = 72
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<1)+uint32(_consts[5]))))
	aZ = cL * 12
	aR = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6])))
	gM = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	if uint32(gM) <= uint32(aR) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6]))) = aR + cM
	gN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(gN+int32(uint32(aR)>>4)))) = uint8(cK)
	ay = aR
Y:
	aS = gL + ay
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ay + 16
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	d5 = 4644688959446712320
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d5
	d6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d5
	cN = b + 1664
	f = *(*float64)(unsafe.Add(a, uint32(cN)))
	d7 = *(*int64)(unsafe.Add(a, uint32(cN)+8))
	d8 = d7 + -1
	if 3 < uint64(d8) {
		goto f
	}
	switch base.I32_wrap_i64(d8) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Z
	}
	d9 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(d9) {
		goto aa
	}
	ea = d9
ab:
	aV = ea
B:
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[3]))
	cR = gS + ay
	*(*int32)(unsafe.Add(a, uint32(cR))) = 1
	if aV == 0 {
		goto ac
	}
	ec = aV
ad:
	*(*int64)(unsafe.Add(a, uint32(cR+gR)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(aS))) = 1
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = z
	ed = 4644688959446712320
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = z
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ee
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(ay)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ef
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lU
	Fn798(m, b+2624, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lW
	Fn1015(m, b+2240, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lY
	Fn2530(m, b+1520)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn2532(m, 42, 67560)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2532(m, 42, 67560)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(l1)
	gH = *(*int32)(unsafe.Add(a, _consts[3]))
	cJ = gH + l1
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(cJ)+2416)))
	ne = *(*float64)(unsafe.Add(a, uint32(cJ)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d4
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lT
	Fn60(m, b+2368, l1, b+272)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
C:
	lp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lq
	Fn62(m, b+2368, l1, b+464)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	Fn61(m, b+2368, l1)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dY
	dZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dZ
	lr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ls
	aw = b + 448
	S = b + 432
	gw = m.G0
	y = gw - 32
	m.G0 = y
	d0 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if d0 != 1 {
		goto ah
	}
	lt = *(*int64)(unsafe.Add(a, uint32(S)+8))
	m9 = *(*float64)(unsafe.Add(a, uint32(aw)))
	na = *(*float64)(unsafe.Add(a, uint32(S)))
	ax = base.B2i32(lt == 1) & base.F64_eq(m9, na)
g:
	m.G0 = y + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	if ax != 0 {
		goto ai
	}
	eP = float64(1)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = eP
	if ax != 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(l1)
	gy = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = gy + l1
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(cC)+2384)))
	nd = *(*float64)(unsafe.Add(a, uint32(cC)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d1
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ly
	Fn103(m, b+2656, l1, b+416)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
ak:
	gA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gA != 9 {
		goto al
	}
	lz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lA
	Fn1130(m, b+2640, b+384)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
am:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = lD
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d2
	if d2 == 1 {
		cD = l2
		goto an
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lF
	Fn1032(m, b+2368, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	cD = b + 2368
an:
	af = *(*float64)(unsafe.Add(a, uint32(cD)))
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	cF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
ap:
	if cF&65536 == 0 {
		goto aq
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = lG
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d3
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = lI
	if d3 == 1 {
		cG = b + 2592
		goto ar
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lK
	Fn1032(m, b+2368, b+352)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cG = b + 2368
ar:
	ag = *(*float64)(unsafe.Add(a, uint32(cG)))
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	cI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_s(cI&-65665 | 128)
	gF = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if gF == 0 {
		goto I
	}
	lL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lO
	Fn1562(m, b+2560, b+336, 32800, b+320, 1370888, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = lQ
au:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lS
	goto b
av:
	ll = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lm
	Fn2643(m, b+2656, b+560, 68448, 1370744)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lo
	Fn60(m, b+2368, l1, b+544)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aw:
	Fn55(m, b+2368, l1)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ax:
	kC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kD
	Fn64(m, b+2368, l1, b+928)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co != 9 {
		goto ay
	}
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kF
	Fn1130(m, b+2656, b+896)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
az:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l2))) = kI
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dM
	if dM == 1 {
		cp = l2
		goto aA
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kK
	Fn1032(m, b+2368, b+880)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	cp = b + 2368
aA:
	ac = *(*float64)(unsafe.Add(a, uint32(cp)))
	if base.F64_lt(base.F64_abs(ac), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
aC:
	if cr&65536 == 0 {
		goto aD
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kL
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dN
	kM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kN
	if dN == 1 {
		cs = b + 2608
		goto aE
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kP
	Fn1032(m, b+2368, b+864)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cs = b + 2368
aE:
	ad = *(*float64)(unsafe.Add(a, uint32(cs)))
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_s(cu&-65665 | 128)
	gf = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if gf == 0 {
		goto L
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kT
	Fn1562(m, b+2576, b+848, 32800, b+832, 1370384, 1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kV
	Fn2643(m, b+2560, b+816, 87936, 1370456)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(l2))) = kX
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dO
	dP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dO
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kZ
	av = b + 800
	R = b + 784
	gi = m.G0
	x = gi - 32
	m.G0 = x
	dQ = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if dQ != 1 {
		goto aH
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	m5 = *(*float64)(unsafe.Add(a, uint32(av)))
	m6 = *(*float64)(unsafe.Add(a, uint32(R)))
	aQ = base.B2i32(k0 == 1) & base.F64_eq(m5, m6)
h:
	m.G0 = x + 32
	if aQ != 0 {
		goto aI
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gk == 0 {
		goto K
	}
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dR
	dS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dS
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dS
	Fn1562(m, b+2368, b+768, 109416, b+752, 1370528, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dT
	dU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dU
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k8
	Fn1562(m, b+2368, b+736, 109432, b+720, 1370600, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
aI:
	if co == 0 {
		goto J
	}
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dV
	dW = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dW
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dV
	Fn1170(m, b+2544, b+704, b+688, -1554927784)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if lb == 1 {
		cx = b + 2544
		goto aJ
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ld
	Fn1032(m, b+1904, b+672)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	cx = b + 1904
aJ:
	ae = *(*float64)(unsafe.Add(a, uint32(cx)))
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	cz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
aL:
	dX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dX
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_s(cz | 4)
	le = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dX
	Fn1562(m, b+2368, b+656, 32800, b+640, 1370672, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = li
aM:
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lk
	goto b
aN:
	jP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jQ
	Fn62(m, b+2368, l1, b+1376)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jS
	Fn2643(m, b+2656, b+1360, 87936, 1369952)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	dx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dx
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dx
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jU
	as = b + 1344
	O = b + 1328
	fU = m.G0
	u = fU - 32
	m.G0 = u
	dz = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if dz != 1 {
		goto aO
	}
	jV = *(*int64)(unsafe.Add(a, uint32(O)+8))
	mT = *(*float64)(unsafe.Add(a, uint32(as)))
	mU = *(*float64)(unsafe.Add(a, uint32(O)))
	aN = base.B2i32(jV == 1) & base.F64_eq(mT, mU)
i:
	m.G0 = u + 32
	if aN != 0 {
		goto D
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j1
	Fn2643(m, b+2368, b+1312, 94056, 1370024)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dB
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dC
	dD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dA
	at = b + 1296
	P = b + 1280
	fX = m.G0
	v = fX - 32
	m.G0 = v
	dE = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if dE != 1 {
		goto aP
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	mX = *(*float64)(unsafe.Add(a, uint32(at)))
	mY = *(*float64)(unsafe.Add(a, uint32(P)))
	aO = base.B2i32(j2 == 1) & base.F64_eq(mX, mY)
j:
	m.G0 = v + 32
	if aO != 0 {
		goto D
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j8
	Fn2643(m, b+2368, b+1264, 87824, 1370096)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dG
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dH
	dI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dF
	au = b + 1248
	Q = b + 1232
	f0 = m.G0
	w = f0 - 32
	m.G0 = w
	dJ = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if dJ != 1 {
		goto aQ
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	m1 = *(*float64)(unsafe.Add(a, uint32(au)))
	m2 = *(*float64)(unsafe.Add(a, uint32(Q)))
	aP = base.B2i32(j9 == 1) & base.F64_eq(m1, m2)
k:
	m.G0 = w + 32
	if aP != 0 {
		goto N
	}
	Fn58(m, b+2368, l1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
D:
	f3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f3 != 9 {
		goto aR
	}
	ke = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kf
	Fn1130(m, b+2368, b+1040)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kh
aS:
	km = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l2))) = km
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dK
	if dK == 1 {
		ci = l2
		goto aT
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ko
	Fn1032(m, b+2368, b+1024)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ci = b + 2368
aT:
	aa = *(*float64)(unsafe.Add(a, uint32(ci)))
	if base.F64_lt(base.F64_abs(aa), float64(9.223372036854776e+18)) == 0 {
		goto aU
	}
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
aV:
	if ck&65536 == 0 {
		goto aW
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kp
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dL
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kr
	if dL == 1 {
		cl = b + 2624
		goto aX
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kt
	Fn1032(m, b+2368, b+1008)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cl = b + 2368
aX:
	ab = *(*float64)(unsafe.Add(a, uint32(cl)))
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_s(cn&-65665 | 128)
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if f8 == 0 {
		goto M
	}
	ku = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kx
	Fn1562(m, b+2592, b+992, 32800, b+976, 1370240, 1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kz
a0:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kB
	goto b
a1:
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = i8
	Fn2643(m, b+2656, b+1776, 87936, 1369664)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dp
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dp
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ja
	aq = b + 1760
	L = b + 1744
	fE = m.G0
	s = fE - 32
	m.G0 = s
	dr = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if dr != 1 {
		goto a2
	}
	jb = *(*int64)(unsafe.Add(a, uint32(L)+8))
	mL = *(*float64)(unsafe.Add(a, uint32(aq)))
	mM = *(*float64)(unsafe.Add(a, uint32(L)))
	aL = base.B2i32(jb == 1) & base.F64_eq(mL, mM)
l:
	m.G0 = s + 32
	if aL != 0 {
		goto a3
	}
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jh
	Fn62(m, b+2368, l1, b+1728)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jj
	Fn2643(m, b+2640, b+1712, 87824, 1369736)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	ds = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ds
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ds
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jl
	ar = b + 1696
	N = b + 1680
	fI = m.G0
	t = fI - 32
	m.G0 = t
	du = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if du != 1 {
		goto a4
	}
	jm = *(*int64)(unsafe.Add(a, uint32(N)+8))
	mP = *(*float64)(unsafe.Add(a, uint32(ar)))
	mQ = *(*float64)(unsafe.Add(a, uint32(N)))
	aM = base.B2i32(jm == 1) & base.F64_eq(mP, mQ)
m:
	m.G0 = t + 32
	if aM != 0 {
		goto W
	}
	Fn58(m, b+2368, l1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
a3:
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fL != 9 {
		goto a5
	}
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = js
	Fn1130(m, b+2368, b+1488)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ju
a6:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jz
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dv
	if dv == 1 {
		b6 = l2
		goto a7
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jB
	Fn1032(m, b+2368, b+1472)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	b6 = b + 2368
a7:
	Y = *(*float64)(unsafe.Add(a, uint32(b6)))
	if base.F64_lt(base.F64_abs(Y), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
a9:
	if b8&65536 == 0 {
		goto ba
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jC
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dw
	jD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jE
	if dw == 1 {
		b9 = b + 2624
		goto bb
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jG
	Fn1032(m, b+2368, b+1456)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	b9 = b + 2368
bb:
	Z = *(*float64)(unsafe.Add(a, uint32(b9)))
	if base.F64_lt(base.F64_abs(Z), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_s(cb&-65665 | 128)
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if fQ == 0 {
		goto V
	}
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jK
	Fn1562(m, b+2592, b+1440, 32800, b+1424, 1369880, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jM
be:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jO
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(l1)
	fs = *(*int32)(unsafe.Add(a, _consts[3]))
	bS = fs + l1
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(bS)+2416)))
	mK = *(*float64)(unsafe.Add(a, uint32(bS)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dn
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iK
	Fn60(m, b+2368, l1, b+208)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	Fn55(m, b+2368, l1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fv != 9 {
		goto bf
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iM
	Fn1130(m, b+2624, b+176)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
bg:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iP
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bd
	if bd == 1 {
		bT = l2
		goto bh
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iR
	Fn1032(m, b+2368, b+160)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	bT = b + 2368
bh:
	V = *(*float64)(unsafe.Add(a, uint32(bT)))
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) == 0 {
		goto bi
	}
	bV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
bj:
	if bV&65536 == 0 {
		goto E
	}
	if bd == 1 {
		bW = l2
		goto bk
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iT
	Fn1032(m, b+2368, b+144)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	bW = b + 2368
bk:
	W = *(*float64)(unsafe.Add(a, uint32(bW)))
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto bl
	}
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
bm:
	if bY&128 != 0 {
		goto E
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iU
	do = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = do
	iV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iW
	if do == 1 {
		bZ = b + 2576
		goto bn
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iY
	Fn1032(m, b+2368, b+128)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	bZ = b + 2368
bn:
	X = *(*float64)(unsafe.Add(a, uint32(bZ)))
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto bo
	}
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_s(b1&-65665 | 128)
	fB = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if fB == 0 {
		goto ae
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i2
	Fn1562(m, b+2368, b+112, 32800, b+96, 1369592, 1)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = i4
bq:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i6
	goto b
y:
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fl != 9 {
		goto br
	}
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ir
	Fn1130(m, b+2656, b+64)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
bs:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iu
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dl
	if dl == 1 {
		bM = l2
		goto bt
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iw
	Fn1032(m, b+2368, b+48)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bM = b + 2368
bt:
	T = *(*float64)(unsafe.Add(a, uint32(bM)))
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) == 0 {
		goto bu
	}
	bO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
bv:
	if bO&65536 == 0 {
		goto bw
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ix
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dm
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iz
	if dm == 1 {
		bP = b + 2608
		goto bx
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iB
	Fn1032(m, b+2368, b+32)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	bP = b + 2368
bx:
	U = *(*float64)(unsafe.Add(a, uint32(bP)))
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_s(bR&-65665 | 128)
	fq = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if fq == 0 {
		goto af
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iF
	Fn1562(m, b+2576, b+16, 32800, b, 1369448, 1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iH
bA:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iJ
	goto b
d:
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a3
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hj
	c1 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a3
	ah = b + 1840
	C = b + 1824
	e1 = m.G0
	h = e1 - 32
	m.G0 = h
	c2 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if c2 != a3 {
		goto bB
	}
	hk = *(*int64)(unsafe.Add(a, uint32(C)+8))
	ma = *(*float64)(unsafe.Add(a, uint32(ah)))
	mb = *(*float64)(unsafe.Add(a, uint32(C)))
	aC = base.B2i32(hk == 1) & base.F64_eq(ma, mb)
n:
	m.G0 = h + 32
	if aC != 0 {
		goto c
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a4
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hq
	c3 = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a4
	ai = b + 1808
	D = b + 1792
	e3 = m.G0
	i = e3 - 32
	m.G0 = i
	c4 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if c4 != a4 {
		goto bC
	}
	hr = *(*int64)(unsafe.Add(a, uint32(D)+8))
	me = *(*float64)(unsafe.Add(a, uint32(ai)))
	mf = *(*float64)(unsafe.Add(a, uint32(D)))
	aD = base.B2i32(hr == 1) & base.F64_eq(me, mf)
o:
	m.G0 = i + 32
	if aD != 0 {
		goto a1
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a5
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hx
	c5 = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a5
	aj = b + 1408
	E = b + 1392
	e5 = m.G0
	j = e5 - 32
	m.G0 = j
	c6 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if c6 != a5 {
		goto bD
	}
	hy = *(*int64)(unsafe.Add(a, uint32(E)+8))
	mi = *(*float64)(unsafe.Add(a, uint32(aj)))
	mj = *(*float64)(unsafe.Add(a, uint32(E)))
	aE = base.B2i32(hy == 1) & base.F64_eq(mi, mj)
p:
	m.G0 = j + 32
	if aE != 0 {
		goto aN
	}
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a6
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hE
	c7 = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a6
	ak = b + 960
	F = b + 944
	e7 = m.G0
	k = e7 - 32
	m.G0 = k
	c8 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if c8 != a6 {
		goto bE
	}
	hF = *(*int64)(unsafe.Add(a, uint32(F)+8))
	mm = *(*float64)(unsafe.Add(a, uint32(ak)))
	mn = *(*float64)(unsafe.Add(a, uint32(F)))
	aF = base.B2i32(hF == 1) & base.F64_eq(mm, mn)
q:
	m.G0 = k + 32
	if aF != 0 {
		goto ax
	}
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a7
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hL
	c9 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	al = b + 624
	G = b + 608
	e9 = m.G0
	l = e9 - 32
	m.G0 = l
	da = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if da != a7 {
		goto bF
	}
	hM = *(*int64)(unsafe.Add(a, uint32(G)+8))
	mq = *(*float64)(unsafe.Add(a, uint32(al)))
	mr = *(*float64)(unsafe.Add(a, uint32(G)))
	aG = base.B2i32(hM == 1) & base.F64_eq(mq, mr)
r:
	m.G0 = l + 32
	if aG != 0 {
		goto aw
	}
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a8
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hS
	db = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	am = b + 592
	H = b + 576
	fb = m.G0
	n = fb - 32
	m.G0 = n
	dc = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if dc != a8 {
		goto bG
	}
	hT = *(*int64)(unsafe.Add(a, uint32(H)+8))
	mu = *(*float64)(unsafe.Add(a, uint32(am)))
	mv = *(*float64)(unsafe.Add(a, uint32(H)))
	aH = base.B2i32(hT == 1) & base.F64_eq(mu, mv)
s:
	m.G0 = n + 32
	if aH != 0 {
		goto av
	}
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a9
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hZ
	dd = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	an = b + 528
	I = b + 512
	fd = m.G0
	o = fd - 32
	m.G0 = o
	de = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if de != a9 {
		goto bH
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	my = *(*float64)(unsafe.Add(a, uint32(an)))
	mz = *(*float64)(unsafe.Add(a, uint32(I)))
	aI = base.B2i32(h0 == 1) & base.F64_eq(my, mz)
t:
	m.G0 = o + 32
	if aI != 0 {
		goto C
	}
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ba
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h6
	df = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	ao = b + 496
	J = b + 480
	ff = m.G0
	p = ff - 32
	m.G0 = p
	dg = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if dg != ba {
		goto bI
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	mC = *(*float64)(unsafe.Add(a, uint32(ao)))
	mD = *(*float64)(unsafe.Add(a, uint32(J)))
	aJ = base.B2i32(h7 == 1) & base.F64_eq(mC, mD)
u:
	m.G0 = p + 32
	if aJ != 0 {
		goto C
	}
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bb
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = id
	dh = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	ap = b + 304
	K = b + 288
	fh = m.G0
	q = fh - 32
	m.G0 = q
	di = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if di != bb {
		goto bJ
	}
	ie = *(*int64)(unsafe.Add(a, uint32(K)+8))
	mG = *(*float64)(unsafe.Add(a, uint32(ap)))
	mH = *(*float64)(unsafe.Add(a, uint32(K)))
	aK = base.B2i32(ie == 1) & base.F64_eq(mG, mH)
v:
	m.G0 = q + 32
	if aK != 0 {
		goto ag
	}
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bc
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = il
	dj = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	aX = b + 256
	aY = b + 240
	fj = m.G0
	r = fj - 32
	m.G0 = r
	dk = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if dk != bc {
		goto bK
	}
w:
	m.G0 = r + 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
H:
	aB = base.I32_trunc_sat_f64_u(aA)
	B = base.I32_wrap_i64(c0)
	eZ = base.B2i32(B != 1)
	if B != 1 {
		goto bL
	}
	if aB == 1 {
		goto y
	}
bL:
	if B != 1 {
		goto bM
	}
	if aB == 3 {
		goto z
	}
bM:
	e0 = base.B2i32(B != 1)
	if B != 1 {
		goto bN
	}
	if aB == 26 {
		goto c
	}
bN:
	if B != 1 {
		goto d
	}
	if aB == 27 {
		goto c
	}
	goto d
bB:
	bs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bt = base.I32_wrap_i64(c2)
	if bt&-129 != 67 {
		goto bO
	}
	if bs&-129 == 67 {
		hl = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = hl
		hm = *(*int64)(unsafe.Add(a, uint32(ah)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = hm
		hn = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(h))) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ho
		e2 = Fn2625(m, h+16, h)
		a = m.M
		aC = e2
		goto n
	}
bO:
	if bt != bs {
		aC = 0
		goto n
	}
	mc = *(*float64)(unsafe.Add(a, uint32(ah)))
	md = *(*float64)(unsafe.Add(a, uint32(C)))
	aC = base.B2i32(base.I32_trunc_sat_f64_u(mc) == base.I32_trunc_sat_f64_u(md))
	goto n
bC:
	bu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bv = base.I32_wrap_i64(c4)
	if bv&-129 != 67 {
		goto bP
	}
	if bu&-129 == 67 {
		hs = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = ht
		hu = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(i))) = hu
		hv = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = hv
		e4 = Fn2625(m, i+16, i)
		a = m.M
		aD = e4
		goto o
	}
bP:
	if bv != bu {
		aD = 0
		goto o
	}
	mg = *(*float64)(unsafe.Add(a, uint32(ai)))
	mh = *(*float64)(unsafe.Add(a, uint32(D)))
	aD = base.B2i32(base.I32_trunc_sat_f64_u(mg) == base.I32_trunc_sat_f64_u(mh))
	goto o
bD:
	bw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bx = base.I32_wrap_i64(c6)
	if bx&-129 != 67 {
		goto bQ
	}
	if bw&-129 == 67 {
		hz = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = hz
		hA = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = hA
		hB = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(j))) = hB
		hC = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = hC
		e6 = Fn2625(m, j+16, j)
		a = m.M
		aE = e6
		goto p
	}
bQ:
	if bx != bw {
		aE = 0
		goto p
	}
	mk = *(*float64)(unsafe.Add(a, uint32(aj)))
	ml = *(*float64)(unsafe.Add(a, uint32(E)))
	aE = base.B2i32(base.I32_trunc_sat_f64_u(mk) == base.I32_trunc_sat_f64_u(ml))
	goto p
bE:
	by = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bz = base.I32_wrap_i64(c8)
	if bz&-129 != 67 {
		goto bR
	}
	if by&-129 == 67 {
		hG = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = hG
		hH = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = hH
		hI = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(k))) = hI
		hJ = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = hJ
		e8 = Fn2625(m, k+16, k)
		a = m.M
		aF = e8
		goto q
	}
bR:
	if bz != by {
		aF = 0
		goto q
	}
	mo = *(*float64)(unsafe.Add(a, uint32(ak)))
	mp = *(*float64)(unsafe.Add(a, uint32(F)))
	aF = base.B2i32(base.I32_trunc_sat_f64_u(mo) == base.I32_trunc_sat_f64_u(mp))
	goto q
bF:
	bA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bB = base.I32_wrap_i64(da)
	if bB&-129 != 67 {
		goto bS
	}
	if bA&-129 == 67 {
		hN = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = hN
		hO = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = hO
		hP = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(l))) = hP
		hQ = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = hQ
		fa = Fn2625(m, l+16, l)
		a = m.M
		aG = fa
		goto r
	}
bS:
	if bB != bA {
		aG = 0
		goto r
	}
	ms = *(*float64)(unsafe.Add(a, uint32(al)))
	mt = *(*float64)(unsafe.Add(a, uint32(G)))
	aG = base.B2i32(base.I32_trunc_sat_f64_u(ms) == base.I32_trunc_sat_f64_u(mt))
	goto r
bG:
	bC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bD = base.I32_wrap_i64(dc)
	if bD&-129 != 67 {
		goto bT
	}
	if bC&-129 == 67 {
		hU = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = hU
		hV = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = hV
		hW = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(n))) = hW
		hX = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = hX
		fc = Fn2625(m, n+16, n)
		a = m.M
		aH = fc
		goto s
	}
bT:
	if bD != bC {
		aH = 0
		goto s
	}
	mw = *(*float64)(unsafe.Add(a, uint32(am)))
	mx = *(*float64)(unsafe.Add(a, uint32(H)))
	aH = base.B2i32(base.I32_trunc_sat_f64_u(mw) == base.I32_trunc_sat_f64_u(mx))
	goto s
bH:
	bE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bF = base.I32_wrap_i64(de)
	if bF&-129 != 67 {
		goto bU
	}
	if bE&-129 == 67 {
		h1 = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = h1
		h2 = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = h2
		h3 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(o))) = h3
		h4 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = h4
		fe = Fn2625(m, o+16, o)
		a = m.M
		aI = fe
		goto t
	}
bU:
	if bF != bE {
		aI = 0
		goto t
	}
	mA = *(*float64)(unsafe.Add(a, uint32(an)))
	mB = *(*float64)(unsafe.Add(a, uint32(I)))
	aI = base.B2i32(base.I32_trunc_sat_f64_u(mA) == base.I32_trunc_sat_f64_u(mB))
	goto t
bI:
	bG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bH = base.I32_wrap_i64(dg)
	if bH&-129 != 67 {
		goto bV
	}
	if bG&-129 == 67 {
		h8 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = h8
		h9 = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = h9
		ia = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(p))) = ia
		ib = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = ib
		fg = Fn2625(m, p+16, p)
		a = m.M
		aJ = fg
		goto u
	}
bV:
	if bH != bG {
		aJ = 0
		goto u
	}
	mE = *(*float64)(unsafe.Add(a, uint32(ao)))
	mF = *(*float64)(unsafe.Add(a, uint32(J)))
	aJ = base.B2i32(base.I32_trunc_sat_f64_u(mE) == base.I32_trunc_sat_f64_u(mF))
	goto u
bJ:
	bI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bJ = base.I32_wrap_i64(di)
	if bJ&-129 != 67 {
		goto bW
	}
	if bI&-129 == 67 {
		ig = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = ig
		ih = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = ih
		ii = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(q))) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = ij
		fi = Fn2625(m, q+16, q)
		a = m.M
		aK = fi
		goto v
	}
bW:
	if bJ != bI {
		aK = 0
		goto v
	}
	mI = *(*float64)(unsafe.Add(a, uint32(ap)))
	mJ = *(*float64)(unsafe.Add(a, uint32(K)))
	aK = base.B2i32(base.I32_trunc_sat_f64_u(mI) == base.I32_trunc_sat_f64_u(mJ))
	goto v
bK:
	bK = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	bL = base.I32_wrap_i64(dk)
	if bL&-129 != 67 {
		goto bX
	}
	if bK&-129 == 67 {
		im = *(*int64)(unsafe.Add(a, uint32(aX)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = im
		in = *(*int64)(unsafe.Add(a, uint32(aX)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = in
		io = *(*int64)(unsafe.Add(a, uint32(aY)))
		*(*int64)(unsafe.Add(a, uint32(r))) = io
		ip = *(*int64)(unsafe.Add(a, uint32(aY)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = ip
		fk = Fn2625(m, r+16, r)
		a = m.M
		goto w
	}
bX:
	if bL != bK {
		goto w
	}
	goto w
br:
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = it
	Fn2643(m, b+2656, b+80, 32800, 1369376)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto bs
bu:
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		bN = 0
		goto bY
	}
	er = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), er)), T)
	if base.F64_lt(be, float64(0)) != 0 {
		goto bZ
	}
	es = be
b0:
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(es))
bY:
	bO = bN
	goto bv
bZ:
	es = base.F64_add(be, er)
	goto b0
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto bA
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		bQ = 0
		goto b1
	}
	et = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), et)), U)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto b2
	}
	eu = bf
b3:
	bQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eu))
b1:
	bR = bQ
	goto bz
b2:
	eu = base.F64_add(bf, et)
	goto b3
bf:
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iO
	Fn2643(m, b+2624, b+192, 32800, 1369520)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto bg
bi:
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		bU = 0
		goto b4
	}
	ev = float64(4.294967296e+09)
	bg = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), ev)), V)
	if base.F64_lt(bg, float64(0)) != 0 {
		goto b5
	}
	ew = bg
b6:
	bU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ew))
b4:
	bV = bU
	goto bj
b5:
	ew = base.F64_add(bg, ev)
	goto b6
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 0
	goto bq
bl:
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		bX = 0
		goto b7
	}
	ex = float64(4.294967296e+09)
	bh = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), ex)), W)
	if base.F64_lt(bh, float64(0)) != 0 {
		goto b8
	}
	ey = bh
b9:
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ey))
b7:
	bY = bX
	goto bm
b8:
	ey = base.F64_add(bh, ex)
	goto b9
bo:
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		b0 = 0
		goto ca
	}
	ez = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), ez)), X)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto cb
	}
	eA = bi
cc:
	b0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eA))
ca:
	b1 = b0
	goto bp
cb:
	eA = base.F64_add(bi, ez)
	goto cc
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b3 = base.I32_wrap_i64(dr)
	if b3&-129 != 67 {
		goto cd
	}
	if b2&-129 == 67 {
		jc = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = jc
		jd = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = jd
		je = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(s))) = je
		jf = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = jf
		fF = Fn2625(m, s+16, s)
		a = m.M
		aL = fF
		goto l
	}
cd:
	if b3 != b2 {
		aL = 0
		goto l
	}
	mN = *(*float64)(unsafe.Add(a, uint32(aq)))
	mO = *(*float64)(unsafe.Add(a, uint32(L)))
	aL = base.B2i32(base.I32_trunc_sat_f64_u(mN) == base.I32_trunc_sat_f64_u(mO))
	goto l
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b5 = base.I32_wrap_i64(du)
	if b5&-129 != 67 {
		goto ce
	}
	if b4&-129 == 67 {
		jn = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = jn
		jo = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = jo
		jp = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(t))) = jp
		jq = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = jq
		fJ = Fn2625(m, t+16, t)
		a = m.M
		aM = fJ
		goto m
	}
ce:
	if b5 != b4 {
		aM = 0
		goto m
	}
	mR = *(*float64)(unsafe.Add(a, uint32(ar)))
	mS = *(*float64)(unsafe.Add(a, uint32(N)))
	aM = base.B2i32(base.I32_trunc_sat_f64_u(mR) == base.I32_trunc_sat_f64_u(mS))
	goto m
a5:
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jw
	Fn2643(m, b+2368, b+1504, 32800, 1369808)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jy
	goto a6
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(Y)&9223372036854775807 {
		b7 = 0
		goto cf
	}
	eB = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(Y, base.F64_mul(base.F64_trunc(base.F64_mul(Y, float64(2.3283064365386963e-10))), eB)), Y)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto cg
	}
	eC = bj
ch:
	b7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eC))
cf:
	b8 = b7
	goto a9
cg:
	eC = base.F64_add(bj, eB)
	goto ch
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto be
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(Z)&9223372036854775807 {
		ca = 0
		goto ci
	}
	eD = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(Z, base.F64_mul(base.F64_trunc(base.F64_mul(Z, float64(2.3283064365386963e-10))), eD)), Z)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto cj
	}
	eE = bk
ck:
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eE))
ci:
	cb = ca
	goto bd
cj:
	eE = base.F64_add(bk, eD)
	goto ck
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cd = base.I32_wrap_i64(dz)
	if cd&-129 != 67 {
		goto cl
	}
	if cc&-129 == 67 {
		jW = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = jW
		jX = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = jX
		jY = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(u))) = jY
		jZ = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = jZ
		fV = Fn2625(m, u+16, u)
		a = m.M
		aN = fV
		goto i
	}
cl:
	if cd != cc {
		aN = 0
		goto i
	}
	mV = *(*float64)(unsafe.Add(a, uint32(as)))
	mW = *(*float64)(unsafe.Add(a, uint32(O)))
	aN = base.B2i32(base.I32_trunc_sat_f64_u(mV) == base.I32_trunc_sat_f64_u(mW))
	goto i
aP:
	ce = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cf = base.I32_wrap_i64(dE)
	if cf&-129 != 67 {
		goto cm
	}
	if ce&-129 == 67 {
		j3 = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = j3
		j4 = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = j4
		j5 = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(v))) = j5
		j6 = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = j6
		fY = Fn2625(m, v+16, v)
		a = m.M
		aO = fY
		goto j
	}
cm:
	if cf != ce {
		aO = 0
		goto j
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(at)))
	m0 = *(*float64)(unsafe.Add(a, uint32(P)))
	aO = base.B2i32(base.I32_trunc_sat_f64_u(mZ) == base.I32_trunc_sat_f64_u(m0))
	goto j
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ch = base.I32_wrap_i64(dJ)
	if ch&-129 != 67 {
		goto cn
	}
	if cg&-129 == 67 {
		ka = *(*int64)(unsafe.Add(a, uint32(au)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = ka
		kb = *(*int64)(unsafe.Add(a, uint32(au)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = kb
		kc = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(w))) = kc
		kd = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = kd
		f1 = Fn2625(m, w+16, w)
		a = m.M
		aP = f1
		goto k
	}
cn:
	if ch != cg {
		aP = 0
		goto k
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(au)))
	m4 = *(*float64)(unsafe.Add(a, uint32(Q)))
	aP = base.B2i32(base.I32_trunc_sat_f64_u(m3) == base.I32_trunc_sat_f64_u(m4))
	goto k
aR:
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kj
	Fn2643(m, b+2368, b+1056, 32800, 1370168)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kl
	goto aS
aU:
	if 9218868437227405311 < base.I64_reinterpret_f64(aa)&9223372036854775807 {
		cj = 0
		goto co
	}
	eF = float64(4.294967296e+09)
	bl = base.F64_copysign(base.F64_sub(aa, base.F64_mul(base.F64_trunc(base.F64_mul(aa, float64(2.3283064365386963e-10))), eF)), aa)
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cp
	}
	eG = bl
cq:
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eG))
co:
	ck = cj
	goto aV
cp:
	eG = base.F64_add(bl, eF)
	goto cq
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto a0
aY:
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		cm = 0
		goto cr
	}
	eH = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), eH)), ab)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto cs
	}
	eI = bm
ct:
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eI))
cr:
	cn = cm
	goto aZ
cs:
	eI = base.F64_add(bm, eH)
	goto ct
ay:
	kG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kH
	Fn2643(m, b+2656, b+912, 32800, 1370312)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto az
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(ac)&9223372036854775807 {
		cq = 0
		goto cu
	}
	eJ = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(ac, base.F64_mul(base.F64_trunc(base.F64_mul(ac, float64(2.3283064365386963e-10))), eJ)), ac)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto cv
	}
	eK = bn
cw:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eK))
cu:
	cr = cq
	goto aC
cv:
	eK = base.F64_add(bn, eJ)
	goto cw
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto aM
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		ct = 0
		goto cx
	}
	eL = float64(4.294967296e+09)
	bo = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), eL)), ad)
	if base.F64_lt(bo, float64(0)) != 0 {
		goto cy
	}
	eM = bo
cz:
	ct = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eM))
cx:
	cu = ct
	goto aG
cy:
	eM = base.F64_add(bo, eL)
	goto cz
aH:
	cv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cw = base.I32_wrap_i64(dQ)
	if cw&-129 != 67 {
		goto cA
	}
	if cv&-129 == 67 {
		k1 = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = k1
		k2 = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = k2
		k3 = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(x))) = k3
		k4 = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = k4
		gj = Fn2625(m, x+16, x)
		a = m.M
		aQ = gj
		goto h
	}
cA:
	if cw != cv {
		aQ = 0
		goto h
	}
	m7 = *(*float64)(unsafe.Add(a, uint32(av)))
	m8 = *(*float64)(unsafe.Add(a, uint32(R)))
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(m7) == base.I32_trunc_sat_f64_u(m8))
	goto h
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		cy = 0
		goto cB
	}
	eN = float64(4.294967296e+09)
	bp = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), eN)), ae)
	if base.F64_lt(bp, float64(0)) != 0 {
		goto cC
	}
	eO = bp
cD:
	cy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eO))
cB:
	cz = cy
	goto aL
cC:
	eO = base.F64_add(bp, eN)
	goto cD
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cB = base.I32_wrap_i64(d0)
	if cB&-129 != 67 {
		goto cE
	}
	if cA&-129 == 67 {
		lu = *(*int64)(unsafe.Add(a, uint32(aw)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = lu
		lv = *(*int64)(unsafe.Add(a, uint32(aw)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = lv
		lw = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(y))) = lw
		lx = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = lx
		gx = Fn2625(m, y+16, y)
		a = m.M
		ax = gx
		goto g
	}
cE:
	if cB != cA {
		ax = 0
		goto g
	}
	nb = *(*float64)(unsafe.Add(a, uint32(aw)))
	nc = *(*float64)(unsafe.Add(a, uint32(S)))
	ax = base.B2i32(base.I32_trunc_sat_f64_u(nb) == base.I32_trunc_sat_f64_u(nc))
	goto g
ai:
	eP = float64(0)
	goto aj
al:
	lB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lC
	Fn2643(m, b+2640, b+400, 32800, 1370816)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto am
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(af)&9223372036854775807 {
		cE = 0
		goto cF
	}
	eQ = float64(4.294967296e+09)
	bq = base.F64_copysign(base.F64_sub(af, base.F64_mul(base.F64_trunc(base.F64_mul(af, float64(2.3283064365386963e-10))), eQ)), af)
	if base.F64_lt(bq, float64(0)) != 0 {
		goto cG
	}
	eR = bq
cH:
	cE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eR))
cF:
	cF = cE
	goto ap
cG:
	eR = base.F64_add(bq, eQ)
	goto cH
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 0
	goto au
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		cH = 0
		goto cI
	}
	eS = float64(4.294967296e+09)
	br = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), eS)), ag)
	if base.F64_lt(br, float64(0)) != 0 {
		goto cJ
	}
	eT = br
cK:
	cH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eT))
cI:
	cI = cH
	goto at
cJ:
	eT = base.F64_add(br, eS)
	goto cK
X:
	gO = Fn2534(m, cM, cK)
	a = m.M
	ay = gO
	goto Y
f:
	aV = d7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto B
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto cL
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
cL:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	cQ = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
cM:
	aV = base.I64_extend_i32_u(cQ) | -2212217395085312
	goto B
aa:
	ea = 9221120237041090560
	goto ab
F:
	gP = 0
	cO = Fn2512(m, gP, 4)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, _consts[3]))
	a0 = cO + gQ
	eb = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(a0))) = base.F64_lt(f, float64(0))
	if uint64(eb) < 4294967296 {
		goto cN
	}
	cP = 2
cO:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cP
	cQ = cO
	goto cM
cN:
	cP = 1
	goto cO
ac:
	ec = -2243003720663040
	goto ad
O:
	g0 = Fn2534(m, cU, cS)
	a = m.M
	az = g0
	goto P
e:
	aW = ei<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto A
Q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto cP
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
cP:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	cY = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
cQ:
	aW = base.I64_extend_i32_u(cY) | -2212217395085312
	goto A
R:
	el = 9221120237041090560
	goto S
G:
	g1 = 0
	cW = Fn2512(m, g1, 4)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = cW + g2
	em = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(a2))) = base.F64_lt(g, float64(0))
	if uint64(em) < 4294967296 {
		goto cR
	}
	cX = 2
cS:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cX
	cY = cW
	goto cQ
cR:
	cX = 1
	goto cS
T:
	en = -2243003720663040
	goto U
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var cP, a, cQ, cR, cS, al, cT, F, cU, cV, cW, am, x, y, cX, cY int32
	var cZ, c0, c1, c2, an, h, c3, c4, c5, c6, c7, c8, c9, ao, ap, da int32
	var db, dc, dd, aq, ar, as, de, df, at, au, av, dg, dh, aw, di, dj int32
	var ax, ay, az, dk, aA, aB, aC, dl, dm, dn, do, dp, dq, aD, dr, ds int32
	var dt, aE, aF, aG, G, z, du, dv, dw, w, A, aH, dx, aI, dy, H int32
	var aJ, aK, dz, dA, aL, dB, dC, dD, dE, dF, dG, aM, aN, aO, dH, dI int32
	var aP, aQ, aR, dJ, dK, aS, dL, dM, aT, aU, aV, dN, aW, aX, aY, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, aZ, a0, a1, dX, dY, a2, a3, a4 int32
	var dZ, d0, d1, d2, d3, a5, a6, a7, d4, a8, a9, ba, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, bb, I, bc, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en int32
	var c, eo, ep, eq, bd, B, er, es, et, eu, J, ev, ew, K, be, ex int64
	var ey, bf, bg, ez, eA, eB, eC, bh, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, L, i, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, bi, N, e7, bj, e8, e9, bk, C int64
	var fa, fb, fc, fd, bl, fe, ff, bm, fg, fh, fi, O, fj, fk, bn, fl int64
	var fm, fn, fo, fp, fq, fr, P, bo, bp, bq, fs, ft, br, fu, fv, fw int64
	var fx, fy, bs, fz, fA, fB, fC, fD, fE, fF, bt, bu, fG, fH, fI, fJ int64
	var fK, Q, fL, fM, fN, fO, fP, fQ, fR, fS, bv, fT, fU, fV, R, bw int64
	var bx, by, bz, bA, bB, bC, bD, D, bE, g, bF, bG, bH, fW, bI, bJ int64
	var d, fX, fY, bK, bL, fZ, f0, bM, f1, f2, f3, S, f4, f5, bN, f6 int64
	var f7, f8, f9, ga, gb, gc, T, bO, bP, bQ, bR, gd, ge, bS, gf, gg int64
	var gh, gi, gj, bT, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, bU, gy, gz, gA, bV, gB, gC, gD, bW, bX, bY, bZ, gE, gF, b0 int64
	var gG, gH, gI, U, gJ, gK, b1, gL, gM, gN, gO, gP, b2, gQ, b3, b4 int64
	var gR, gS, b5, gT, gU, gV, gW, gX, b6, gY, gZ, g0, g1, g2, g3, g4 int64
	var b7, b8, g5, g6, g7, g8, g9, ha, V, b9, hb, hc, hd, he, ca, cb int64
	var hf, hg, cc, hh, cd, ce, hi, cf, hj, hk, hl, hm, hn, ho, W, cg int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, ch, X, ci int64
	var cj, ck, hM, hN, hO, e, hP, hQ, Y, hR, hS, E, j, cl, Z, cm float64
	var k, cn, aa, co, hT, cp, l, cq, ab, cr, n, cs, ac, ct, cu, cv float64
	var hU, hV, f, o, cw, ad, cx, p, cy, ae, cz, hW, cA, q, cB, af float64
	var cC, r, cD, ag, cE, hX, hY, hZ, s, cF, ah, cG, t, cH, ai, cI float64
	var h0, u, cJ, aj, cK, v, cL, ak, cM, h1, h2, h3, cN, h4, cO, h5 float64
	var h6 float64
	_, _, _, _ = cX, de, dH, dX
	cP = m.G0
	a = cP - 4224
	m.G0 = a
	if 33030144 <= uint32(a+2144) {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cQ-(a+2144)) < 131073 {
		goto l
	}
	Fn935(m, a+2144)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
l:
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
	eo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ep
	Fn2643(m, a+2112, a+1568, 87840, 1361168)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = eq
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bd
	cj = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	B = bd & 4294967295
	if B != 7 {
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 2
	al = base.I32_trunc_sat_f64_u(cj)
	if al != 0 {
		goto C
	}
	ck = float64(0)
D:
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = ck
	if al != 0 {
		goto m
	}
E:
	if B != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(cj) == 0 {
		goto n
	}
F:
	F = *(*int32)(unsafe.Add(b, _consts[3]))
	J = B
o:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ew
	Fn2643(m, a+4208, a+1520, 87920, 1361312)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = K
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = be
	if base.I32_wrap_i64(K) != 7 {
		goto G
	}
	hM = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(hM) == 0 {
		goto H
	}
G:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ey
	Fn2643(m, a+4208, a+1504, 87840, 1361384)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bf
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eA
	Fn2643(m, a+4208, a+1488, 88056, 1361456)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = eC
I:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bh
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eD
	if base.I32_wrap_i64(bh) != 7 {
		goto J
	}
	hN = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(hN) == 0 {
		goto b
	}
J:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eH
	hO = *(*float64)(unsafe.Add(b, uint32(l3)))
	am = base.I32_trunc_sat_f64_u(hO)
	x = F + am
	e = float64(0)
K:
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = e
	y = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	cX = base.B2i32(y != 72)
	if y != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 1
	cY = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(cY)
M:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if eM != 1 {
		goto p
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if eN != 1 {
		goto p
	}
	hP = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.F64_lt(hP, hQ) != 0 {
		goto q
	}
N:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = fO
	aD = 4208
	Fn2643(m, a+aD, a+1424, aD, 1362392)
	b = m.M
	dr = m.ExcPending
	if dr == 0 {
		fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
		*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fP
		fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
		*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fQ
		goto I
	}
a:
	return
O:
	Fn2532(m, 42, 67560)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	er = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eu
	Fn1562(m, a+2096, a+1552, 4488, a+1536, 1361240, 1)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto E
B:
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 4607182418800017408
	if B == 0 {
		goto O
	}
	goto m
C:
	ck = float64(1)
	goto D
n:
	ci = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ci
	*(*int64)(unsafe.Add(b, uint32(l0))) = ci
	m.G0 = a + 4224
	return
b:
	ed = *(*int32)(unsafe.Add(b, uint32(a)+2072))
	switch ed {
	case 0:
		goto P
	default:
	case 7:
		goto Q
	}
R:
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a))) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hI
	Fn1562(m, a+4208, a+16, 4488, a, 1363616, 1)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = hK
g:
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = hL
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ch
	X = ch & 4294967295
	if X != 7 {
		J = X
		goto o
	}
	h6 = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	if base.I32_trunc_sat_f64_u(h6) != 0 {
		J = X
		goto o
	}
	goto n
f:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 0
	goto b
H:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fS
	Fn2643(m, a+4208, a+960, 87784, 1362464)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bv
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fT
	if bv != 1 {
		goto r
	}
	hU = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if base.F64_ne(hU, float64(18)) != 0 {
		goto r
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fV
	Fn2643(m, a+4208, a+944, 4488, 1362536)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = R
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bw
	switch base.I32_wrap_i64(R) {
	case 0:
		goto S
	default:
	case 7:
		goto T
	}
U:
	bK = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bK
	bL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bL
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bL
	Fn1170(m, a+4208, a+768, a+752, -1595575382)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bM
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = f1
	if bM == 1 {
		aM = a + 1968
		goto V
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = f3
	Fn1032(m, a+4192, a+736)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aM = a + 4192
V:
	o = *(*float64)(unsafe.Add(b, uint32(aM)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
X:
	S = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	dH = base.B2i32(S == 1)
	if S == 1 {
		aP = l4
		goto Y
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = f5
	Fn1032(m, a+1888, a+720)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aP = a + 1888
Y:
	p = *(*float64)(unsafe.Add(b, uint32(aP)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aa:
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_s(aR | aO)
	bN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bN
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bN
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f8
	Fn1562(m, a+4208, a+704, 88040, a+688, 1362608, 1)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gc
	Fn2643(m, a+4208, a+672, 87824, 1362680)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = T
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bO
	bP = T & 4294967295
	if bP != 7 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	hW = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	aS = base.I32_trunc_sat_f64_u(hW)
	if aS != 0 {
		goto ac
	}
	cA = float64(0)
ad:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = cA
	if aS != 0 {
		goto s
	}
ae:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gv
	Fn464(m, a+4208, a+560, a+544, a+528)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto f
L:
	eI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eJ
	Fn1721(m, a+4208, a+1472)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eL
	goto M
q:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eT
	Fn2643(m, a+2032, a+1408, 67600, 1361528)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = e
	L = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	Y = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if y != 72 {
		goto af
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto t
	}
	h = base.I32_trunc_sat_f64_u(e)
ag:
	if 2147483646 < uint32(h) {
		goto u
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(x)))
	if uint32(c3) <= uint32(h) {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(c4) <= uint32(h) {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	i = *(*int64)(unsafe.Add(b, uint32(F+c5+h<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = i
i:
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = N
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = e7
	if base.I32_wrap_i64(N) != 0 {
		bk = N
		goto ai
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(am)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bj
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = e8
	Fn1614(m, a+2000, a+1296, h)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	bk = e9
ai:
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	C = bk
	E = hS
aj:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = C
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = L
	if L != 1 {
		goto ak
	}
	if C != 1 {
		goto c
	}
	if base.F64_ne(Y, E) != 0 {
		goto c
	}
v:
	db = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if db == 0 {
		goto al
	}
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bl
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ff
	bm = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bl
	Fn1170(m, a+1984, a+1248, a+1232, -1595575382)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if fg == 1 {
		aq = a + 1984
		goto am
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fi
	Fn1032(m, a+4192, a+1216)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aq = a + 4192
am:
	j = *(*float64)(unsafe.Add(b, uint32(aq)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ao:
	O = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	de = base.B2i32(O == 1)
	if O == 1 {
		at = l4
		goto ap
	}
	fj = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fk
	Fn1032(m, a+1888, a+1200)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	at = a + 1888
ap:
	k = *(*float64)(unsafe.Add(b, uint32(at)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ar:
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_s(av | as)
	bn = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bn
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bn
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fn
	Fn1562(m, a+4208, a+1184, 88040, a+1168, 1361600, 1)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fr
	Fn2643(m, a+4208, a+1152, 87824, 1361672)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = P
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bo
	bp = P & 4294967295
	if bp != 7 {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 2
	hT = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	aw = base.I32_trunc_sat_f64_u(hT)
	if aw != 0 {
		goto at
	}
	cp = float64(0)
au:
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = cp
	if aw != 0 {
		goto w
	}
av:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fF
	Fn2643(m, a+4208, a+1040, 4488, 1362320)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bt
	fG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fJ
	Fn464(m, a+4208, a+1024, a+1008, a+992)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fK
	Q = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = Q
	if 1 < uint64(Q+-1) {
		goto aw
	}
	cu = *(*float64)(unsafe.Add(b, uint32(l5)))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) != 1 {
		goto f
	}
	goto b
p:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eR
	c0 = Fn2637(m, a+1456, a+1440)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != -1 {
		goto N
	}
	goto q
h:
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bi
	goto i
j:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	hR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	C = e6
	E = hR
	goto aj
af:
	if y&-129 != 67 {
		goto ax
	}
	eY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = e1
	Fn1117(m, a+4208, a+1360, a+1344)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto j
t:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ay
	}
	an = 0
az:
	h = an
	goto ag
ay:
	an = -1
	goto az
u:
	eU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eX
	Fn1714(m, a+4208, a+1328, a+1312)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto j
ah:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
ax:
	e2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = e5
	Fn1714(m, a+4208, a+1392, a+1376)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto j
c:
	e = base.F64_add(e, float64(1))
	goto K
ak:
	ao = base.I32_wrap_i64(C)
	ap = base.I32_wrap_i64(L)
	if ap&-129 != 67 {
		goto aA
	}
	if ao&-129 == 67 {
		goto aB
	}
aA:
	if ap != ao {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Y) == base.I32_trunc_sat_f64_u(E) {
		goto v
	}
	goto c
aB:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fd
	da = Fn2625(m, a+1280, a+1264)
	b = m.M
	if da == 0 {
		goto c
	}
	goto v
aC:
	Fn2532(m, 42, 67560)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2532(m, 42, 67560)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ar = 0
		goto aD
	}
	cl = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cl)), j)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto aE
	}
	cm = Z
aF:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cm))
aD:
	as = ar
	goto ao
aE:
	cm = base.F64_add(Z, cl)
	goto aF
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		au = 0
		goto aG
	}
	cn = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cn)), k)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto aH
	}
	co = aa
aI:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
aG:
	av = au
	goto ar
aH:
	co = base.F64_add(aa, cn)
	goto aI
w:
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bq
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ft
	br = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bq
	Fn1170(m, a+1968, a+1136, a+1120, -1595575382)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if fu == 1 {
		ax = a + 1968
		goto aJ
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fw
	Fn1032(m, a+4192, a+1104)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ax = a + 4192
aJ:
	l = *(*float64)(unsafe.Add(b, uint32(ax)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aL:
	if O == 1 {
		aA = l4
		goto aM
	}
	fx = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fy
	Fn1032(m, a+1888, a+1088)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	aA = a + 1888
aM:
	n = *(*float64)(unsafe.Add(b, uint32(aA)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aN
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aO:
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_s(aC | az)
	bs = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bs
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bs
	fB = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fB
	Fn1562(m, a+4208, a+1072, 88040, a+1056, 1361744, 1)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fD
	goto av
as:
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 4607182418800017408
	if bp == 0 {
		goto aC
	}
	goto w
at:
	cp = float64(1)
	goto au
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ay = 0
		goto aP
	}
	cq = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cq)), l)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto aQ
	}
	cr = ab
aR:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
aP:
	az = ay
	goto aL
aQ:
	cr = base.F64_add(ab, cq)
	goto aR
aN:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aB = 0
		goto aS
	}
	cs = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cs)), n)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto aT
	}
	ct = ac
aU:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ct))
aS:
	aC = aB
	goto aO
aT:
	ct = base.F64_add(ac, cs)
	goto aU
aw:
	if Q == 0 {
		goto f
	}
	fL = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fM
	do = Fn2518(m, a+976)
	b = m.M
	if do != 0 {
		goto b
	}
	goto f
aV:
	Fn2532(m, 42, 67560)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn2532(m, 42, 67560)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gx
	Fn2643(m, a+4208, a+512, 87784, 1362824)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bU
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = gy
	if bU != 1 {
		goto d
	}
	hX = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.F64_ne(hX, float64(13)) != 0 {
		goto d
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gA
	Fn2643(m, a+4208, a+496, 87936, 1362896)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bV
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = gB
	if base.I32_wrap_i64(bV) != 7 {
		goto aX
	}
	hY = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.I32_trunc_sat_f64_u(hY) == 0 {
		goto d
	}
aX:
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gD
	Fn2643(m, a+4208, a+480, 87936, 1362968)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bW
	Fn2643(m, a+4208, a+464, 94056, 1363040)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if dU != 7 {
		goto d
	}
	hZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(hZ) != 0 {
		goto d
	}
	if J == 0 {
		goto aV
	}
	bY = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bZ
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bZ
	Fn1170(m, a+4208, a+448, a+432, -1595575382)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = b0
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gG
	if b0 == 1 {
		aZ = a + 1968
		goto aY
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gI
	Fn1032(m, a+4192, a+416)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aZ = a + 4192
aY:
	s = *(*float64)(unsafe.Add(b, uint32(aZ)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
a0:
	U = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	dX = base.B2i32(U == 1)
	if U == 1 {
		a2 = l4
		goto a1
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gK
	Fn1032(m, a+1888, a+400)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	a2 = a + 1888
a1:
	t = *(*float64)(unsafe.Add(b, uint32(a2)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto a2
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
a3:
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_s(a4 | a1)
	b1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = b1
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b1
	gN = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gN
	Fn1562(m, a+4208, a+384, 88040, a+368, 1363112, 1)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gP
	Fn2643(m, a+2016, a+352, 87824, 1363184)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = b2
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = gQ
	switch base.I32_wrap_i64(b2) {
	case 0:
		goto a4
	default:
	case 7:
		goto a5
	}
a6:
	b3 = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = b4
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b4
	Fn1170(m, a+4208, a+336, a+320, -1595575382)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = b5
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gT
	if b5 == 1 {
		a5 = a + 1968
		goto a7
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gV
	Fn1032(m, a+4192, a+304)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	a5 = a + 4192
a7:
	u = *(*float64)(unsafe.Add(b, uint32(a5)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
a9:
	if U == 1 {
		a8 = l4
		goto ba
	}
	gW = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gX
	Fn1032(m, a+1888, a+288)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	a8 = a + 1888
ba:
	v = *(*float64)(unsafe.Add(b, uint32(a8)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bc:
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_s(ba | a7)
	b6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = b6
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b6
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g0
	Fn1562(m, a+4208, a+272, 88040, a+256, 1363256, 1)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = g2
bd:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g4
	Fn2643(m, a+4208, a+240, 4488, 1363328)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = b7
	g5 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g8
	Fn464(m, a+4208, a+224, a+208, a+192)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ha
	Fn2643(m, a+4208, a+176, 87840, 1363400)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = V
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = b9
	if base.I32_wrap_i64(V) != 7 {
		goto be
	}
	h1 = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(h1) == 0 {
		goto bf
	}
be:
	hb = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hc
	Fn2643(m, a+1952, a+160, 87808, 1363472)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = he
bg:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ca
	goto b
S:
	Fn2532(m, 42, 67560)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	hV = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(hV) != 0 {
		goto U
	}
	aE = 72
	aF = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(aF<<1)+uint32(_consts[5]))))
	G = aF * 12
	z = *(*int32)(unsafe.Add(b, uint32(G)+uint32(_consts[6])))
	du = *(*int32)(unsafe.Add(b, uint32(G)+uint32(_consts[7])))
	if uint32(du) <= uint32(z) {
		goto bh
	}
	*(*int32)(unsafe.Add(b, uint32(G)+uint32(_consts[6]))) = z + aG
	dv = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(dv+int32(uint32(z)>>4)))) = uint8(aE)
	w = z
bi:
	A = F + w
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(A)+4)) = w + 16
	*(*int32)(unsafe.Add(b, uint32(A))) = 0
	bx = 4644706551632756736
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bx
	by = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bx
	aH = a + 928
	f = *(*float64)(unsafe.Add(b, uint32(aH)))
	bz = *(*int64)(unsafe.Add(b, uint32(aH)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto k
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bj
	}
	bB = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bB) {
		goto bk
	}
	bC = bB
bl:
	D = bC
x:
	dz = 0
	dA = *(*int32)(unsafe.Add(b, _consts[3]))
	aL = dA + w
	*(*int32)(unsafe.Add(b, uint32(aL))) = 1
	if D == 0 {
		goto bm
	}
	bE = D
bn:
	*(*int64)(unsafe.Add(b, uint32(aL+dz)+16)) = bE
	*(*int32)(unsafe.Add(b, uint32(A))) = 1
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = g
	bF = 4644706551632756736
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bF
	bG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bG
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(w)
	bH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bH
	fW = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fW
	Fn798(m, a+4208, a+912, a+896, a+880, a+864)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bJ
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d
	Fn1015(m, a+1760, a+848, a+832, a+816, a+800)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fY
	Fn2530(m, a+784)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dw = Fn2534(m, aG, aE)
	b = m.M
	w = dw
	goto bi
k:
	D = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto x
bj:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto k
	}
bo:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bp:
	D = base.I64_extend_i32_u(aK) | -2212217395085312
	goto x
bk:
	bC = 9221120237041090560
	goto bl
y:
	dx = 0
	aI = Fn2512(m, dx, 4)
	b = m.M
	dy = *(*int32)(unsafe.Add(b, _consts[3]))
	H = aI + dy
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(b, uint32(H)+8)) = bD
	*(*int32)(unsafe.Add(b, uint32(H))) = base.F64_lt(f, float64(0))
	if uint64(bD) < 4294967296 {
		goto bq
	}
	aJ = 2
br:
	*(*int32)(unsafe.Add(b, uint32(H)+4)) = aJ
	aK = aI
	goto bp
bq:
	aJ = 1
	goto br
bm:
	bE = -2243003720663040
	goto bn
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aN = 0
		goto bs
	}
	cw = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cw)), o)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bt
	}
	cx = ad
bu:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
bs:
	aO = aN
	goto X
bt:
	cx = base.F64_add(ad, cw)
	goto bu
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aQ = 0
		goto bv
	}
	cy = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cy)), p)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto bw
	}
	cz = ae
bx:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
bv:
	aR = aQ
	goto aa
bw:
	cz = base.F64_add(ae, cy)
	goto bx
s:
	bQ = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bR
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ge
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bR
	Fn1170(m, a+4208, a+656, a+640, -1595575382)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bS
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gf
	if bS == 1 {
		aT = a + 1968
		goto by
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gh
	Fn1032(m, a+4192, a+624)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aT = a + 4192
by:
	q = *(*float64)(unsafe.Add(b, uint32(aT)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bA:
	if S == 1 {
		aW = l4
		goto bB
	}
	gi = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gj
	Fn1032(m, a+1888, a+608)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aW = a + 1888
bB:
	r = *(*float64)(unsafe.Add(b, uint32(aW)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bC
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bD:
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_s(aY | aV)
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bT
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bT
	gm = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gm
	Fn1562(m, a+4208, a+592, 88040, a+576, 1362752, 1)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = gp
	goto ae
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4607182418800017408
	if bP == 0 {
		goto aW
	}
	goto s
ac:
	cA = float64(1)
	goto ad
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aU = 0
		goto bE
	}
	cB = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cB)), q)
	if base.F64_lt(af, float64(0)) != 0 {
		goto bF
	}
	cC = af
bG:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cC))
bE:
	aV = aU
	goto bA
bF:
	cC = base.F64_add(af, cB)
	goto bG
bC:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aX = 0
		goto bH
	}
	cD = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cD)), r)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto bI
	}
	cE = ag
bJ:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cE))
bH:
	aY = aX
	goto bD
bI:
	cE = base.F64_add(ag, cD)
	goto bJ
d:
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hg
	Fn2643(m, a+4208, a+144, 87840, 1363544)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = h2
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = cc
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hh
	goto b
aZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		a0 = 0
		goto bK
	}
	cF = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cF)), s)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto bL
	}
	cG = ah
bM:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
bK:
	a1 = a0
	goto a0
bL:
	cG = base.F64_add(ah, cF)
	goto bM
a2:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		a3 = 0
		goto bN
	}
	cH = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cH)), t)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bO
	}
	cI = ai
bP:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cI))
bN:
	a4 = a3
	goto a3
bO:
	cI = base.F64_add(ai, cH)
	goto bP
a5:
	h0 = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(h0) == 0 {
		goto bd
	}
	goto a6
a4:
	Fn2532(m, 42, 67560)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		a6 = 0
		goto bQ
	}
	cJ = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cJ)), u)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto bR
	}
	cK = aj
bS:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
bQ:
	a7 = a6
	goto a9
bR:
	cK = base.F64_add(aj, cJ)
	goto bS
bb:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		a9 = 0
		goto bT
	}
	cL = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cL)), v)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bU
	}
	cM = ak
bV:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
bT:
	ba = a9
	goto bc
bU:
	cM = base.F64_add(ak, cL)
	goto bV
bf:
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 0
	goto bg
P:
	Fn2532(m, 42, 67560)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	h3 = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(h3) != 0 {
		goto R
	}
	cN = *(*float64)(unsafe.Add(b, uint32(l2)))
	cd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bb = base.I32_wrap_i64(cd)
	I = a + 2128
bW:
	ce = *(*int64)(unsafe.Add(b, uint32(I)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ce
	hi = *(*int64)(unsafe.Add(b, uint32(I)))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = hi
	if base.I32_wrap_i64(ce) != 7 {
		goto bX
	}
	h4 = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.I32_trunc_sat_f64_u(h4) == 0 {
		goto g
	}
bX:
	cO = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if cf != 1 {
		goto bY
	}
	if cd != 1 {
		goto e
	}
	if base.F64_ne(cO, cN) != 0 {
		goto e
	}
z:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 0
	goto g
bZ:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hu
	Fn2643(m, a+4208, a+80, 4488, 1363760)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = hw
	ei = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	if ei == 0 {
		goto b0
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = hA
	Fn1562(m, a+4208, a+64, 4488, a+48, 1363832, 1)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = hE
	goto g
e:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ho
	Fn2643(m, a+4208, a+96, 87808, 1363688)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = W
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cg
	if base.I32_wrap_i64(W) != 7 {
		goto A
	}
	h5 = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	if base.I32_trunc_sat_f64_u(h5) != 0 {
		goto A
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hq
	Fn2643(m, a+4208, a+32, 4488, 1363904)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = hs
	I = a + 2112
	goto bW
bY:
	bc = base.I32_wrap_i64(cf)
	if bc&-129 != 67 {
		goto b1
	}
	if bb&-129 == 67 {
		goto b2
	}
b1:
	if bc != bb {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cO) == base.I32_trunc_sat_f64_u(cN) {
		goto z
	}
	goto e
b2:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hm
	ee = Fn2625(m, a+128, a+112)
	b = m.M
	if ee == 0 {
		goto e
	}
	goto z
A:
	goto bZ
b0:
	Fn2532(m, 42, 67560)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var eK, b, eL, eM, aP, c, s, eN, t, ad, eO, aQ, aR, aS, eP, eQ int32
	var aT, g, eR, u, ae, eS, aU, aV, aW, aX, eT, aY, eU, aZ, a0, eV int32
	var eW, eX, a1, a2, h, eY, v, af, eZ, a3, a4, a5, e0, e1, a6, e2 int32
	var a7, a8, e3, e4, e5, a9, d, e6, w, ag, e7, ba, bb, bc, e8, e9 int32
	var bd, fa, be, bf, fb, fc, fd, fe, x, ah, ff, bg, bh, bi, fg, fh int32
	var bj, fi, bk, bl, fj, fk, fl, fm, y, ai, fn, bm, bn, bo, fo, fp int32
	var bp, i, fq, z, aj, fr, bq, br, bs, fs, ft, bt, fu, bu, bv, fv int32
	var fw, fx, fy, A, ak, fz, bw, bx, by, fA, fB, bz, fC, bA, bB, fD int32
	var fE, fF, fG, B, al, fH, bC, bD, bE, fI, fJ, bF, fK, bG, bH, fL int32
	var fM, fN, fO, C, am, fP, bI, bJ, bK, fQ, fR, bL, fS, bM, bN, fT int32
	var fU, fV, fW, D, an, fX, bO, bP, bQ, bR, fY, bS, fZ, bT, bU, f0 int32
	var f1, f2, bV, E, f3, F, ao, f4, bW, bX, bY, f5, f6, f7, f8, G int32
	var ap, f9, bZ, b0, b1, b2, ga, b3, gb, b4, b5, gc, gd, ge, b6, H int32
	var gf, I, aq, gg, b7, b8, b9, gh, gi, gj, J, ar, gk, ca, cb, cc int32
	var cd, gl, ce, gm, cf, cg, gn, gp, gq, gr, K, as, gs, ch, ci, cj int32
	var ck, gt, cl, gu, cm, cn, gv, gw, gx, gy, L, at, gz, co, cp, cq int32
	var cr, gA, cs, gB, ct, cu, gC, gD, gE, gF, N, au, gG, cv, cw, cx int32
	var cy, gH, cz, gI, cA, cB, gJ, gK, gL, gM, O, av, gN, cC, cD, cE int32
	var cF, gO, cG, gP, cH, cI, gQ, gR, gS, gT, P, aw, gU, cJ, cK, cL int32
	var cM, gV, cN, gW, cO, cP, gX, gY, gZ, g0, Q, ax, g1, cQ, cR, cS int32
	var cT, g2, cU, g3, cV, cW, g4, g5, g6, g7, g8, R, ay, g9, cX, cY int32
	var cZ, c0, ha, c1, hb, c2, c3, hc, hd, he, hf, hg, S, az, hh, c4 int32
	var c5, c6, c7, hi, c8, hj, c9, da, hk, hl, hm, db, j, hn, T, aA int32
	var ho, dc, dd, de, df, hp, dg, hq, dh, di, hr, hs, ht, dj, k, hu int32
	var U, aB, hv, dk, dl, dm, dn, hw, do, hx, dp, dq, hy, hz, hA, dr int32
	var l, hB, V, aC, hC, ds, dt, du, dv, hD, dw, hE, dx, dy, hF, hG int32
	var hH, dz, n, hI, W, aD, hJ, dA, dB, dC, dD, hK, dE, hL, dF, dG int32
	var hM, hN, hO, dH, o, hP, X, aE, hQ, dI, dJ, dK, hR, hS, dL, hT int32
	var dM, dN, hU, hV, hW, dO, Y, hX, Z, aF, hY, dP, dQ, dR, hZ, h0 int32
	var dS, p, h1, aa, aG, h2, dT, dU, dV, dW, h3, dX, h4, dY, dZ, h5 int32
	var h6, h7, d0, q, h8, ab, aH, h9, d1, d2, d3, ia, ib, d4, ic, d5 int32
	var d6, id, ie, ig, ih, ii, ac, aI, ij, d7, d8, d9, ea, ik, eb, il int32
	var ec, ed, im, in, io, ip, iq int32
	var ee, e, ir, is, it, iu, iv, iw, ef, ix, iy, iz, iA, iB, iC, eg int64
	var iD, iE, iF, iG, iH, iI, iJ, eh, iK, iL, iM, iN, iO, iP, iQ, iR int64
	var iS, iT, iU, iV, iW, iX, iY, iZ, ei, i0, i1, i2, i3, i4, i5, i6 int64
	var i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, aJ, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, ej int64
	var ek, aK, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, aL, jM, jN int64
	var jO, jP, jQ, jR, jS, el, jT, jU, jV, jW, jX, jY, em, jZ, j0, j1 int64
	var j2, j3, j4, en, j5, j6, j7, j8, j9, ka, eo, kb, kc, kd, ke, kf int64
	var kg, ep, kh, ki, kj, kk, kl, km, eq, kn, ko, kp, kq, kr, ks, er int64
	var es, aM, kt, ku, kv, kw, kx, ky, et, eu, aN, kz, kA, kB, kC, kD int64
	var kE, kF, ev, kG, kH, kI, kJ, kK, kL, kM, ew, kN, kO, kP, kQ, kR int64
	var kS, kT, ex, kU, kV, kW, kX, kY, kZ, k0, ey, k1, k2, k3, k4, k5 int64
	var k6, ez, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, eA int64
	var lk, ll, lm, ln, lo, lp, eB, lq, lr, ls, lt, lu, lv, lw, eC, eD int64
	var r, eE, aO, lx, ly, lz, lA, lB, lC, lD, lE, eF int64
	var lF, lG, lH, f, lI, lJ, lK, eG, lL, lM, lN, lO, lP, lQ, lR, lS float64
	var eH, eI, lT, lU, lV, lW, lX, lY, lZ, ma, mb, mc, md, me, mf, eJ float64
	eK = m.G0
	b = eK - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eL-(b+1232)) < 131073 {
		goto C
	}
	Fn935(m, b+1232)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
C:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ee
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 4607182418800017408
	aP = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	lF = *(*float64)(unsafe.Add(a, uint32(l3)))
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ir == 7 {
		goto ak
	}
	s = aP
al:
	if s == 0 {
		t = aP
		goto am
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = eN
am:
	if t == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[13])))
	if int32(uint32(ad)>>16) != t {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aQ = c + eO
	aR = ad & 65535
	aS = aR << 3
	*(*int64)(unsafe.Add(a, uint32(aQ+aS+ad&65528)+8)) = 4607182418800017408
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))) = uint8(eP)
an:
	aT = 0
	lG = *(*float64)(unsafe.Add(a, uint32(l3)))
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iw == 7 {
		goto ao
	}
	g = aT
ap:
	if g == 0 {
		u = aT
		goto aq
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	u = eR
aq:
	if u == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[14])))
	if int32(uint32(ae)>>16) != u {
		goto E
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aU = c + eS
	aV = ae & 65535
	aW = 3
	aX = aV << (uint(aW) % 32)
	lH = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(aU+aX+ae&65528)+8)) = lH
	*(*uint8)(unsafe.Add(a, uint32(aU+aV+aX&524224))) = uint8(ef)
	if uint32(base.I32_wrap_i64(ef)) < uint32(aW) {
		goto b
	}
	eT = 0
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	if aY == eT {
		goto b
	}
	if uint32(g) < uint32(aY) {
		goto ar
	}
	eU = *(*int32)(unsafe.Add(a, _consts[16]))
	aZ = int32(uint32(g) >> 5)
	a0 = eU + aZ&134217472 + aZ&224
	ix = *(*int64)(unsafe.Add(a, uint32(a0)))
	iy = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if ix&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(iy^-1) == 0 {
		goto b
	}
ar:
	eV = *(*int32)(unsafe.Add(a, _consts[17]))
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(eV+int32(uint32(g)>>9)))) = uint8(eW)
b:
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	eg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eg
	a1 = 0
	a2 = base.I32_trunc_sat_f64_u(f)
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iD == eg {
		goto as
	}
	h = a1
at:
	if h == 0 {
		v = a1
		goto au
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	v = eY
au:
	if v == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[18])))
	if int32(uint32(af)>>16) != v {
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	a3 = c + eZ
	a4 = af & 65535
	a5 = a4 << 3
	*(*int64)(unsafe.Add(a, uint32(a3+a5+af&65528)+8)) = 0
	e0 = 7
	*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))) = uint8(e0)
	e1 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if a6 == e1 {
		goto t
	}
	if uint32(h) < uint32(a6) {
		goto av
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[16]))
	a7 = int32(uint32(h) >> 5)
	a8 = e2 + a7&134217472 + a7&224
	iE = *(*int64)(unsafe.Add(a, uint32(a8)))
	iF = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	if iE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(iF^-1) == 0 {
		goto t
	}
av:
	e3 = *(*int32)(unsafe.Add(a, _consts[17]))
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(h)>>9)))) = uint8(e4)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	eh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eh
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	a9 = 0
	if e == eh {
		goto aw
	}
	d = a9
ax:
	if d == 0 {
		w = a9
		goto ay
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = e6
ay:
	if w == 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[19])))
	if int32(uint32(ag)>>16) != w {
		goto G
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ba = c + e7
	bb = ag & 65535
	bc = bb << 3
	*(*int64)(unsafe.Add(a, uint32(ba+bc+ag&65528)+8)) = 0
	e8 = 7
	*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))) = uint8(e8)
	e9 = 0
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	if bd == e9 {
		goto u
	}
	if uint32(d) < uint32(bd) {
		goto az
	}
	fa = *(*int32)(unsafe.Add(a, _consts[16]))
	be = int32(uint32(d) >> 5)
	bf = fa + be&134217472 + be&224
	iK = *(*int64)(unsafe.Add(a, uint32(bf)))
	iL = *(*int64)(unsafe.Add(a, uint32(bf)+16))
	if iK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(iL^-1) == 0 {
		goto u
	}
az:
	fb = *(*int32)(unsafe.Add(a, _consts[17]))
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(fb+int32(uint32(d)>>9)))) = uint8(fc)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	if d != 0 {
		goto aA
	}
	x = 0
aB:
	if x == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[20])))
	if int32(uint32(ah)>>16) != x {
		goto H
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bg = c + ff
	bh = ah & 65535
	bi = bh << 3
	*(*int64)(unsafe.Add(a, uint32(bg+bi+ah&65528)+8)) = 0
	fg = 7
	*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))) = uint8(fg)
	fh = 0
	bj = *(*int32)(unsafe.Add(a, _consts[15]))
	if bj == fh {
		goto v
	}
	if uint32(d) < uint32(bj) {
		goto aC
	}
	fi = *(*int32)(unsafe.Add(a, _consts[16]))
	bk = int32(uint32(d) >> 5)
	bl = fi + bk&134217472 + bk&224
	iQ = *(*int64)(unsafe.Add(a, uint32(bl)))
	iR = *(*int64)(unsafe.Add(a, uint32(bl)+16))
	if iQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(iR^-1) == 0 {
		goto v
	}
aC:
	fj = *(*int32)(unsafe.Add(a, _consts[17]))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(fj+int32(uint32(d)>>9)))) = uint8(fk)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = -4616189618054758400
	if d != 0 {
		goto aD
	}
	y = 0
aE:
	if y == 0 {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[21])))
	if int32(uint32(ai)>>16) != y {
		goto I
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bm = c + fn
	bn = ai & 65535
	bo = bn << 3
	*(*int64)(unsafe.Add(a, uint32(bm+bo+ai&65528)+8)) = -4616189618054758400
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))) = uint8(fo)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	ei = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ei
	bp = 0
	lI = *(*float64)(unsafe.Add(a, uint32(l3)))
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i0 == ei {
		goto aG
	}
	i = bp
aH:
	if i == 0 {
		z = bp
		goto aI
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	z = fq
aI:
	if z == 0 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[22])))
	if int32(uint32(aj)>>16) != z {
		goto J
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	bq = c + fr
	br = aj & 65535
	bs = br << 3
	*(*int64)(unsafe.Add(a, uint32(bq+bs+aj&65528)+8)) = 0
	fs = 7
	*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))) = uint8(fs)
	ft = 0
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	if bt == ft {
		goto w
	}
	if uint32(i) < uint32(bt) {
		goto aJ
	}
	fu = *(*int32)(unsafe.Add(a, _consts[16]))
	bu = int32(uint32(i) >> 5)
	bv = fu + bu&134217472 + bu&224
	i1 = *(*int64)(unsafe.Add(a, uint32(bv)))
	i2 = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	if i1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(i2^-1) == 0 {
		goto w
	}
aJ:
	fv = *(*int32)(unsafe.Add(a, _consts[17]))
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(i)>>9)))) = uint8(fw)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	if d != 0 {
		goto aK
	}
	A = 0
aL:
	if A == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[23])))
	if int32(uint32(ak)>>16) != A {
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bw = c + fz
	bx = ak & 65535
	by = bx << 3
	*(*int64)(unsafe.Add(a, uint32(bw+by+ak&65528)+8)) = 0
	fA = 7
	*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))) = uint8(fA)
	fB = 0
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	if bz == fB {
		goto x
	}
	if uint32(d) < uint32(bz) {
		goto aM
	}
	fC = *(*int32)(unsafe.Add(a, _consts[16]))
	bA = int32(uint32(d) >> 5)
	bB = fC + bA&134217472 + bA&224
	i7 = *(*int64)(unsafe.Add(a, uint32(bB)))
	i8 = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	if i7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(i8^-1) == 0 {
		goto x
	}
aM:
	fD = *(*int32)(unsafe.Add(a, _consts[17]))
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(d)>>9)))) = uint8(fE)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	if d != 0 {
		goto aN
	}
	B = 0
aO:
	if B == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[24])))
	if int32(uint32(al)>>16) != B {
		goto L
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bC = c + fH
	bD = al & 65535
	bE = bD << 3
	*(*int64)(unsafe.Add(a, uint32(bC+bE+al&65528)+8)) = 0
	fI = 7
	*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))) = uint8(fI)
	fJ = 0
	bF = *(*int32)(unsafe.Add(a, _consts[15]))
	if bF == fJ {
		goto y
	}
	if uint32(d) < uint32(bF) {
		goto aP
	}
	fK = *(*int32)(unsafe.Add(a, _consts[16]))
	bG = int32(uint32(d) >> 5)
	bH = fK + bG&134217472 + bG&224
	jd = *(*int64)(unsafe.Add(a, uint32(bH)))
	je = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	if jd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(je^-1) == 0 {
		goto y
	}
aP:
	fL = *(*int32)(unsafe.Add(a, _consts[17]))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(fL+int32(uint32(d)>>9)))) = uint8(fM)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	if d != 0 {
		goto aQ
	}
	C = 0
aR:
	if C == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[25])))
	if int32(uint32(am)>>16) != C {
		goto M
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bI = c + fP
	bJ = am & 65535
	bK = bJ << 3
	*(*int64)(unsafe.Add(a, uint32(bI+bK+am&65528)+8)) = 0
	fQ = 7
	*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))) = uint8(fQ)
	fR = 0
	bL = *(*int32)(unsafe.Add(a, _consts[15]))
	if bL == fR {
		goto z
	}
	if uint32(d) < uint32(bL) {
		goto aS
	}
	fS = *(*int32)(unsafe.Add(a, _consts[16]))
	bM = int32(uint32(d) >> 5)
	bN = fS + bM&134217472 + bM&224
	jj = *(*int64)(unsafe.Add(a, uint32(bN)))
	jk = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	if jj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(jk^-1) == 0 {
		goto z
	}
aS:
	fT = *(*int32)(unsafe.Add(a, _consts[17]))
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(fT+int32(uint32(d)>>9)))) = uint8(fU)
z:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aJ
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	if d != 0 {
		goto aT
	}
	D = 0
aU:
	if D == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[26])))
	if int32(uint32(an)>>16) != D {
		goto N
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bO = c + fX
	bP = an & 65535
	bQ = 3
	bR = bP << (uint(bQ) % 32)
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(bO+bR+an&65528)+8)) = lJ
	*(*uint8)(unsafe.Add(a, uint32(bO+bP+bR&524224))) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < uint32(bQ) {
		goto c
	}
	fY = 0
	bS = *(*int32)(unsafe.Add(a, _consts[15]))
	if bS == fY {
		goto c
	}
	if uint32(d) < uint32(bS) {
		goto aV
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[16]))
	bT = int32(uint32(d) >> 5)
	bU = fZ + bT&134217472 + bT&224
	jq = *(*int64)(unsafe.Add(a, uint32(bU)))
	jr = *(*int64)(unsafe.Add(a, uint32(bU)+16))
	if jq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(jr^-1) == 0 {
		goto c
	}
aV:
	f0 = *(*int32)(unsafe.Add(a, _consts[17]))
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f0+int32(uint32(d)>>9)))) = uint8(f1)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	bV = 0
	lK = *(*float64)(unsafe.Add(a, uint32(l3)))
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jw == 7 {
		goto aW
	}
	E = bV
aX:
	if E == 0 {
		F = bV
		goto aY
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = f3
aY:
	if F == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[27])))
	if int32(uint32(ao)>>16) != F {
		goto O
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bW = c + f4
	bX = ao & 65535
	bY = bX << 3
	*(*int64)(unsafe.Add(a, uint32(bW+bY+ao&65528)+8)) = 0
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))) = uint8(f5)
aZ:
	ej = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ej
	ek = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ek
	Fn462(m, b+3312, b+720)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = eG
	if d != 0 {
		goto a0
	}
	G = 0
a1:
	if G == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[28])))
	if int32(uint32(ap)>>16) != G {
		goto P
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bZ = c + f9
	b0 = ap & 65535
	b1 = 3
	b2 = b0 << (uint(b1) % 32)
	*(*float64)(unsafe.Add(a, uint32(bZ+b2+ap&65528)+8)) = eG
	*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b2&524224))) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < uint32(b1) {
		goto d
	}
	ga = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b3 == ga {
		goto d
	}
	if uint32(d) < uint32(b3) {
		goto a2
	}
	gb = *(*int32)(unsafe.Add(a, _consts[16]))
	b4 = int32(uint32(d) >> 5)
	b5 = gb + b4&134217472 + b4&224
	jB = *(*int64)(unsafe.Add(a, uint32(b5)))
	jC = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	if jB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(jC^-1) == 0 {
		goto d
	}
a2:
	gc = *(*int32)(unsafe.Add(a, _consts[17]))
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(gc+int32(uint32(d)>>9)))) = uint8(gd)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	b6 = 0
	lL = *(*float64)(unsafe.Add(a, uint32(l3)))
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jH == 7 {
		goto a3
	}
	H = b6
a4:
	if H == 0 {
		I = b6
		goto a5
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = gf
a5:
	if I == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[29])))
	if int32(uint32(aq)>>16) != I {
		goto Q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	b7 = c + gg
	b8 = aq & 65535
	b9 = b8 << 3
	*(*int64)(unsafe.Add(a, uint32(b7+b9+aq&65528)+8)) = 0
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))) = uint8(gh)
a6:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	if d != 0 {
		goto a7
	}
	J = 0
a8:
	if J == 0 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[30])))
	if int32(uint32(ar)>>16) != J {
		goto R
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ca = c + gk
	cb = ar & 65535
	cc = 3
	cd = cb << (uint(cc) % 32)
	lM = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(ca+cd+ar&65528)+8)) = lM
	*(*uint8)(unsafe.Add(a, uint32(ca+cb+cd&524224))) = uint8(aL)
	if uint32(base.I32_wrap_i64(aL)) < uint32(cc) {
		goto e
	}
	gl = 0
	ce = *(*int32)(unsafe.Add(a, _consts[15]))
	if ce == gl {
		goto e
	}
	if uint32(d) < uint32(ce) {
		goto a9
	}
	gm = *(*int32)(unsafe.Add(a, _consts[16]))
	cf = int32(uint32(d) >> 5)
	cg = gm + cf&134217472 + cf&224
	jN = *(*int64)(unsafe.Add(a, uint32(cg)))
	jO = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	if jN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(jO^-1) == 0 {
		goto e
	}
a9:
	gn = *(*int32)(unsafe.Add(a, _consts[17]))
	gp = 1
	*(*uint8)(unsafe.Add(a, uint32(gn+int32(uint32(d)>>9)))) = uint8(gp)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	if d != 0 {
		goto ba
	}
	K = 0
bb:
	if K == 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[31])))
	if int32(uint32(as)>>16) != K {
		goto S
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	gs = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ch = c + gs
	ci = as & 65535
	cj = 3
	ck = ci << (uint(cj) % 32)
	lN = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(ch+ck+as&65528)+8)) = lN
	*(*uint8)(unsafe.Add(a, uint32(ch+ci+ck&524224))) = uint8(el)
	if uint32(base.I32_wrap_i64(el)) < uint32(cj) {
		goto f
	}
	gt = 0
	cl = *(*int32)(unsafe.Add(a, _consts[15]))
	if cl == gt {
		goto f
	}
	if uint32(d) < uint32(cl) {
		goto bc
	}
	gu = *(*int32)(unsafe.Add(a, _consts[16]))
	cm = int32(uint32(d) >> 5)
	cn = gu + cm&134217472 + cm&224
	jT = *(*int64)(unsafe.Add(a, uint32(cn)))
	jU = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	if jT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(jU^-1) == 0 {
		goto f
	}
bc:
	gv = *(*int32)(unsafe.Add(a, _consts[17]))
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(d)>>9)))) = uint8(gw)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	if d != 0 {
		goto bd
	}
	L = 0
be:
	if L == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[32])))
	if int32(uint32(at)>>16) != L {
		goto T
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	gz = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	co = c + gz
	cp = at & 65535
	cq = 3
	cr = cp << (uint(cq) % 32)
	lO = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(co+cr+at&65528)+8)) = lO
	*(*uint8)(unsafe.Add(a, uint32(co+cp+cr&524224))) = uint8(em)
	if uint32(base.I32_wrap_i64(em)) < uint32(cq) {
		goto g
	}
	gA = 0
	cs = *(*int32)(unsafe.Add(a, _consts[15]))
	if cs == gA {
		goto g
	}
	if uint32(d) < uint32(cs) {
		goto bf
	}
	gB = *(*int32)(unsafe.Add(a, _consts[16]))
	ct = int32(uint32(d) >> 5)
	cu = gB + ct&134217472 + ct&224
	jZ = *(*int64)(unsafe.Add(a, uint32(cu)))
	j0 = *(*int64)(unsafe.Add(a, uint32(cu)+16))
	if jZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(j0^-1) == 0 {
		goto g
	}
bf:
	gC = *(*int32)(unsafe.Add(a, _consts[17]))
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(d)>>9)))) = uint8(gD)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	if d != 0 {
		goto bg
	}
	N = 0
bh:
	if N == 0 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[33])))
	if int32(uint32(au)>>16) != N {
		goto U
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	gG = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cv = c + gG
	cw = au & 65535
	cx = 3
	cy = cw << (uint(cx) % 32)
	lP = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cv+cy+au&65528)+8)) = lP
	*(*uint8)(unsafe.Add(a, uint32(cv+cw+cy&524224))) = uint8(en)
	if uint32(base.I32_wrap_i64(en)) < uint32(cx) {
		goto h
	}
	gH = 0
	cz = *(*int32)(unsafe.Add(a, _consts[15]))
	if cz == gH {
		goto h
	}
	if uint32(d) < uint32(cz) {
		goto bi
	}
	gI = *(*int32)(unsafe.Add(a, _consts[16]))
	cA = int32(uint32(d) >> 5)
	cB = gI + cA&134217472 + cA&224
	j5 = *(*int64)(unsafe.Add(a, uint32(cB)))
	j6 = *(*int64)(unsafe.Add(a, uint32(cB)+16))
	if j5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(j6^-1) == 0 {
		goto h
	}
bi:
	gJ = *(*int32)(unsafe.Add(a, _consts[17]))
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(gJ+int32(uint32(d)>>9)))) = uint8(gK)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	if d != 0 {
		goto bj
	}
	O = 0
bk:
	if O == 0 {
		goto V
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[34])))
	if int32(uint32(av)>>16) != O {
		goto V
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	gN = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cC = c + gN
	cD = av & 65535
	cE = 3
	cF = cD << (uint(cE) % 32)
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cC+cF+av&65528)+8)) = lQ
	*(*uint8)(unsafe.Add(a, uint32(cC+cD+cF&524224))) = uint8(eo)
	if uint32(base.I32_wrap_i64(eo)) < uint32(cE) {
		goto i
	}
	gO = 0
	cG = *(*int32)(unsafe.Add(a, _consts[15]))
	if cG == gO {
		goto i
	}
	if uint32(d) < uint32(cG) {
		goto bl
	}
	gP = *(*int32)(unsafe.Add(a, _consts[16]))
	cH = int32(uint32(d) >> 5)
	cI = gP + cH&134217472 + cH&224
	kb = *(*int64)(unsafe.Add(a, uint32(cI)))
	kc = *(*int64)(unsafe.Add(a, uint32(cI)+16))
	if kb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(kc^-1) == 0 {
		goto i
	}
bl:
	gQ = *(*int32)(unsafe.Add(a, _consts[17]))
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(d)>>9)))) = uint8(gR)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	if d != 0 {
		goto bm
	}
	P = 0
bn:
	if P == 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[35])))
	if int32(uint32(aw)>>16) != P {
		goto W
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	gU = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cJ = c + gU
	cK = aw & 65535
	cL = 3
	cM = cK << (uint(cL) % 32)
	lR = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cJ+cM+aw&65528)+8)) = lR
	*(*uint8)(unsafe.Add(a, uint32(cJ+cK+cM&524224))) = uint8(ep)
	if uint32(base.I32_wrap_i64(ep)) < uint32(cL) {
		goto j
	}
	gV = 0
	cN = *(*int32)(unsafe.Add(a, _consts[15]))
	if cN == gV {
		goto j
	}
	if uint32(d) < uint32(cN) {
		goto bo
	}
	gW = *(*int32)(unsafe.Add(a, _consts[16]))
	cO = int32(uint32(d) >> 5)
	cP = gW + cO&134217472 + cO&224
	kh = *(*int64)(unsafe.Add(a, uint32(cP)))
	ki = *(*int64)(unsafe.Add(a, uint32(cP)+16))
	if kh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ki^-1) == 0 {
		goto j
	}
bo:
	gX = *(*int32)(unsafe.Add(a, _consts[17]))
	gY = 1
	*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(d)>>9)))) = uint8(gY)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = f
	if d != 0 {
		goto bp
	}
	Q = 0
bq:
	if Q == 0 {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[36])))
	if int32(uint32(ax)>>16) != Q {
		goto X
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	g1 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cQ = c + g1
	cR = ax & 65535
	cS = 3
	cT = cR << (uint(cS) % 32)
	lS = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cQ+cT+ax&65528)+8)) = lS
	*(*uint8)(unsafe.Add(a, uint32(cQ+cR+cT&524224))) = uint8(eq)
	if uint32(base.I32_wrap_i64(eq)) < uint32(cS) {
		goto k
	}
	g2 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[15]))
	if cU == g2 {
		goto k
	}
	if uint32(d) < uint32(cU) {
		goto br
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[16]))
	cV = int32(uint32(d) >> 5)
	cW = g3 + cV&134217472 + cV&224
	kn = *(*int64)(unsafe.Add(a, uint32(cW)))
	ko = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if kn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ko^-1) == 0 {
		goto k
	}
br:
	g4 = *(*int32)(unsafe.Add(a, _consts[17]))
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(g4+int32(uint32(d)>>9)))) = uint8(g5)
k:
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = er
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = es
	Fn462(m, b+3312, b+416)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = eH
	if d != 0 {
		goto bs
	}
	R = 0
bt:
	if R == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[37])))
	if int32(uint32(ay)>>16) != R {
		goto Y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cX = c + g9
	cY = ay & 65535
	cZ = 3
	c0 = cY << (uint(cZ) % 32)
	*(*float64)(unsafe.Add(a, uint32(cX+c0+ay&65528)+8)) = eH
	*(*uint8)(unsafe.Add(a, uint32(cX+cY+c0&524224))) = uint8(aM)
	if uint32(base.I32_wrap_i64(aM)) < uint32(cZ) {
		goto l
	}
	ha = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c1 == ha {
		goto l
	}
	if uint32(d) < uint32(c1) {
		goto bu
	}
	hb = *(*int32)(unsafe.Add(a, _consts[16]))
	c2 = int32(uint32(d) >> 5)
	c3 = hb + c2&134217472 + c2&224
	kt = *(*int64)(unsafe.Add(a, uint32(c3)))
	ku = *(*int64)(unsafe.Add(a, uint32(c3)+16))
	if kt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ku^-1) == 0 {
		goto l
	}
bu:
	hc = *(*int32)(unsafe.Add(a, _consts[17]))
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(hc+int32(uint32(d)>>9)))) = uint8(hd)
l:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = et
	eu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	Fn462(m, b+3312, b+368)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = eI
	if d != 0 {
		goto bv
	}
	S = 0
bw:
	if S == 0 {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[38])))
	if int32(uint32(az)>>16) != S {
		goto Z
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	c4 = c + hh
	c5 = az & 65535
	c6 = 3
	c7 = c5 << (uint(c6) % 32)
	*(*float64)(unsafe.Add(a, uint32(c4+c7+az&65528)+8)) = eI
	*(*uint8)(unsafe.Add(a, uint32(c4+c5+c7&524224))) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < uint32(c6) {
		goto m
	}
	hi = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c8 == hi {
		goto m
	}
	if uint32(d) < uint32(c8) {
		goto bx
	}
	hj = *(*int32)(unsafe.Add(a, _consts[16]))
	c9 = int32(uint32(d) >> 5)
	da = hj + c9&134217472 + c9&224
	kz = *(*int64)(unsafe.Add(a, uint32(da)))
	kA = *(*int64)(unsafe.Add(a, uint32(da)+16))
	if kz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(kA^-1) == 0 {
		goto m
	}
bx:
	hk = *(*int32)(unsafe.Add(a, _consts[17]))
	hl = 1
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(d)>>9)))) = uint8(hl)
m:
	db = 0
	lT = *(*float64)(unsafe.Add(a, uint32(l3)))
	kF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kF == 7 {
		goto by
	}
	j = db
bz:
	if j == 0 {
		T = db
		goto bA
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	T = hn
bA:
	if T == 0 {
		goto aa
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[39])))
	if int32(uint32(aA)>>16) != T {
		goto aa
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	dc = c + ho
	dd = aA & 65535
	de = 3
	df = dd << (uint(de) % 32)
	lU = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(dc+df+aA&65528)+8)) = lU
	*(*uint8)(unsafe.Add(a, uint32(dc+dd+df&524224))) = uint8(ev)
	if uint32(base.I32_wrap_i64(ev)) < uint32(de) {
		goto n
	}
	hp = 0
	dg = *(*int32)(unsafe.Add(a, _consts[15]))
	if dg == hp {
		goto n
	}
	if uint32(j) < uint32(dg) {
		goto bB
	}
	hq = *(*int32)(unsafe.Add(a, _consts[16]))
	dh = int32(uint32(j) >> 5)
	di = hq + dh&134217472 + dh&224
	kG = *(*int64)(unsafe.Add(a, uint32(di)))
	kH = *(*int64)(unsafe.Add(a, uint32(di)+16))
	if kG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(kH^-1) == 0 {
		goto n
	}
bB:
	hr = *(*int32)(unsafe.Add(a, _consts[17]))
	hs = 1
	*(*uint8)(unsafe.Add(a, uint32(hr+int32(uint32(j)>>9)))) = uint8(hs)
n:
	dj = 0
	lV = *(*float64)(unsafe.Add(a, uint32(l3)))
	kM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kM == 7 {
		goto bC
	}
	k = dj
bD:
	if k == 0 {
		U = dj
		goto bE
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	U = hu
bE:
	if U == 0 {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[40])))
	if int32(uint32(aB)>>16) != U {
		goto ab
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	dk = c + hv
	dl = aB & 65535
	dm = 3
	dn = dl << (uint(dm) % 32)
	lW = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(dk+dn+aB&65528)+8)) = lW
	*(*uint8)(unsafe.Add(a, uint32(dk+dl+dn&524224))) = uint8(ew)
	if uint32(base.I32_wrap_i64(ew)) < uint32(dm) {
		goto o
	}
	hw = 0
	do = *(*int32)(unsafe.Add(a, _consts[15]))
	if do == hw {
		goto o
	}
	if uint32(k) < uint32(do) {
		goto bF
	}
	hx = *(*int32)(unsafe.Add(a, _consts[16]))
	dp = int32(uint32(k) >> 5)
	dq = hx + dp&134217472 + dp&224
	kN = *(*int64)(unsafe.Add(a, uint32(dq)))
	kO = *(*int64)(unsafe.Add(a, uint32(dq)+16))
	if kN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(kO^-1) == 0 {
		goto o
	}
bF:
	hy = *(*int32)(unsafe.Add(a, _consts[17]))
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(hy+int32(uint32(k)>>9)))) = uint8(hz)
o:
	dr = 0
	lX = *(*float64)(unsafe.Add(a, uint32(l3)))
	kT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kT == 7 {
		goto bG
	}
	l = dr
bH:
	if l == 0 {
		V = dr
		goto bI
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	V = hB
bI:
	if V == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[41])))
	if int32(uint32(aC)>>16) != V {
		goto ac
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ds = c + hC
	dt = aC & 65535
	du = 3
	dv = dt << (uint(du) % 32)
	lY = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(ds+dv+aC&65528)+8)) = lY
	*(*uint8)(unsafe.Add(a, uint32(ds+dt+dv&524224))) = uint8(ex)
	if uint32(base.I32_wrap_i64(ex)) < uint32(du) {
		goto p
	}
	hD = 0
	dw = *(*int32)(unsafe.Add(a, _consts[15]))
	if dw == hD {
		goto p
	}
	if uint32(l) < uint32(dw) {
		goto bJ
	}
	hE = *(*int32)(unsafe.Add(a, _consts[16]))
	dx = int32(uint32(l) >> 5)
	dy = hE + dx&134217472 + dx&224
	kU = *(*int64)(unsafe.Add(a, uint32(dy)))
	kV = *(*int64)(unsafe.Add(a, uint32(dy)+16))
	if kU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(kV^-1) == 0 {
		goto p
	}
bJ:
	hF = *(*int32)(unsafe.Add(a, _consts[17]))
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(l)>>9)))) = uint8(hG)
p:
	dz = 0
	lZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k0 == 7 {
		goto bK
	}
	n = dz
bL:
	if n == 0 {
		W = dz
		goto bM
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	W = hI
bM:
	if W == 0 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[42])))
	if int32(uint32(aD)>>16) != W {
		goto ad
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	dA = c + hJ
	dB = aD & 65535
	dC = 3
	dD = dB << (uint(dC) % 32)
	ma = *(*float64)(unsafe.Add(a, uint32(l10)))
	*(*float64)(unsafe.Add(a, uint32(dA+dD+aD&65528)+8)) = ma
	*(*uint8)(unsafe.Add(a, uint32(dA+dB+dD&524224))) = uint8(ey)
	if uint32(base.I32_wrap_i64(ey)) < uint32(dC) {
		goto q
	}
	hK = 0
	dE = *(*int32)(unsafe.Add(a, _consts[15]))
	if dE == hK {
		goto q
	}
	if uint32(n) < uint32(dE) {
		goto bN
	}
	hL = *(*int32)(unsafe.Add(a, _consts[16]))
	dF = int32(uint32(n) >> 5)
	dG = hL + dF&134217472 + dF&224
	k1 = *(*int64)(unsafe.Add(a, uint32(dG)))
	k2 = *(*int64)(unsafe.Add(a, uint32(dG)+16))
	if k1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(k2^-1) == 0 {
		goto q
	}
bN:
	hM = *(*int32)(unsafe.Add(a, _consts[17]))
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(n)>>9)))) = uint8(hN)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	ez = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ez
	dH = 0
	mb = *(*float64)(unsafe.Add(a, uint32(l3)))
	k7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k7 == ez {
		goto bO
	}
	o = dH
bP:
	if o == 0 {
		X = dH
		goto bQ
	}
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	X = hP
bQ:
	if X == 0 {
		goto ae
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[43])))
	if int32(uint32(aE)>>16) != X {
		goto ae
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	dI = c + hQ
	dJ = aE & 65535
	dK = dJ << 3
	*(*int64)(unsafe.Add(a, uint32(dI+dK+aE&65528)+8)) = 0
	hR = 7
	*(*uint8)(unsafe.Add(a, uint32(dI+dJ+dK&524224))) = uint8(hR)
	hS = 0
	dL = *(*int32)(unsafe.Add(a, _consts[15]))
	if dL == hS {
		goto A
	}
	if uint32(o) < uint32(dL) {
		goto bR
	}
	hT = *(*int32)(unsafe.Add(a, _consts[16]))
	dM = int32(uint32(o) >> 5)
	dN = hT + dM&134217472 + dM&224
	k8 = *(*int64)(unsafe.Add(a, uint32(dN)))
	k9 = *(*int64)(unsafe.Add(a, uint32(dN)+16))
	if k8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(k9^-1) == 0 {
		goto A
	}
bR:
	hU = *(*int32)(unsafe.Add(a, _consts[17]))
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(hU+int32(uint32(o)>>9)))) = uint8(hV)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	dO = 0
	mc = *(*float64)(unsafe.Add(a, uint32(l3)))
	le = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if le == 7 {
		goto bS
	}
	Y = dO
bT:
	if Y == 0 {
		Z = dO
		goto bU
	}
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = hX
bU:
	if Z == 0 {
		goto af
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[44])))
	if int32(uint32(aF)>>16) != Z {
		goto af
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	dP = c + hY
	dQ = aF & 65535
	dR = dQ << 3
	*(*int64)(unsafe.Add(a, uint32(dP+dR+aF&65528)+8)) = 0
	hZ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP+dQ+dR&524224))) = uint8(hZ)
bV:
	dS = 0
	md = *(*float64)(unsafe.Add(a, uint32(l3)))
	lj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lj == 7 {
		goto bW
	}
	p = dS
bX:
	if p == 0 {
		aa = dS
		goto bY
	}
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	aa = h1
bY:
	if aa == 0 {
		goto ag
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[45])))
	if int32(uint32(aG)>>16) != aa {
		goto ag
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	dT = c + h2
	dU = aG & 65535
	dV = 3
	dW = dU << (uint(dV) % 32)
	me = *(*float64)(unsafe.Add(a, uint32(l12)))
	*(*float64)(unsafe.Add(a, uint32(dT+dW+aG&65528)+8)) = me
	*(*uint8)(unsafe.Add(a, uint32(dT+dU+dW&524224))) = uint8(eA)
	if uint32(base.I32_wrap_i64(eA)) < uint32(dV) {
		goto r
	}
	h3 = 0
	dX = *(*int32)(unsafe.Add(a, _consts[15]))
	if dX == h3 {
		goto r
	}
	if uint32(p) < uint32(dX) {
		goto bZ
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[16]))
	dY = int32(uint32(p) >> 5)
	dZ = h4 + dY&134217472 + dY&224
	lk = *(*int64)(unsafe.Add(a, uint32(dZ)))
	ll = *(*int64)(unsafe.Add(a, uint32(dZ)+16))
	if lk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(ll^-1) == 0 {
		goto r
	}
bZ:
	h5 = *(*int32)(unsafe.Add(a, _consts[17]))
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(h5+int32(uint32(p)>>9)))) = uint8(h6)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = 0
	eB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eB
	d0 = 0
	mf = *(*float64)(unsafe.Add(a, uint32(l3)))
	lq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lq == eB {
		goto b0
	}
	q = d0
b1:
	if q == 0 {
		ab = d0
		goto b2
	}
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	ab = h8
b2:
	if ab == 0 {
		goto ah
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[46])))
	if int32(uint32(aH)>>16) != ab {
		goto ah
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	d1 = c + h9
	d2 = aH & 65535
	d3 = d2 << 3
	*(*int64)(unsafe.Add(a, uint32(d1+d3+aH&65528)+8)) = 0
	ia = 7
	*(*uint8)(unsafe.Add(a, uint32(d1+d2+d3&524224))) = uint8(ia)
	ib = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[15]))
	if d4 == ib {
		goto B
	}
	if uint32(q) < uint32(d4) {
		goto b3
	}
	ic = *(*int32)(unsafe.Add(a, _consts[16]))
	d5 = int32(uint32(q) >> 5)
	d6 = ic + d5&134217472 + d5&224
	lr = *(*int64)(unsafe.Add(a, uint32(d6)))
	ls = *(*int64)(unsafe.Add(a, uint32(d6)+16))
	if lr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(ls^-1) == 0 {
		goto B
	}
b3:
	id = *(*int32)(unsafe.Add(a, _consts[17]))
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(id+int32(uint32(q)>>9)))) = uint8(ie)
B:
	eC = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eC
	eD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eD
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = r
	eE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn1017(m, b+3312, b+64, b+48, b+32)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = eJ
	if d != 0 {
		goto b4
	}
	ac = 0
b5:
	if ac == 0 {
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[47])))
	if int32(uint32(aI)>>16) != ac {
		goto ai
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	d7 = c + ij
	d8 = aI & 65535
	d9 = 3
	ea = d8 << (uint(d9) % 32)
	*(*float64)(unsafe.Add(a, uint32(d7+ea+aI&65528)+8)) = eJ
	*(*uint8)(unsafe.Add(a, uint32(d7+d8+ea&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(d9) {
		goto s
	}
	ik = 0
	eb = *(*int32)(unsafe.Add(a, _consts[15]))
	if eb == ik {
		goto s
	}
	if uint32(d) < uint32(eb) {
		goto b6
	}
	il = *(*int32)(unsafe.Add(a, _consts[16]))
	ec = int32(uint32(d) >> 5)
	ed = il + ec&134217472 + ec&224
	lx = *(*int64)(unsafe.Add(a, uint32(ed)))
	ly = *(*int64)(unsafe.Add(a, uint32(ed)+16))
	if lx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ly^-1) == 0 {
		goto s
	}
b6:
	im = *(*int32)(unsafe.Add(a, _consts[17]))
	in = 1
	*(*uint8)(unsafe.Add(a, uint32(im+int32(uint32(d)>>9)))) = uint8(in)
s:
	ip = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ip == 0 {
		goto b7
	}
	lD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lE
b8:
	m.G0 = b + 3328
	return
a:
	return
aj:
	Fn2532(m, 42, 67560)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	s = base.I32_trunc_sat_f64_u(lF)
	goto al
D:
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iv
	Fn1562(m, b+3312, b+1104, 87784, b+1088, 1310552, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto an
ao:
	g = base.I32_trunc_sat_f64_u(lG)
	goto ap
E:
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iC
	Fn1562(m, b+3312, b+1072, 72688, b+1056, 1310624, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto b
as:
	h = a2
	goto at
F:
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iJ
	Fn1562(m, b+3312, b+1040, 88376, b+1024, 1310696, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto t
aw:
	d = a2
	goto ax
G:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iP
	Fn1562(m, b+3312, b+1008, 69792, b+992, 1310768, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto u
aA:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = fe
	goto aB
H:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iV
	Fn1562(m, b+3312, b+976, 105656, b+960, 1310840, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto v
aD:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	y = fm
	goto aE
I:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iZ
	Fn1562(m, b+3312, b+944, 90544, b+928, 1310912, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto aF
aG:
	i = base.I32_trunc_sat_f64_u(lI)
	goto aH
J:
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i6
	Fn1562(m, b+3312, b+912, 90520, b+896, 1310984, 1)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto w
aK:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	A = fy
	goto aL
K:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jc
	Fn1562(m, b+3312, b+880, 67600, b+864, 1311056, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto x
aN:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	B = fG
	goto aO
L:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ji
	Fn1562(m, b+3312, b+848, 105264, b+832, 1311128, 1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto y
aQ:
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	C = fO
	goto aR
M:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jo
	Fn1562(m, b+3312, b+816, 4208, b+800, 1311200, 1)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto z
aT:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	D = fW
	goto aU
N:
	js = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jv
	Fn1562(m, b+3312, b+784, 90752, b+768, 1311272, 1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto c
aW:
	E = base.I32_trunc_sat_f64_u(lK)
	goto aX
O:
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jA
	Fn1562(m, b+3312, b+752, 90768, b+736, 1311344, 1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto aZ
a0:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	G = f8
	goto a1
P:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jG
	Fn1562(m, b+3312, b+704, 90712, b+688, 1311488, 1)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto d
a3:
	H = base.I32_trunc_sat_f64_u(lL)
	goto a4
Q:
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jL
	Fn1562(m, b+3312, b+672, 87720, b+656, 1311560, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto a6
a7:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	J = gj
	goto a8
R:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jS
	Fn1562(m, b+3312, b+640, 90568, b+624, 1311632, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto e
ba:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	K = gr
	goto bb
S:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jY
	Fn1562(m, b+3312, b+608, 90592, b+592, 1311704, 1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto f
bd:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	L = gy
	goto be
T:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j4
	Fn1562(m, b+3312, b+576, 90696, b+560, 1311776, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto g
bg:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	N = gF
	goto bh
U:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ka
	Fn1562(m, b+3312, b+544, 90736, b+528, 1311848, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto h
bj:
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	O = gM
	goto bk
V:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kg
	Fn1562(m, b+3312, b+512, 94088, b+496, 1311920, 1)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto i
bm:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	P = gT
	goto bn
W:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = km
	Fn1562(m, b+3312, b+480, 88440, b+464, 1311992, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto j
bp:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	Q = g0
	goto bq
X:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ks
	Fn1562(m, b+3312, b+448, 90608, b+432, 1312064, 1)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto k
bs:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	R = g8
	goto bt
Y:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ky
	Fn1562(m, b+3312, b+400, 90632, b+384, 1312136, 1)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto l
bv:
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	S = hg
	goto bw
Z:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kE
	Fn1562(m, b+3312, b+352, 90672, b+336, 1312208, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto m
by:
	j = base.I32_trunc_sat_f64_u(lT)
	goto bz
aa:
	kI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kL
	Fn1562(m, b+3312, b+320, 99096, b+304, 1312280, 1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto n
bC:
	k = base.I32_trunc_sat_f64_u(lV)
	goto bD
ab:
	kP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kS
	Fn1562(m, b+3312, b+288, 91504, b+272, 1312352, 1)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto o
bG:
	l = base.I32_trunc_sat_f64_u(lX)
	goto bH
ac:
	kW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kZ
	Fn1562(m, b+3312, b+256, 91648, b+240, 1312424, 1)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto p
bK:
	n = base.I32_trunc_sat_f64_u(lZ)
	goto bL
ad:
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k6
	Fn1562(m, b+3312, b+224, 99488, b+208, 1312496, 1)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto q
bO:
	o = base.I32_trunc_sat_f64_u(mb)
	goto bP
ae:
	la = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ld
	Fn1562(m, b+3312, b+192, 99416, b+176, 1312568, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto A
bS:
	Y = base.I32_trunc_sat_f64_u(mc)
	goto bT
af:
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = li
	Fn1562(m, b+3312, b+160, 99392, b+144, 1312640, 1)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bV
bW:
	p = base.I32_trunc_sat_f64_u(md)
	goto bX
ag:
	lm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lp
	Fn1562(m, b+3312, b+128, 100160, b+112, 1312712, 1)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto r
b0:
	q = base.I32_trunc_sat_f64_u(mf)
	goto b1
ah:
	lt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lw
	Fn1562(m, b+3312, b+96, 87736, b+80, 1312784, 1)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto B
b4:
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ac = ii
	goto b5
ai:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b))) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lC
	Fn1562(m, b+3312, b+16, 105672, b, 1312856, 1)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto s
b7:
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eF
	*(*int64)(unsafe.Add(a, uint32(l0))) = eF
	goto b8
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var fc, b, fd, fe, c, bh, bi, ax, I, ff, fg, fh, fi, e, fj, J int32
	var bj, bk, fk, bl, fl, bm, bn, fm, i, bo, fn, bp, fo, bq, br, fp int32
	var fq, bs, fr, bt, fs, bu, bv, ft, fu, K, fv, bw, fw, bx, by, fx int32
	var fy, fz, fA, bz, fB, fC, fD, bA, L, fE, N, ay, fF, bB, bC, bD int32
	var fG, bE, bF, bG, bH, az, O, fH, fI, fJ, fK, A, fL, bI, P, bJ int32
	var bK, fM, q, fN, Q, aA, fO, bL, bM, bN, bO, fP, bP, fQ, bQ, bR int32
	var fR, fS, fT, bS, R, fU, S, aB, fV, bT, bU, bV, fW, fX, fY, bW int32
	var fZ, bX, bY, f0, f1, bZ, f2, f3, f4, f5, f6, f7, b0, f8, b1, b2 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, b3, b4, b5, aC, T, gh, gi, gj int32
	var w, U, b6, gk, b7, gl, aD, b8, b9, gm, gn, ca, cb, gp, cc, gq int32
	var aE, cd, ce, gr, cf, cg, gs, ch, gt, aF, ci, cj, gu, ck, gv, gw int32
	var cl, gx, cm, cn, aG, V, gy, gz, gA, gB, W, gC, gD, X, co, cp int32
	var cq, Y, gE, gF, cr, gG, gH, r, gI, B, aH, cs, aI, gJ, gK, gL int32
	var aJ, aK, aL, gM, gN, ct, cu, gO, gP, gQ, gR, gS, gT, gU, gV, cv int32
	var cw, cx, aM, Z, gW, gX, gY, C, D, cy, gZ, cz, g0, aN, cA, cB int32
	var g1, cC, g2, g3, g4, g5, g6, cD, g7, cE, cF, aO, aa, g8, g9, ha int32
	var hb, ab, hc, hd, ac, cG, cH, cI, f, he, cJ, hf, hg, s, hh, E int32
	var aP, cK, aQ, hi, hj, hk, aR, aS, aT, hl, hm, cL, cM, hn, ho, hp int32
	var cN, cO, aU, ad, hq, hr, hs, ht, ae, hu, hv, af, cP, cQ, cR, g int32
	var hw, cS, hx, hy, t, hz, F, aV, cT, aW, hA, hB, hC, aX, aY, aZ int32
	var hD, hE, cU, cV, hF, cW, cX, cY, a0, ag, hG, hH, hI, G, ah, cZ int32
	var hJ, c0, hK, a1, c1, c2, hL, hM, c3, hN, hO, c4, hP, c5, c6, a2 int32
	var ai, hQ, hR, hS, hT, aj, hU, hV, ak, c7, c8, c9, h, hW, da, hX int32
	var hY, u, hZ, H, a3, db, a4, h0, h1, h2, a5, a6, a7, h3, h4, dc int32
	var dd, h5, h6, de, al, h7, am, a8, h8, df, dg, dh, h9, ia, di, dj int32
	var ib, ic, id, ie, dk, ig, ih, ii, dl, v, ij, an, a9, ik, dm, dn int32
	var do, dp, il, dq, im, dr, ds, in, io, ip, iq, ir int32
	var d, dt, du, is, it, dv, iu, iv, x, iw, ix, dw, ba, dx, bb, iy int64
	var iz, bc, iA, iB, iC, iD, dy, ao, iE, iF, iG, iH, dz, iI, iJ, iK int64
	var iL, dA, y, iM, iN, iO, iP, dB, iQ, iR, iS, iT, dC, iU, iV, iW int64
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, bd, be, i6, i7, i8, i9, ja int64
	var jb, jc, dD, jd, je, jf, jg, bf, jh, ji, jj, jk, jl, bg, jm, jn int64
	var jo, jp, jq, jr, js, dE, jt, ju, dF, dG, dH, dI, jv, jw, jx, jy int64
	var jz, jA, jB, jC, jD, jE, jF, jG, dJ, dK, dL, dM, jH, jI, jJ, jK int64
	var jL, jM, jN, jO, jP, jQ, jR, jS, dN, jT, jU, dO, dP, dQ, dR, dS int64
	var ap, dT, jV, jW, dU, dV, dW, dX, dY, aq, dZ, jX, jY, d0, d1, d2 int64
	var d3, d4, ar, d5, d6, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, d7 int64
	var d8, j9, ka, d9, ea, kb, eb, kc, kd, ke, ec, ed, kf, kg, kh, ki int64
	var kj, kk, kl, km, kn, ko, ee, kp, kq, kr, ef, ks, kt, eg, eh, ei int64
	var ej, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, ek, el, kE, kF, kG int64
	var kH, kI, kJ, kK, kL, kM, kN, em, en, eo, ep, eq, as, er, es, kO int64
	var kP, kQ, kR, kS, kT, kU, kV, kW, et, eu, ev, ew, kX, kY, kZ, k0 int64
	var k1, k2, k3, k4, k5, k6, k7, k8, k9, ex, ey, la, ez, lb, lc, ld int64
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int64
	var lu, lv, lw, lx, ly, lz, lA, lB, eA, eB, lC, eC, lD, lE, lF, lG int64
	var lH, eD, eE, eF, eG, eH, at, eI, eJ, lI, lJ, lK, lL, lM, lN, lO int64
	var lP, lQ, lR, lS, lT, lU, eK, eL, lV, eM, lW, lX, lY, lZ, l7, l8 int64
	var l9, ma, mb, mc, md, me, mf, mg, mh, eN, eO, mi, mj, mk, j, eP int64
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, eQ, my, mz int64
	var mA, mB, mC, mD, mE, mF, eR int64
	var eS, eT, au, eU, eV, eW, av, eX, eY, eZ, z, mG, mH, mI, e0, mJ float64
	var mK, mL, mM, mN, mO, e1, e2, e3, mP, e4, e5, e6, e7, e8, e9, k float64
	var l, n, mQ, fa, fb, o, mR, mS, aw, mT, mU, mV, mW, mX, mY, mZ float64
	var m0, m1, m2, m3, m4, p, m5, m6, m7, m8, m9, na, nb float64
	fc = m.G0
	b = fc - 4144
	m.G0 = b
	if 33030144 <= uint32(b+2080) {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fd-(b+2080)) < 131073 {
		goto q
	}
	Fn935(m, b+2080)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
q:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[5]))))
	ax = bh * 12
	I = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6])))
	ff = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	if uint32(ff) <= uint32(I) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6]))) = I + bi
	fg = *(*int32)(unsafe.Add(a, _consts[8]))
	fh = 37
	*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(I)>>4)))) = uint8(fh)
	e = I
S:
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(fj+e))) = l1
	J = e + 32
	bj = 0
T:
	bk = 0
	fk = *(*int32)(unsafe.Add(a, _consts[3]))
	bl = fk + J
	*(*uint8)(unsafe.Add(a, uint32(bl+-16))) = uint8(bk)
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(bl+-24))) = dt
	fl = *(*int32)(unsafe.Add(a, _consts[3]))
	bm = fl + J
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bk)
	*(*int64)(unsafe.Add(a, uint32(bm+-8))) = dt
	bn = bj + 2
	if 4 != bn {
		J = J + 32
		bj = bn
		goto T
	}
	fm = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(fm+e)+4)) = 4
	i = c + e
	eS = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = eS
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(du)
	bo = base.I32_wrap_i64(du)
	if uint32(bo) < 3 {
		goto e
	}
	fn = 0
	bp = *(*int32)(unsafe.Add(a, _consts[15]))
	if bp == fn {
		goto e
	}
	if uint32(e) < uint32(bp) {
		goto U
	}
	fo = *(*int32)(unsafe.Add(a, _consts[16]))
	bq = int32(uint32(e) >> 5)
	br = fo + bq&134217472 + bq&224
	is = *(*int64)(unsafe.Add(a, uint32(br)))
	it = *(*int64)(unsafe.Add(a, uint32(br)+16))
	if is&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(it^-1) == 0 {
		goto e
	}
U:
	fp = *(*int32)(unsafe.Add(a, _consts[17]))
	fq = 1
	*(*uint8)(unsafe.Add(a, uint32(fp+int32(uint32(e)>>9)))) = uint8(fq)
e:
	eT = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = eT
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(dv)
	bs = base.I32_wrap_i64(dv)
	if uint32(bs) < 3 {
		goto f
	}
	fr = 0
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	if bt == fr {
		goto f
	}
	if uint32(e) < uint32(bt) {
		goto V
	}
	fs = *(*int32)(unsafe.Add(a, _consts[16]))
	bu = int32(uint32(e) >> 5)
	bv = fs + bu&134217472 + bu&224
	iu = *(*int64)(unsafe.Add(a, uint32(bv)))
	iv = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	if iu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(iv^-1) == 0 {
		goto f
	}
V:
	ft = *(*int32)(unsafe.Add(a, _consts[17]))
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(ft+int32(uint32(e)>>9)))) = uint8(fu)
f:
	au = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = au
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+64)) = uint8(x)
	K = base.I32_wrap_i64(x)
	if uint32(K) < 3 {
		goto W
	}
	fv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[15]))
	if bw == fv {
		goto r
	}
	if uint32(e) < uint32(bw) {
		goto X
	}
	fw = *(*int32)(unsafe.Add(a, _consts[16]))
	bx = int32(uint32(e) >> 5)
	by = fw + bx&134217472 + bx&224
	iw = *(*int64)(unsafe.Add(a, uint32(by)))
	ix = *(*int64)(unsafe.Add(a, uint32(by)+16))
	if iw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(ix^-1) == 0 {
		goto r
	}
X:
	fx = *(*int32)(unsafe.Add(a, _consts[17]))
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(e)>>9)))) = uint8(fy)
r:
	dw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dw
Y:
	bb = 7
	eU = float64(0)
	if base.B2i32(x != bb)|base.B2i32(base.I32_trunc_sat_f64_u(au) != 0) != 1 {
		y = bb
		z = eU
		goto b
	}
	if K == 2 {
		y = bb
		z = eU
		goto b
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iz
	Fn2643(m, b+2040, b+1528, 87536, 1284416)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bc
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iA
	if 1 < uint64(bc+-1) {
		goto Z
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) != 1 {
		goto g
	}
s:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iD
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dy
	av = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	ao = dy & 4294967295
	if ao == 7 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 4607182418800017408
ab:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iF
	Fn2643(m, b+1992, b+1496, 87552, 1284488)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iH
ac:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	if 1 < uint64(dz+-1) {
		goto ad
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) != 1 {
		y = ao
		z = av
		goto b
	}
ae:
	fD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fD == 0 {
		goto af
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iL
h:
	m.G0 = b + 4144
	return
a:
	return
R:
	fi = Fn2534(m, bi, 37)
	a = m.M
	e = fi
	goto S
ag:
	Fn2532(m, 42, 67560)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = 0
	mG = *(*float64)(unsafe.Add(a, uint32(l3)))
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iM == 7 {
		goto ah
	}
	L = bA
ai:
	if L == 0 {
		N = bA
		goto aj
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = fE
aj:
	if N == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[49])))
	if int32(uint32(ay)>>16) != N {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bB = c + fF
	bC = ay & 65535
	bD = bC << 3
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = iN
	mH = *(*float64)(unsafe.Add(a, uint32(bB+bD+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = mH
ak:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dB
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iQ
	if base.I32_wrap_i64(dB) == 7 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 0
u:
	bS = 0
	mL = *(*float64)(unsafe.Add(a, uint32(l3)))
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i2 == 7 {
		goto am
	}
	R = bS
an:
	if R == 0 {
		S = bS
		goto ao
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = fU
ao:
	if S == 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[52])))
	if int32(uint32(aB)>>16) != S {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bT = c + fV
	bU = aB & 65535
	bV = bU << 3
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = i3
	mM = *(*float64)(unsafe.Add(a, uint32(bT+bV+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = mM
ap:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = be
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jb
	Fn815(m, b+1784, b, b+1400, b+1384, b+1368, b+1352)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	if jc != 1 {
		goto w
	}
	mN = *(*float64)(unsafe.Add(a, uint32(b)+1784))
	if base.F64_ne(mN, float64(-1)) != 0 {
		goto w
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dD)
	mO = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = mO
	if uint32(base.I32_wrap_i64(dD)) < 3 {
		goto i
	}
	fY = 0
	bW = *(*int32)(unsafe.Add(a, _consts[15]))
	if bW == fY {
		goto i
	}
	if uint32(e) < uint32(bW) {
		goto aq
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[16]))
	bX = int32(uint32(e) >> 5)
	bY = fZ + bX&134217472 + bX&224
	jd = *(*int64)(unsafe.Add(a, uint32(bY)))
	je = *(*int64)(unsafe.Add(a, uint32(bY)+16))
	if jd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(je^-1) == 0 {
		goto i
	}
aq:
	f0 = *(*int32)(unsafe.Add(a, _consts[17]))
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f0+int32(uint32(e)>>9)))) = uint8(f1)
i:
	jf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = jg
	if x != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 0
x:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bf
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jh
	if 1 < uint64(bf+-1) {
		goto as
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	e3 = float64(0)
	if base.F64_gt(e2, e3)|base.F64_lt(e2, e3) == 1 {
		goto y
	}
j:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bg
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jm
	if 1 < uint64(bg+-1) {
		goto at
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+2024))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) == 1 {
		goto z
	}
k:
	if base.I32_wrap_i64(y) == 7 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 4607182418800017408
av:
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jq
	Fn2643(m, b+2024, b+1288, 82144, 1285352)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+2032))
	if ga != 6 {
		goto aw
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = js
	Fn1538(m, b+1768, b+1160)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	if 1 < uint64(dE+-1) {
		goto ax
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1768))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) == 1 {
		goto A
	}
B:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	b4 = 72
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<1)+uint32(_consts[5]))))
	aC = b3 * 12
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6])))
	gh = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	if uint32(gh) <= uint32(T) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6]))) = T + b5
	gi = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(gi+int32(uint32(T)>>4)))) = uint8(b4)
	w = T
az:
	U = c + w
	dN = 3
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	jT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jU
	b6 = b + 1016
	k = *(*float64)(unsafe.Add(a, uint32(b6)))
	dO = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	dP = dO + -1
	if uint64(dN) < uint64(dP) {
		goto l
	}
	switch base.I32_wrap_i64(dP) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aA
	}
	dQ = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dQ) {
		goto aB
	}
	dR = dQ
aC:
	ap = dR
C:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[3]))
	ca = gn + w
	*(*int32)(unsafe.Add(a, uint32(ca))) = 1
	if ap == 0 {
		goto aD
	}
	dT = ap
aE:
	*(*int64)(unsafe.Add(a, uint32(ca+gm)+16)) = dT
	jV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jW
	cb = b + 1000
	l = *(*float64)(unsafe.Add(a, uint32(cb)))
	dU = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	dV = dU + -1
	if 3 < uint64(dV) {
		goto m
	}
	switch base.I32_wrap_i64(dV) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aF
	}
	dW = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dW) {
		goto aG
	}
	dX = dW
aH:
	aq = dX
D:
	gr = *(*int32)(unsafe.Add(a, _consts[3]))
	cf = gr + w
	*(*int32)(unsafe.Add(a, uint32(cf))) = 2
	if aq == 0 {
		goto aI
	}
	dZ = aq
aJ:
	*(*int64)(unsafe.Add(a, uint32(cf+8)+16)) = dZ
	jX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jY
	cg = b + 984
	n = *(*float64)(unsafe.Add(a, uint32(cg)))
	d0 = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	d1 = d0 + -1
	if 3 < uint64(d1) {
		goto n
	}
	switch base.I32_wrap_i64(d1) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aK
	}
	d2 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(d2) {
		goto aL
	}
	d3 = d2
aM:
	ar = d3
E:
	gu = *(*int32)(unsafe.Add(a, _consts[3]))
	ck = gu + w
	*(*int32)(unsafe.Add(a, uint32(ck))) = 3
	if ar == 0 {
		goto aN
	}
	d5 = ar
aO:
	*(*int64)(unsafe.Add(a, uint32(ck+16)+16)) = d5
	*(*int32)(unsafe.Add(a, uint32(U))) = 3
	d6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(w)
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j1
	Fn1169(m, b+4128, b+968, b+952, b+936)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j5
aP:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j7
aQ:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = j8
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d8
	Fn2643(m, b+1976, b+920, 82112, 1285496)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ka
	cl = b + 1912
	gx = 2
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[5]))))
	aG = cm * 12
	V = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6])))
	gy = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	if uint32(gy) <= uint32(V) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6]))) = V + cn
	gz = *(*int32)(unsafe.Add(a, _consts[8]))
	gA = 7
	*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(V)>>4)))) = uint8(gA)
	W = V
aS:
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cl))) = base.F64_convert_i32_u(W)
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[3]))
	X = gD + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(gx)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(gC)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	co = W + 16
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto aT
	}
	cq = cp
aU:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cq
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	Y = c + base.I32_trunc_sat_f64_u(mQ)
	gE = 2
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(gE)
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = 4607182418800017408
	gF = 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(gF)
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if cr != 0 {
		goto aV
	}
	gG = 0
	gH = m.G0
	r = gH - 32
	m.G0 = r
	gI = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[55])))
	aH = Fn2603(m, B, B)
	a = m.M
	cs = B << 3
	if cs == gG {
		goto aW
	}
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	gJ = *(*int32)(unsafe.Add(a, uint32(aI+aH)+4))
	base.MemoryCopy(m, aI+gJ, aI+103248, cs)
aW:
	if B < 1 {
		goto aX
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = 103248
	aK = gK
	aL = gL
aY:
	d9 = *(*int64)(unsafe.Add(a, uint32(aL+aJ)))
	if d9&-8796093022208 != -1618481116086272 {
		ct = aL
		goto aZ
	}
	gM = Fn2612(m, base.I32_wrap_i64(d9))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(gM)
	ea = 72
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ea
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ea
	kb = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = kb
	Fn2609(m, aH, aK, r)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, _consts[3]))
	ct = gN
aZ:
	cu = aK + 1
	if B != cu {
		aJ = aJ + 8
		aK = cu
		aL = ct
		goto aY
	}
aX:
	m.G0 = r + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1736)) = base.F64_convert_i32_u(aH)
	eb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ke
	Fn1487(m, b+4128, b+904, 1066832, b+888)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
a0:
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ec
	ed = 4680756239372648448
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ed
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ec
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = km
	Fn2470(m, b+4128, b+872, b+856, b+840, b+824, b+808)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ko
	Fn2643(m, b+4128, b+792, 82144, 1285568)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ee
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kp
	if base.I32_wrap_i64(ee) != 6 {
		goto a1
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kr
	Fn1538(m, b+1704, b+680)
	a = m.M
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	if 1 < uint64(ef+-1) {
		goto a2
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	fb = float64(0)
	if base.F64_gt(fa, fb)|base.F64_lt(fa, fb) == 1 {
		goto F
	}
G:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cw = 72
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[5]))))
	aM = cv * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	gW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[7])))
	if uint32(gW) <= uint32(Z) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6]))) = Z + cx
	gX = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(Z)>>4)))) = uint8(cw)
	C = Z
a4:
	D = c + C
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = -536561674267088
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kN
	cy = b + 552
	o = *(*float64)(unsafe.Add(a, uint32(cy)))
	em = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	en = em + -1
	if 3 < uint64(en) {
		goto o
	}
	switch base.I32_wrap_i64(en) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto a5
	}
	eo = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(eo) {
		goto a6
	}
	ep = eo
a7:
	as = ep
H:
	g1 = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = g1 + C
	*(*int32)(unsafe.Add(a, uint32(cC))) = 2
	if as == 0 {
		goto a8
	}
	er = as
a9:
	*(*int64)(unsafe.Add(a, uint32(cC+8)+16)) = er
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = base.F64_convert_i32_u(C)
	es = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = es
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kS
	Fn1169(m, b+4128, b+536, b+520, b+504)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
ba:
	mR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kT
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = mR
bb:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = kU
	mS = *(*float64)(unsafe.Add(a, uint32(b)+1880))
	aw = mS
bc:
	kV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kW
	Fn816(m, b+2064, b+488)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+1968))
	if g4 != 72 {
		goto bd
	}
	mT = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	g5 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mT))+12))
	if g5 == 0 {
		goto be
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = et
	Fn2643(m, b+4128, b+376, 68512, 1285712)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ev
	kX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	cD = b + 1864
	g7 = 5
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[5]))))
	aO = cE * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	if uint32(g8) <= uint32(aa) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6]))) = aa + cF
	g9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ha = 7
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(aa)>>4)))) = uint8(ha)
	ab = aa
bg:
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_convert_i32_u(ab)
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = hd + ab
	*(*uint16)(unsafe.Add(a, uint32(ac)+2)) = uint16(g7)
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(hc)
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = 65536
	cG = ab + 16
	cH = 2147483647
	if uint32(cG) < uint32(cH) {
		goto bh
	}
	cI = cH
bi:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cI
	mU = *(*float64)(unsafe.Add(a, uint32(b)+1864))
	f = c + base.I32_trunc_sat_f64_u(mU)
	mV = *(*float64)(unsafe.Add(a, uint32(b)+1928))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = mV
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k6)
	mW = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = mW
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(k7)
	mX = *(*float64)(unsafe.Add(a, uint32(b)+1896))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = mX
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(k8)
	mY = *(*float64)(unsafe.Add(a, uint32(b)+1880))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = mY
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(k9)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(k5)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = aw
	he = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(he)
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if cJ != 0 {
		goto bj
	}
	hf = 0
	hg = m.G0
	s = hg - 32
	m.G0 = s
	hh = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[58])))
	aP = Fn2603(m, E, E)
	a = m.M
	cK = E << 3
	if cK == hf {
		goto bk
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	hi = *(*int32)(unsafe.Add(a, uint32(aQ+aP)+4))
	base.MemoryCopy(m, aQ+hi, aQ+103288, cK)
bk:
	if E < 1 {
		goto bl
	}
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = 103288
	aS = hj
	aT = hk
bm:
	ex = *(*int64)(unsafe.Add(a, uint32(aT+aR)))
	if ex&-8796093022208 != -1618481116086272 {
		cL = aT
		goto bn
	}
	hl = Fn2612(m, base.I32_wrap_i64(ex))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(hl)
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ey
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ey
	la = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = la
	Fn2609(m, aP, aS, s)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, _consts[3]))
	cL = hm
bn:
	cM = aS + 1
	if E != cM {
		aR = aR + 8
		aS = cM
		aT = cL
		goto bm
	}
bl:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = base.F64_convert_i32_u(aP)
	ez = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ez
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ld
	Fn1487(m, b+4128, b+360, 1066904, b+344)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
bo:
	le = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lj
	Fn1713(m, b+4128, b+328, b+312, b+296)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ll
bp:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lO
bq:
	de = 0
	m7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	me = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if me == 7 {
		goto br
	}
	al = de
bs:
	if al == 0 {
		am = de
		goto bt
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+al)+6)))
	am = h7
bt:
	if am == 0 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+am<<2&28)+uint32(_consts[59])))
	if int32(uint32(a8)>>16) != am {
		goto I
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c+al)+12))
	df = c + h8
	dg = a8 & 65535
	dh = dg << 3
	mf = int64(*(*uint8)(unsafe.Add(a, uint32(df+dg+dh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = mf
	m8 = *(*float64)(unsafe.Add(a, uint32(df+dh+a8&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = m8
bu:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	Fn2643(m, b+4128, b+184, 87840, 1285928)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 37
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2008)) = base.F64_convert_i32_u(di)
	dj = c + di
	mk = int64(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[60]))))
	m9 = *(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+1992)) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mk
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[62]))
	id = Fn2512(m, ib, 6)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, _consts[3]))
	dk = id + ie
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(dk))) = ic + 136
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = j
	eP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = j
	ig = *(*int32)(unsafe.Add(a, uint32(i)))
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mw
	Fn800(m, b+4128, b+168, ig, b+152, b+136, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
w:
	ii = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ii == 0 {
		goto ag
	}
	dl = 0
	na = *(*float64)(unsafe.Add(a, uint32(l3)))
	mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mx == 7 {
		goto bv
	}
	v = dl
bw:
	if v == 0 {
		an = dl
		goto bx
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	an = ij
bx:
	if an == 0 {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[63])))
	if int32(uint32(a9)>>16) != an {
		goto J
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	ik = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	dm = c + ik
	dn = a9 & 65535
	do = 3
	dp = dn << (uint(do) % 32)
	nb = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	*(*float64)(unsafe.Add(a, uint32(dm+dp+a9&65528)+8)) = nb
	*(*uint8)(unsafe.Add(a, uint32(dm+dn+dp&524224))) = uint8(eQ)
	if uint32(base.I32_wrap_i64(eQ)) < uint32(do) {
		goto c
	}
	il = 0
	dq = *(*int32)(unsafe.Add(a, _consts[15]))
	if dq == il {
		goto c
	}
	if uint32(v) < uint32(dq) {
		goto by
	}
	im = *(*int32)(unsafe.Add(a, _consts[16]))
	dr = int32(uint32(v) >> 5)
	ds = im + dr&134217472 + dr&224
	my = *(*int64)(unsafe.Add(a, uint32(ds)))
	mz = *(*int64)(unsafe.Add(a, uint32(ds)+16))
	if my&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(v)>>4)))%64))&(mz^-1) == 0 {
		goto c
	}
by:
	in = *(*int32)(unsafe.Add(a, _consts[17]))
	io = 1
	*(*uint8)(unsafe.Add(a, uint32(in+int32(uint32(v)>>9)))) = uint8(io)
c:
	iq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iq == 0 {
		goto bz
	}
	mE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mF
	goto h
W:
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ba
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ba
	if base.B2i32(x == dx) == 0 {
		goto Y
	}
	y = ba
	z = float64(0)
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 0
	goto s
Z:
	if bc == 0 {
		goto g
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iC
	fA = Fn2518(m, b+1512)
	a = m.M
	if fA != 0 {
		goto s
	}
	goto g
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 2
	bz = base.I32_trunc_sat_f64_u(av)
	if bz != 0 {
		goto bA
	}
	eX = float64(0)
bB:
	*(*float64)(unsafe.Add(a, uint32(b)+2008)) = eX
	if bz == 0 {
		goto ac
	}
	goto ab
bA:
	eX = float64(1)
	goto bB
ad:
	if dz == 0 {
		y = ao
		z = av
		goto b
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iJ
	fC = Fn2518(m, b+1480)
	a = m.M
	if fC == 0 {
		y = ao
		z = av
		goto b
	}
	goto ae
af:
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	goto h
ah:
	L = base.I32_trunc_sat_f64_u(mG)
	goto ai
t:
	iO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iP
	Fn1556(m, b+4128, b+1464, 91784, 1284560)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto ak
bC:
	Fn2532(m, 42, 67560)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 2
	mI = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	bE = base.I32_trunc_sat_f64_u(mI)
	if bE != 0 {
		goto bD
	}
	e0 = float64(1)
bE:
	*(*float64)(unsafe.Add(a, uint32(b)+2024)) = e0
	if bE != 0 {
		goto u
	}
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iS
	bF = 0
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<1)+uint32(_consts[5]))))
	az = bG * 12
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	fH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	if uint32(fH) <= uint32(O) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6]))) = O + bH
	fI = *(*int32)(unsafe.Add(a, _consts[8]))
	fJ = 72
	*(*uint8)(unsafe.Add(a, uint32(fI+int32(uint32(O)>>4)))) = uint8(fJ)
	A = O
bG:
	fL = 0
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	P = bI + A
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 4
	bJ = A + 16
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	base.MemoryFill(m, bI+bJ, int32(0), int32(32))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c+A))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1992)) = base.F64_convert_i32_u(A)
	fM = *(*int32)(unsafe.Add(a, uint32(b)+2016))
	if fM == bK {
		goto bC
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iT == 7 {
		goto bH
	}
	q = 0
bI:
	if q == 0 {
		Q = bF
		goto bJ
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	Q = fN
bJ:
	if Q == 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[65])))
	if int32(uint32(aA)>>16) != Q {
		goto K
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	fO = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bL = c + fO
	bM = aA & 65535
	bN = 3
	bO = bM << (uint(bN) % 32)
	mK = *(*float64)(unsafe.Add(a, uint32(b)+1992))
	*(*float64)(unsafe.Add(a, uint32(bL+bO+aA&65528)+8)) = mK
	*(*uint8)(unsafe.Add(a, uint32(bL+bM+bO&524224))) = uint8(dC)
	if uint32(base.I32_wrap_i64(dC)) < uint32(bN) {
		goto d
	}
	fP = 0
	bP = *(*int32)(unsafe.Add(a, _consts[15]))
	if bP == fP {
		goto d
	}
	if uint32(q) < uint32(bP) {
		goto bK
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[16]))
	bQ = int32(uint32(q) >> 5)
	bR = fQ + bQ&134217472 + bQ&224
	iU = *(*int64)(unsafe.Add(a, uint32(bR)))
	iV = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	if iU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(iV^-1) == 0 {
		goto d
	}
bK:
	fR = *(*int32)(unsafe.Add(a, _consts[17]))
	fS = 1
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(q)>>9)))) = uint8(fS)
d:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = i1
	goto u
bD:
	e0 = float64(0)
	goto bE
bF:
	fK = Fn2534(m, bH, 72)
	a = m.M
	A = fK
	goto bG
bH:
	q = base.I32_trunc_sat_f64_u(mJ)
	goto bI
K:
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iZ
	Fn1562(m, b+4128, b+1448, 91784, b+1432, 1284632, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto d
am:
	R = base.I32_trunc_sat_f64_u(mL)
	goto an
v:
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i5
	Fn1556(m, b+4128, b+1416, 91784, 1284704)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto ap
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 2
	bZ = base.B2i32(x != 7) | base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = base.F64_convert_i32_u(bZ)
	if bZ != 1 {
		goto x
	}
	if K != 2 {
		goto bL
	}
	e1 = float64(0)
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = e1
	goto x
bL:
	e1 = float64(1)
	goto bM
y:
	jk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jl
	Fn2643(m, b+2008, b+1320, 91832, 1285064)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 2
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+2016))
	mP = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+2024)) = base.F64_convert_i32_u(base.B2i32(f4 == 2) & base.B2i32(base.I32_trunc_sat_f64_u(mP) == 1))
	goto j
as:
	if bf == 0 {
		goto j
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jj
	f2 = Fn2518(m, b+1336)
	a = m.M
	if f2 == 0 {
		goto j
	}
	goto y
z:
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[62]))
	b0 = Fn2512(m, f6, 6)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, _consts[3]))
	b1 = b0 + f8
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b1))) = f7 + 739
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = base.F64_convert_i32_u(b0)
	goto k
at:
	if bg == 0 {
		goto k
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jo
	f5 = Fn2518(m, b+1304)
	a = m.M
	if f5 == 0 {
		goto k
	}
	goto z
au:
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 2
	e6 = float64(0)
	b2 = base.I32_trunc_sat_f64_u(z)
	if b2 != 0 {
		goto bN
	}
	e7 = e6
bO:
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = e7
	if b2 == 0 {
		aw = e6
		goto bc
	}
	goto av
bN:
	e7 = float64(1)
	goto bO
aw:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dJ
	Fn2643(m, b+1896, b+1272, 69336, 1477304)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dM
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dL
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jQ
	Fn2471(m, b+4128, b+1256, b+1240, b+1224, b+1208, b+1192, b+1176)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jS
	goto aQ
A:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dF
	Fn2643(m, b+1928, b+1128, 69336, 1285424)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dI
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dH
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jE
	Fn2471(m, b+4128, b+1112, b+1096, b+1080, b+1064, b+1048, b+1032)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = jG
	goto aP
ax:
	if dE == 0 {
		goto B
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ju
	gb = Fn2518(m, b+1144)
	a = m.M
	if gb == 0 {
		goto B
	}
	goto A
ay:
	gj = Fn2534(m, b5, b4)
	a = m.M
	w = gj
	goto az
l:
	ap = dO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto C
aA:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bP
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto l
	}
bP:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	b9 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bQ:
	ap = base.I64_extend_i32_u(b9) | -2212217395085312
	goto C
aB:
	dR = 9221120237041090560
	goto aC
L:
	gk = 0
	b7 = Fn2512(m, gk, 4)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = b7 + gl
	dS = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(k, float64(0))
	if uint64(dS) < 4294967296 {
		goto bR
	}
	b8 = 2
bS:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = b8
	b9 = b7
	goto bQ
bR:
	b8 = 1
	goto bS
aD:
	dT = -2243003720663040
	goto aE
m:
	aq = dU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto D
aF:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto m
	}
bT:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	ce = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bU:
	aq = base.I64_extend_i32_u(ce) | -2212217395085312
	goto D
aG:
	dX = 9221120237041090560
	goto aH
M:
	gp = 0
	cc = Fn2512(m, gp, 4)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = cc + gq
	dY = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(l, float64(0))
	if uint64(dY) < 4294967296 {
		goto bV
	}
	cd = 2
bW:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cd
	ce = cc
	goto bU
bV:
	cd = 1
	goto bW
aI:
	dZ = -2243003720663040
	goto aJ
n:
	ar = d0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto E
aK:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto n
	}
bX:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	cj = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bY:
	ar = base.I64_extend_i32_u(cj) | -2212217395085312
	goto E
aL:
	d3 = 9221120237041090560
	goto aM
N:
	gs = 0
	ch = Fn2512(m, gs, 4)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = ch + gt
	d4 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(n, float64(0))
	if uint64(d4) < 4294967296 {
		goto bZ
	}
	ci = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ci
	cj = ch
	goto bY
bZ:
	ci = 1
	goto b0
aN:
	d5 = -2243003720663040
	goto aO
aR:
	gB = Fn2534(m, cn, 7)
	a = m.M
	W = gB
	goto aS
aT:
	cq = co
	goto aU
aV:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(cr)
	goto a0
a1:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kD
	Fn2643(m, b+1816, b+776, 69336, 1477376)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	ek = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ek
	el = 4680756239372648448
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ek
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kL
	Fn2470(m, b+1880, b+760, b+744, b+728, b+712, b+696)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto bb
F:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eg
	Fn2643(m, b+1848, b+648, 69336, 1285640)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	ei = 4680756239372648448
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ei
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ej
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kB
	Fn2470(m, b+4128, b+632, b+616, b+600, b+584, b+568)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto ba
a2:
	if ef == 0 {
		goto G
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kt
	gR = Fn2518(m, b+664)
	a = m.M
	if gR == 0 {
		goto G
	}
	goto F
a3:
	gY = Fn2534(m, cx, cw)
	a = m.M
	C = gY
	goto a4
o:
	as = em<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto H
a5:
	if base.F64_ge(o, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto o
	}
b1:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	cB = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
b2:
	as = base.I64_extend_i32_u(cB) | -2212217395085312
	goto H
a6:
	ep = 9221120237041090560
	goto a7
O:
	gZ = 0
	cz = Fn2512(m, gZ, 4)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = cz + g0
	eq = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(o, float64(0))
	if uint64(eq) < 4294967296 {
		goto b3
	}
	cA = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cA
	cB = cz
	goto b2
b3:
	cA = 1
	goto b4
a8:
	er = -2243003720663040
	goto a9
bd:
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lQ
	Fn2643(m, b+4128, b+472, 68512, 1477448)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lS
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+1944))
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	lU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	c4 = b + 1800
	hP = 5
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5<<1)+uint32(_consts[5]))))
	a2 = c5 * 12
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[6])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[7])))
	if uint32(hQ) <= uint32(ai) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[6]))) = ai + c6
	hR = *(*int32)(unsafe.Add(a, _consts[8]))
	hS = 7
	*(*uint8)(unsafe.Add(a, uint32(hR+int32(uint32(ai)>>4)))) = uint8(hS)
	aj = ai
b6:
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(c4))) = base.F64_convert_i32_u(aj)
	hU = 0
	hV = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = hV + aj
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(hP)
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(hU)
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = 65536
	c7 = aj + 16
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto b7
	}
	c9 = c8
b8:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = c9
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+1800))
	h = c + base.I32_trunc_sat_f64_u(m6)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(lU)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(lT)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = eT
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eS
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = au
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = m5
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = aw
	hW = 5
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(hW)
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if da != 0 {
		goto b9
	}
	hX = 0
	hY = m.G0
	u = hY - 32
	m.G0 = u
	hZ = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[67])))
	a3 = Fn2603(m, H, H)
	a = m.M
	db = H << 3
	if db == hX {
		goto ca
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	h0 = *(*int32)(unsafe.Add(a, uint32(a4+a3)+4))
	base.MemoryCopy(m, a4+h0, a4+112272, db)
ca:
	if H < 1 {
		goto cb
	}
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = 112272
	a6 = h1
	a7 = h2
cc:
	eK = *(*int64)(unsafe.Add(a, uint32(a7+a5)))
	if eK&-8796093022208 != -1618481116086272 {
		dc = a7
		goto cd
	}
	h3 = Fn2612(m, base.I32_wrap_i64(eK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_convert_i32_u(h3)
	eL = 72
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = eL
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eL
	lV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = lV
	Fn2609(m, a3, a6, u)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, _consts[3]))
	dc = h4
cd:
	dd = a6 + 1
	if H != dd {
		a5 = a5 + 8
		a6 = dd
		a7 = dc
		goto cc
	}
cb:
	m.G0 = u + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1592)) = base.F64_convert_i32_u(a3)
	eM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eM
	lW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lY
	Fn1487(m, b+4128, b+456, 1285784, b+440)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
ce:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lZ
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mb
	Fn1713(m, b+4128, b+424, b+408, b+392)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = md
	goto bq
be:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ln
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = aw
	lo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lu
	hp = 5
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(cN<<1)+uint32(_consts[5]))))
	aU = cN * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6])))
	hq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7])))
	if uint32(hq) <= uint32(ad) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6]))) = ad + cO
	hr = *(*int32)(unsafe.Add(a, _consts[8]))
	hs = 7
	*(*uint8)(unsafe.Add(a, uint32(hr+int32(uint32(ad)>>4)))) = uint8(hs)
	ae = ad
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_u(ae)
	hu = 0
	hv = *(*int32)(unsafe.Add(a, _consts[3]))
	af = hv + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(hp)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(hu)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	cP = ae + 16
	cQ = 2147483647
	if uint32(cP) < uint32(cQ) {
		goto ch
	}
	cR = cQ
ci:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cR
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lw
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+1896))
	g = c + base.I32_trunc_sat_f64_u(mZ)
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = m0
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(lx)
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+1992))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = m1
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ly)
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+1976))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = m2
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(lz)
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+1928))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = m3
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(lA)
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = m4
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(lB)
	hw = 5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(hw)
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if cS != 0 {
		goto cj
	}
	hx = 0
	hy = m.G0
	t = hy - 32
	m.G0 = t
	hz = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[69])))
	aV = Fn2603(m, F, F)
	a = m.M
	cT = F << 3
	if cT == hx {
		goto ck
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	hA = *(*int32)(unsafe.Add(a, uint32(aW+aV)+4))
	base.MemoryCopy(m, aW+hA, aW+103344, cT)
ck:
	if F < 1 {
		goto cl
	}
	hB = 0
	hC = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = 103344
	aY = hB
	aZ = hC
cm:
	eA = *(*int64)(unsafe.Add(a, uint32(aZ+aX)))
	if eA&-8796093022208 != -1618481116086272 {
		cU = aZ
		goto cn
	}
	hD = Fn2612(m, base.I32_wrap_i64(eA))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_convert_i32_u(hD)
	eB = 72
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eB
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eB
	lC = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = lC
	Fn2609(m, aV, aY, t)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, _consts[3]))
	cU = hE
cn:
	cV = aY + 1
	if F != cV {
		aX = aX + 8
		aY = cV
		aZ = cU
		goto cm
	}
cl:
	m.G0 = t + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1624)) = base.F64_convert_i32_u(aV)
	eC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lF
	Fn1487(m, b+4128, b+280, 1066976, b+264)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
co:
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cX = 72
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cW<<1)+uint32(_consts[5]))))
	a0 = cW * 12
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6])))
	hG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	if uint32(hG) <= uint32(ag) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6]))) = ag + cY
	hH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(hH+int32(uint32(ag)>>4)))) = uint8(cX)
	G = ag
cq:
	ah = c + G
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lH
	cZ = b + 248
	p = *(*float64)(unsafe.Add(a, uint32(cZ)))
	eD = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	eE = eD + -1
	if 3 < uint64(eE) {
		goto p
	}
	switch base.I32_wrap_i64(eE) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto cr
	}
	eF = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(eF) {
		goto cs
	}
	eG = eF
ct:
	at = eG
P:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[3]))
	c3 = hM + G
	*(*int32)(unsafe.Add(a, uint32(c3))) = 1
	if at == 0 {
		goto cu
	}
	eI = at
cv:
	*(*int64)(unsafe.Add(a, uint32(c3+hL)+16)) = eI
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1608)) = base.F64_convert_i32_u(G)
	eJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lK
	Fn1167(m, b+4128, b+232, b+216)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lM
	goto bp
bf:
	hb = Fn2534(m, cF, 7)
	a = m.M
	ab = hb
	goto bg
bh:
	cI = cG
	goto bi
bj:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(cJ)
	goto bo
cf:
	ht = Fn2534(m, cO, 7)
	a = m.M
	ae = ht
	goto cg
ch:
	cR = cP
	goto ci
cj:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cS)
	goto co
cp:
	hI = Fn2534(m, cY, cX)
	a = m.M
	G = hI
	goto cq
p:
	at = eD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto P
cr:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cw
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto p
	}
cw:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	c2 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cx:
	at = base.I64_extend_i32_u(c2) | -2212217395085312
	goto P
cs:
	eG = 9221120237041090560
	goto ct
Q:
	hJ = 0
	c0 = Fn2512(m, hJ, 4)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = c0 + hK
	eH = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(p, float64(0))
	if uint64(eH) < 4294967296 {
		goto cy
	}
	c1 = 2
cz:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = c1
	c2 = c0
	goto cx
cy:
	c1 = 1
	goto cz
cu:
	eI = -2243003720663040
	goto cv
b5:
	hT = Fn2534(m, c6, 7)
	a = m.M
	aj = hT
	goto b6
b7:
	c9 = c7
	goto b8
b9:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(da)
	goto ce
br:
	al = base.I32_trunc_sat_f64_u(m7)
	goto bs
I:
	mg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mh
	Fn1556(m, b+4128, b+200, 98544, 1285856)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto bu
bv:
	v = base.I32_trunc_sat_f64_u(na)
	goto bw
J:
	mA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mD
	Fn1562(m, b+4128, b+24, 91784, b+8, 1286072, 1)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto c
bz:
	eR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR
	goto h
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aY, a, aZ, a0, L, d, l, a1, n, t, a2, N, O, P, a3, a4 int32
	var a5, a6, u, v, w, a7, Q, o, a8, p, x, a9, R, S, T, ba int32
	var e, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, U, q int32
	var bo, bp, bq, br, bs, V, h, bt, bu, bv, W, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, X, r, bL, bM, bN, bO int32
	var bP, Y, i, bQ, bR, bS, Z, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, y, z, A, b6, b7, b8, B, C, D int32
	var c, b9, ca, cb, cc, aa, ab, ac, ad, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, E, ae, cp, cq, cr, cs, af, ct, cu, cv, cw int64
	var cx, cy, cz, ag, cA, cB, cC, cD, ah, cE, ai, aj, ak, al, am, an int64
	var cF, cG, ao, ap, cH, cI, F, G, aq, ar, cJ, cK, cL, as, cM, cN int64
	var cO, cP, cQ, H, cR, cS, cT, cU, cV, j, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, at, au, de, av int64
	var df, dg, dh, di, dj, aw, ax, ay, az, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, aA, aB, aC, dC, dD int64
	var dE, dF, dG, aD, aE, aF, dH, dI, dJ, dK, dL, dM, dN, aG, dO, dP int64
	var dQ, dR, dS, I, dT, dU, dV, dW, dX, k, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aH, aI, eg, aJ int64
	var eh, ei, ej, ek, el, aK, aL, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aM int64
	var aN, aO, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aP int64
	var aQ, aR, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb int64
	var fc, fd, fe, ff, fg, fh, s, fi, aS, aT, fj, fk, aU, aV, f, fl float64
	var J, fm, fn, fo, aW, aX, g, fp, K, fq, fr, fs, ft, fu float64
	_, _ = bo, bL
	aY = m.G0
	a = aY - 3712
	m.G0 = a
	if 33030144 <= uint32(a+1648) {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aZ-(a+1648)) < 131073 {
		goto m
	}
	Fn935(m, a+1648)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
m:
	c = 0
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
	L = 0
	d = *(*int32)(unsafe.Add(b, _consts[3]))
	fc = *(*float64)(unsafe.Add(b, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if b9 == 7 {
		goto D
	}
	l = L
E:
	if l == 0 {
		n = L
		goto F
	}
	a1 = int32(*(*uint16)(unsafe.Add(b, uint32(d+l)+6)))
	n = a1
F:
	if n == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(b, uint32(d+n<<2&28)+uint32(_consts[70])))
	if int32(uint32(t)>>16) != n {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	N = d + a2
	O = t & 65535
	P = O << 3
	ca = int64(*(*uint8)(unsafe.Add(b, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ca
	fd = *(*float64)(unsafe.Add(b, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = fd
G:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aa
	Fn801(m, a+1632, a+1296)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(a)+1640))
	if a5 != 7 {
		goto o
	}
	fe = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	if base.I32_trunc_sat_f64_u(fe) != 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if a6 == 0 {
		goto H
	}
	ac = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ac
	cd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ce
	u = a + 16
	v = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if v < 6 {
		goto p
	}
	if v&2147483519 == 67 {
		goto p
	}
	ff = *(*float64)(unsafe.Add(b, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ff) != 0) != 0 {
		w = u
		goto I
	}
p:
	w = a
I:
	cf = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cg
b:
	m.G0 = a + 3712
	return
a:
	return
D:
	l = base.I32_trunc_sat_f64_u(fc)
	goto E
n:
	cb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cc
	Fn1556(m, a+3696, a+1312, 98544, 1287296)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto G
o:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ci
	Fn805(m, a+3696, a, a+1280)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ck
	Q = 0
	fg = *(*float64)(unsafe.Add(b, uint32(l3)))
	cl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if cl == 7 {
		goto J
	}
	o = Q
K:
	if o == 0 {
		p = Q
		goto L
	}
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(d+o)+6)))
	p = a8
L:
	if p == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(b, uint32(d+p<<2&28)+uint32(_consts[71])))
	if int32(uint32(x)>>16) != p {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	R = d + a9
	S = x & 65535
	T = S << 3
	cm = int64(*(*uint8)(unsafe.Add(b, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = cm
	fh = *(*float64)(unsafe.Add(b, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = fh
M:
	E = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = E
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = E
	s = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	e = base.I32_wrap_i64(E)
	if e == 72 {
		goto N
	}
	if e != 7 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto f
	}
O:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cq
	Fn1721(m, a+3696, a+1248)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cs
P:
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = 0
	af = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = af
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if ct != af {
		goto Q
	}
	fi = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_gt(fi, float64(0)) == 0 {
		goto f
	}
c:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cD
	Fn2643(m, a+3696, a+1072, 72672, 1287512)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ah
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cE
	if ah != 1 {
		goto r
	}
	fj = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_ne(fj, float64(9)) != 0 {
		goto r
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ai
	Fn2643(m, a+1552, a+1056, 103384, 1287584)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = al
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ak
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cG
	Fn1713(m, a+3696, a+1040, a+1024, a+1008)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
R:
	fk = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cL
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = fk
	as = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(as+-1) {
		goto S
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto s
	}
d:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aA
	Fn2643(m, a+3696, a+576, 97288, 1288016)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fn = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fn
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aC
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dG
	Fn1713(m, a+3696, a+560, a+544, a+528)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aE
	Fn2643(m, a+3696, a+512, 68136, 1288088)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	fo = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fo
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dL
	Fn1713(m, a+3696, a+496, a+480, a+464)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(l4))) = dN
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(aG+-1) {
		goto T
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto t
	}
e:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aM
	Fn2643(m, a+3696, a+112, 91768, 1288448)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fr
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aO
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eO
	Fn1713(m, a+3696, a+96, a+80, a+64)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b5 == 0 {
		goto U
	}
	eP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eS
	y = a + 48
	z = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if z < 6 {
		goto u
	}
	if z&2147483519 == 67 {
		goto u
	}
	fs = *(*float64)(unsafe.Add(b, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fs) != 0) != 0 {
		A = y
		goto V
	}
u:
	A = a + 32
V:
	eT = *(*int64)(unsafe.Add(b, uint32(A)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(A)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eU
	goto b
H:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto b
J:
	o = base.I32_trunc_sat_f64_u(fg)
	goto K
q:
	cn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = co
	Fn1556(m, a+3696, a+1264, 91784, 1287368)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto M
v:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aP
	Fn2643(m, a+3696, a+1168, 68136, 1288520)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = ft
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aR
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = e1
	Fn1713(m, a+3696, a+1152, a+1136, a+1120)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = e3
	b8 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b8 == 0 {
		goto W
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = e7
	B = a + 1104
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if C < 6 {
		goto w
	}
	if C&2147483519 == 67 {
		goto w
	}
	fu = *(*float64)(unsafe.Add(b, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fu) != 0) != 0 {
		D = B
		goto X
	}
w:
	D = a + 1088
X:
	e8 = *(*int64)(unsafe.Add(b, uint32(D)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = e9
	goto b
f:
	cy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cz
	Fn2643(m, a+1616, a+1200, 68024, 1287440)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(ag+-1) {
		goto Y
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto c
	}
	goto v
N:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	bc = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(s))))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(bc)
	goto P
Q:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cx
	bd = Fn2637(m, a+1232, a+1216)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == -1 {
		goto c
	}
	goto f
Y:
	if ag == 0 {
		goto c
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cB
	bg = Fn2518(m, a+1184)
	b = m.M
	if bg != 0 {
		goto v
	}
	goto c
r:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ao
	ap = 4680375258593624064
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ao
	Fn1541(m, a+1568, a+992, -1925467671)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cI
	Fn2643(m, a+3696, a+976, 103408, 1287656)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = F
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = F
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cK
	Fn1713(m, a+3696, a+960, a+944, a+928)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto R
s:
	U = base.I32_trunc_sat_f64_u(s)
	q = d + U
	bo = base.B2i32(e != 72)
	f = float64(0)
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = f
	if e != 72 {
		goto aa
	}
	bp = *(*int32)(unsafe.Add(b, uint32(q)))
	H = 1
	J = base.F64_convert_i32_u(bp)
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = J
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if cR != 1 {
		goto x
	}
	if H != 1 {
		goto x
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_lt(fm, J) == 0 {
		goto d
	}
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = f
	if e != 72 {
		goto ad
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto y
	}
	h = base.I32_trunc_sat_f64_u(f)
ae:
	if 2147483646 < uint32(h) {
		goto z
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(bt) <= uint32(h) {
		goto g
	}
	bu = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(bu) <= uint32(h) {
		goto g
	}
	bv = *(*int32)(unsafe.Add(b, uint32(q)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bv+h<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = j
h:
	au = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	de = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = de
	if base.I32_wrap_i64(au) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(U)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = av
	df = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = df
	Fn1614(m, a+1536, a+752, h)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
ag:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dh
i:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dj
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ax
	Fn2643(m, a+3696, a+736, 82112, 1287728)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ay
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dl
	Fn2643(m, a+1504, a+720, 68448, 1287800)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dn
	Fn2643(m, a+1488, a+704, 91808, 1287872)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dp
	Fn2643(m, a+1472, a+688, 91904, 1287944)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dr
	Fn816(m, a+1456, a+672)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dB
	Fn2470(m, a+3696, a+656, a+640, a+624, a+608, a+592)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = base.F64_add(f, float64(1))
	goto Z
S:
	if as == 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cN
	bn = Fn2518(m, a+912)
	b = m.M
	if bn == 0 {
		goto d
	}
	goto s
aa:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cP
	Fn1721(m, a+3696, a+896)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	fl = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	H = cQ
	J = fl
	goto ab
x:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cV
	br = Fn2637(m, a+880, a+864)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != -1 {
		goto d
	}
	goto ac
g:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = at
	goto h
ad:
	if e&-129 != 67 {
		goto ah
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c5
	Fn1117(m, a+3696, a+816, a+800)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c7
	goto i
y:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ai
	}
	V = 0
aj:
	h = V
	goto ae
ai:
	V = -1
	goto aj
z:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cZ
	Fn1714(m, a+3696, a+784, a+768)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c1
	goto i
af:
	if j&4398046511104 != 0 {
		W = a + 3696
		*(*int64)(unsafe.Add(b, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
ah:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = db
	Fn1714(m, a+3696, a+848, a+832)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dd
	goto i
t:
	X = base.I32_trunc_sat_f64_u(s)
	r = d + X
	bL = base.B2i32(e != 72)
	g = float64(0)
ak:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = g
	if e != 72 {
		goto al
	}
	bM = *(*int32)(unsafe.Add(b, uint32(r)))
	I = 1
	K = base.F64_convert_i32_u(bM)
am:
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = K
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if dT != 1 {
		goto A
	}
	if I != 1 {
		goto A
	}
	fq = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_lt(fq, K) == 0 {
		goto e
	}
an:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = g
	if e != 72 {
		goto ao
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_u(g)
ap:
	if 2147483646 < uint32(i) {
		goto C
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(bQ) <= uint32(i) {
		goto j
	}
	bR = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(bR) <= uint32(i) {
		goto j
	}
	bS = *(*int32)(unsafe.Add(b, uint32(r)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bS+i<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = k
k:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aI
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eg
	if base.I32_wrap_i64(aI) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_convert_i32_u(X)
	aJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aJ
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eh
	Fn1614(m, a+3696, a+288, i)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ej
ar:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = el
l:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aK
	Fn2643(m, a+3696, a+272, 82144, 1288160)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ep
	Fn2643(m, a+3696, a+256, 68448, 1288232)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = et
	Fn2643(m, a+3696, a+240, 91808, 1288304)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ex
	Fn2643(m, a+1440, a+224, 91904, 1288376)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ez
	Fn816(m, a+1424, a+208)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eJ
	Fn2470(m, a+3696, a+192, a+176, a+160, a+144, a+128)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto ak
T:
	if aG == 0 {
		goto e
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dP
	bK = Fn2518(m, a+448)
	b = m.M
	if bK == 0 {
		goto e
	}
	goto t
al:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dR
	Fn1721(m, a+3696, a+432)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	fp = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	I = dS
	K = fp
	goto am
A:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dX
	bO = Fn2637(m, a+416, a+400)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != -1 {
		goto e
	}
	goto an
j:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = aH
	goto k
ao:
	if e&-129 != 67 {
		goto as
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d7
	Fn1117(m, a+3696, a+352, a+336)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d9
	goto l
B:
	if base.F64_gt(g, float64(0)) != 0 {
		goto at
	}
	Y = 0
au:
	i = Y
	goto ap
at:
	Y = -1
	goto au
C:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d1
	Fn1714(m, a+3696, a+320, a+304)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d3
	goto l
aq:
	if k&4398046511104 != 0 {
		Z = a + 3696
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
as:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ed
	Fn1714(m, a+3696, a+384, a+368)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ef
	goto l
U:
	eV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eW
	goto b
W:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fb
	goto b
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c1, b, c2, c3, n, c4, c, j, c5, c6, c7, an, c8, c9, da, db int32
	var ao, dc, P, x, dd, de, e, ap, Q, df, dg, dh, aq, ar, di, dj int32
	var as, dk, dl, at, dm, dn, do, au, dp, av, dq, dr, ds, dt, aw, du int32
	var dv, dw, ax, dx, dy, dz, ay, dA, dB, dC, dD, az, dE, aA, dF, dG int32
	var dH, dI, D, y, dJ, q, aB, aC, dK, E, dL, dM, dN, aD, dO, dP int32
	var dQ, dR, d, z, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, R, d5, d6, aE, d7, aF, aG, aH, S, H, d8, d9, ea, F, I int32
	var aI, eb, aJ, ec, T, aK, aL, ed, ee, aM, ef, eg, eh, ei, ej, ek int32
	var el, em, en, aN, A, eo, ep, f, aO, U, eq, er, es, aP, et, V int32
	var aQ, eu, ev, aR, B, ew, ex, g, aS, W, ey, ez, eA, aT, eB, C int32
	var eC, eD, h, aU, X, eE, eF, eG, aV, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, aW, aX, aY, Y int32
	var J, e0, e1, e2, G, K, aZ, e3, a0, e4, Z, a1, a2, e5, e6, a3 int32
	var e7, e8, e9 int32
	var i, a4, a5, fa, fb, fc, fd, fe, ff, fg, fh, a6, a7, fi, fj, aa int64
	var fk, fl, a8, t, a9, ba, fm, fn, fo, fp, fq, bb, bc, fr, fs, bd int64
	var be, ft, fu, bf, fv, fw, fx, fy, fz, bg, bh, fA, fB, bi, bj, fC int64
	var fD, bk, bl, fE, fF, bm, bn, fG, fH, bo, bp, fI, fJ, bq, br, fK int64
	var fL, fM, fN, ab, fO, fP, fQ, ac, fR, bs, fS, fT, fU, fV, bt, fW int64
	var fX, fY, fZ, bu, f0, f1, f2, f3, f4, f5, f6, f7, f8, bv, bw, f9 int64
	var ga, gb, gc, gd, ge, bx, by, gf, gg, bz, bA, bB, gh, gi, bC, bD int64
	var gj, gk, ad, bE, bF, bG, gl, gm, gn, gp, bH, gq, gr, bI, bJ, gs int64
	var gt, gu, gv, bK, bL, gw, gx, gy, gz, bM, bN, gA, gB, bO, gC, gD int64
	var gE, gF, gG, gH, gI, bP, bQ, gJ, gK, gL, gM, gN, gO, bR, bS, bT int64
	var bU, bV, bW, bX, L, bY, r, bZ, b0, b1, gP, k, gQ, gR, gS, gT int64
	var b2, b3, b4, gU, gV, gW, gX, b5, gY, gZ, g0, b6, g1, g2, ae, g3 int64
	var b7, g4, g5, g6, g7, N, g8, g9, b8, u, b9, ca, ha, hb, hc, hd int64
	var he, cb, cc, hf, hg, cd, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, ce, v, cf, cg, hs, ht, hu, hv, hw, hx, hy, ch, w, ci, cj int64
	var hz, hA, hB, hC, hD, hE, ck, af, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, cl, cm, hO, hP, hQ, hR, hS, hT, cn, hU, hV, hW, hX, hY, ag int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ah, ai, ib, ic int64
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int64
	var iu, iv, iw, ix, co, cp, cq, iy, iz, iA, iB, iC, iD, iE, iF, iG int64
	var iH, iI, iJ, iK, cr, cs, ct, iL, iM, cu, cv, cw, cx, cy, cz, cA int64
	var cB, O, cC, s, cD, cE, cF, iN, l, iO, iP, iQ, iR int64
	var iS, iT, iU, iV, cG, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, cH float64
	var i6, cI, i7, cJ, cK, cL, cM, i8, i9, o, ja, cN, cO, jb, aj, jc float64
	var jd, cP, cQ, ak, cR, cS, cT, cU, je, jf, jg, cV, al, jh, ji, cW float64
	var cX, jj, cY, cZ, jk, jl, am, c0, jm, jn, jo, jp, p float64
	c1 = m.G0
	b = c1 - 5216
	m.G0 = b
	if 33030144 <= uint32(b+3152) {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c2-(b+3152)) < 131073 {
		goto r
	}
	Fn935(m, b+3152)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
r:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = i
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if n|128 == 195 {
		goto K
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	d = c4
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	cI = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = cI
	z = d + l1
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(z)+816)))
	i7 = *(*float64)(unsafe.Add(a, uint32(z)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ad
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bE
	Fn2643(m, b+3056, b+1104, 67016, 1472192)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bG
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gp
	Fn1713(m, b+3104, b+1088, b+1072, b+1056)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(bH+-1) {
		goto L
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) != 1 {
		goto j
	}
b:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	m.G0 = b + 5216
	return
a:
	return
k:
	aW = 72
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[5]))))
	Y = aX * 12
	J = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	if uint32(e0) <= uint32(J) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))) = J + aY
	e1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(J)>>4)))) = uint8(aW)
	G = J
N:
	K = c + G
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	cv = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cv
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cv
	aZ = b + 1344
	p = *(*float64)(unsafe.Add(a, uint32(aZ)))
	cx = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto l
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto O
	}
	cz = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cz) {
		goto P
	}
	cA = cz
Q:
	O = cA
s:
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[3]))
	a3 = e6 + G
	*(*int32)(unsafe.Add(a, uint32(a3))) = 1
	if O == 0 {
		goto R
	}
	cC = O
S:
	*(*int64)(unsafe.Add(a, uint32(a3+e5)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = s
	cD = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = s
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(G)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cF
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iN
	Fn798(m, b+3120, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = l
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iP
	Fn1015(m, b+2656, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iR
	Fn2530(m, b+1200)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cr == 0 {
		goto b
	}
	if cr != 7 {
		goto U
	}
	jp = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(jp) == 0 {
		goto b
	}
U:
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cs
	ct = 4680884332477284352
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cs
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iM
	Fn289(m, b+5200, l1, b+1872, b+1856)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto b
m:
	eS = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+912)) = uint8(eS)
	*(*int64)(unsafe.Add(a, uint32(z)+904)) = 4607182418800017408
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = in
	Fn1121(m, b+5200, b+192, b+176)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	if base.F64_eq(jm, float64(0)) != 0 {
		goto V
	}
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = is
	it = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = it
	Fn1716(m, b+5200, b+32, b+16, b)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto b
t:
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b3
	b4 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b4
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b3
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gX
	Fn1740(m, l7, b+848, b+832, b+816)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = cI
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(z)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b5
	ja = *(*float64)(unsafe.Add(a, uint32(z)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ja
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b5
	Fn1714(m, b+3040, b+800, b+784)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(b6+-1) {
		goto W
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) != 1 {
		goto n
	}
u:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ae
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(l3))) = g3
	if ae == 0 {
		goto X
	}
	if ae != 7 {
		goto v
	}
	jb = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(jb) != 0 {
		goto v
	}
X:
	b7 = 7
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	V = 7
	cb = b7
	cQ = float64(0)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	if V == 6 {
		goto Z
	}
	ak = float64(0)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ak
	if V != 6 {
		goto ab
	}
	cR = float64(0)
ac:
	aQ = 0
	cc = cb
	cS = ak
	cT = cR
	cU = cQ
ad:
	if base.F64_eq(cS, float64(0)) != 0 {
		goto ae
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hg
	Fn2643(m, b+5200, b+688, 82144, 1203128)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = je
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cd
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hp
	Fn2470(m, b+5200, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
ae:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aR != 33 {
		goto af
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hr
	B = b + 2288
	ew = 0
	ex = m.G0
	g = ex - 48
	m.G0 = g
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	jf = *(*float64)(unsafe.Add(a, uint32(b+592)))
	W = aS + base.I32_trunc_sat_f64_u(jf)
	ey = *(*int32)(unsafe.Add(a, uint32(W)))
	if ey == ew {
		goto ag
	}
	ez = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if ez != 0 {
		goto ah
	}
ag:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ce
f:
	cg = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cg
	hs = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = hs
	aT = base.I32_wrap_i64(cg)
	if aT == 33 {
		goto ai
	}
	if aT != 6 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665034322607079424
w:
	m.G0 = g + 48
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hw
	eB = Fn2624(m, b+576, 7560, 8)
	a = m.M
	al = base.F64_convert_i32_s(eB)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = al
	if base.F64_eq(al, float64(0)) != 0 {
		goto m
	}
	if aQ == 0 {
		cX = cT
		goto al
	}
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hy
	C = b + 2272
	eC = 0
	eD = m.G0
	h = eD - 48
	m.G0 = h
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	jh = *(*float64)(unsafe.Add(a, uint32(b+560)))
	X = aU + base.I32_trunc_sat_f64_u(jh)
	eE = *(*int32)(unsafe.Add(a, uint32(X)))
	if eE == eC {
		goto am
	}
	eF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if eF != 0 {
		goto an
	}
am:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ch
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ch
g:
	cj = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cj
	hz = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hz
	aV = base.I32_wrap_i64(cj)
	if aV == 33 {
		goto ao
	}
	if aV != 6 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(C))) = 4665034322607079424
x:
	m.G0 = h + 48
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hD
	eH = Fn2624(m, b+544, 7560, 8)
	a = m.M
	if eH != 0 {
		goto aq
	}
	cW = float64(1)
ar:
	cX = cW
al:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = cX
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hE
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ck
	jj = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.F64_eq(jj, float64(0)) != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(cc) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cU) != 0))
as:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = af
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hF
	if 1 < uint64(af+-1) {
		goto at
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) == 1 {
		goto y
	}
e:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ia
	Fn2643(m, b+5200, b+288, 82112, 1203344)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ij
	Fn2470(m, b+5200, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto b
o:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = b2
	goto t
au:
	Fn2532(m, 42, 67560)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn2532(m, 42, 67560)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aF = 72
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[5]))))
	S = aG * 12
	H = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	d8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(d8) <= uint32(H) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = H + aH
	d9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(H)>>4)))) = uint8(aF)
	F = H
ax:
	I = c + F
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	bR = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bR
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bR
	aI = b + 1584
	o = *(*float64)(unsafe.Add(a, uint32(aI)))
	bT = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	bU = bT + -1
	if 3 < uint64(bU) {
		goto p
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto ay
	}
	bV = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bV) {
		goto az
	}
	bW = bV
aA:
	L = bW
A:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = ee + F
	*(*int32)(unsafe.Add(a, uint32(aM))) = 1
	if L == 0 {
		goto aB
	}
	bY = L
aC:
	*(*int64)(unsafe.Add(a, uint32(aM+ed)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = r
	bZ = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = r
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(F)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b1
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gP
	Fn798(m, b+3120, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gR
	Fn1015(m, b+2512, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gT
	Fn2530(m, b+1440)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = c + l1
	d7 = 2
	*(*uint8)(unsafe.Add(a, uint32(aE)+912)) = uint8(d7)
	*(*int64)(unsafe.Add(a, uint32(aE)+904)) = 4607182418800017408
	goto b
aD:
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bP
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bP
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gK
	Fn1199(m, b+3104, b+1808, b+1792)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gO
	Fn846(m, b+5200, b+1776, b+1760)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto d
K:
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	iS = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = c + base.I32_trunc_sat_f64_u(iS)
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	switch c5 + -3 {
	case 0:
		goto aE
	default:
		d = c
		goto c
	case 2:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 8:
		goto aJ
	case 20:
		goto aK
	case 21:
		goto aL
	case 27:
		goto aM
	}
aN:
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bC
	bD = 4681069050430750720
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bD
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bC
	dR = Fn2625(m, b+1904, b+1888)
	a = m.M
	if dR != 0 {
		goto T
	}
	d = c
	goto c
aO:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bx
	by = 4681115229919117312
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = by
	gf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bx
	dP = Fn2625(m, b+1968, b+1952)
	a = m.M
	if dP == 0 {
		d = c
		goto c
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bz == 0 {
		goto b
	}
	if bz != 7 {
		goto aP
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(i6) == 0 {
		goto b
	}
aP:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bA
	bB = 4681222982058639360
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bA
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gi
	Fn289(m, b+5200, l1, b+1936, b+1920)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
aQ:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bv
	bw = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bw
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bv
	dN = Fn2625(m, b+1840, b+1824)
	a = m.M
	if dN == 0 {
		d = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aD&-129 != 67 {
		goto aR
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ge
	Fn846(m, b+5200, b+1744, b+1728)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto d
B:
	bq = 4681378013198155776
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = br
	fK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = br
	Fn1121(m, b+5200, b+1648, b+1632)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	if base.F64_eq(iY, float64(0)) != 0 {
		goto k
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fN
	Fn2643(m, b+3136, b+1616, 96648, 1202768)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ab
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fO
	if ab == 0 {
		goto d
	}
	if ab != 7 {
		goto aS
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(iZ) == 0 {
		goto d
	}
aS:
	fP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fQ
	Fn2643(m, b+5200, b+1600, 69488, 1202840)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ac
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fR
	if ac == 0 {
		goto aT
	}
	if ac != 7 {
		goto z
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.I32_trunc_sat_f64_u(i0) != 0 {
		goto z
	}
aT:
	bs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if bs == 0 {
		goto C
	}
	if bs != 7 {
		goto aU
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(i1) == 0 {
		goto C
	}
aU:
	fS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fT
	Fn2643(m, b+3120, b+1424, 96648, 1202912)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fV
aV:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fZ
	D = b + 1408
	y = b + 1392
	dJ = m.G0
	q = dJ - 32
	m.G0 = q
	bu = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if bu != 1 {
		goto aW
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	i2 = *(*float64)(unsafe.Add(a, uint32(D)))
	i3 = *(*float64)(unsafe.Add(a, uint32(y)))
	E = base.B2i32(f0 == 1) & base.F64_eq(i2, i3)
q:
	m.G0 = q + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	if E != 0 {
		goto aX
	}
	cH = float64(1)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = cH
	if E != 0 {
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dL == 0 {
		goto av
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f8
	Fn1562(m, b+3104, b+1376, 92344, b+1360, 1202984, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto d
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	aA = base.B2i32(uint32(P&-5) < 3) | base.B2i32(P&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(aA)
	if aA != 0 {
		goto k
	}
	goto B
aE:
	if n != 195 {
		goto a0
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	az = dC
a1:
	if az != 114 {
		d = c
		goto c
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bo
	bp = 4679439574198386688
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bp
	fI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bo
	dE = Fn2625(m, b+2224, b+2208)
	a = m.M
	if dE == 0 {
		d = c
		goto c
	}
	goto b
aI:
	if n != 195 {
		goto a2
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	ay = dy
a3:
	if ay != 105 {
		d = c
		goto c
	}
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bk
	bl = 4681082244570284032
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bl
	fE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bk
	dA = Fn2625(m, b+2192, b+2176)
	a = m.M
	if dA != 0 {
		goto b
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bm
	bn = 4681092140174934016
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bn
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bm
	dB = Fn2625(m, b+2160, b+2144)
	a = m.M
	if dB == 0 {
		d = c
		goto c
	}
	goto b
aL:
	if n != 195 {
		goto a4
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	ax = dv
a5:
	if ax != 115 {
		d = c
		goto c
	}
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bi
	bj = 4681126774791208960
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bj
	fC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bi
	dx = Fn2625(m, b+2128, b+2112)
	a = m.M
	if dx == 0 {
		d = c
		goto c
	}
	goto b
aM:
	if n != 195 {
		goto a6
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	aw = ds
a7:
	if aw != 115 {
		d = c
		goto c
	}
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bg
	bh = 4681124026012139520
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bh
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bg
	du = Fn2625(m, b+2096, b+2080)
	a = m.M
	if du == 0 {
		d = c
		goto c
	}
	goto b
aG:
	if n != 195 {
		goto a8
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	au = dn
a9:
	if au != 111 {
		d = c
		goto c
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bd
	be = 4681098737244700672
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = be
	ft = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bd
	dp = Fn2625(m, b+2064, b+2048)
	a = m.M
	if dp == 0 {
		d = c
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bf == 0 {
		goto b
	}
	if bf != 7 {
		goto ba
	}
	iW = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(iW) == 0 {
		goto b
	}
ba:
	av = c + l1
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(av)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fv
	iX = *(*float64)(unsafe.Add(a, uint32(av)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = iX
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dq == 0 {
		goto au
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fz
	Fn1562(m, b+3088, b+2032, 93920, b+2016, 1203056, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
aJ:
	if n != 195 {
		goto bb
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	at = dk
bc:
	switch at&65535 + -111 {
	case 0:
		goto aO
	default:
		d = c
		goto c
	case 5:
		goto bd
	}
aH:
	if n != 195 {
		goto be
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	as = di
bf:
	switch as&65535 + -99 {
	case 0:
		goto aQ
	default:
		d = c
		goto c
	case 12:
		goto aN
	}
aK:
	if n != 195 {
		goto bg
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	ao = da
bh:
	if ao != 100 {
		d = c
		goto c
	}
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a6
	a7 = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a7
	fi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a6
	dc = Fn2625(m, b+1712, b+1696)
	a = m.M
	if dc == 0 {
		d = c
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aa == 0 {
		goto d
	}
	if aa != 7 {
		goto bi
	}
	iT = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(iT) == 0 {
		goto d
	}
bi:
	P = base.I32_wrap_i64(aa)
	if P != 33 {
		goto aZ
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fl
	x = b + 2768
	dd = 0
	de = m.G0
	e = de - 48
	m.G0 = e
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	iU = *(*float64)(unsafe.Add(a, uint32(b+1680)))
	Q = ap + base.I32_trunc_sat_f64_u(iU)
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if df == dd {
		goto bj
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if dg != 0 {
		goto bk
	}
bj:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a8
h:
	ba = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ba
	fm = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fm
	aq = base.I32_wrap_i64(ba)
	if aq == 33 {
		goto bl
	}
	if aq != 6 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665034322607079424
D:
	m.G0 = e + 48
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fq
	ar = Fn2624(m, b+1664, 7576, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	if ar != 0 {
		goto bn
	}
	cG = float64(1)
bo:
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = cG
	if ar != 0 {
		goto B
	}
	goto k
aF:
	if n != 195 {
		goto bp
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	an = c6
bq:
	if an != 115 {
		d = c
		goto c
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = a4
	a5 = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = a5
	fa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a4
	c8 = Fn2625(m, b+1184, b+1168)
	a = m.M
	if c8 == 0 {
		d = c
		goto c
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fh
	Fn625(m, b+5200, l1, b+1152, b+1136, b+1120)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
bp:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	an = c7
	goto bq
bg:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ao = db
	goto bh
bk:
	dh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(a, uint32(ap+dh)))
	if t == 0 {
		a9 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = a9
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = a9
		goto h
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = t
		goto h
	}
	if t&4398046511104 != 0 {
		Fn2513(m, e+32, t)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto h
bm:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665051914793123840
	goto D
bl:
	fn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fo
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	iV = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iV))
	goto D
bn:
	cG = float64(0)
	goto bo
be:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	as = dj
	goto bf
bb:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	at = dl
	goto bc
bd:
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bb
	bc = 4681118528454000640
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bc
	fr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bb
	dm = Fn2625(m, b+2000, b+1984)
	a = m.M
	if dm == 0 {
		d = c
		goto c
	}
	goto b
a8:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	au = do
	goto a9
a6:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aw = dt
	goto a7
a4:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ax = dw
	goto a5
a2:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ay = dz
	goto a3
a0:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	az = dD
	goto a1
C:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bt
	goto aV
aW:
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aC = base.I32_wrap_i64(bu)
	if aC&-129 != 67 {
		goto br
	}
	if aB&-129 == 67 {
		f1 = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = f1
		f2 = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = f2
		f3 = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(q))) = f3
		f4 = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = f4
		dK = Fn2625(m, q+16, q)
		a = m.M
		E = dK
		goto q
	}
br:
	if aC != aB {
		E = 0
		goto q
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(D)))
	i5 = *(*float64)(unsafe.Add(a, uint32(y)))
	E = base.B2i32(base.I32_trunc_sat_f64_u(i4) == base.I32_trunc_sat_f64_u(i5))
	goto q
aX:
	cH = float64(0)
	goto aY
aR:
	switch aD + -1 {
	case 0, 3:
		goto aD
	default:
		goto b
	}
j:
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bJ
	gs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bI
	Fn1714(m, b+2400, b+1024, b+1008)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gv
	dW = Fn2624(m, b+992, 96968, 1)
	a = m.M
	if dW == 0 {
		goto m
	}
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bK
	bL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bL
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bK
	Fn1714(m, b+2368, b+976, b+960)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gz
	dY = Fn2624(m, b+944, 96984, 1)
	a = m.M
	if dY == 0 {
		goto m
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bM
	bN = 4681227380105150464
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bN
	gA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bM
	Fn1741(m, l6, b+928, b+912)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bO+-1) {
		goto bs
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l6)))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto E
	}
	goto o
L:
	if bH == 0 {
		goto j
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gr
	dU = Fn2518(m, b+1040)
	a = m.M
	if dU != 0 {
		goto b
	}
	goto j
E:
	d1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d1 != 72 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	i8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(i8))))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(d2)
	R = b + 3072
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_add(i9, float64(-7))
	goto t
bs:
	if bO == 0 {
		goto o
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gD
	d0 = Fn2518(m, b+896)
	a = m.M
	if d0 == 0 {
		goto o
	}
	goto E
bt:
	gE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gF
	Fn1721(m, b+3072, b+880)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if gG == 1 {
		R = b + 3072
		goto F
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gI
	Fn1032(m, b+5200, b+864)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	R = b + 5200
	goto F
aw:
	ea = Fn2534(m, aH, aF)
	a = m.M
	F = ea
	goto ax
p:
	L = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto A
ay:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto p
	}
bu:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bv:
	L = base.I64_extend_i32_u(aL) | -2212217395085312
	goto A
az:
	bW = 9221120237041090560
	goto aA
G:
	eb = 0
	aJ = Fn2512(m, eb, 4)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, _consts[3]))
	T = aJ + ec
	bX = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(o, float64(0))
	if uint64(bX) < 4294967296 {
		goto bw
	}
	aK = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aK
	aL = aJ
	goto bv
bw:
	aK = 1
	goto bx
aB:
	bY = -2243003720663040
	goto aC
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	goto u
W:
	if b6 == 0 {
		goto n
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g2
	em = Fn2518(m, b+768)
	a = m.M
	if em != 0 {
		goto u
	}
	goto n
v:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g7
	Fn1714(m, b+5200, b+752, b+736)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l3))) = aj
	aN = base.I32_wrap_i64(N)
	if aN != 33 {
		V = aN
		cb = N
		cQ = aj
		goto Y
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g9
	A = b + 2304
	eo = 0
	ep = m.G0
	f = ep - 48
	m.G0 = f
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	jc = *(*float64)(unsafe.Add(a, uint32(b+720)))
	U = aO + base.I32_trunc_sat_f64_u(jc)
	eq = *(*int32)(unsafe.Add(a, uint32(U)))
	if eq == eo {
		goto by
	}
	er = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if er != 0 {
		goto bz
	}
by:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = b8
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = b8
i:
	ca = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ca
	ha = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ha
	aP = base.I32_wrap_i64(ca)
	if aP == 33 {
		goto bA
	}
	if aP != 6 {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665034322607079424
H:
	m.G0 = f + 48
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = he
	et = Fn2624(m, b+704, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	cP = base.F64_convert_i32_s(et)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = cP
	aQ = 1
	cc = N
	cS = cP
	cT = float64(1)
	cU = aj
	goto ad
bz:
	es = *(*int32)(unsafe.Add(a, uint32(U)+4))
	u = *(*int64)(unsafe.Add(a, uint32(aO+es)))
	if u == 0 {
		b9 = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = b9
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = b9
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = u
		goto i
	}
	if u&4398046511104 != 0 {
		Fn2513(m, f+32, u)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
bB:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665051914793123840
	goto H
bA:
	hb = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hc
	Fn1314(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	jd = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jd))
	goto H
Z:
	ak = float64(1)
	goto aa
ab:
	cR = float64(1)
	goto ac
af:
	if aR == 6 {
		goto bC
	}
	cV = float64(0)
bD:
	al = cV
	goto ak
ah:
	eA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	v = *(*int64)(unsafe.Add(a, uint32(aS+eA)))
	if v == 0 {
		cf = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = cf
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = cf
		goto f
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = v
		goto f
	}
	if v&4398046511104 != 0 {
		Fn2513(m, g+32, v)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto f
aj:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665051914793123840
	goto w
ai:
	ht = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hu
	Fn1314(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	jg = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jg))
	goto w
bC:
	cV = float64(1)
	goto bD
an:
	eG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = *(*int64)(unsafe.Add(a, uint32(aU+eG)))
	if w == 0 {
		ci = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = ci
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = ci
		goto g
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = w
		goto g
	}
	if w&4398046511104 != 0 {
		Fn2513(m, h+32, w)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto g
ap:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(C))) = 4665051914793123840
	goto x
ao:
	hA = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hB
	Fn1314(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	ji = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ji))
	goto x
aq:
	cW = float64(0)
	goto ar
y:
	hI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hN
	Fn1121(m, b+5200, b+512, b+496)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	jk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	if base.F64_eq(jk, float64(0)) != 0 {
		goto bE
	}
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cm
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cm
	Fn1716(m, b+5200, b+336, b+320, b+304)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto e
at:
	if af == 0 {
		goto e
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hH
	eI = Fn2518(m, b+528)
	a = m.M
	if eI == 0 {
		goto e
	}
	goto y
bE:
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hT
	Fn2643(m, b+5200, b+480, 97112, 1203200)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	jl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = jl
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hY
	Fn1713(m, b+5200, b+464, b+448, b+432)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = am
	if 1 < uint64(ag+-1) {
		goto bF
	}
	c0 = float64(0)
	if base.F64_gt(am, c0)|base.F64_lt(am, c0) != 1 {
		goto e
	}
bG:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h2
	Fn2643(m, b+2976, b+400, 93352, 1203272)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h8
	Fn1713(m, b+5200, b+384, b+368, b+352)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto e
bF:
	if ag == 0 {
		goto e
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h0
	eN = Fn2518(m, b+416)
	a = m.M
	if eN == 0 {
		goto e
	}
	goto bG
V:
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eV != 2 {
		goto I
	}
	jn = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(jn) != 1 {
		goto I
	}
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ix
	Fn2643(m, b+5200, b+112, 86200, 1203416)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jo
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cp
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	Fn1720(m, b+5200, b+96, b+80, b+64, b+48)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iE
	goto b
I:
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iK
	Fn843(m, b+3056, l1, b+160, b+144, b+128)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto b
M:
	e2 = Fn2534(m, aY, aW)
	a = m.M
	G = e2
	goto N
l:
	O = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto s
O:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto l
	}
bH:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bI:
	O = base.I64_extend_i32_u(a2) | -2212217395085312
	goto s
P:
	cA = 9221120237041090560
	goto Q
J:
	e3 = 0
	a0 = Fn2512(m, e3, 4)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = a0 + e4
	cB = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(p, float64(0))
	if uint64(cB) < 4294967296 {
		goto bJ
	}
	a1 = 2
bK:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a1
	a2 = a0
	goto bI
bJ:
	a1 = 1
	goto bK
R:
	cC = -2243003720663040
	goto S
}
func Fn1119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, c9, ah, da, db, ba, ay, x, dc, y, K, bb, bc, bd, dd int64
	var be, z, bf, bg, bh, de, df, dg, dh, A, di, ai, dj, dk, bi, bj int64
	var bk, aj, dl, dm, bl, bm, ak, dn, do, dp, dq, bn, dr, ds, bo, dt int64
	var du, L, N, dv, dw, bp, B, bq, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, br, bs, bt, az, dH, bu, C, bv, bw, dI, dJ, dK, dL, bx int64
	var D, by, bz, E, bA, bB, dM, dN, dO, dP, bC, F, bD, bE, dQ, dR int64
	var dS, dT, bF, G, bG, bH, dU, dV, dW, dX, dY, dZ, d0, bI, H, bJ int64
	var d1, d2, bK, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bL int64
	var bM, bN, aA, ef, aB, eg, eh, bO, ei, ej, ek, bP, I, bQ, bR, el int64
	var em, en, eo, bS, ep, eq, er, bT, es, et, eu, ev, bU, bV, bW, bX int64
	var bY, ew, ex, bZ, b0, ey int64
	var ez, b, g, h, d, eA, eB, eC, b1, eD, O, eE, eF, b2, eG, P int32
	var eH, eI, b3, b4, b5, b6, b7, eJ, aC, eK, eL, eM, b8, eN, eO, eP int32
	var eQ, b9, eR, J, eS, eT, eU, eV, eW, eX, aD, eY, eZ, e0, ca, cb int32
	var cc, f, cd, Q, e1, e2, e3, ce, l, cf, cg, aE, e4, e5, e6, e7 int32
	var e8, R, ch, e9, fa, ci, aF, cj, S, i, ck, cl, T, n, cm, aG int32
	var fb, fc, fd, fe, o, cn, co, aH, ff, fg, fh, cp, cq, aI, cr, U int32
	var p, cs, aJ, fi, fj, fk, fl, aK, ct, V, q, cu, aL, fm, fn, fo int32
	var fp, cv, cw, aM, al, fq, fr, fs, ft, W, fu, cx, am, cy, cz, X int32
	var r, cA, aN, fv, fw, fx, fy, cB, Y, s, cC, aO, fz, fA, fB, fC int32
	var cD, fD, cE, an, fE, ao, ap, cF, ac, cG, cH, ad, cI, aP, fF, cJ int32
	var aQ, aq, cK, ae, cL, cM, fG, cN, ar, fH, as, at, cO, af, cP, cQ int32
	var ag, aR, fI, aS, aT, fJ, cR, aU, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, aV, au, fK, fL, fM, aW, aX, fN, fO, fP, fQ, c1, Z, t, c2 int32
	var aY, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, aZ, a0, c3, a1, f1, u, f2, j, f3, a2, a3, c4, a4, f4 float64
	var k, a5, f5, aa, a6, a7, a8, c, c5, f6, ab, f7, f8, f9, av, aw float64
	var ga, ax, v, c6, c7, a9, gb, gc, c8, gd float64
	e = 0
	ez = m.G0
	b = ez - 1280
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	fZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(fZ)
	d = g + h
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eA) < 3 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eB) < 3 {
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int64)(unsafe.Add(a, uint32(g+eC)+16))
	if w == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(w) {
		goto R
	}
	a0 = base.F64_reinterpret_i64(w)
S:
	c3 = float64(0)
	if base.F64_gt(a0, c3)|base.F64_lt(a0, c3) == 1 {
		goto y
	}
c:
	a1 = float64(0)
	ay = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != 0 {
		goto T
	}
	y = ay
	P = O
	u = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = u
	if uint32(P) < 4 {
		j = a1
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eH) < 4 {
		j = a1
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int64)(unsafe.Add(a, uint32(g+eI)+24))
	if K == 0 {
		j = a1
		goto e
	}
	if 18444492273895866367 < uint64(K) {
		goto U
	}
	j = base.F64_reinterpret_i64(K)
e:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto z
	}
	b6 = base.I32_trunc_sat_f64_s(j)
V:
	switch b6 {
	case 0:
		goto W
	default:
	case 4:
		goto X
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	Fn1442(m, b+1136, b+80)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eO) < 3 {
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eP) < 3 {
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int64)(unsafe.Add(a, uint32(g+eQ)+16))
	if A == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(A) {
		goto Y
	}
	a3 = base.F64_reinterpret_i64(A)
Z:
	c4 = float64(0)
	if base.F64_gt(a3, c4)|base.F64_lt(a3, c4) == 1 {
		goto A
	}
f:
	bV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bV
	bW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	Fn2609(m, h, 2, b+48)
	a = m.M
	bX = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ex
	Fn1170(m, b+1264, b+32, b+16, 344506837)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bZ
	b0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b0
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	Fn2609(m, h, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	*(*float64)(unsafe.Add(a, uint32(l0))) = gd
b:
	m.G0 = b + 1280
	return
y:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
aa:
	if ah == 0 {
		goto c
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = db
	eD = Fn2518(m, b+752)
	a = m.M
	if eD == 0 {
		goto c
	}
	goto y
R:
	if w&4398046511104 == 0 {
		goto ab
	}
	b1 = b + 1264
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aZ = f0
	ah = c9
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ah
	if 1 < uint64(ah+-1) {
		goto aa
	}
	a0 = aZ
	goto S
ab:
	aZ = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	ah = int64(uint64(w)>>43) & 255
	goto ac
T:
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eE == 0 {
		y = ay
		P = O
		u = float64(0)
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int64)(unsafe.Add(a, uint32(g+eF)))
	if base.B2i32(x == 0) != 0 {
		y = ay
		P = O
		u = float64(0)
		goto d
	}
	if !(18444492273895866367 < uint64(x)) {
		y = 1
		P = O
		u = base.F64_reinterpret_i64(x)
		goto d
	}
	if x&4398046511104 != 0 {
		b2 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		eG = *(*int32)(unsafe.Add(a, uint32(d)))
		dc = *(*int64)(unsafe.Add(a, uint32(b)+1272))
		f1 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		y = dc
		P = eG
		u = f1
		goto d
	}
	y = int64(uint64(x)>>43) & 255
	P = O
	u = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto d
U:
	if K&4398046511104 != 0 {
		b3 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		f2 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		j = f2
		goto e
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto e
z:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ad
	}
	b4 = 2147483647
ae:
	if base.F64_ne(j, j) != 0 {
		goto af
	}
	b5 = b4
ag:
	b6 = b5
	goto V
ad:
	b4 = -2147483648
	goto ae
af:
	b5 = 0
	goto ag
W:
	J = base.I32_wrap_i64(y)
	if J != 38 {
		goto ah
	}
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	Fn2609(m, h, 2, b+256)
	a = m.M
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	eS = Fn2473(m, b+240, b+224, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS == 0 {
		goto ai
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto b
X:
	bb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bb
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	Fn2609(m, h, 2, b+128)
	a = m.M
	b7 = base.I32_trunc_sat_f64_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(b7)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	Fn1520(m, b+1184, b+112)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aC = g + b7
	eK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(eK) < 3 {
		goto aj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if 2 < uint32(eL) {
		goto ak
	}
aj:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = be
n:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	Fn2609(m, h, 2, b+96)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto b
a:
	return
ak:
	eM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	z = *(*int64)(unsafe.Add(a, uint32(g+eM)+16))
	if z == 0 {
		bf = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bf
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bf
		goto n
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = z
		goto n
	}
	if z&4398046511104 != 0 {
		b8 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto n
A:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
al:
	if ai == 0 {
		goto f
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	eR = Fn2518(m, b+64)
	a = m.M
	if eR == 0 {
		goto f
	}
	goto A
Y:
	if A&4398046511104 == 0 {
		goto am
	}
	b9 = b + 1264
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	di = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	a2 = f3
	ai = di
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ai
	if 1 < uint64(ai+-1) {
		goto al
	}
	a3 = a2
	goto Z
am:
	a2 = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	ai = int64(uint64(A)>>43) & 255
	goto an
ah:
	a4 = float64(0)
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eY) < 2 {
		k = a4
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eZ) < 2 {
		k = a4
		goto g
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int64)(unsafe.Add(a, uint32(g+e0)+8))
	if L == 0 {
		k = a4
		goto g
	}
	if 18444492273895866367 < uint64(L) {
		goto ao
	}
	k = base.F64_reinterpret_i64(L)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto B
	}
	f = base.I32_trunc_sat_f64_s(k)
ap:
	if 1 < uint32(J+-11) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 72
	cd = g + base.I32_trunc_sat_f64_u(u)
	Q = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(Q)
	a5 = float64(0)
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e1) < 8 {
		aa = a5
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e2) < 8 {
		aa = a5
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int64)(unsafe.Add(a, uint32(g+e3)+56))
	if N == 0 {
		aa = a5
		goto h
	}
	if 18444492273895866367 < uint64(N) {
		goto ar
	}
	aa = base.F64_reinterpret_i64(N)
h:
	if Q == base.I32_trunc_sat_f64_u(aa) {
		R = f
		goto as
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dw
	l = b + 1152
	cf = 7
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = cg + h
	e4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(e4) <= uint32(cf) {
		goto at
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(cf) < uint32(e5) {
		goto au
	}
at:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(l))) = bp
o:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dA
	e7 = Fn1600(m, b+528, b+512, f)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dC
	Fn2609(m, h, 7, b+496)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dE
	R = e7
as:
	a6 = base.F64_convert_i32_s(R)
	ch = g + Q
	e9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	a7 = base.F64_convert_i32_u(e9)
	if base.F64_lt(a6, a7) == 0 {
		i = R
		c = a6
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ci = g + fa
	dF = *(*int64)(unsafe.Add(a, uint32(ci+R<<3)))
	if dF != -1 {
		i = R
		c = a6
		goto t
	}
	aF = R
av:
	cj = aF + 1
	if cj < aF {
		goto aw
	}
	S = cj
ax:
	a8 = base.F64_convert_i32_s(S)
	if base.F64_lt(a8, a7) == 0 {
		i = S
		c = a8
		goto t
	}
	dG = *(*int64)(unsafe.Add(a, uint32(ci+S<<3)))
	if dG == -1 {
		aF = S
		goto av
	}
	i = S
	c = a8
t:
	if base.F64_ge(c, a7) == 0 {
		goto ay
	}
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	Fn2609(m, h, 2, b+480)
	a = m.M
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto b
ai:
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bm
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	Fn2609(m, h, 2, b+208)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ak
	Fn2474(m, b+1264, b+192)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dq
	eV = Fn2475(m, b+176)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto az
	}
	aD = b + 1264
aA:
	dt = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto b
az:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bn
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ds
	bo = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	Fn1170(m, b+1248, b+160, b+144, 344506837)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aD = b + 1248
	goto aA
ao:
	if L&4398046511104 != 0 {
		ca = b + 1264
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		f4 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		k = f4
		goto g
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto g
B:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aB
	}
	cb = 2147483647
aC:
	if base.F64_ne(k, k) != 0 {
		goto aD
	}
	cc = cb
aE:
	f = cc
	goto ap
aB:
	cb = -2147483648
	goto aC
aD:
	cc = 0
	goto aE
aq:
	if 11 < uint32(J+-80) {
		goto aF
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eb
	cD = b + 736
	fD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[3]))
	f9 = *(*float64)(unsafe.Add(a, uint32(cD)))
	an = cE + base.I32_trunc_sat_f64_u(f9)
	fE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(cE+(fE-ao)+-4)))
	if fD <= ap {
		goto aG
	}
	aq = -1
u:
	if aq <= -1 {
		goto aH
	}
aF:
	cK = base.I32_trunc_sat_f64_u(u)
	ae = g + cK
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cL != -1 {
		aU = cL
		goto aI
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ed
	cM = b + 720
	aw = float64(0)
	fG = 0
	cN = *(*int32)(unsafe.Add(a, _consts[3]))
	ga = *(*float64)(unsafe.Add(a, uint32(cM)))
	ar = cN + base.I32_trunc_sat_f64_u(ga)
	fH = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	at = *(*int32)(unsafe.Add(a, uint32(cN+(fH-as)+-4)))
	if at < fG {
		v = aw
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if -1 < cO {
		aT = cO
		goto C
	}
	ee = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	af = base.I32_wrap_i64(ee)
	if 83 <= af {
		goto aJ
	}
	ag = 1
v:
	aR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if -1 < aR {
		goto aK
	}
	if at < as {
		v = aw
		goto p
	}
	ax = base.F64_floor(base.F64_div(base.F64_convert_i32_s(at-as), base.F64_convert_i32_u(ag)))
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto D
	}
	aS = base.I32_trunc_sat_f64_s(ax)
aL:
	if aS < 0 {
		v = aw
		goto p
	}
	aT = aS
C:
	v = base.F64_convert_i32_u(aT)
p:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto E
	}
	cR = base.I32_trunc_sat_f64_s(v)
aM:
	aU = cR
aI:
	if f < aU {
		goto aN
	}
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bL
	bM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bL
	Fn2609(m, h, 2, b+704)
	a = m.M
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto b
ar:
	if N&4398046511104 != 0 {
		ce = b + 1264
		*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		f5 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		aa = f5
		goto h
	}
	aa = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto h
au:
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	B = *(*int64)(unsafe.Add(a, uint32(cg+e6+56)))
	if B == 0 {
		bq = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bq
		*(*int64)(unsafe.Add(a, uint32(l))) = bq
		goto o
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = B
		goto o
	}
	if B&4398046511104 != 0 {
		Fn2513(m, l, B)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto o
aw:
	S = 2147483647
	goto ax
ay:
	ck = 1
	c5 = base.F64_convert_i32_s(i + ck)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c5
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	dH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dH
	Fn2609(m, h, ck, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c5
	if J != 11 {
		goto aO
	}
	if -1 < i {
		T = i
		goto aP
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto aQ
	}
	cl = 0
aR:
	T = cl
aP:
	if 2147483646 < uint32(T) {
		goto F
	}
	if base.F64_ne(c, base.F64_convert_i32_u(T)) != 0 {
		goto F
	}
	n = b + 1264
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = cm + Q
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(fb) <= uint32(T) {
		goto aS
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(T) < uint32(fc) {
		goto aT
	}
aS:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(n))) = bu
i:
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	*(*float64)(unsafe.Add(a, uint32(l0))) = f6
	goto b
aO:
	o = b + 1264
	cn = 6
	co = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = co + h
	ff = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(ff) <= uint32(cn) {
		goto aU
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(cn) < uint32(fg) {
		goto aV
	}
aU:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(o))) = bx
q:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aI = base.I32_trunc_sat_f64_s(ab)
aW:
	if aI != 1 {
		goto aX
	}
	if -1 < i {
		U = i
		goto aY
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto aZ
	}
	cr = 0
a0:
	U = cr
aY:
	if 2147483646 < uint32(U) {
		goto H
	}
	if base.F64_ne(c, base.F64_convert_i32_u(U)) != 0 {
		goto H
	}
	p = b + 1264
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = cs + Q
	fi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(fi) <= uint32(U) {
		goto a1
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(U) < uint32(fj) {
		goto a2
	}
a1:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(p))) = bz
j:
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	*(*float64)(unsafe.Add(a, uint32(l0))) = f7
	goto b
aQ:
	cl = -1
	goto aR
F:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	dK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	Fn1152(m, b+1264, b+288, b+272)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto i
aT:
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	C = *(*int64)(unsafe.Add(a, uint32(cm+fd+T<<3)))
	if C == 0 {
		bv = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bv
		*(*int64)(unsafe.Add(a, uint32(n))) = bv
		goto i
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = C
		goto i
	}
	if C&4398046511104 != 0 {
		Fn2513(m, n, C)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto i
aV:
	fh = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	D = *(*int64)(unsafe.Add(a, uint32(co+fh+48)))
	if D == 0 {
		by = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = by
		*(*int64)(unsafe.Add(a, uint32(o))) = by
		goto q
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto q
	}
	if D&4398046511104 != 0 {
		Fn2513(m, o, D)
		a = m.M
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto q
G:
	if base.F64_lt(ab, float64(0)) != 0 {
		goto a3
	}
	cp = 2147483647
a4:
	if base.F64_ne(ab, ab) != 0 {
		goto a5
	}
	cq = cp
a6:
	aI = cq
	goto aW
a3:
	cp = -2147483648
	goto a4
a5:
	cq = 0
	goto a6
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	aK = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(aK)
	if aI != 2 {
		goto a7
	}
	if -1 < i {
		V = i
		goto a8
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto a9
	}
	ct = 0
ba:
	V = ct
a8:
	if 2147483646 < uint32(V) {
		goto I
	}
	if base.F64_ne(c, base.F64_convert_i32_u(V)) != 0 {
		goto I
	}
	q = b + 1264
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = cu + aK
	fm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(fm) <= uint32(V) {
		goto bb
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(V) < uint32(fn) {
		goto bc
	}
bb:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(q))) = bC
k:
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dT
	*(*float64)(unsafe.Add(a, uint32(l0))) = f8
	goto b
aZ:
	cr = -1
	goto a0
H:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	dO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dO
	Fn1152(m, b+1264, b+320, b+304)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto j
a2:
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cs+fk+U<<3)))
	if E == 0 {
		bA = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bA
		*(*int64)(unsafe.Add(a, uint32(p))) = bA
		goto j
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = E
		goto j
	}
	if E&4398046511104 != 0 {
		Fn2513(m, p, E)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto j
a7:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[5]))))
	aM = cv * 12
	al = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	fq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[7])))
	if uint32(fq) <= uint32(al) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6]))) = al + cw
	fr = *(*int32)(unsafe.Add(a, _consts[8]))
	fs = 72
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(al)>>4)))) = uint8(fs)
	W = al
be:
	fu = 0
	cx = *(*int32)(unsafe.Add(a, _consts[3]))
	am = cx + W
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 4
	cy = W + 16
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	base.MemoryFill(m, cx+cy, int32(0), int32(32))
	if -1 < i {
		X = i
		goto bf
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bg
	}
	cz = 0
bh:
	X = cz
bf:
	if 2147483646 < uint32(X) {
		goto J
	}
	if base.F64_ne(c, base.F64_convert_i32_u(X)) != 0 {
		goto J
	}
	r = b + 1168
	cA = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = cA + Q
	fv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(fv) <= uint32(X) {
		goto bi
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(X) < uint32(fw) {
		goto bj
	}
bi:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(r))) = bF
l:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dY
	Fn2609(m, W, 0, b+416)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d0
	if -1 < i {
		Y = i
		goto bk
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bl
	}
	cB = 0
bm:
	Y = cB
bk:
	if 2147483646 < uint32(Y) {
		goto K
	}
	if base.F64_ne(c, base.F64_convert_i32_u(Y)) != 0 {
		goto K
	}
	s = b + 1264
	cC = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = cC + aK
	fz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(fz) <= uint32(Y) {
		goto bn
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(Y) < uint32(fA) {
		goto bo
	}
bn:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(s))) = bI
r:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d2
bp:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d9
	Fn2609(m, W, 1, b+368)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(W)
	goto b
a9:
	ct = -1
	goto ba
I:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bE
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dS
	Fn1152(m, b+1264, b+352, b+336)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto k
bc:
	fo = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	F = *(*int64)(unsafe.Add(a, uint32(cu+fo+V<<3)))
	if F == 0 {
		bD = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = bD
		*(*int64)(unsafe.Add(a, uint32(q))) = bD
		goto k
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(q))) = F
		goto k
	}
	if F&4398046511104 != 0 {
		Fn2513(m, q, F)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto k
bd:
	ft = Fn2534(m, cw, 72)
	a = m.M
	W = ft
	goto be
bg:
	cz = -1
	goto bh
J:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bH
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bH
	dW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	Fn1152(m, b+1168, b+448, b+432)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto l
bj:
	fx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	G = *(*int64)(unsafe.Add(a, uint32(cA+fx+X<<3)))
	if G == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = bG
		*(*int64)(unsafe.Add(a, uint32(r))) = bG
		goto l
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(r))) = G
		goto l
	}
	if G&4398046511104 != 0 {
		Fn2513(m, r, G)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto l
bl:
	cB = -1
	goto bm
K:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = c
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bK
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bK
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d5
	Fn1152(m, b+1264, b+400, b+384)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d7
	goto bp
bo:
	fB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	H = *(*int64)(unsafe.Add(a, uint32(cC+fB+Y<<3)))
	if H == 0 {
		bJ = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = bJ
		*(*int64)(unsafe.Add(a, uint32(s))) = bJ
		goto r
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = H
		goto r
	}
	if H&4398046511104 != 0 {
		Fn2513(m, s, H)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto r
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*float64)(unsafe.Add(a, uint32(l0))) = c8
	goto b
M:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bU = ev
	c8 = gc
	goto L
s:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(f)
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bT
	es = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bT
	eu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	Fn1117(m, b+1264, b+576, b+560)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto M
aH:
	Fn2532(m, 42, 4408)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	if -1 < cF {
		aQ = cF
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if 83 <= ac {
		goto bq
	}
	ad = 1
x:
	cI = -1
	aP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if cI < aP {
		goto br
	}
	if ap < ao {
		aQ = cI
		goto w
	}
	av = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ap-ao), base.F64_convert_i32_u(ad)))
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto N
	}
	aq = base.I32_trunc_sat_f64_s(av)
	goto u
w:
	aq = aQ
	goto u
bq:
	if !(85 <= uint32(ac)) {
		ad = 2
		goto x
	}
	if !(87 <= uint32(ac)) {
		ad = 4
		goto x
	}
	if ac == 90 {
		goto bs
	}
	cG = 8
bt:
	if ac == 89 {
		goto bu
	}
	cH = cG
bv:
	ad = cH
	goto x
bs:
	cG = 4
	goto bt
bu:
	cH = 2
	goto bv
br:
	if ap < aP*ad+ao {
		goto bw
	}
	cJ = aP
bx:
	aQ = cJ
	goto w
N:
	fF = Fn2521(m, av)
	a = m.M
	aq = fF
	goto u
bw:
	cJ = -1
	goto bx
aJ:
	if !(85 <= uint32(af)) {
		ag = 2
		goto v
	}
	if !(87 <= uint32(af)) {
		ag = 4
		goto v
	}
	if af == 90 {
		goto by
	}
	cP = 8
bz:
	if af == 89 {
		goto bA
	}
	cQ = cP
bB:
	ag = cQ
	goto v
by:
	cP = 4
	goto bz
bA:
	cQ = 2
	goto bB
D:
	fI = Fn2521(m, ax)
	a = m.M
	aS = fI
	goto aL
aK:
	if aR*ag+as <= at {
		aT = aR
		goto C
	}
	v = aw
	goto p
E:
	fJ = Fn2521(m, v)
	a = m.M
	cR = fJ
	goto aM
aN:
	cS = 1
	cT = f + cS
	c6 = base.F64_convert_i32_s(cT)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c6
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	ef = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ef
	Fn2609(m, h, cS, b+688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c6
	if J != 67 {
		goto O
	}
	if aU <= cT {
		goto O
	}
	cU = ae + f<<1
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+4)))
	if cV&64512 != 55296 {
		goto s
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+6)))
	if cW&-1024&65535 != 56320 {
		goto s
	}
	c7 = base.F64_convert_i32_s(f + 2)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c7
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aB
	eg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eg
	cX = 1
	Fn2609(m, h, cX, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c7
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	cZ = 67
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<(uint(cX)%32))+uint32(_consts[5]))))
	aV = cY * 12
	au = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	fK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	if uint32(fK) <= uint32(au) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6]))) = au + c0
	fL = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(fL+int32(uint32(au)>>4)))) = uint8(cZ)
	aW = au
bD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	aX = g + aW
	*(*uint16)(unsafe.Add(a, uint32(aX)+6)) = uint16(cW)
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(aX))) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aW)
	goto b
O:
	switch J + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto bE
	case 5:
		goto bF
	default:
	}
	if J == 195 {
		goto s
	}
bE:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(f)
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bS
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bS
	er = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = er
	Fn1152(m, b+1264, b+608, b+592)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto M
bC:
	fM = Fn2534(m, c0, cZ)
	a = m.M
	aW = fM
	goto bD
bF:
	fN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(fN) <= uint32(f) {
		goto P
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(fO) <= uint32(f) {
		goto P
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eh = *(*int64)(unsafe.Add(a, uint32(g+fP+f<<3)))
	if eh != 0 {
		goto bG
	}
P:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(f)
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bO
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	ek = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ek
	Fn1152(m, l0, b+640, b+624)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto b
bG:
	a9 = base.F64_convert_i32_s(f)
	if -1 < f {
		Z = f
		goto bH
	}
	if base.F64_gt(a9, float64(0)) != 0 {
		goto bI
	}
	c1 = 0
bJ:
	Z = c1
bH:
	if 2147483646 < uint32(Z) {
		goto Q
	}
	if base.F64_ne(a9, base.F64_convert_i32_u(Z)) != 0 {
		goto Q
	}
	t = b + 1168
	c2 = *(*int32)(unsafe.Add(a, _consts[3]))
	aY = c2 + cK
	fR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(fR) <= uint32(Z) {
		goto bK
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(Z) < uint32(fS) {
		goto bL
	}
bK:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(t))) = bP
m:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bU = eo
	c8 = gb
	goto L
bI:
	c1 = -1
	goto bJ
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a9
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	el = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bR
	en = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = en
	Fn1152(m, b+1168, b+672, b+656)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto m
bL:
	fT = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c2+fT+Z<<3)))
	if I == 0 {
		bQ = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = bQ
		*(*int64)(unsafe.Add(a, uint32(t))) = bQ
		goto m
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = I
		goto m
	}
	if I&4398046511104 != 0 {
		Fn2513(m, t, I)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto m
}
func Fn1520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, aJ, o, v, W, p, aK, C, aL, aM, aN, aO, q, aP, D int64
	var aQ, aR, X, aS, aT, Y, aU, aV, Z, r, aa, aW, aX, I, J, aY int64
	var ab, aZ, a0, ac, s, ad, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, K, t, bi, i, bj, bk, bl, bm, ae int64
	var u, af, ag, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var L, by, bz, j, bA, d, bB, N, O, ah, bC, P, Q, ai, bD, bE float64
	var w, R, aj, ak, B, al, am, k, bF, bG, S, bH, l, an, bI float64
	var bJ, b, e, ao, c, x, bK, bL, ap, bM, y, bN, bO, aq, ar, as int32
	var E, n, at, au, bP, bQ, bR, av, bS, F, aw, bT, bU, bV, bW, bX int32
	var bY, bZ, ax, b0, b1, b2, b3, b4, b5, b6, ay, az, aA, z, g, aB int32
	var T, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aC, ch, U, ci, cj int32
	var ck, aD, cl, aE, aF, aG, V, G, cm, cn, co, cp, A, cq, aH, H int32
	var aI int32
	f = 0
	L = float64(0)
	bJ = m.G0
	b = bJ - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = base.I32_trunc_sat_f64_u(by)
	c = e + ao
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto x
	}
	o = f
	y = x
	j = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = j
	if uint32(y) < 7 {
		d = L
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bN) < 7 {
		d = L
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int64)(unsafe.Add(a, uint32(e+bO)+48))
	if v == 0 {
		d = L
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto y
	}
	d = base.F64_reinterpret_i64(v)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	E = base.I32_trunc_sat_f64_s(d)
z:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	n = base.I32_wrap_i64(o)
	at = n + -80
	if uint32(at) < 12 {
		goto j
	}
	au = n + -11
	if 27 < uint32(au) {
		goto A
	}
	if int32(1)<<(uint(au)%32)&134217731 != 0 {
		goto j
	}
A:
	switch n + -67 {
	case 0, 5:
		goto j
	case 1, 2, 3, 4:
		goto p
	default:
	}
	if n != 195 {
		goto p
	}
j:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bP) < 3 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bQ) < 3 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+bR)+16))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto B
	}
	O = base.F64_reinterpret_i64(p)
C:
	ah = float64(0)
	F = base.F64_gt(O, ah) | base.F64_lt(O, ah) ^ 1
l:
	if 11 < uint32(at) {
		goto q
	}
	if F == 0 {
		goto q
	}
	aw = e + base.I32_trunc_sat_f64_u(j)
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bT-bU+e+-4)))
	if bV <= -1 {
		goto D
	}
q:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn1119(m, b+352, b+64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
e:
	S = float64(0)
	K = 0
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ce) < 3 {
		i = K
		l = S
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cf) < 3 {
		i = K
		l = S
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+cg)+16))
	if t == 0 {
		i = K
		l = S
		goto f
	}
	if 18444492273895866367 < uint64(t) {
		goto E
	}
	i = 1
	l = base.F64_reinterpret_i64(t)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	if 1 < uint64(i+-1) {
		goto F
	}
	an = float64(0)
	U = base.F64_gt(l, an) | base.F64_lt(l, an) ^ 1
r:
	if base.B2i32(n != 12)&base.B2i32(E != 0)&U != 1 {
		goto G
	}
	if n != 11 {
		goto H
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
I:
	if E != 1 {
		goto J
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
s:
	m.G0 = b + 400
	return
x:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bK == 0 {
		o = f
		y = x
		j = float64(0)
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+bL)))
	if base.B2i32(h == 0) != 0 {
		o = f
		y = x
		j = float64(0)
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
		o = 1
		y = x
		j = base.F64_reinterpret_i64(h)
		goto c
	}
	if h&4398046511104 != 0 {
		ap = b + 384
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		bM = *(*int32)(unsafe.Add(a, uint32(c)))
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
		bz = *(*float64)(unsafe.Add(a, uint32(b)+384))
		o = aJ
		y = bM
		j = bz
		goto c
	}
	o = int64(uint64(h)>>43) & 255
	y = x
	j = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
y:
	if v&4398046511104 != 0 {
		aq = b + 384
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		bA = *(*float64)(unsafe.Add(a, uint32(b)+384))
		d = bA
		goto d
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
o:
	if base.F64_lt(d, float64(0)) != 0 {
		goto K
	}
	ar = 2147483647
L:
	if base.F64_ne(d, d) != 0 {
		goto M
	}
	as = ar
N:
	E = as
	goto z
K:
	ar = -2147483648
	goto L
M:
	as = 0
	goto N
m:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	goto e
t:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	Fn1117(m, b+320, b+176, b+160)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto m
D:
	Fn2532(m, 42, 4240)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bX) < 3 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bY) < 3 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+bZ)+16))
	if q == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(q) {
		goto O
	}
	Q = base.F64_reinterpret_i64(q)
P:
	ai = float64(0)
	if base.F64_gt(Q, ai)|base.F64_lt(Q, ai) != 1 {
		goto b
	}
	goto e
Q:
	if base.B2i32(C == 0) == 0 {
		goto R
	}
	F = 1
	goto l
u:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	if 1 < uint64(C+-1) {
		goto Q
	}
	O = N
	goto C
S:
	N = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	C = int64(uint64(p)>>43) & 255
	goto u
k:
	F = 1
	goto l
B:
	if p&4398046511104 == 0 {
		goto S
	}
	av = b + 384
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	N = bB
	C = aK
	goto u
R:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	bS = Fn2518(m, b+80)
	a = m.M
	F = base.B2i32(bS == 0)
	goto l
a:
	return
b:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Y = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Fn1152(m, b+336, b+256, b+240)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if b2 != 1 {
		goto T
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = bD
U:
	R = float64(0)
	if base.F64_gt(w, R)|base.F64_lt(w, R) != 1 {
		B = R
		goto n
	}
	if base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto V
	}
	B = w
n:
	al = float64(9.007199254740991e+15)
	if base.F64_gt(B, al) != 0 {
		goto W
	}
	am = B
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b4) < 2 {
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(b5) {
		goto Z
	}
Y:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	k = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ge(k, am) == 0 {
		goto aa
	}
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn2609(m, ao, 2, b+208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	goto e
ab:
	if D == 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	b0 = Fn2518(m, b+272)
	a = m.M
	if b0 != 0 {
		goto e
	}
	goto b
O:
	if q&4398046511104 == 0 {
		goto ac
	}
	ax = b + 384
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+384))
	P = bC
	D = aP
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	if 1 < uint64(D+-1) {
		goto ab
	}
	Q = P
	goto P
ac:
	P = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	D = int64(uint64(q)>>43) & 255
	goto ad
T:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	Fn1020(m, b+384, b+224)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+384))
	w = bE
	goto U
V:
	aj = float64(0)
	ak = base.F64_trunc(w)
	if base.F64_eq(ak, aj) != 0 {
		B = aj
		goto n
	}
	B = ak
	goto n
W:
	am = al
	goto X
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+b6)+8))
	if r == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
		goto h
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
		goto h
	}
	if r&4398046511104 != 0 {
		ay = b + 384
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(k, float64(1))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	bF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	az = 1
	Fn2609(m, base.I32_trunc_sat_f64_u(bF), az, b+192)
	a = m.M
	if E == az {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = k
	switch n + -67 {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto ae
	case 5:
		goto af
	default:
	}
	if n == 195 {
		goto t
	}
ae:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	Fn1152(m, b+384, b+112, b+96)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	goto m
af:
	if base.F64_gt(k, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto v
	}
	z = base.I32_trunc_sat_f64_u(k)
ag:
	if 2147483646 < uint32(z) {
		goto w
	}
	if base.F64_ne(k, base.F64_convert_i32_u(z)) != 0 {
		goto w
	}
	g = b + 384
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	T = aB + base.I32_trunc_sat_f64_u(j)
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(b7) <= uint32(z) {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(z) < uint32(b8) {
		goto ai
	}
ah:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(g))) = ac
g:
	bG = *(*float64)(unsafe.Add(a, uint32(b)+384))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bG
	goto m
v:
	if base.F64_gt(k, float64(0)) != 0 {
		goto aj
	}
	aA = 0
ak:
	z = aA
	goto ag
aj:
	aA = -1
	goto ak
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn1152(m, b+384, b+144, b+128)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto g
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aB+b9+z<<3)))
	if s == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(g))) = ad
		goto g
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = s
		goto g
	}
	if s&4398046511104 != 0 {
		Fn2513(m, g, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
E:
	if t&4398046511104 != 0 {
		aC = b + 384
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
		bH = *(*float64)(unsafe.Add(a, uint32(b)+384))
		i = bi
		l = bH
		goto f
	}
	i = int64(uint64(t)>>43) & 255
	l = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto f
F:
	if base.B2i32(i == 0) != 0 {
		U = 1
		goto r
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	ch = Fn2518(m, b+48)
	a = m.M
	U = base.B2i32(ch == 0)
	goto r
G:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto s
H:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ci) < 2 {
		goto al
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(cj) {
		goto am
	}
al:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
i:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	if ag == 1 {
		aE = b + 320
		goto an
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	Fn1032(m, b+384, b+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aE = b + 384
an:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	bI = *(*float64)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_add(bI, float64(-1))
	goto I
am:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+ck)+8))
	if u == 0 {
		af = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
		goto i
	}
	if u&4398046511104 != 0 {
		aD = b + 384
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
J:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[5]))))
	V = aF * 12
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	cm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	if uint32(cm) <= uint32(G) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6]))) = G + aG
	cn = *(*int32)(unsafe.Add(a, _consts[8]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(G)>>4)))) = uint8(co)
	A = G
ap:
	cq = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	H = aH + A
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aI = A + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, aH+aI, int32(0), int32(32))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	Fn2609(m, A, 0, b+16)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	Fn2609(m, A, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	goto s
ao:
	cp = Fn2534(m, aG, 72)
	a = m.M
	A = cp
	goto ap
}
