package p126

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p125"
	"unsafe"
)

func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var br, b, bs, bt, d, D, s, X, bu, bv, Y, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, Z, aa, g, q, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, ab, ac, ad, ae, bS, bT, bU, bV, bW, af, j int32
	var ag, E, bX, bY, bZ, ah, b0, b1, b2, b3, ai, aj, k, ak, F, b4 int32
	var b5, b6, al, b7, b8, b9, ca, cb, am, l, cc, cd, ce, an, cf, cg int32
	var ch, ci, cj, ck, cl, G, cm, cn, co, cp, ao, ap, aq, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, H, cz, ar, cA, as, h, cB, cC, at, cD int32
	var cE, au, i, cF, cG, av, cH, cI, cJ, cK, aw, cL, cM, I, cN, cO int32
	var cP, cQ, t, u, ax, ay, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1 int32
	var c, az, v, c2, c3, c4, c5, c6, aA, aB, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, aC, dl, dm, dn, do, dp, dq, J int64
	var K, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, aD, aE, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, L, N, dR int64
	var dS, dT, dU, w, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, aF, d5 int64
	var d6, d7, d8, d9, ea, O, P, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, Q, R, el, em, en, eo, x, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, n, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, aG int64
	var aH, e1, aI, e2, e3, e4, e5, e6, o, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, aJ, aK, fp, aL, fq int64
	var fr, fs, ft, fu, fv, fw, p, fx, fy, fz, fA, fB, fC, aM, aN, fD int64
	var aO, fE, fF, fG, fH, fI, aP, aQ, y, fJ, fK, fL, fM, fN, fO, aR int64
	var aS, fP, fQ, aT, fR, fS, fT, fU, fV, fW, fX, fY, aU, aV, fZ, f0 int64
	var aW, f1, f2, f3, f4, f5, f6, aX, f7, aY, aZ, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, r, a0, gP, gQ, gR, gS, gT, a1, gU, gV, gW int64
	var gX, gY, a2, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, z, ha int64
	var hb, hc, hd, he, hf, hg, hh, a3, hi, a4, a5, a6, a7, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, A, ht, hu, hv, hw, hx, hy, hz, hA int64
	var a8, a9, S, T, hB, hC, hD, hE, hF, hG, hH, hI, ba, hJ, hK, hL int64
	var hM, hN, hO, hP, bb, bc, hQ, hR, bd, be, hS, hT, hU, hV, hW, hX int64
	var hY, hZ, U, h0, bf, B, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int64
	var bg, bh, ib, ic, id, ie, ig, ih, ii, ij, C, bi, bj int64
	var ik, il, bk, bl, bm, im, bn, bo, e, in, io, ip, iq, ir, V, f float64
	var is, it, W, iu, iv, iw, bp, ix, iy, iz, iA, iB, bq, iC float64
	_ = bS
	br = m.G0
	b = br - 4800
	m.G0 = b
	if 33030144 <= uint32(b+2752) {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bs-(b+2752)) < 131073 {
		goto l
	}
	Fn8678(m, b+2752)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn10114(m, l1, 1)
	a = m.M
	s = d + D
	ik = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = ik
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(az)
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto F
	}
	Fn10056(m, D)
	a = m.M
F:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = v
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c2
	if v == 0 {
		goto m
	}
	il = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	X = base.I32_trunc_sat_f64_u(il)
	if v != 7 {
		goto G
	}
	if X == 0 {
		goto m
	}
G:
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = Fn10113(m, bu+7388, D)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(bv)
	Y = base.I32_wrap_i64(v)
	if Y == 81 {
		goto H
	}
	if Y != 72 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+X)+12))
	if bw == 0 {
		goto J
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c6
	Fn10157(m, b+2656, b+1776, 435952, 5155368)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aB
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c7
	Fn9870(m, b+2688, b+1760, b+1744, b+1728)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
K:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = di
n:
	Z = 0
	aa = Fn10106(m, Z, 2)
	a = m.M
	g = d + aa
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 72
	bm = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bm
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 81 {
		goto L
	}
	if q != 72 {
		goto M
	}
	im = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(im))+12))
	if bH == 0 {
		goto N
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dQ
	Fn10157(m, b+2336, b+1472, 97256, 5155512)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = L
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dU
	Fn9870(m, b+2720, b+1456, b+1440, b+1424)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
O:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d2
o:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ey
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	ab = b + 2176
	ac = b + 2144
	ad = b + 2112
	ae = b + 2080
	bS = base.B2i32(q != 72)
	e = float64(0)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = e
	if q != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	in = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(in))))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(bT)
R:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if eD != 1 {
		goto p
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if eE != 1 {
		goto p
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.F64_lt(io, ip) != 0 {
		goto q
	}
S:
	cT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cT == 0 {
		goto T
	}
	bb = 4686542969069633536
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bc
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bc
	Fn9303(m, b+2336, b+1248, b+1232, 394662465)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bd
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hT
	Fn9881(m, b+2336, b+1216, b+1200)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hV
U:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = U
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h0
	if U == 0 {
		goto r
	}
	bf = U
V:
	if bf != 7 {
		goto W
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.I32_trunc_sat_f64_u(iC) == 0 {
		goto r
	}
W:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = B
	h1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	h4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = B
	h7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h8
	Fn9876(m, b+2336, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cY == 0 {
		goto X
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ia
	Fn10157(m, b+2336, b+1104, 212544, 5156448)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bg
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ic
	Fn9881(m, b+2336, b+1088, b+1072)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ie
Y:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = C
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = C
	if C != 0 {
		bf = C
		goto V
	}
r:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = b + 4800
	return
a:
	return
s:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dM
	goto n
b:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dI
	Fn9055(m, b+2336, b+1808, b+1792)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dK
	goto s
m:
	Fn10017(m, 42, 97192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dA
	Fn10157(m, b+2528, b+1680, 435952, 6280224)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aE
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dB
	Fn9870(m, b+2704, b+1664, b+1648, b+1632)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto n
H:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dk
	Fn8778(m, b+2320, b+1904)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(aC+-1) {
		goto Z
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto t
	}
	goto b
J:
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = de
	Fn8739(m, b+2336, b+1712, b+1696)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dg
	goto K
t:
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dq
	Fn10157(m, b+2336, b+1872, 435952, 5155440)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = J
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = du
	Fn9870(m, b+2336, b+1856, b+1840, b+1824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dw
	goto s
Z:
	if aC == 0 {
		goto b
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dm
	bA = Fn10003(m, b+1888)
	a = m.M
	if bA == 0 {
		goto b
	}
	goto t
u:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ew
	goto o
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = x
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = x
	Fn9106(m, b+2336, b+1520, b+1504, b+1488)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eu
	goto u
M:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ek
	Fn10157(m, b+2336, b+1360, 97256, 6280296)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Q
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eo
	Fn9870(m, b+2736, b+1344, b+1328, b+1312)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto o
L:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d4
	Fn8778(m, b+2288, b+1616)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(aF+-1) {
		goto aa
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto v
	}
	goto c
N:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = w
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = w
	Fn8733(m, b+2336, b+1408, b+1392, b+1376)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d0
	goto O
v:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ea
	Fn10157(m, b+2336, b+1584, 97256, 5155584)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = P
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ee
	Fn9870(m, b+2336, b+1568, b+1552, b+1536)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eg
	goto u
aa:
	if aF == 0 {
		goto c
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d6
	bL = Fn10003(m, b+1600)
	a = m.M
	if bL == 0 {
		goto c
	}
	goto v
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eA
	Fn9872(m, b+2336, b+1296)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eC
	goto R
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = e
	if q != 72 {
		goto ac
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto w
	}
	j = base.I32_trunc_sat_f64_u(e)
ad:
	if 2147483646 < uint32(j) {
		goto x
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto x
	}
	iq = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = base.I32_trunc_sat_f64_u(iq)
	E = d + ag
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bX) <= uint32(j) {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bY) <= uint32(j) {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bZ+j<<3)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = n
e:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aH
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = e1
	if base.I32_wrap_i64(aH) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(ag)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aI
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e2
	Fn9424(m, b+2672, b+944, j)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
af:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = e4
f:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if ai != 72 {
		goto ag
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto y
	}
	k = base.I32_trunc_sat_f64_u(e)
ah:
	if 2147483646 < uint32(k) {
		goto z
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto z
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	ak = base.I32_trunc_sat_f64_u(ir)
	F = d + ak
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(b4) <= uint32(k) {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(b5) <= uint32(k) {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+b6+k<<3)))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = o
h:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aK
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fp
	if base.I32_wrap_i64(aK) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(ak)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fq
	Fn9424(m, b+2336, b+832, k)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fs
aj:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fu
i:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	V = base.F64_add(base.F64_convert_i32_u(cb), float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = V
	if base.F64_ge(V, float64(0)) == 0 {
		goto A
	}
	f = V
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto B
	}
	l = base.I32_trunc_sat_f64_u(f)
al:
	if 2147483646 < uint32(l) {
		goto C
	}
	if base.F64_ne(f, base.F64_convert_i32_u(l)) != 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cc) <= uint32(l) {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cd) <= uint32(l) {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ce+l<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = p
k:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aN
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fD
	if base.I32_wrap_i64(aN) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bm
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fE
	Fn9424(m, b+2336, b+784, l)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fG
an:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fI
ao:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aQ
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = y
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aP
	Fn9870(m, b+2544, b+768, b+752, b+736)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fO
	Fn10157(m, b+2336, b+720, 128016, 5155656)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aR
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fQ
	Fn10157(m, b+2336, b+704, 128040, 5155728)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aT
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if fS != 1 {
		goto D
	}
	if aT != 1 {
		goto D
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	it = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	G = base.F64_ge(is, it)
ap:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fY
	Fn10157(m, b+2336, b+656, 128040, 5155800)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aU
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f0
	Fn10157(m, b+2336, b+640, 128040, 5155872)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aW
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = f1
	W = base.F64_convert_i32_u(G)
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if f2 != 1 {
		goto E
	}
	if aW != 1 {
		goto E
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	ao = base.F64_le(iu, iv)
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(ap)
	aq = d + ap
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+1120)))
	iw = *(*float64)(unsafe.Add(a, uint32(aq)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aX
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f7
	Fn10157(m, b+2336, b+592, 487464, 5155944)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = W
	bp = float64(0)
	if base.F64_gt(W, bp)|base.F64_lt(W, bp) != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(ao)
ar:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gb
	Fn10157(m, b+2512, b+576, 128016, 5156016)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if gc&4294967167 != 67 {
		goto as
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ge
at:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gk
	Fn10157(m, b+2480, b+544, 128040, 5156088)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if gl&4294967167 != 67 {
		goto au
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gn
av:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gu
	Fn10157(m, b+2448, b+512, 128016, 5156160)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if gv&4294967167 != 67 {
		goto aw
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gx
ax:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gD
	Fn10157(m, b+2416, b+480, 128040, 5156232)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if gE&4294967167 != 67 {
		goto ay
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gG
az:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(ae))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(ad))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = gO
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = 4694072287257690112
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = r
	a0 = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4687710100662517760
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(ac))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a0
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(ab))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4662254757212061696
	Fn10143(m, b+2336, 9, b+2064)
	a = m.M
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	H = Fn10106(m, 0, 2)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = d + cz
	iy = *(*float64)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[5]))))
	as = 3
	Fn9120(m, b+2384, as)
	a = m.M
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	h = d + base.I32_trunc_sat_f64_u(iz)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cA)
	cB = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cB)
	cC = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cC)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = iy
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if at != 0 {
		goto aA
	}
	cD = Fn10115(m, 678168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(cD)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gW
	Fn9394(m, b+2336, b+448, 2434632, b+432)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
aB:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gY
	Fn10112(m, H, 0, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+H))) = 1
	au = 3
	Fn9120(m, b+2368, au)
	a = m.M
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	i = d + base.I32_trunc_sat_f64_u(iA)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(gT)
	cF = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cF)
	cG = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694071874940829696
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = ix
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(H)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if av != 0 {
		goto aC
	}
	cH = Fn10115(m, 678208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(cH)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g1
	Fn9394(m, b+2336, b+400, 2434704, b+384)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
aD:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g9
	Fn9876(m, b+2336, b+368, b+352, b+336, b+320)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if G == 0 {
		goto A
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = z
	ha = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(l6)))
	he = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hh
	Fn9876(m, b+2336, b+304, b+288, b+272, b+256)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a3
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hi
	aw = base.I32_wrap_i64(a3)
	if aw != 72 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = f
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iB))
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a4
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a5
	a6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a6
	a7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hk
	Fn9083(m, b+2336, b+208, b+192, b+176)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	I = b + 2672
aF:
	hr = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hs
	bq = base.F64_add(f, float64(-1))
	if base.F64_ge(bq, float64(0)) != 0 {
		f = bq
		goto ak
	}
A:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = A
	ht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hA
	Fn9876(m, b+2336, b+160, b+144, b+128, b+112)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cO == 0 {
		goto aG
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn10157(m, b+2336, b+96, 111680, 5156376)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hE
	Fn9870(m, b+2336, b+80, b+64, b+48)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hG
aH:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hP
	e = base.F64_add(e, float64(1))
	goto P
p:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eI
	bV = Fn10149(m, b+1280, b+1264)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != -1 {
		goto S
	}
	goto q
d:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aG
	goto e
ac:
	if q&-129 != 67 {
		goto aI
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eS
	Fn9060(m, b+2336, b+1008, b+992)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = eU
	goto f
w:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aJ
	}
	af = 0
aK:
	j = af
	goto ad
aJ:
	af = -1
	goto aK
x:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eM
	Fn9878(m, b+2336, b+976, b+960)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = eO
	goto f
ae:
	if n&4398046511104 != 0 {
		ah = b + 2336
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto e
aI:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eY
	Fn9878(m, b+2336, b+1040, b+1024)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = e0
	goto f
g:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aJ
	goto h
ag:
	if ai&-129 != 67 {
		goto aL
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fg
	Fn9060(m, b+2336, b+896, b+880)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fi
	goto i
y:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aM
	}
	aj = 0
aN:
	k = aj
	goto ah
aM:
	aj = -1
	goto aN
z:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fa
	Fn9878(m, b+2336, b+864, b+848)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fc
	goto i
ai:
	if o&4398046511104 != 0 {
		al = b + 2336
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
aL:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fm
	Fn9878(m, b+2336, b+928, b+912)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fo
	goto i
B:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aO
	}
	am = 0
aP:
	l = am
	goto al
aO:
	am = -1
	goto aP
j:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aM
	goto k
C:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fA
	Fn9878(m, b+2336, b+816, b+800)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fC
	goto ao
am:
	if p&4398046511104 != 0 {
		an = b + 2336
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
D:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fW
	ck = Fn10149(m, b+688, b+672)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	G = base.B2i32(uint32(ck) < 2)
	goto ap
E:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f6
	co = Fn10149(m, b+624, b+608)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ao = base.B2i32(co < 1)
	goto aq
as:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gg
	Fn9072(m, b+2336, b+560)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto at
au:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gq
	Fn9072(m, b+2336, b+528)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto av
aw:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gz
	Fn9072(m, b+2336, b+496)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto ax
ay:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gI
	Fn9072(m, b+2336, b+464)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(at)
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(av)
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = f
	if aw == 0 {
		goto ab
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ho
	Fn9166(m, b+2336, b+240, 352, b+224, 5156304, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hq
	I = b + 2656
	goto aF
aG:
	t = Fn10049(m, bR, 72)
	a = m.M
	u = d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + ax
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hI
	Fn10109(m, t, ay, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(t)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b))) = hL
	Fn9301(m, b+2336, b+ax, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hN
	goto aH
T:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hX
	Fn8734(m, b+2336, b+1184)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hZ
	goto U
X:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ih
	Fn8734(m, b+2336, b+1056)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ij
	goto Y
}
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cC, b, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, d, av, cO int32
	var cP, aw, I, ax, g, ay, cQ, cR, cS, J, cT, cU, cV, az, cW, cX int32
	var cY, w, D, cZ, aA, K, x, c0, c1, c2, c3, aB, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, L, de, df, dg, aC, N, dh, di, dj, dk int32
	var aD, O, f, aE, dl, dm, dn, do, P, dp, dq, dr, aF, ds, y, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, Q, R, l, dC, dD, aG, dE, dF int32
	var aH, h, dG, dH, aI, dI, dJ, dK, dL, dM, aJ, S, e, aK, dN, dO int32
	var dP, dQ, T, dR, dS, dT, aL, dU, i, aM, U, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, aN, V, d7, d8, d9, ea, eb, ec int32
	var c, aO, aP, aQ, ed, ee, aR, ef, eg, aS, aT, eh, ei, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, aU, aV, eF, eG, eH, eI, eJ, eK, aW, eL, eM, W, aX int64
	var aY, aZ, eN, eO, a0, a1, a2, a3, z, n, eP, eQ, eR, o, a4, a5 int64
	var eS, eT, eU, eV, eW, a6, a7, eX, a8, eY, eZ, e0, e1, e2, e3, X int64
	var a9, ba, e4, e5, bb, bc, Y, bd, G, p, e6, Z, be, e7, e8, bf int64
	var bg, bh, e9, fa, fb, fc, fd, fe, ff, fg, bi, bj, fh, fi, fj, bk int64
	var bl, fk, fl, bm, bn, fm, fn, fo, aa, q, bo, ab, fp, bp, fq, fr int64
	var bq, ac, ad, j, fs, ft, fu, fv, fw, fx, fy, br, bs, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, bt, bu, bv, fJ, fK, bw, bx, r, fL int64
	var ae, by, fM, fN, af, fO, fP, ag, s, bz, bA, fQ, fR, E, fS, fT int64
	var fU, bB, fV, fW, bC, bD, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, ah, gb, gc, gd, ge, gf, gg, gh, bE, gi, bF, bG int64
	var gj, gk, gl, gm, gn, bH, ai, gp, gq, gr, bI, gs, gt, gu, gv, gw int64
	var gx, bJ, bK, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var bL, bM, bN, gL, gM, bO, bP, t, gN, aj, bQ, gO, gP, ak, gQ, gR int64
	var al, u, bR, bS, gS, gT, v, gU, bT, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, bU, g5, g6, g7, g8, bV, bW, g9, ha, bX, bY, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, bZ, hz, hA, hB, hC, b0, b1, hD, hE, b2 int64
	var b3, hF, hG, hH, hI, hJ, hK, hL, hM, am, b4, hN, hO, hP, hQ, hR int64
	var hS, hT, hU, hV, hW, b5, hX, hY, b6, b7, hZ, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im int64
	var b8, b9, ca, in, cb, A, B, io, ip, cc, cd, iq, ir, is, it, ce float64
	var iu, iv, iw, ix, iy, an, iz, ao, k, iA, cf, cg, ch, iB, ci, iC float64
	var ap, aq, iD, cj, ck, H, cl, cm, ar, cn, iE, iF, iG, co, cp, iH float64
	var iI, iJ, iK, cq, iL, cr, iM, as, at, iN, cs, ct, C, cu, cv, cw float64
	var iO, iP, cx, cy, au, cz, cA, cB, F float64
	cC = m.G0
	b = cC - 4752
	m.G0 = b
	if 33030144 <= uint32(b+2688) {
		goto C
	}
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cD-(b+2688)) < 131073 {
		goto C
	}
	Fn8678(m, b+2688)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
C:
	c = 0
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
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aO
	aP = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aP
	aQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	Fn9121(m, l0, b+1936, b+1920, b+1904)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ee
	Fn8778(m, b+2368, b+1888)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(aR+-1) {
		goto U
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto D
	}
E:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eA
	Fn10157(m, b+2656, b+1728, 622488, 4811352)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eE
	Fn10157(m, b+4736, b+1712, 622488, 4811424)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aV
	eF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aU
	Fn8759(m, b+4736, b+1696, b+1680, b+1664)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eK
V:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	av = d + l1
	aW = 0
	ca = float64(0)
W:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eM
	Fn10157(m, b+4736, b+1648, 427392, 4811496)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = W
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aX
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aX
	aZ = W & 4294967295
	if aZ == 72 {
		goto X
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eO
	Fn9115(m, b+4736, b+1632)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a0
	Fn10116(m, b+1616)
	a = m.M
X:
	in = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aw = base.I32_trunc_sat_f64_u(in)
	I = d + aw
	a2 = aZ
	a3 = aW
	cb = ca
	ax = 0
	A = float64(0)
Y:
	z = a3
	B = cb
	g = ax
f:
	if a2&4294967295 != 72 {
		goto Z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if ay <= g {
		goto k
	}
	if uint32(ay) <= uint32(g) {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cQ) <= uint32(g) {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cR+g<<3)))
	if n == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(n) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a7
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eX
	if base.I32_wrap_i64(a7) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(aw)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a8
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eY
	Fn9424(m, b+4736, b+1552, g)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e0
ab:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = e2
	w = g + 1
ac:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = e3
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = X
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a9
	D = base.I32_wrap_i64(a9)
	if uint32(D+-80) < 12 {
		bf = X
		goto F
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	ba = 0
	if D == 72 {
		G = ba
		goto G
	}
	if D == 195 {
		G = ba
		goto G
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e5
	Fn9115(m, b+4736, b+1536)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bb
	Fn10116(m, b+1520)
	a = m.M
	is = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aA = base.I32_trunc_sat_f64_u(is)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	bd = Y & 4294967295
	if bd != 0 {
		goto H
	}
	if aA != 0 {
		goto H
	}
	G = Y
G:
	if D != 72 {
		bf = G
		goto F
	}
	K = base.I32_trunc_sat_f64_u(ir)
	x = d + K
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c0 == 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if c1 == 0 {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+c2)))
	if p == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto ad
	}
	aa = 1
	an = base.F64_reinterpret_i64(p)
I:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(da) < 2 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(db) <= 1 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dc)+8))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q
o:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ab
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fp
	if base.I32_wrap_i64(ab) != 0 {
		bq = ab
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(K)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fq
	Fn9424(m, b+2544, b+1488, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bq = fr
af:
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	L = 0
	ac = G
	ao = iz
	ad = bq
	j = aa
	k = an
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = ao
	if ac != 0 {
		goto ag
	}
	if L == 0 {
		goto ah
	}
ag:
	Fn10117(m)
	a = m.M
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ft
	Fn9116(m, b+4736, b+1312)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
ah:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fv
	Fn10157(m, b+4736, b+1296, 111736, 4811568)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fw
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = iA
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fy
	Fn10157(m, b+2528, b+1280, 622488, 4811640)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	br = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if bs != 1 {
		goto ai
	}
	if br != 1 {
		goto d
	}
	if base.F64_eq(cf, cg) != 0 {
		z = j
		B = k
		g = w
		goto f
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 0
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fI
	Fn10157(m, b+4736, b+1200, 622760, 4811712)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bu
	ch = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = ch
	bv = bu & 4294967295
	if bv == 72 {
		goto aj
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fK
	Fn9115(m, b+4736, b+1184)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bw
	Fn10116(m, b+1168)
	a = m.M
aj:
	aD = base.I32_trunc_sat_f64_u(ch)
	O = d + aD
	f = 0
p:
	if bv != 72 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if aE <= f {
		goto q
	}
	if uint32(aE) <= uint32(f) {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(dl) <= uint32(f) {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+dm+f<<3)))
	if r == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(r) {
		goto al
	}
	af = 1
	ap = base.F64_reinterpret_i64(r)
K:
	y = f + 1
	E = af
	H = ap
r:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = E
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fU
	Fn8778(m, b+2176, b+1104)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(bB+-1) {
		goto am
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto L
	}
M:
	f7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ga
	Fn8758(m, b+4736, b+992, b+976)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
an:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ah
	if 1 < uint64(ah+-1) {
		goto ao
	}
	cn = float64(0)
	if base.F64_gt(ar, cn)|base.F64_lt(ar, cn) != 1 {
		f = y
		goto p
	}
ap:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ge
q:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if gf != 0 {
		goto aq
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(iE) == 0 {
		goto ar
	}
aq:
	Fn10117(m)
	a = m.M
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gh
	Fn9116(m, b+4736, b+944)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
ar:
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(av)+1120)))
	iF = *(*float64)(unsafe.Add(a, uint32(av)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bE
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gi
	Fn10157(m, b+4736, b+928, 487464, 4811784)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bF
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.I32_trunc_sat_f64_u(iG) != 0 {
		goto as
	}
	co = float64(0)
at:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if dA == 7 {
		goto au
	}
	cp = float64(1)
av:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = cp
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if gj&4294967167 != 67 {
		goto aw
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gl
ax:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bH
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ai
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gp
	iH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4693737692125462528
	Q = 3
	Fn10143(m, b+2464, Q, b+2112)
	a = m.M
	R = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+4736, Q)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gr
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	l = d + base.I32_trunc_sat_f64_u(iI)
	dC = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dC)
	dD = 1799
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(dD)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = ai
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Q)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if aG != 0 {
		goto ay
	}
	dE = Fn10115(m, 639240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(dE)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bI
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gu
	Fn9394(m, b+4736, b+896, 2394024, b+880)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
az:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gw
	Fn10112(m, R, 0, b+864)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+R))) = 1
	aH = 4
	Fn9120(m, b+2432, aH)
	a = m.M
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	h = d + base.I32_trunc_sat_f64_u(iJ)
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = iK
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(gx)
	dG = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dG)
	dH = 1864
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(dH)
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bJ
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(R)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bJ
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if aI != 0 {
		goto aA
	}
	dI = Fn10115(m, 639280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(dI)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bK
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gA
	Fn9394(m, b+4736, b+848, 2394096, b+832)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
aB:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gI
	Fn9876(m, b+4736, b+816, b+800, b+784, b+768)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gK
	Fn10157(m, b+4736, b+752, 622760, 4811856)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bM
	cq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cq
	bN = bM & 4294967295
	if bN == 72 {
		goto aC
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gM
	Fn9115(m, b+4736, b+736)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bO
	Fn10116(m, b+720)
	a = m.M
aC:
	aJ = base.I32_trunc_sat_f64_u(cq)
	S = d + aJ
	e = 0
b:
	if bN != 72 {
		goto aD
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if aK <= e {
		goto s
	}
	if uint32(aK) <= uint32(e) {
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(dN) <= uint32(e) {
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+dO+e<<3)))
	if t == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(t) {
		goto aE
	}
	ak = 1
	as = base.F64_reinterpret_i64(t)
N:
	i = e + 1
	v = ak
	C = as
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = v
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gU
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if v != 1 {
		goto aF
	}
	if bT != 1 {
		goto e
	}
	if base.F64_eq(C, cu) != 0 {
		e = i
		goto b
	}
e:
	g3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g4
	Fn8778(m, b+2032, b+192)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(bU+-1) {
		goto aG
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto O
	}
P:
	hf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hi
	Fn8757(m, b+4736, b+80, b+64)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
aH:
	iO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	if base.I32_wrap_i64(hj) != 0 {
		goto aI
	}
	if base.I32_trunc_sat_f64_u(iO) == 0 {
		e = i
		goto b
	}
aI:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hr
	Fn2357(m, b+4736, b+48, b+32, b+16, b)
	a = m.M
	d1 = m.ExcPending
	if d1 == 0 {
		hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ht
		e = i
		goto b
	}
a:
	return
D:
	aS = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aT
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aT
	Fn9303(m, b+2640, b+1856, b+1840, 1512546099)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = em
	Fn10157(m, b+2624, b+1824, 622488, 4811208)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eq
	Fn10157(m, b+2592, b+1808, 622488, 4811280)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l0)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = et
	Fn9876(m, b+2672, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto V
U:
	if aR == 0 {
		goto E
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eg
	cG = Fn10003(m, b+1872)
	a = m.M
	if cG == 0 {
		goto E
	}
	goto D
l:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a6
	goto m
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = z
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if eU != 0 {
		goto aJ
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.I32_trunc_sat_f64_u(iq) == 0 {
		goto aK
	}
aJ:
	Fn10117(m)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eW
	Fn9116(m, b+4736, b+1568)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
aK:
	if base.F64_ne(A, float64(0)) != 0 {
		aW = z
		ca = B
		goto W
	}
	m.G0 = b + 4752
	return
Z:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eQ
	Fn9207(m, b+4736, b+1600)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	io = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	J = d + base.I32_trunc_sat_f64_u(ip)
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cT) < 3 {
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(cU) <= 2 {
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cV)+16))
	if o == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(o) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = o
v:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(a5+-1) {
		goto aM
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		goto w
	}
	goto k
aa:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
u:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a4
	goto v
aL:
	if o&4398046511104 != 0 {
		az = b + 2320
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eR
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = io
	w = g
	goto ac
aM:
	if a5 == 0 {
		goto w
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eT
	cW = Fn10003(m, b+1584)
	a = m.M
	if cW != 0 {
		goto k
	}
	goto w
Q:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if aB != 67 {
		goto aN
	}
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bl
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bl
	Fn9060(m, b+4736, b+1344, b+1328)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
aO:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	L = 0
	ac = bf
	ao = iy
	ad = fo
	j = fj
	k = ix
	goto J
aP:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bj
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bj
	Fn9060(m, b+4736, b+1408, b+1392)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto Q
H:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fc
	Fn9207(m, b+4736, b+1472)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	iv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	Fn9207(m, b+4736, b+1456)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	iw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	L = base.B2i32(bd == 0) | base.B2i32(aA != 0)
	ac = Y
	ao = iw
	ad = fg
	j = ff
	k = iv
	goto J
F:
	aB = D & -129
	if aB == 67 {
		goto aP
	}
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bg
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bh
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bh
	Fn9878(m, b+4736, b+1440, b+1424)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto Q
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(K)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = be
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e7
	Fn9424(m, b+4736, b+1504, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	iu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	aa = e8
	an = iu
	goto I
ad:
	if p&4398046511104 == 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	it = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	Z = e6
	ce = it
aR:
	if base.I32_wrap_i64(Z) != 0 {
		aa = Z
		an = ce
		goto I
	}
	goto g
aQ:
	Z = int64(uint64(p)>>43) & 255
	ce = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aR
aN:
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bn
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bn
	Fn9878(m, b+4736, b+1376, b+1360)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aO
n:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bo
	goto o
ae:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
ai:
	aC = base.I32_wrap_i64(br)
	N = base.I32_wrap_i64(bs)
	if N&-129 != 67 {
		goto aS
	}
	if aC&-129 == 67 {
		goto aT
	}
aS:
	if N != aC {
		goto d
	}
	if N != 4 {
		goto aU
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fC
	dh = Fn10146(m, b+1264, b+1248)
	a = m.M
	if dh == 0 {
		z = j
		B = k
		g = w
		goto f
	}
	goto d
aT:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fG
	di = Fn10130(m, b+1232, b+1216)
	a = m.M
	if di != 0 {
		z = j
		B = k
		g = w
		goto f
	}
	goto d
aU:
	if base.I32_trunc_sat_f64_u(cf) == base.I32_trunc_sat_f64_u(cg) {
		z = j
		B = k
		g = w
		goto f
	}
	goto d
ak:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9207(m, b+4736, b+1152)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	P = d + base.I32_trunc_sat_f64_u(iD)
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(dp) < 3 {
		goto x
	}
	dq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(dq) <= 2 {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+dr)+16))
	if s == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(s) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = s
y:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(bA+-1) {
		goto aW
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		y = f
		E = ag
		H = aq
		goto r
	}
	goto q
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(aD)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = by
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fM
	Fn9424(m, b+4736, b+1120, f)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	iC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	af = fN
	ap = iC
	goto K
al:
	if r&4398046511104 == 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	iB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ae = fL
	ci = iB
aY:
	if base.I32_wrap_i64(ae) != 0 {
		af = ae
		ap = ci
		goto K
	}
	goto h
aX:
	ae = int64(uint64(r)>>43) & 255
	ci = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aY
x:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bz
	goto y
aV:
	if s&4398046511104 != 0 {
		aF = b + 2192
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto y
aW:
	if bA == 0 {
		y = f
		E = ag
		H = aq
		goto r
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	ds = Fn10003(m, b+1136)
	a = m.M
	if ds != 0 {
		goto q
	}
	y = f
	E = ag
	H = aq
	goto r
L:
	bC = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bC
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bD
	fX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bD
	Fn9303(m, b+2448, b+1072, b+1056, -1535856657)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f3
	Fn9870(m, b+4736, b+1040, b+1024, b+1008)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto an
am:
	if bB == 0 {
		goto M
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fW
	dt = Fn10003(m, b+1088)
	a = m.M
	if dt == 0 {
		goto M
	}
	goto L
ao:
	if ah == 0 {
		f = y
		goto p
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gc
	dx = Fn10003(m, b+960)
	a = m.M
	if dx == 0 {
		f = y
		goto p
	}
	goto ap
as:
	co = float64(1)
	goto at
au:
	cp = co
	goto av
aw:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gn
	Fn9072(m, b+4736, b+912)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ax
ay:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aG)
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aI)
	goto aB
s:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if hu != 0 {
		goto aZ
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(iP) == 0 {
		goto a0
	}
aZ:
	Fn10117(m)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hw
	Fn9116(m, b+4736, b+672)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
a0:
	hx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hy
	Fn8778(m, b+2000, b+656)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(bZ+-1) {
		goto a1
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto R
	}
S:
	hJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hM
	Fn8757(m, b+4736, b+544, b+528)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
a2:
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	au = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = am
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if am != 1 {
		goto a3
	}
	if b4 != 1 {
		goto c
	}
	if base.F64_ne(au, cz) != 0 {
		goto c
	}
	F = A
j:
	im = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2664)))
	a2 = im
	a3 = j
	cb = k
	ax = w
	A = F
	goto Y
aD:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gR
	Fn9207(m, b+4736, b+704)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	T = d + base.I32_trunc_sat_f64_u(iN)
	dR = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dR) < 3 {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dS) <= 2 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+dT)+16))
	if u == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(u) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = u
A:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(bS+-1) {
		goto a5
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) != 1 {
		i = e
		v = al
		C = at
		goto t
	}
	goto s
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aJ)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gO
	Fn9424(m, b+4736, b+272, e)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ak = gP
	as = iM
	goto N
aE:
	if t&4398046511104 == 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	iL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	aj = gN
	cr = iL
a7:
	if base.I32_wrap_i64(aj) != 0 {
		ak = aj
		as = cr
		goto N
	}
	goto i
a6:
	aj = int64(uint64(t)>>43) & 255
	cr = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto a7
z:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bR
	goto A
a4:
	if u&4398046511104 != 0 {
		aL = b + 2048
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto A
a5:
	if bS == 0 {
		i = e
		v = al
		C = at
		goto t
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gT
	dU = Fn10003(m, b+688)
	a = m.M
	if dU != 0 {
		goto s
	}
	i = e
	v = al
	C = at
	goto t
aF:
	aM = base.I32_wrap_i64(bT)
	U = base.I32_wrap_i64(v)
	if U&-129 != 67 {
		goto a8
	}
	if aM&-129 == 67 {
		goto a9
	}
a8:
	if U != aM {
		goto e
	}
	if U != 4 {
		goto ba
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gY
	dV = Fn10146(m, b+256, b+240)
	a = m.M
	if dV == 0 {
		e = i
		goto b
	}
	goto e
a9:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g2
	dW = Fn10130(m, b+224, b+208)
	a = m.M
	if dW != 0 {
		e = i
		goto b
	}
	goto e
ba:
	if base.I32_trunc_sat_f64_u(C) == base.I32_trunc_sat_f64_u(cu) {
		e = i
		goto b
	}
	goto e
O:
	g7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g8
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bV
	bW = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bW
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ha = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g9
	Fn9303(m, b+4736, b+160, b+144, -1892672149)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(l0)))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hb
	Fn9870(m, b+4736, b+128, b+112, b+96)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aH
aG:
	if bU == 0 {
		goto P
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g6
	dX = Fn10003(m, b+176)
	a = m.M
	if dX == 0 {
		goto P
	}
	goto O
R:
	hB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hC
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b0
	b1 = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b1
	hD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	hE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hD
	Fn9303(m, b+4736, b+624, b+608, -1892672149)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b2
	hF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l0)))
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hF
	Fn9870(m, b+4736, b+592, b+576, b+560)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto a2
a1:
	if bZ == 0 {
		goto S
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hA
	d3 = Fn10003(m, b+640)
	a = m.M
	if d3 == 0 {
		goto S
	}
	goto R
c:
	hV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hW
	Fn8778(m, b+1968, b+448)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(b5+-1) {
		goto bb
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto B
	}
T:
	id = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ij
	Fn8759(m, b+4736, b+320, b+304, b+288)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = il
bc:
	F = float64(1)
	goto j
a3:
	aN = base.I32_wrap_i64(b4)
	V = base.I32_wrap_i64(am)
	if V&-129 != 67 {
		goto bd
	}
	if aN&-129 == 67 {
		goto be
	}
bd:
	if V != aN {
		goto c
	}
	if V != 4 {
		goto bf
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hQ
	d7 = Fn10146(m, b+512, b+496)
	a = m.M
	if d7 != 0 {
		goto c
	}
	F = A
	goto j
be:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hU
	d8 = Fn10130(m, b+480, b+464)
	a = m.M
	if d8 != 0 {
		F = A
		goto j
	}
	goto c
bf:
	if base.I32_trunc_sat_f64_u(au) != base.I32_trunc_sat_f64_u(cz) {
		goto c
	}
	F = A
	goto j
B:
	b6 = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b7
	hZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	Fn9303(m, b+2496, b+416, b+400, 1512546099)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	h6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h5
	Fn9876(m, b+4736, b+384, b+368, b+352, b+336)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ic
	goto bc
bb:
	if b5 == 0 {
		goto T
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hY
	d9 = Fn10003(m, b+432)
	a = m.M
	if d9 == 0 {
		goto T
	}
	goto B
	goto B
}
func Fn5555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b5, b, b6, b7, b8, e, b9, c, ca, cb, cc, y, cd, ce, cf, cg int32
	var ch, ci, z, A, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var B, C, cv, cw, cx, cy, cz, f, cA, cB, cC, cD, D, cE, cF, cG int32
	var E, cH, cI, cJ, F, G, cK, cL, cM, cN, cO, cP, cQ, H, I, cR int32
	var cS, cT, cU, J, cV, cW, cX, K, L, cY, cZ, c0, c1, N, O, c2 int32
	var c3, c4, c5, P, c6, c7, c8, c9, Q, da, db, p, dc, dd, de, df int32
	var dg, dh, q, di, dj, dk, k, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, R, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, r, dV, dW, dX int32
	var dY, dZ, d0, s, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var d, eb, ec, S, ed, ee, T, U, ef, eg, V, W, eh, ei, X, Y int64
	var ej, ek, Z, aa, el, em, ab, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, ac, ad, eJ int64
	var eK, ae, af, eL, eM, ag, ah, eN, eO, ai, aj, eP, eQ, ak, al, eR int64
	var eS, am, an, eT, eU, ao, ap, eV, eW, aq, ar, eX, eY, as, at, eZ int64
	var e0, au, av, e1, e2, aw, ax, e3, e4, ay, az, e5, e6, aA, aB, e7 int64
	var e8, aC, aD, e9, fa, aE, aF, fb, fc, aG, aH, fd, fe, aI, aJ, ff int64
	var fg, aK, aL, fh, fi, aM, aN, fj, fk, aO, aP, fl, fm, aQ, aR, fn int64
	var fo, aS, aT, fp, fq, aU, aV, fr, fs, aW, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, aX, fN int64
	var fO, aY, fP, fQ, aZ, fR, fS, fT, fU, g, fV, fW, a0, a1, a2, a3 int64
	var fX, t, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, l, f8, f9, ga int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt, gu, a4, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var a5, gH, gI, n, gJ, gK, gL, gM, gN, gO, gP, a6, a7, a8, a9, ba int64
	var gQ, gR, bb, bc, gS, gT, bd, be, gU, gV, bf, bg, gW, gX, bh, bi int64
	var gY, gZ, bj, bk, g0, g1, bl, bm, g2, g3, bn, bo, g4, g5, bp, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, bq, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var br, hC, hD, bs, hE, hF, bt, bu, hG, hH, bv, bw, hI, hJ, bx, by int64
	var hK, hL, bz, bA, hM, hN, bB, bC, hO, hP, bD, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, bE, bF, bG, h, bH, bI, bJ, hZ, h0, h1, h2 int64
	var h3, bK, bL, bM, bN, o, h4, bO, bP, bQ, u, v, bR, bS, bT, bU float64
	var bV, bW, i, j, w, bX, x, bY, bZ, b0, h5, b1, b2, b3, b4 float64
	b5 = m.G0
	b = b5 - 5760
	m.G0 = b
	if 33030144 <= uint32(b+3648) {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b6-(b+3648)) < 131073 {
		goto n
	}
	Fn8678(m, b+3648)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = d
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ec
	Fn10157(m, b+3632, b+2536, 139696, 4922520)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if e|128 != 195 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	c = b9 + base.I32_trunc_sat_f64_u(h3)
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ca + -5 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 10:
		goto I
	case 11:
		goto J
	case 13:
		goto K
	case 19:
		goto L
	}
a:
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hT
	Fn10157(m, b+3600, b+104, 139696, 4924392)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hU&4294967167 != 67 {
		goto M
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hW
o:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bF
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 4693918699227185152
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 4681425292198150144
	Fn10143(m, b+3568, 3, b+2552)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = h
	bH = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn9118(m, b+5744, b+72, b+56, b+40, b+24)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h2
	Fn10015(m, b+8)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	m.G0 = b + 5760
	return
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
N:
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bC
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hP
	bD = 4693390796206899200
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	d6 = Fn10130(m, b+296, b+280)
	a = m.M
	if d6 == 0 {
		goto a
	}
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	switch base.I32_rotl(f+-70, int32(30)) {
	case 0:
		goto q
	case 1:
		goto f
	case 2:
		goto O
	case 3:
		goto i
	default:
		goto a
	}
P:
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bs
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hF
	bt = 4681728207651602432
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bs
	d1 = Fn10130(m, b+2168, b+2152)
	a = m.M
	if d1 != 0 {
		goto c
	}
	goto a
Q:
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hp
	Fn10157(m, b+3600, b+232, 660208, 4922592)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hr
	Fn10157(m, b+3568, b+216, 594632, 4922664)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ht
	Fn10157(m, b+3552, b+200, 594416, 4922736)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hv
	Fn10157(m, b+3536, b+184, 183536, 4922808)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hy
	Fn9870(m, b+2752, b+168, b+152, b+136)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(br+-1) {
		goto R
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	b4 = float64(0)
	s = base.F64_gt(b3, b4) | base.F64_lt(b3, b4) ^ 1
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	goto d
s:
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g9
	Fn10157(m, b+3600, b+408, 660232, 4924176)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hb
	Fn10157(m, b+3568, b+392, 594632, 4924248)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hd
	Fn10157(m, b+3552, b+376, 183536, 4924320)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hg
	Fn9870(m, b+2600, b+360, b+344, b+328)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	if 1 < uint64(bq+-1) {
		goto S
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2600))
	b2 = float64(0)
	r = base.F64_gt(b1, b2) | base.F64_lt(b1, b2) ^ 1
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	goto d
T:
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bo
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g5
	bp = 4693483086464155648
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	dP = Fn10130(m, b+440, b+424)
	a = m.M
	if dP == 0 {
		goto N
	}
	goto s
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
U:
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bm
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g3
	bn = 4693396568642945024
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bm
	dO = Fn10130(m, b+1000, b+984)
	a = m.M
	if dO == 0 {
		goto a
	}
	goto e
V:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bk
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g1
	bl = 4693352519458357248
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bk
	dN = Fn10130(m, b+2200, b+2184)
	a = m.M
	if dN == 0 {
		goto P
	}
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
W:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bi
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gZ
	bj = 4693555860390019072
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	dM = Fn10130(m, b+472, b+456)
	a = m.M
	if dM == 0 {
		goto a
	}
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
X:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bg
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gX
	bh = 4693365713597890560
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bg
	dL = Fn10130(m, b+1656, b+1640)
	a = m.M
	if dL == 0 {
		goto a
	}
	goto k
Y:
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = be
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gV
	bf = 4681773837384155136
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = be
	dK = Fn10130(m, b+568, b+552)
	a = m.M
	if dK == 0 {
		goto a
	}
	goto c
Z:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bc
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gT
	bd = 4693547751491764224
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	dJ = Fn10130(m, b+264, b+248)
	a = m.M
	if dJ != 0 {
		goto Q
	}
	goto a
aa:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ba
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gR
	bb = 4693430309906022400
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ba
	dI = Fn10130(m, b+1912, b+1896)
	a = m.M
	if dI == 0 {
		goto h
	}
	goto e
ab:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aY
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fQ
	aZ = 4693421032776663040
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aY
	di = Fn10130(m, b+1560, b+1544)
	a = m.M
	if di == 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fS
	Fn10157(m, b+3616, b+1528, 594632, 4923600)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fU
	Fn10157(m, b+3600, b+1512, 137896, 4923672)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fW
	k = b + 1496
	a0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto u
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto ac
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(k)))
	if 18444492273895866367 < uint64(a2) {
		goto ad
	}
	a3 = a2
ae:
	t = a3
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f3
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn9927(m, b+3584, 2, dl+7355, b+1480, l1, b+1464, b+1448, 1, b+2664)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f5
	Fn9115(m, b+3568, b+1432)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f7
	Fn10116(m, b+1416)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = l
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f9
	bP = float64(1)
	do = Fn9956(m, b+1400, b+1384, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	if do != 0 {
		bZ = bP
		b0 = bP
		goto af
	}
	bQ = float64(0)
	u = bQ
	v = bQ
ag:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gb
	Fn9957(m, b+3536, b+1368)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gd
	dr = Fn9958(m, b+1352)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	if dr == 0 {
		goto ah
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gf
	Fn9477(m, b+5744, b+1336)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gh
ah:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gl
	Fn10157(m, b+3504, b+1320, 660232, 4923744)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gn
	Fn10157(m, b+3488, b+1304, 183536, 4923816)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gr
	Fn9870(m, b+2632, b+1288, b+1272, b+1256)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	if 1 < uint64(a4+-1) {
		goto ai
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2632))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) != 1 {
		goto l
	}
aj:
	bW = float64(1)
	i = bW
	j = bW
w:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = n
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = n
	dC = Fn9956(m, b+1128, b+1112, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	if dC == 0 {
		u = i
		v = j
		goto ag
	}
	w = float64(0)
	if base.F64_gt(i, w)|base.F64_lt(i, w) != 0 {
		goto ak
	}
	bX = float64(1)
al:
	x = float64(0)
	if base.F64_gt(j, x)|base.F64_lt(j, x) != 0 {
		goto am
	}
	bY = float64(1)
an:
	bZ = bY
	b0 = bX
af:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if gL != 0 {
		goto ao
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.I32_trunc_sat_f64_u(h5) == 0 {
		goto ap
	}
ao:
	Fn10117(m)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gN
	Fn9116(m, b+5744, b+1096)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
ap:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gP
	Fn10157(m, b+5744, b+1080, 594632, 4924032)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a6
	Fn10157(m, b+5744, b+1064, 139696, 4924104)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a8
	dH = Fn10129(m, b+1048, 593944, 8)
	a = m.M
	if dH == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = bZ
	goto d
ar:
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fy
	Fn10157(m, b+5744, b+760, 660208, 4923312)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fC
	Fn10157(m, b+3568, b+744, 594632, 4923384)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fE
	Fn10157(m, b+3552, b+728, 594416, 4923456)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fG
	Fn10157(m, b+3536, b+712, 183536, 4923528)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fJ
	Fn9870(m, b+2720, b+696, b+680, b+664)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(aX+-1) {
		goto as
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	bN = float64(0)
	q = base.F64_gt(bM, bN) | base.F64_lt(bM, bN) ^ 1
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	goto d
at:
	if base.B2i32(ac == 0) == 0 {
		goto au
	}
	p = 1
	goto m
A:
	if e != 195 {
		goto av
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Q = c8
aw:
	if Q != 74 {
		goto a
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aV
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fs
	aW = 4681907428046929920
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aV
	da = Fn10130(m, b+2520, b+2504)
	a = m.M
	if da != 0 {
		goto c
	}
	goto a
C:
	if e != 195 {
		goto ax
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	P = c4
ay:
	switch P&65535 + -76 {
	case 0:
		goto az
	default:
		goto a
	case 4:
		goto aA
	}
K:
	if e != 195 {
		goto aB
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	N = c0
aC:
	O = N & 65535
	if O == 84 {
		goto aD
	}
	if O != 70 {
		goto a
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aN
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fk
	aO = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aN
	c2 = Fn10130(m, b+2392, b+2376)
	a = m.M
	if c2 != 0 {
		goto c
	}
	goto a
J:
	if e != 195 {
		goto aE
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	K = cW
aF:
	L = K & 65535
	if L == 79 {
		goto aG
	}
	if L != 66 {
		goto a
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aJ
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fg
	aK = 4681477519000469504
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aJ
	cY = Fn10130(m, b+2328, b+2312)
	a = m.M
	if cY != 0 {
		goto c
	}
	goto a
L:
	if e != 195 {
		goto aH
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	J = cT
aI:
	if J != 84 {
		goto a
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aH
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fe
	aI = 4681776036407410688
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aH
	cV = Fn10130(m, b+2296, b+2280)
	a = m.M
	if cV != 0 {
		goto g
	}
	goto a
I:
	if e != 195 {
		goto aJ
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	H = cP
aK:
	I = H & 65535
	switch I + -84 {
	case 0:
		goto aL
	case 1:
		goto V
	default:
	}
	if I != 65 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aD
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fa
	aE = 4681450031209775104
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aD
	cR = Fn10130(m, b+2232, b+2216)
	a = m.M
	if cR != 0 {
		goto c
	}
	goto a
H:
	if e != 195 {
		goto aM
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = cI
aN:
	G = F & 65535
	switch G + -67 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	switch G + -78 {
	case 0:
		goto aQ
	default:
		goto a
	case 2:
		goto aR
	}
z:
	if e != 195 {
		goto aS
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = cF
aT:
	if E != 65 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ar
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eY
	as = 4693469136410378240
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ar
	cH = Fn10130(m, b+1976, b+1960)
	a = m.M
	if cH != 0 {
		goto e
	}
	goto a
B:
	if e != 195 {
		goto aU
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = cC
aV:
	if D != 68 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ap
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eW
	aq = 4693564450324611072
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ap
	cE = Fn10130(m, b+1944, b+1928)
	a = m.M
	if cE == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
G:
	if e != 195 {
		goto aW
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = cy
aX:
	if f == 67 {
		goto aa
	}
	if f != 80 {
		goto h
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = al
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eS
	am = 4693483842378399744
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = al
	cA = Fn10130(m, b+1880, b+1864)
	a = m.M
	if cA != 0 {
		goto s
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = an
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eU
	ao = 4693429622711255040
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = an
	cB = Fn10130(m, b+1848, b+1832)
	a = m.M
	if cB != 0 {
		goto e
	}
	goto h
E:
	if e != 195 {
		goto aY
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = ct
aZ:
	C = B & 65535
	switch C + -68 {
	case 0:
		goto ab
	case 1, 2, 4, 5, 7:
		goto a
	case 3:
		goto a0
	case 6:
		goto a1
	case 8:
		goto X
	default:
	}
	if C != 83 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = af
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eM
	ag = 4693355817993240576
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = af
	cv = Fn10130(m, b+1592, b+1576)
	a = m.M
	if cv != 0 {
		goto e
	}
	goto a
D:
	if e != 195 {
		goto a2
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = ch
a3:
	A = z & 65535
	switch A + -76 {
	case 0:
		goto a4
	case 1:
		goto U
	default:
	}
	if A != 83 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aa
	el = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = em
	ab = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aa
	cj = Fn10130(m, b+968, b+952)
	a = m.M
	if cj == 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eo
	Fn10157(m, b+3616, b+936, 594632, 4922880)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eq
	Fn10157(m, b+3600, b+920, 139696, 4922952)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = es
	cm = Fn10129(m, b+904, 593944, 8)
	a = m.M
	if cm == 0 {
		goto ar
	}
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eu
	Fn10157(m, b+3568, b+888, 660232, 4923024)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ey
	Fn10157(m, b+3536, b+872, 594632, 4923096)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eA
	Fn10157(m, b+3520, b+856, 594416, 4923168)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eC
	Fn10157(m, b+3504, b+840, 183536, 4923240)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eF
	Fn9870(m, b+2736, b+824, b+808, b+792)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if 1 < uint64(ac+-1) {
		goto at
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bL = float64(0)
	p = base.F64_gt(bK, bL) | base.F64_lt(bK, bL) ^ 1
	goto m
F:
	if e != 195 {
		goto a5
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = cb
a6:
	switch y&65535 + -67 {
	case 0:
		goto a7
	case 1:
		goto Z
	default:
		goto a
	case 6:
		goto W
	case 10:
		goto Y
	case 12:
		goto a8
	case 13:
		goto T
	case 16:
		goto a9
	}
a5:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = cc
	goto a6
a8:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = Y
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ek
	Z = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Y
	cg = Fn10130(m, b+632, b+616)
	a = m.M
	if cg != 0 {
		goto c
	}
	goto a
a7:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = W
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ei
	X = 4693393338827538432
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	cf = Fn10130(m, b+600, b+584)
	a = m.M
	if cf != 0 {
		goto c
	}
	goto a
a9:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = S
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ee
	T = 4693359460125507584
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	cd = Fn10130(m, b+536, b+520)
	a = m.M
	if cd != 0 {
		goto k
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = U
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eg
	V = 4693597229515014144
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	ce = Fn10130(m, b+504, b+488)
	a = m.M
	if ce == 0 {
		goto a
	}
	goto p
a2:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = ci
	goto a3
a4:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eK
	ae = 4693365232561553408
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ad
	cs = Fn10130(m, b+1032, b+1016)
	a = m.M
	if cs != 0 {
		goto c
	}
	goto a
aY:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	B = cu
	goto aZ
a1:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aj
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eQ
	ak = 4693454636600786944
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aj
	cx = Fn10130(m, b+1688, b+1672)
	a = m.M
	if cx != 0 {
		goto c
	}
	goto a
a0:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ah
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eO
	ai = 4693554760878391296
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ah
	cw = Fn10130(m, b+1624, b+1608)
	a = m.M
	if cw != 0 {
		goto j
	}
	goto a
aW:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = cz
	goto aX
aU:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = cD
	goto aV
aS:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	E = cG
	goto aT
aM:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	F = cJ
	goto aN
aP:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aB
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e8
	aC = 4693529472110952448
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aB
	cO = Fn10130(m, b+2136, b+2120)
	a = m.M
	if cO != 0 {
		goto k
	}
	goto a
aQ:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = az
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e6
	aA = 4693560670753390592
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = az
	cN = Fn10130(m, b+2104, b+2088)
	a = m.M
	if cN != 0 {
		goto j
	}
	goto a
aR:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ax
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e4
	ay = 4693464257327529984
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ax
	cM = Fn10130(m, b+2072, b+2056)
	a = m.M
	if cM != 0 {
		goto e
	}
	goto a
aO:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = at
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e0
	au = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = at
	cK = Fn10130(m, b+2040, b+2024)
	a = m.M
	if cK != 0 {
		goto e
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = av
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e2
	aw = 4693464875802820608
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = av
	cL = Fn10130(m, b+2008, b+1992)
	a = m.M
	if cL != 0 {
		goto e
	}
	goto a
aJ:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	H = cQ
	goto aK
aL:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aF
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fc
	aG = 4681729856919044096
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aF
	cS = Fn10130(m, b+2264, b+2248)
	a = m.M
	if cS != 0 {
		goto c
	}
	goto a
aH:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	J = cU
	goto aI
aE:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	K = cX
	goto aF
aG:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aL
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fi
	aM = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aL
	cZ = Fn10130(m, b+2360, b+2344)
	a = m.M
	if cZ != 0 {
		goto c
	}
	goto a
aB:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	N = c1
	goto aC
aD:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aP
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fm
	aQ = 4681758444221366272
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aP
	c3 = Fn10130(m, b+2424, b+2408)
	a = m.M
	if c3 != 0 {
		goto c
	}
	goto a
ax:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	P = c5
	goto ay
aA:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aT
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fq
	aU = 4693366194634227712
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aT
	c7 = Fn10130(m, b+2488, b+2472)
	a = m.M
	if c7 != 0 {
		goto c
	}
	goto a
az:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aR
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fo
	aS = 4693353069214171136
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aR
	c6 = Fn10130(m, b+2456, b+2440)
	a = m.M
	if c6 != 0 {
		goto c
	}
	goto a
av:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Q = c9
	goto aw
au:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fu
	db = Fn10003(m, b+776)
	a = m.M
	p = base.B2i32(db == 0)
	goto m
as:
	if base.B2i32(aX == 0) != 0 {
		q = 1
		goto x
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fO
	dh = Fn10003(m, b+648)
	a = m.M
	q = base.B2i32(dh == 0)
	goto x
y:
	t = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bO)) | -2251799813685248
	goto v
u:
	h4 = *(*float64)(unsafe.Add(a, uint32(k)))
	bO = h4
	goto y
ac:
	o = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_ge(o, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		bO = o
		goto y
	}
ba:
	fX = Fn9997(m, o)
	a = m.M
	t = fX
	goto v
ad:
	a3 = 9221120237041090560
	goto ae
l:
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gy
	Fn10157(m, b+3472, b+1224, 660208, 4923888)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gA
	Fn10157(m, b+3456, b+1208, 183536, 4923960)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gD
	Fn9870(m, b+2616, b+1192, b+1176, b+1160)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	if 1 < uint64(a5+-1) {
		goto bb
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2616))
	bU = float64(0)
	R = base.F64_gt(bT, bU) | base.F64_lt(bT, bU) ^ 1
bc:
	if R != 0 {
		goto bd
	}
	bV = float64(1)
be:
	i = bV
	j = v
	goto w
ai:
	if a4 == 0 {
		goto l
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gw
	dx = Fn10003(m, b+1240)
	a = m.M
	if dx != 0 {
		goto aj
	}
	goto l
bb:
	if a5 == 0 {
		i = u
		j = v
		goto w
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gI
	dB = Fn10003(m, b+1144)
	a = m.M
	R = base.B2i32(dB == 0)
	goto bc
bd:
	bV = u
	goto be
ak:
	bX = w
	goto al
am:
	bY = x
	goto an
aq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b0
	goto d
S:
	if base.B2i32(bq == 0) != 0 {
		r = 1
		goto t
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hl
	dU = Fn10003(m, b+312)
	a = m.M
	r = base.B2i32(dU == 0)
	goto t
R:
	if base.B2i32(br == 0) != 0 {
		s = 1
		goto r
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hD
	d0 = Fn10003(m, b+120)
	a = m.M
	s = base.B2i32(d0 == 0)
	goto r
f:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bA
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hN
	bB = 4693453537089159168
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bA
	d5 = Fn10130(m, b+1720, b+1704)
	a = m.M
	if d5 != 0 {
		goto c
	}
	goto a
i:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = by
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hL
	bz = 4681763941779505152
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = by
	d4 = Fn10130(m, b+1752, b+1736)
	a = m.M
	if d4 != 0 {
		goto c
	}
	if f != 74 {
		goto a
	}
	goto f
q:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bw
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hJ
	bx = 4693596817198153728
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bw
	d3 = Fn10130(m, b+1784, b+1768)
	a = m.M
	if d3 != 0 {
		goto p
	}
	if f == 74 {
		goto f
	}
	if f != 82 {
		goto a
	}
	goto i
O:
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bu
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hH
	bv = 4681765591046946816
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bu
	d2 = Fn10130(m, b+1816, b+1800)
	a = m.M
	if d2 != 0 {
		goto g
	}
	switch f + -70 {
	case 0:
		goto q
	case 1, 2, 3:
		goto a
	case 4:
		goto f
	default:
	}
	if f == 82 {
		goto i
	}
	goto a
M:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hY
	Fn9072(m, b+5744, b+88)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	goto o
	goto o
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cF, b, cG, cH, as, c, f, cI, g, Q, cJ, at, au, av, cK, cL int32
	var cM, cN, cO, aw, cP, cQ, cR, ax, h, cS, i, R, cT, ay, az, aA int32
	var cU, cV, cW, cX, cY, cZ, c0, aB, j, c1, k, S, c2, aC, aD, aE int32
	var c3, aF, l, c4, n, T, c5, aG, aH, aI, c6, c7, c8, aJ, c9, da int32
	var db, dc, aK, U, dd, de, aL, o, df, p, V, dg, aM, aN, aO, dh int32
	var aP, q, di, r, W, dj, aQ, aR, aS, dk, dl, dm, dn, aT, do, dp int32
	var dq, dr, ds, aU, s, dt, t, X, du, aV, aW, aX, dv, u, dw, aY int32
	var dx, dy, dz, aZ, v, dA, w, Y, dB, a0, a1, a2, dC, a3, x, dD int32
	var y, Z, dE, a4, a5, a6, dF, dG, dH, dI, a7, z, dJ, A, aa, dK int32
	var a8, a9, ba, dL, dM, dN, bb, B, dO, C, ab, dP, bc, bd, be, dQ int32
	var dR, dS, dT, bf, D, dU, E, ac, dV, bg, bh, bi, dW, bj, F, dX int32
	var G, ad, dY, bk, bl, bm, dZ, d0, d1, d2, bn, H, d3, I, ae, d4 int32
	var bo, bp, bq, d5, d6, d7, br, J, d8, K, af, d9, bs, bt, bu, ea int32
	var eb, bv, L, ec, N, ag, ed, bw, bx, by, ee, ef, eg, eh, bz, ei int32
	var ej, ek, el, em, en, eo, bA, ep, eq, er, es, et int32
	var d, eu, ev, ew, ex, bB, bC, ey, ez, eA, eB, eC, eD, bD, bE, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, bF int64
	var bG, bH, bI, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, bJ, bK, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var bL, e, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, O, bM int64
	var fx, fy, fz, fA, bN, bO, bP, bQ, ah, bR, fB, fC, bS, bT, bU, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, ai int64
	var fT, bV, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var f8, f9, ga, gb, bW, bX, aj, bY, bZ, gc, gd, ge, gf, gg, b0, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, b1, b2, b3, b4, gs, gt, gu int64
	var gv, ak, gw, b5, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, b6, b7, gN, gO, al, gP, b8, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, b9, ca, cb int64
	var cc, g8, g9, cd, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	var ce, cf, cg, ch, hm, hn, ho, hp, am, hq, ci, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, an int64
	var ao, cj, ck, hL, hM, ap, hN, cl, hO, hP, hQ, hR, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, cm, cn, co, cp, h6, h7 int64
	var h8, h9, cq, cr, cs, ct, aq, cu, ia, ib, cv, cw, cx, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, cy int64
	var cz, cA, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int64
	var iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, ar, iX, cB float64
	var P, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, cC, i9, ja, jb float64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, cD, cE, jl, jm, jn, jo, jp float64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB float64
	_ = dc
	cF = m.G0
	b = cF - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1952) {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cG-(b+1952)) < 131073 {
		goto k
	}
	Fn8678(m, b+1952)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
k:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	as = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	iK = *(*float64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eu == 7 {
		goto R
	}
	f = as
S:
	if f == 0 {
		g = as
		goto T
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = cI
T:
	if g == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(Q)>>16) != g {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	at = c + cJ
	au = Q & 65535
	av = au << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ev
	iL = *(*float64)(unsafe.Add(a, uint32(at+av+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = iL
U:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bB
	Fn10157(m, b+1872, b+1584, 125312, 3251688)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ez
	Fn9067(m, b+1888, b+1568)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eD
	cN = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if cN != 4 {
		goto V
	}
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bD
	bE = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bD
	Fn9085(m, b+1824, b+1552)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	aw = base.B2i32(eE == 1)
W:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if eF != 1 {
		goto m
	}
	if aw == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	iM = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(iM, iN)
X:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if cQ == 0 {
		goto Y
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eN
	Fn9166(m, b+1792, b+1504, 125312, b+1488, 3251760, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eP
d:
	ax = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eQ == 7 {
		goto Z
	}
	h = ax
aa:
	if h == 0 {
		i = ax
		goto ab
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cS
ab:
	if i == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+3251832+i<<2&28)))
	if int32(uint32(R)>>16) != i {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ay = c + cT
	az = R & 65535
	aA = az << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eR
	iP = *(*float64)(unsafe.Add(a, uint32(ay+aA+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = iP
ac:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bF
	Fn10157(m, b+4000, b+1456, 125312, 3251904)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bH
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW != 72 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	iQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iQ))))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(cX)
ae:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if eW != 1 {
		goto o
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if eX != 1 {
		goto o
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	iS = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.F64_ge(iR, iS) == 0 {
		goto p
	}
af:
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iu
	Fn10155(m, b+4000, b+1392, 245448, 3251976, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(l1)
	eo = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	bA = c + eo
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+144)))
	jB = *(*float64)(unsafe.Add(a, uint32(bA)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cA
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iv
	Fn10157(m, b+1744, b+1376, 238208, 3252048)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ix
	Fn10155(m, b+1728, b+1360, 245536, 3252120, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iz
	Fn10157(m, b+1712, b+1344, 262944, 3252192)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iC
	Fn9876(m, b+1680, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iJ
	Fn10015(m, b+1264)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
R:
	f = base.I32_trunc_sat_f64_u(iK)
	goto S
l:
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ex
	Fn9162(m, b+4000, b+1600, 245536, 3251616)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 4607182418800017408
	aw = 1
	goto W
m:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eJ
	Fn9558(m, b+1808, b+1536, b+1520)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto X
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	h = base.I32_trunc_sat_f64_u(iO)
	goto aa
n:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eT
	Fn9162(m, b+4000, b+1472, 245536, 3251832)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ac
ad:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eV
	Fn9872(m, b+1856, b+1440)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ae
p:
	aB = 0
	iT = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 7 {
		goto ag
	}
	j = aB
ah:
	if j == 0 {
		k = aB
		goto ai
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = c1
ai:
	if k == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+3252264+k<<2&28)))
	if int32(uint32(S)>>16) != k {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aC = c + c2
	aD = S & 65535
	aE = aD << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = e3
	iU = *(*float64)(unsafe.Add(a, uint32(aC+aE+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = iU
aj:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	aF = 0
	iV = *(*float64)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e8 == 7 {
		goto ak
	}
	l = aF
al:
	if l == 0 {
		n = aF
		goto am
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = c4
am:
	if n == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+3252336+n<<2&28)))
	if int32(uint32(T)>>16) != n {
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aG = c + c5
	aH = T & 65535
	aI = aH << 3
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = e9
	iW = *(*float64)(unsafe.Add(a, uint32(aG+aI+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = iW
an:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bJ
	Fn10157(m, b+4000, b+1216, 125312, 3252408)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fd
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if c8 != 195 {
		goto c
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if fe != 1 {
		goto c
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_ge(ar, float64(0)) == 0 {
		goto c
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aJ = c + base.I32_trunc_sat_f64_u(iX)
	c9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(ar, base.F64_convert_i32_s(c9)) == 0 {
		goto c
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+base.I32_trunc_sat_f64_u(ar))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(da)
ao:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cB = *(*float64)(unsafe.Add(a, uint32(l3)))
	P = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	e = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	dc = base.B2i32(e != 1)
	if e != 1 {
		goto ap
	}
	if bL != 1 {
		goto b
	}
	if base.F64_ne(P, cB) != 0 {
		goto b
	}
e:
	aL = 0
	iY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ft == 7 {
		goto aq
	}
	o = aL
ar:
	if o == 0 {
		p = aL
		goto as
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = df
as:
	if p == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[21])))
	if int32(uint32(V)>>16) != p {
		goto t
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aM = c + dg
	aN = V & 65535
	aO = aN << 3
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fu
	iZ = *(*float64)(unsafe.Add(a, uint32(aM+aO+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = iZ
at:
	O = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = O
	bM = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = O
	if O == 0 {
		goto u
	}
	if O != 7 {
		goto au
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.I32_trunc_sat_f64_u(i0) == 0 {
		goto u
	}
au:
	aP = 0
	i1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fx == 7 {
		goto av
	}
	q = aP
aw:
	if q == 0 {
		r = aP
		goto ax
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = di
ax:
	if r == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[22])))
	if int32(uint32(W)>>16) != r {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aQ = c + dj
	aR = W & 65535
	aS = aR << 3
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fy
	i2 = *(*float64)(unsafe.Add(a, uint32(aQ+aS+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = i2
ay:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bN
	Fn10157(m, b+4000, b+1072, 125312, 3253704)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bP
	Fn9067(m, b+4000, b+1056)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ah
	bR = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bR
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ah
	if base.I32_wrap_i64(ah) != 4 {
		goto az
	}
	bS = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bT
	Fn9085(m, b+4000, b+1040)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bU
	fD = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fD
	aT = base.B2i32(bU == 1)
aA:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if fE != 1 {
		goto w
	}
	if aT == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_add(i3, i4)
aB:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if dp == 0 {
		goto aC
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fM
	Fn9166(m, b+1760, b+992, 125312, b+976, 3253776, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fS
	Fn9874(m, b+4000, b+960, b+944, b+928)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ai
	fT = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fT
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if bV&4294967167 != 67 {
		goto aD
	}
	if ai&4294967167 != 67 {
		goto f
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fX
	Fn10122(m, b+4000, b+880, b+864)
	a = m.M
	fY = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fZ
x:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f7
	aU = 0
	i7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f8 == 7 {
		goto aE
	}
	s = aU
aF:
	if s == 0 {
		t = aU
		goto aG
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dt
aG:
	if t == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[23])))
	if int32(uint32(X)>>16) != t {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aV = c + du
	aW = X & 65535
	aX = aW << 3
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = f9
	i8 = *(*float64)(unsafe.Add(a, uint32(aV+aX+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = i8
aH:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bW
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if aj&-129 != 67 {
		goto aI
	}
	u = -32
aJ:
	dw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	if dw != base.I32_trunc_sat_f64_u(cC) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))) = 0
aK:
	aY = u + 4
	if aY != 0 {
		u = aY
		goto aJ
	}
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = cC
	bY = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bY
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bZ
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bZ
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ge
	Fn9876(m, b+4000, b+832, b+816, b+800, b+784)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	m.G0 = b + 4016
	return
o:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e1
	cZ = Fn10149(m, b+1424, b+1408)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if uint32(cZ) <= 1 {
		goto af
	}
	goto p
ag:
	j = base.I32_trunc_sat_f64_u(iT)
	goto ah
r:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e5
	Fn9162(m, b+4000, b+1248, 45304, 3252264)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto aj
ak:
	l = base.I32_trunc_sat_f64_u(iV)
	goto al
s:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fb
	Fn9162(m, b+4000, b+1232, 245536, 3252336)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto an
c:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fi
	Fn9869(m, b+4000, b+1200, b+1184)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fk
	goto ao
b:
	if e != 1 {
		goto aL
	}
	if base.F64_eq(P, float64(38)) != 0 {
		goto z
	}
A:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g9
	Fn5579(m, b+4000, b+768)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	if 1 < uint64(cd+-1) {
		goto aM
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto B
	}
C:
	bv = 0
	jx = *(*float64)(unsafe.Add(a, uint32(l2)))
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h6 == 7 {
		goto aN
	}
	L = bv
aO:
	if L == 0 {
		N = bv
		goto aP
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = ec
aP:
	if N == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+3253344+N<<2&28)))
	if int32(uint32(ag)>>16) != N {
		goto D
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bw = c + ed
	bx = ag & 65535
	by = bx << 3
	h7 = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = h7
	jy = *(*float64)(unsafe.Add(a, uint32(bw+by+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = jy
aQ:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cq
	Fn10157(m, b+4000, b+400, 125312, 3253416)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	Fn9067(m, b+4000, b+384)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aq
	cu = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cu
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aq
	if base.I32_wrap_i64(aq) != 4 {
		goto aR
	}
	cv = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cv
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	Fn9085(m, b+4000, b+368)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cx
	ic = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ic
	bz = base.B2i32(cx == 1)
aS:
	id = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if id != 1 {
		goto E
	}
	if bz == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	jz = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	jA = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(jz, jA)
aT:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if ej == 0 {
		goto q
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = io
	Fn9166(m, b+4000, b+320, 125312, b+304, 3253488, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iq
	goto d
ap:
	aK = base.I32_wrap_i64(bL)
	U = base.I32_wrap_i64(e)
	if U&-129 != 67 {
		goto aU
	}
	if aK&-129 == 67 {
		goto aV
	}
aU:
	if U != aK {
		goto b
	}
	if U != 4 {
		goto aW
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fo
	dd = Fn10146(m, b+1168, b+1152)
	a = m.M
	if dd != 0 {
		goto b
	}
	goto e
aW:
	if base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(cB) {
		goto b
	}
	goto e
aV:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fs
	de = Fn10130(m, b+1136, b+1120)
	a = m.M
	if de != 0 {
		goto e
	}
	goto b
aq:
	o = base.I32_trunc_sat_f64_u(iY)
	goto ar
t:
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fw
	Fn9162(m, b+4000, b+1104, 45304, 3253560)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto at
aC:
	Fn10017(m, 42, 96824)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 97192)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	q = base.I32_trunc_sat_f64_u(i1)
	goto aw
v:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fA
	Fn9162(m, b+4000, b+1088, 245536, 3253632)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto ay
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4607182418800017408
	aT = 1
	goto aA
w:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fI
	Fn9558(m, b+1776, b+1024, b+1008)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aB
f:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f3
	Fn9559(m, b+4000, b+912, b+896)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f5
	goto x
aD:
	if bV != 1 {
		goto f
	}
	if ai != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(i5, i6)
	goto x
aE:
	s = base.I32_trunc_sat_f64_u(i7)
	goto aF
y:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gb
	Fn9162(m, b+4000, b+848, 264992, 3253848)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aH
z:
	aZ = 0
	i9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gh == 7 {
		goto aX
	}
	v = aZ
aY:
	if v == 0 {
		w = aZ
		goto aZ
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dA
aZ:
	if w == 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+3252480+w<<2&28)))
	if int32(uint32(Y)>>16) != w {
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	a0 = c + dB
	a1 = Y & 65535
	a2 = a1 << 3
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = gi
	ja = *(*float64)(unsafe.Add(a, uint32(a0+a2+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = ja
a0:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gm
	a3 = 0
	jb = *(*float64)(unsafe.Add(a, uint32(l2)))
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gn == 7 {
		goto a1
	}
	x = a3
a2:
	if x == 0 {
		y = a3
		goto a3
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dD
a3:
	if y == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+3252552+y<<2&28)))
	if int32(uint32(Z)>>16) != y {
		goto G
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a4 = c + dE
	a5 = Z & 65535
	a6 = a5 << 3
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = gp
	jc = *(*float64)(unsafe.Add(a, uint32(a4+a6+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = jc
a4:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b1
	Fn10157(m, b+4000, b+256, 125312, 3252624)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b4
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	Fn9874(m, b+4000, b+240, b+224, b+208)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ak
	gw = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gw
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if b5&4294967167 != 67 {
		goto a5
	}
	if ak&4294967167 != 67 {
		goto g
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gA
	Fn10122(m, b+1840, b+160, b+144)
	a = m.M
H:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gI
	a7 = 0
	jf = *(*float64)(unsafe.Add(a, uint32(l2)))
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gJ == 7 {
		goto a6
	}
	z = a7
a7:
	if z == 0 {
		A = a7
		goto a8
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dJ
a8:
	if A == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+3252696+A<<2&28)))
	if int32(uint32(aa)>>16) != A {
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a8 = c + dK
	a9 = aa & 65535
	ba = a9 << 3
	gK = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = gK
	jg = *(*float64)(unsafe.Add(a, uint32(a8+ba+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = jg
a9:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gO
	Fn9881(m, b+4000, b+112, b+96)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = al
	gP = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gP
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if b8&4294967167 != 67 {
		goto ba
	}
	if al&4294967167 != 67 {
		goto h
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gT
	Fn10122(m, b+4000, b+48, b+32)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gV
J:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g3
	bb = 0
	jj = *(*float64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g4 == 7 {
		goto bb
	}
	B = bb
bc:
	if B == 0 {
		C = bb
		goto bd
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dO
bd:
	if C == 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+3252768+C<<2&28)))
	if int32(uint32(ab)>>16) != C {
		goto K
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bc = c + dP
	bd = ab & 65535
	be = bd << 3
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = g5
	jk = *(*float64)(unsafe.Add(a, uint32(bc+be+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = jk
be:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ca
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	Fn10157(m, b+4000, b, 125312, 3252840)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cb
	goto d
aL:
	if base.I32_wrap_i64(e) != 1 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(P) != 38 {
		goto A
	}
	goto z
aX:
	v = base.I32_trunc_sat_f64_u(i9)
	goto aY
F:
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gk
	Fn9162(m, b+4000, b+288, 45304, 3252480)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto a0
a1:
	x = base.I32_trunc_sat_f64_u(jb)
	goto a2
G:
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gr
	Fn9162(m, b+4000, b+272, 245536, 3252552)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto a4
g:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gE
	Fn9559(m, b+4000, b+192, b+176)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gG
	goto H
a5:
	if b5 != 1 {
		goto g
	}
	if ak != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	je = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_add(jd, je)
	goto H
a6:
	z = base.I32_trunc_sat_f64_u(jf)
	goto a7
I:
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	Fn9162(m, b+4000, b+128, 288936, 3252696)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto a9
h:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gZ
	Fn9559(m, b+4000, b+80, b+64)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g1
	goto J
ba:
	if b8 != 1 {
		goto h
	}
	if al != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	jh = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	ji = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_add(jh, ji)
	goto J
bb:
	B = base.I32_trunc_sat_f64_u(jj)
	goto bc
K:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g7
	Fn9162(m, b+4000, b+16, 245536, 3252768)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto be
B:
	bf = 0
	jl = *(*float64)(unsafe.Add(a, uint32(l2)))
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hc == 7 {
		goto bf
	}
	D = bf
bg:
	if D == 0 {
		E = bf
		goto bh
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dU
bh:
	if E == 0 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+3252912+E<<2&28)))
	if int32(uint32(ac)>>16) != E {
		goto L
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bg = c + dV
	bh = ac & 65535
	bi = bh << 3
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = hd
	jm = *(*float64)(unsafe.Add(a, uint32(bg+bi+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = jm
bi:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hh
	bj = 0
	jn = *(*float64)(unsafe.Add(a, uint32(l2)))
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hi == 7 {
		goto bj
	}
	F = bj
bk:
	if F == 0 {
		G = bj
		goto bl
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dX
bl:
	if G == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+3252984+G<<2&28)))
	if int32(uint32(ad)>>16) != G {
		goto M
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bk = c + dY
	bl = ad & 65535
	bm = bl << 3
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = hj
	jo = *(*float64)(unsafe.Add(a, uint32(bk+bm+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = jo
bm:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ce
	Fn10157(m, b+4000, b+704, 125312, 3253056)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ch
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cg
	Fn9874(m, b+4000, b+688, b+672, b+656)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = am
	hq = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hq
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if ci&4294967167 != 67 {
		goto bn
	}
	if am&4294967167 != 67 {
		goto i
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hu
	Fn10122(m, b+4000, b+608, b+592)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hw
N:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hG
	bn = 0
	jr = *(*float64)(unsafe.Add(a, uint32(l2)))
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hH == 7 {
		goto bo
	}
	H = bn
bp:
	if H == 0 {
		I = bn
		goto bq
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = d3
bq:
	if I == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+3253128+I<<2&28)))
	if int32(uint32(ae)>>16) != I {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bo = c + d4
	bp = ae & 65535
	bq = bp << 3
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = hI
	js = *(*float64)(unsafe.Add(a, uint32(bo+bq+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = js
br:
	an = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = an
	cj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cj
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hL
	Fn9870(m, b+4000, b+560, b+544, b+528)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ap
	hN = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hN
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if cl&4294967167 != 67 {
		goto bs
	}
	if ap&4294967167 != 67 {
		goto j
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hR
	Fn10122(m, b+4000, b+480, b+464)
	a = m.M
	hS = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hT
P:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = h1
	br = 0
	jv = *(*float64)(unsafe.Add(a, uint32(l2)))
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h2 == 7 {
		goto bt
	}
	J = br
bu:
	if J == 0 {
		K = br
		goto bv
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = d8
bv:
	if K == 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+3253200+K<<2&28)))
	if int32(uint32(af)>>16) != K {
		goto Q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bs = c + d9
	bt = af & 65535
	bu = bt << 3
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = h3
	jw = *(*float64)(unsafe.Add(a, uint32(bs+bu+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = jw
bw:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cm
	Fn10157(m, b+4000, b+432, 125312, 3253272)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = co
	goto d
aM:
	if cd == 0 {
		goto C
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hb
	dT = Fn10003(m, b+752)
	a = m.M
	if dT == 0 {
		goto C
	}
	goto B
bf:
	D = base.I32_trunc_sat_f64_u(jl)
	goto bg
L:
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hf
	Fn9162(m, b+4000, b+736, 45304, 3252912)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto bi
bj:
	F = base.I32_trunc_sat_f64_u(jn)
	goto bk
M:
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hl
	Fn9162(m, b+4000, b+720, 245536, 3252984)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto bm
i:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hA
	Fn9559(m, b+4000, b+640, b+624)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hC
	goto N
bn:
	if ci != 1 {
		goto i
	}
	if am != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 1
	jp = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	jq = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_add(jp, jq)
	goto N
bo:
	H = base.I32_trunc_sat_f64_u(jr)
	goto bp
O:
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hK
	Fn9162(m, b+4000, b+576, 288960, 3253128)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto br
j:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hX
	Fn9559(m, b+4000, b+512, b+496)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hZ
	goto P
bs:
	if cl != 1 {
		goto j
	}
	if ap != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 1
	jt = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	ju = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_add(jt, ju)
	goto P
bt:
	J = base.I32_trunc_sat_f64_u(jv)
	goto bu
Q:
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h5
	Fn9162(m, b+4000, b+448, 245536, 3253200)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto bw
aN:
	L = base.I32_trunc_sat_f64_u(jx)
	goto aO
D:
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h9
	Fn9162(m, b+4000, b+416, 245536, 3253344)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 4607182418800017408
	bz = 1
	goto aS
E:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ii
	Fn9558(m, b+4000, b+352, b+336)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ik
	goto aT
	goto q
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bE, b, bF, bG, bH, bI, bJ, e, Q, w, g, R, bK, bL, S, bM int32
	var x, bN, bO, bP, T, bQ, bR, bS, U, bT, V, bU, W, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, X, b8, Y, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, Z, cq int32
	var cr, y, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, o, cJ, j, p, cK, f, aa, cL, cM, cN, cO, ab, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var ac, ad, c6, c7, c8, c9, da, db, ae, d, dc, dd, af, de, df, dg int32
	var dh, di, q, dj, dk, dl, z, dm, dn, do, dp, dq, dr, ds int32
	var c, dt, du, ag, ah, dv, ai, dw, dx, dy, dz, h, dA, dB, dC, dD int64
	var i, aj, ak, dE, dF, dG, dH, dI, dJ, dK, k, al, am, an, A, B int64
	var dL, dM, dN, dO, r, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, ao int64
	var dZ, d0, ap, aq, C, D, d1, d2, d3, d4, d5, d6, ar, as, at, d7 int64
	var d8, d9, ea, eb, s, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, l, au, av, aw, E int64
	var F, ey, ez, eA, eB, eC, eD, t, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, ax, eO, eP, ay, az, G, H, eQ, eR, eS, eT, eU, eV, aA int64
	var aB, aC, eW, eX, eY, eZ, e0, e1, e2, u, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, I, aD, aE, fj, fk, J int64
	var fl, fm, fn, K, fo, aF, aG, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, aH, aI, fB, fC, L, fD, fE, fF, aJ, aK, fG, fH, fI int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	var fZ, aL, aM, aN, aO, f0, f1, aP, f2, f3, f4, f5, aQ, aR, f6, f7 int64
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, aS, gh, gi, gj, gk, gl, gm int64
	var aT, aU, gn, gp, aV, aW, aX, aY, gq, N, aZ, a0, gr, gs, v, gt int64
	var gu, a1, a2, gv, gw, gx, gy, a3, a4, gz, gA, a5, gB, a6, gC, a7 int64
	var a8, gD, gE, a9, ba, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, bb int64
	var bc, gP, gQ, gR, gS, gT, gU, bd, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, be int64
	var hy, hz, hA, hB, hC, bf, bg, hD, bh, hE, O, P, bi, bj, hF, hG int64
	var bk, bl, hH, hI, hJ, hK, hL, hM, bm, bn, bo, bp, bq, br, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, bs, bt, h5, h6, bu, bv, h7, h8, bw, bx, h9, by, ia, ib float64
	var ic, id, ie, bz, bA, bB, ig, ih, bC, bD, n, ii, ij, ik, il, im float64
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz float64
	bE = m.G0
	b = bE - 4704
	m.G0 = b
	if 33030144 <= uint32(b+2656) {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bF-(b+2656)) < 131073 {
		goto n
	}
	Fn8678(m, b+2656)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
n:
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
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = du
	Fn10157(m, b+2640, b+2056, 135176, 5276256)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ah
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dv
	ai = ah & 4294967295
	if ai == 72 {
		goto E
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dx
	Fn9115(m, b+2608, b+2040)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dz
	Fn10116(m, b+2024)
	a = m.M
E:
	bJ = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	Q = base.I32_trunc_sat_f64_u(h3)
	w = e + Q
	g = bJ
F:
	if ai != 72 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if R <= g {
		goto c
	}
	if uint32(R) <= uint32(g) {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bK) <= uint32(g) {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+bL+g<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = h
e:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bg
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hD
	if base.I32_wrap_i64(bg) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(Q)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hE
	Fn9424(m, b+2560, b+232, g)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
I:
	q = g + 1
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	Fn10157(m, b+2304, b+216, 139696, 5276328)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	dk = Fn10129(m, b+200, 102208, 10)
	a = m.M
	if dk != 0 {
		z = b + 2576
		goto J
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hG
	Fn10157(m, b+2512, b+184, 594416, 5276400)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	z = b + 2512
J:
	bk = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bk
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hI
	Fn10157(m, b+2304, b+168, 433832, 5276472)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hM
	Fn10157(m, b+2304, b+152, 183536, 5276544)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	Fn10157(m, b+2304, b+136, 593888, 5276616)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bq
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	Fn9901(m, b+2304, b+120, b+104, b+88)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hS
	Fn10157(m, b+2528, b+72, 135424, 5276688)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hW
	Fn10157(m, b+2496, b+56, 183536, 5276760)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hZ
	Fn9870(m, b+2304, b+40, b+24, b+8)
	a = m.M
	ds = m.ExcPending
	if ds == 0 {
		g = q
		goto F
	}
a:
	return
d:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bf
	goto e
c:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if dG != 0 {
		goto K
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(h5) == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dI
	Fn9116(m, b+2304, b+1976)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
L:
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dK
	Fn10157(m, b+2304, b+1960, 135176, 5276832)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = k
	al = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = al
	if k == 0 {
		goto M
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	U = base.I32_trunc_sat_f64_u(h6)
	if k != 7 {
		goto o
	}
	if U != 0 {
		goto o
	}
M:
	Fn10017(m, 42, 97192)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dB
	Fn9207(m, b+2304, b+2008)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dD
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	x = e + base.I32_trunc_sat_f64_u(h4)
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bN) < 3 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bO) <= 2 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+bP)+16))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = i
h:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(ak+-1) {
		goto O
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) != 1 {
		q = g
		goto f
	}
	goto c
H:
	if h&4398046511104 != 0 {
		S = b + 2304
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
g:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aj
	goto h
N:
	if i&4398046511104 != 0 {
		T = b + 2272
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
O:
	if ak == 0 {
		q = g
		goto f
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dF
	bQ = Fn10003(m, b+1992)
	a = m.M
	if bQ == 0 {
		q = g
		goto f
	}
	goto c
o:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	bU = Fn10113(m, V+7842, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(bU)
	W = base.I32_wrap_i64(k)
	if W == 81 {
		goto P
	}
	if W != 72 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+U)+12))
	if bV == 0 {
		goto R
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = am
	Fn10157(m, b+2304, b+1800, 97256, 5277840)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = A
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dO
	Fn9870(m, b+2576, b+1784, b+1768, b+1752)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
S:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dW
p:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ep
	Fn10157(m, b+2624, b+1624, 127048, 5367048)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = et
	Fn207(m, b+2464, l1, b+1608, b+1592)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ex
	Fn10157(m, b+2304, b+1576, 132024, 5367120)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = au
	if l == 0 {
		goto q
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	X = base.I32_trunc_sat_f64_u(h8)
	if l != 7 {
		goto T
	}
	if X == 0 {
		goto q
	}
T:
	b8 = Fn10113(m, V+7843, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(b8)
	Y = base.I32_wrap_i64(l)
	if Y == 81 {
		goto U
	}
	if Y != 72 {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+X)+12))
	if b9 == 0 {
		goto W
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = av
	Fn10157(m, b+2304, b+1416, 97256, 5367336)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = E
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eB
	Fn9870(m, b+2304, b+1400, b+1384, b+1368)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eD
X:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eL
r:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if ck == 0 {
		goto Y
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fe
	Fn9166(m, b+2304, b+1240, 132024, b+1224, 5367480, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fi
	Fn10157(m, b+2304, b+1208, 127048, 5367552)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aD
	aE = I & 4294967295
	if aE == 72 {
		goto Z
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fk
	Fn9872(m, b+2304, b+1192)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = J
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fl
	by = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if J != 1 {
		goto aa
	}
	if base.F64_ne(by, float64(0)) != 0 {
		goto i
	}
b:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fZ
	Fn10157(m, b+2304, b+920, 262976, 5367840)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aL
	Fn10157(m, b+2304, b+904, 609056, 5367912)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aN
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f1
	Fn9881(m, b+2128, b+888, b+872)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(aP+-1) {
		goto ab
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	bB = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = bB
	o = e + l1
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = f6
	ig = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = ig
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f8
	Fn10157(m, b+2304, b+808, 316048, 5368056)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gc
	j = b + 2112
	p = b + 792
	cK = m.G0
	f = cK - 48
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aa == 6 {
		goto ac
	}
	if aa != 33 {
		goto ad
	}
	gd = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ge
	Fn8721(m, f+32, f+16)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = gg
	Fn8779(m, j, f)
	a = m.M
u:
	m.G0 = f + 48
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(aS+-1) {
		goto ae
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto v
	}
w:
	Fn10017(m, 42, 243456)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ej
	goto p
j:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = s
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = s
	Fn9106(m, b+2304, b+1848, b+1832, b+1816)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eh
	goto x
Q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ar
	Fn10157(m, b+2304, b+1688, 97256, 6284040)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = h7
	at = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = at
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eb
	Fn9870(m, b+2592, b+1672, b+1656, b+1640)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto p
P:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dY
	Fn8778(m, b+2224, b+1944)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(ao+-1) {
		goto af
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto y
	}
	goto j
R:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = r
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = r
	Fn8733(m, b+2304, b+1736, b+1720, b+1704)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dU
	goto S
y:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ap
	Fn10157(m, b+2304, b+1912, 97256, 5277912)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = C
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d4
	Fn9870(m, b+2304, b+1896, b+1880, b+1864)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d6
	goto x
af:
	if ao == 0 {
		goto j
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d0
	bZ = Fn10003(m, b+1928)
	a = m.M
	if bZ == 0 {
		goto j
	}
	goto y
z:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fa
	goto r
k:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = u
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = u
	Fn9106(m, b+2304, b+1464, b+1448, b+1432)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e8
	goto z
q:
	Fn10017(m, 42, 97192)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aA
	Fn10157(m, b+2304, b+1304, 97256, 6286776)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = h9
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aC
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e0
	Fn9870(m, b+2304, b+1288, b+1272, b+1256)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = e2
	goto r
U:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eN
	Fn8778(m, b+2176, b+1560)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(ax+-1) {
		goto ag
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto A
	}
	goto k
W:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = t
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = t
	Fn8733(m, b+2304, b+1352, b+1336, b+1320)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eJ
	goto X
A:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ay
	Fn10157(m, b+2304, b+1528, 97256, 5367408)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = G
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eT
	Fn9870(m, b+2304, b+1512, b+1496, b+1480)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eV
	goto z
ag:
	if ax == 0 {
		goto k
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eP
	cd = Fn10003(m, b+1544)
	a = m.M
	if cd == 0 {
		goto k
	}
	goto A
B:
	m.G0 = b + 4704
	return
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fy
	Fn9878(m, b+2432, b+1112, b+1096)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fA
	Fn10157(m, b+2304, b+1080, 97528, 5367624)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aH
	cu = Fn10129(m, b+1064, 99408, 15)
	a = m.M
	if cu == 0 {
		goto b
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fC
	Fn10157(m, b+2304, b+1048, 141216, 5367696)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = L
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fD
	if L == 0 {
		goto ah
	}
	if L != 7 {
		goto b
	}
	id = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(id) != 0 {
		goto b
	}
ah:
	if aE != 72 {
		goto ai
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cw = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ie))+12))
	if cw == 0 {
		goto aj
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fF
	Fn10157(m, b+2304, b+984, 212544, 5367768)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fH
	Fn9881(m, b+2304, b+968, b+952)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fJ
ak:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fP
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	ic = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_add(ic, float64(-1))
	goto C
al:
	if K == 1 {
		y = b + 2624
		goto l
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fu
	Fn9067(m, b+2304, b+1160)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	y = b + 2304
	goto l
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	ia = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	Z = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ia))))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(Z)
	if Z == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cq = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ib))))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(cq)
	y = b + 2624
	goto l
i:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fn
	Fn9872(m, b+2304, b+1176)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = K
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fo
	if base.I32_wrap_i64(K) != 4 {
		goto al
	}
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aG
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aG
	Fn9070(m, b+2304, 1, b+1144, b+1128)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fs
	goto C
aa:
	if base.I32_wrap_i64(J) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto b
	}
	goto i
ai:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fR
	Fn10157(m, b+2400, b+1032, 212544, 6286848)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fV
	Fn9881(m, b+2304, b+1016, b+1000)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fX
	goto b
aj:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fL
	Fn8734(m, b+2304, b+936)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fN
	goto ak
s:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f5
	Fn10157(m, b+2304, b+840, 262976, 5367984)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aQ
	Fn5612(m, l0, l1, b+824)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto B
ab:
	if aP == 0 {
		goto t
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f3
	cF = Fn10003(m, b+856)
	a = m.M
	if cF == 0 {
		goto t
	}
	goto s
ac:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	ih = *(*float64)(unsafe.Add(a, uint32(p)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+base.I32_trunc_sat_f64_u(ih))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(cN)>>4) & 1)
	goto u
ad:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto u
v:
	ab = b + 2304
	Fn9120(m, ab, 4)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gm
	Fn10157(m, ab, b+760, 376, 5368128)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aU
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aT
	Fn9306(m, b+2304, b+744, b+728)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	aW = aV + -1
	if 3 < uint64(aW) {
		goto m
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aX = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aX) {
		goto an
	}
	aY = aX
ao:
	N = aY
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a0
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a0
	Fn9895(m, b+2416, b+712, b+696, b+680, 1, b+2104)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = v
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gu
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a2
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	Fn5615(m, b+2304, b+664, b+648, b+632)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gy
	Fn10157(m, b+2304, b+616, 128032, 5368200)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a3
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gA
	Fn10157(m, b+2304, b+600, 111736, 5368272)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a5
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gB
	if base.I32_wrap_i64(a5) != 7 {
		goto ap
	}
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(ii) == 0 {
		goto aq
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = bB
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[29]))))
	ij = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a6
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gC
	Fn10157(m, b+2304, b+584, 183536, 5368344)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a7
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gE
	Fn10157(m, b+2304, b+568, 111736, 5368416)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ba
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a9
	Fn9870(m, b+2304, b+552, b+536, b+520)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gK
ar:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gO
	Fn10157(m, b+2304, b+504, 470784, 5368488)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bb
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gU
	Fn10157(m, b+2304, b+488, 135192, 5368560)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bd
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gX
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	Fn10157(m, b+2384, b+472, 135208, 5368632)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	il = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g0
	Fn10157(m, b+2304, b+456, 694752, 5368704)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	im = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	Fn10157(m, b+2304, b+440, 702664, 5368776)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	in = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	Fn10157(m, b+2304, b+424, 702680, 5368848)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	io = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	Fn10157(m, b+2304, b+408, 702696, 5368920)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	Fn10157(m, b+2304, b+392, 702720, 5368992)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	ac = 0
	ad = Fn10106(m, ac, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+ad))) = ac
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hf
	Fn10157(m, b+2368, b+376, 316048, 5369064)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hh
	Fn10157(m, b+2304, b+360, 643712, 5369136)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hk
	Fn10157(m, b+2352, b+344, 316048, 5369208)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hm
	Fn10157(m, b+2304, b+328, 688040, 5369280)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	is = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hp
	Fn10157(m, b+2336, b+312, 316048, 5369352)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hr
	Fn10157(m, b+2304, b+296, 687072, 5369424)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	it = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	ae = 17
	Fn9120(m, b+2320, ae)
	a = m.M
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	d = e + base.I32_trunc_sat_f64_u(iu)
	dc = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694282843734409216
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = iv
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ht)
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = iw
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(hu)
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ix
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hv)
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = iy
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(hw)
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = iz
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ik
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(hx)
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = il
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = im
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(gY)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = in
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(g3)
	*(*float64)(unsafe.Add(a, uint32(d)+112)) = io
	*(*uint8)(unsafe.Add(a, uint32(d)+89)) = uint8(g6)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = ip
	*(*uint8)(unsafe.Add(a, uint32(d)+90)) = uint8(g9)
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = iq
	*(*uint8)(unsafe.Add(a, uint32(d)+91)) = uint8(hc)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = base.F64_convert_i32_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(hd)
	*(*float64)(unsafe.Add(a, uint32(d)+144)) = ir
	dd = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+93)) = uint8(dd)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = is
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(hi)
	*(*uint8)(unsafe.Add(a, uint32(d)+95)) = uint8(hn)
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(hs)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = it
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if af != 0 {
		goto as
	}
	de = Fn10115(m, 702784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2072)) = base.F64_convert_i32_u(de)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hA
	Fn9394(m, b+2304, b+280, 2463576, b+264)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
at:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hC
	Fn5611(m, l0, l1, b+248)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto B
ae:
	if aS == 0 {
		goto w
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gi
	cO = Fn10003(m, b+776)
	a = m.M
	if cO == 0 {
		goto w
	}
	goto v
m:
	N = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto D
am:
	if base.F64_ge(n, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto m
	}
au:
	gq = Fn9997(m, n)
	a = m.M
	N = gq
	goto D
an:
	aY = 9221120237041090560
	goto ao
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(af)
	goto at
}
func Fn6994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cX, b, cY, cZ, ap, c, j, c0, k, T, c1, aq, ar, as, c2, at int32
	var l, c3, n, U, c4, au, av, aw, c5, c6, c7, ax, o, c8, p, V int32
	var c9, ay, az, aA, da, aB, q, db, r, W, dc, aC, aD, aE, dd, de int32
	var df, aF, s, dg, t, X, dh, aG, aH, aI, di, dj, aJ, u, dk, v int32
	var Y, dl, aK, aL, aM, dm, dn, aN, w, do, x, Z, dp, aO, aP, aQ int32
	var dq, dr, ds, dt, du, dv, dw, aR, y, dx, z, aa, dy, aS, aT, aU int32
	var dz, dA, dB, dC, aV, A, dD, B, ab, dE, aW, aX, aY, dF, dG, aZ int32
	var C, dH, D, ac, dI, a0, a1, a2, dJ, dK, dL, a3, E, dM, F, ad int32
	var dN, a4, a5, a6, dO, a7, dP, dQ, dR, dS, dT, a8, dU, a9, ba, G int32
	var dV, H, ae, dW, bb, bc, bd, dX, dY, dZ, g, I, d0, e, be, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, bf, J, ea, K, af, eb, bg, bh int32
	var bi, ec, ed, bj, L, ee, N, ag, ef, bk, bl, bm, eg, eh, ei, ej int32
	var ek, el, em, en, ah, eo, ep, eq, bn, O, er, P, ai, es, bo, bp int32
	var bq, et, eu, ev, ew, br, ex, ey, ez, bs, Q, eA, R, aj, eB, bt int32
	var bu, bv, eC, eD, eE, eF, ak, eG, eH, eI, eJ int32
	var d, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, bw, bx, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, by, bz, e2, e3, e4, e5, bA, bB, e6, bC, e7 int64
	var e8, bD, e9, fa, fb, fc, bE, bF, fd, fe, ff, fg, fh, fi, bG, bH int64
	var fj, fk, fl, fm, fn, bI, bJ, bK, bL, fo, fp, fq, fr, fs, ft, fu int64
	var fv, bM, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, bN, bO, fR, bP, bQ, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, bR, f6, f7, f8, f9, ga int64
	var gb, gc, gd, ge, bS, gf, gg, gh, gi, gj, gk, gl, bT, gm, gn, gp int64
	var gq, gr, gs, bU, bV, gt, gu, gv, bW, bX, gw, gx, bY, bZ, gy, gz int64
	var b0, b1, gA, gB, gC, gD, gE, gF, gG, gH, gI, S, gJ, gK, gL, gM int64
	var gN, gO, b2, b3, gP, gQ, b4, b5, gR, gS, gT, gU, gV, gW, b6, gX int64
	var gY, gZ, g0, b7, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, b8, b9 int64
	var ca, cb, hb, al, cc, cd, ce, hc, am, cf, cg, ch, hd, an, ci, cj int64
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ck, cl, ho, hp, cm, hq int64
	var hr, hs, ht, hu, hv, cn, co, cp, hw, hx, hy, hz, hA, hB, hC, hD int64
	var cq, cr, hE, hF, hG, hH, hI, hJ, cs, ct, hK, hL, hM, hN, cu, cv int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, cw, cx, cy, cz, ao, cA int64
	var hY, hZ, cB, cC, cD, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, cE, cF, cG, ij, ik, il, im, in, io int64
	var ip, iq, cH, cI, ir, is, it, iu, iv, iw, cJ, cK, ix, iy, iz, iA int64
	var cL, cM, iB, iC, iD, iE, iF, iG, cN int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW float64
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, cO, cP, i6, i7, i8, i9, ja float64
	var jb, f, jc, jd, h, je, cQ, cR, i, jf, jg, cS, jh, ji, cT, cU float64
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, cV, cW, js, jt, ju float64
	cX = m.G0
	b = cX - 4208
	m.G0 = b
	if 33030144 <= uint32(b+2160) {
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cY-(b+2160)) < 131073 {
		goto j
	}
	Fn8678(m, b+2160)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	ap = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	iH = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto Q
	}
	j = ap
R:
	if j == 0 {
		k = ap
		goto S
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = c0
S:
	if k == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[32])))
	if int32(uint32(T)>>16) != k {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aq = c + c1
	ar = T & 65535
	as = ar << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eL
	iI = *(*float64)(unsafe.Add(a, uint32(aq+as+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iI
T:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eP
	at = 0
	iJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eQ == 7 {
		goto U
	}
	l = at
V:
	if l == 0 {
		n = at
		goto W
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = c3
W:
	if n == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[33])))
	if int32(uint32(U)>>16) != n {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	au = c + c4
	av = U & 65535
	aw = av << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eR
	iK = *(*float64)(unsafe.Add(a, uint32(au+aw+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iK
X:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bw
	Fn10157(m, b+2096, b+1496, 125312, 3062256)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eX
	Fn9878(m, b+2144, b+1480, b+1464)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	ax = 0
	iL = *(*float64)(unsafe.Add(a, uint32(l2)))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eY == 7 {
		goto Y
	}
	o = ax
Z:
	if o == 0 {
		p = ax
		goto aa
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = c8
aa:
	if p == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[34])))
	if int32(uint32(V)>>16) != p {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ay = c + c9
	az = V & 65535
	aA = az << 3
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eZ
	iM = *(*float64)(unsafe.Add(a, uint32(ay+aA+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iM
ab:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = by
	aB = 0
	iN = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 7 {
		goto ac
	}
	q = aB
ad:
	if q == 0 {
		r = aB
		goto ae
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = db
ae:
	if r == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[35])))
	if int32(uint32(W)>>16) != r {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aC = c + dc
	aD = W & 65535
	aE = aD << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e3
	iO = *(*float64)(unsafe.Add(a, uint32(aC+aE+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iO
af:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bA
	Fn10157(m, b+2064, b+1416, 125312, 3062472)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if e6 != 1 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_add(iP, float64(1))
ah:
	aF = 0
	iQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e9 == 7 {
		goto ai
	}
	s = aF
aj:
	if s == 0 {
		t = aF
		goto ak
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dg
ak:
	if t == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[36])))
	if int32(uint32(X)>>16) != t {
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aG = c + dh
	aH = X & 65535
	aI = aH << 3
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fa
	iR = *(*float64)(unsafe.Add(a, uint32(aG+aI+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iR
al:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bE
	Fn10157(m, b+2016, b+1352, 125880, 3062616)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fe
	aJ = 0
	iS = *(*float64)(unsafe.Add(a, uint32(l2)))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ff == 7 {
		goto am
	}
	u = aJ
an:
	if u == 0 {
		v = aJ
		goto ao
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = dk
ao:
	if v == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[37])))
	if int32(uint32(Y)>>16) != v {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aK = c + dl
	aL = Y & 65535
	aM = aL << 3
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fg
	iT = *(*float64)(unsafe.Add(a, uint32(aK+aM+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iT
ap:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bG
	Fn10157(m, b+1776, b+1320, 125896, 3062760)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fj
	iU = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = iU
	aN = 0
	iV = *(*float64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fk == 7 {
		goto aq
	}
	w = aN
ar:
	if w == 0 {
		x = aN
		goto as
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = do
as:
	if x == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[38])))
	if int32(uint32(Z)>>16) != x {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aO = c + dp
	aP = Z & 65535
	aQ = aP << 3
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fl
	iW = *(*float64)(unsafe.Add(a, uint32(aO+aQ+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iW
at:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bJ
	bK = 4683384072163033088
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bL
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bJ
	Fn6984(m, b+2080, l1, b+1288, b+1272, b+1256, b+1240, b+1224, b+1208)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if bM == 0 {
		goto r
	}
	if bM != 7 {
		goto au
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if base.I32_trunc_sat_f64_u(iX) == 0 {
		goto r
	}
au:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fx
	Fn10157(m, b+1920, b+1192, 126080, 3062904)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fB
	Fn10157(m, b+1888, b+1176, 126088, 3062976)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fF
	Fn10157(m, b+1856, b+1160, 125312, 3063048)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fJ
	Fn10157(m, b+1776, b+1144, 125896, 3063120)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fK
	iY = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iY
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fM
	Fn10157(m, b+1824, b+1128, 125880, 3063192)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aR = 0
	iZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fN == 7 {
		goto av
	}
	y = aR
aw:
	if y == 0 {
		z = aR
		goto ax
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dx
ax:
	if z == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[39])))
	if int32(uint32(aa)>>16) != z {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aS = c + dy
	aT = aa & 65535
	aU = aT << 3
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fO
	i0 = *(*float64)(unsafe.Add(a, uint32(aS+aU+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = i0
ay:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bN
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if fR != 1 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_add(i1, float64(1))
aA:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if dB == 0 {
		goto aB
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fZ
	Fn9166(m, b+1776, b+1064, 125312, b+1048, 3063336, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f1
	aV = 0
	i2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f2 == 7 {
		goto aC
	}
	A = aV
aD:
	if A == 0 {
		B = aV
		goto aE
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dD
aE:
	if B == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[40])))
	if int32(uint32(ab)>>16) != B {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aW = c + dE
	aX = ab & 65535
	aY = aX << 3
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f3
	i3 = *(*float64)(unsafe.Add(a, uint32(aW+aY+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = i3
aF:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bR
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f6
	if base.I32_wrap_i64(bR) == 0 {
		goto aG
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ga
	Fn9166(m, b+2112, b+1016, 125880, b+1000, 3063480, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aZ = 0
	i4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gb == 7 {
		goto aH
	}
	C = aZ
aI:
	if C == 0 {
		D = aZ
		goto aJ
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dH
aJ:
	if D == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[41])))
	if int32(uint32(ac)>>16) != D {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a0 = c + dI
	a1 = ac & 65535
	a2 = a1 << 3
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gc
	i5 = *(*float64)(unsafe.Add(a, uint32(a0+a2+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = i5
aK:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bS
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gf
	if base.I32_wrap_i64(bS) == 0 {
		goto aL
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gj
	Fn9166(m, b+1776, b+968, 125896, b+952, 3063624, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gl
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(bT+-1) {
		goto aM
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto v
	}
b:
	bf = 0
	jf = *(*float64)(unsafe.Add(a, uint32(l2)))
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hk == 7 {
		goto aN
	}
	J = bf
aO:
	if J == 0 {
		K = bf
		goto aP
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = ea
aP:
	if K == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[42])))
	if int32(uint32(af)>>16) != K {
		goto w
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bg = c + eb
	bh = af & 65535
	bi = bh << 3
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hl
	jg = *(*float64)(unsafe.Add(a, uint32(bg+bi+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = jg
aQ:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ck
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hp
	Fn9885(m, b+1656, b+536, b+520)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1656))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	if cm != 1 {
		goto aR
	}
	if base.F64_eq(cS, float64(96)) != 0 {
		goto x
	}
y:
	bn = 0
	jm = *(*float64)(unsafe.Add(a, uint32(l2)))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hU == 7 {
		goto aS
	}
	O = bn
aT:
	if O == 0 {
		P = bn
		goto aU
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = er
aU:
	if P == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[43])))
	if int32(uint32(ai)>>16) != P {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bo = c + es
	bp = ai & 65535
	bq = bp << 3
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hV
	jn = *(*float64)(unsafe.Add(a, uint32(bo+bq+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = jn
aV:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cw
	Fn10157(m, b+1776, b+488, 125312, 3064488)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cy
	Fn9067(m, b+1776, b+472)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ao
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cA
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ao
	if base.I32_wrap_i64(ao) != 4 {
		goto aW
	}
	cB = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cC
	Fn9085(m, b+1776, b+456)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cD
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = h0
	br = base.B2i32(cD == 1)
aX:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if h1 != 1 {
		goto A
	}
	if br == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_add(jo, jp)
aY:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if ey == 0 {
		goto aZ
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h9
	Fn9166(m, b+1776, b+408, 125312, b+392, 3064560, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = id
	bs = 0
	jq = *(*float64)(unsafe.Add(a, uint32(l2)))
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ie == 7 {
		goto a0
	}
	Q = bs
a1:
	if Q == 0 {
		R = bs
		goto a2
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = eA
a2:
	if R == 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[44])))
	if int32(uint32(aj)>>16) != R {
		goto B
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bt = c + eB
	bu = aj & 65535
	bv = bu << 3
	ig = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ig
	jr = *(*float64)(unsafe.Add(a, uint32(bt+bv+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = jr
a3:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cE
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(cG+-1) {
		goto a4
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto C
	}
D:
	il = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if il != 1 {
		goto E
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if im != 1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	js = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	jt = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_add(js, jt)
c:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iw
a5:
	cJ = 4687719721389260800
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cK
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cK
	Fn9233(m, b+1776, b+280, b+264)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iA
a6:
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cL
	cM = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cM
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iD
	Fn9876(m, b+1776, b+248, b+232, b+216, b+200)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
a7:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
	m.G0 = b + 4208
	return
a:
	return
Q:
	j = base.I32_trunc_sat_f64_u(iH)
	goto R
k:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eN
	Fn9162(m, b+1776, b+1528, 45304, 3062112)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto T
U:
	l = base.I32_trunc_sat_f64_u(iJ)
	goto V
l:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eT
	Fn9162(m, b+1776, b+1512, 245536, 3062184)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto X
Y:
	o = base.I32_trunc_sat_f64_u(iL)
	goto Z
m:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e1
	Fn9162(m, b+1776, b+1448, 45304, 3062328)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ab
ac:
	q = base.I32_trunc_sat_f64_u(iN)
	goto ad
n:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e5
	Fn9162(m, b+1776, b+1432, 245536, 3062400)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto af
ag:
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bC
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e8
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bC
	Fn9558(m, b+2048, b+1400, b+1384)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ah
ai:
	s = base.I32_trunc_sat_f64_u(iQ)
	goto aj
o:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fc
	Fn9162(m, b+1776, b+1368, 245536, 3062544)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto al
am:
	u = base.I32_trunc_sat_f64_u(iS)
	goto an
p:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fi
	Fn9162(m, b+1776, b+1336, 245536, 3062688)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ap
aq:
	w = base.I32_trunc_sat_f64_u(iV)
	goto ar
q:
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fn
	Fn9162(m, b+1776, b+1304, 264408, 3062832)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto at
d:
	Fn10017(m, 42, 243456)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cu
	cv = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cv
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hQ
	Fn9876(m, b+1776, b+56, b+40, b+24, b+8)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto a7
e:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if hy != 1 {
		goto G
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if hz != 1 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	jk = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_add(jj, jk)
f:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hJ
a8:
	cs = 4681425292198150144
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cs
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ct
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	Fn9233(m, b+1776, b+88, b+72)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hN
	goto F
a9:
	Fn10017(m, 42, 96824)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn10017(m, 42, 96824)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96968)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	y = base.I32_trunc_sat_f64_u(iZ)
	goto aw
s:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fQ
	Fn9162(m, b+1776, b+1112, 245536, 3063264)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto ay
az:
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bQ
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bQ
	Fn9558(m, b+1776, b+1096, b+1080)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fV
	goto aA
aC:
	A = base.I32_trunc_sat_f64_u(i2)
	goto aD
t:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f5
	Fn9162(m, b+1776, b+1032, 245536, 3063408)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aF
aH:
	C = base.I32_trunc_sat_f64_u(i4)
	goto aI
u:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ge
	Fn9162(m, b+1776, b+984, 245536, 3063552)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto aK
v:
	a3 = 0
	i6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gp == 7 {
		goto ba
	}
	E = a3
bb:
	if E == 0 {
		F = a3
		goto bc
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dM
bc:
	if F == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[45])))
	if int32(uint32(ad)>>16) != F {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	a4 = c + dN
	a5 = ad & 65535
	a6 = a5 << 3
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gq
	i7 = *(*float64)(unsafe.Add(a, uint32(a4+a6+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = i7
bd:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(l1)
	a7 = c + l1
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gt
	i8 = *(*float64)(unsafe.Add(a, uint32(a7)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = i8
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gv
	Fn10157(m, b+1776, b+904, 125896, 3063768)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bW
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gx
	Fn10157(m, b+1776, b+888, 125312, 3063840)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bY
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gz
	Fn10157(m, b+1984, b+872, 125880, 3063912)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if base.I32_wrap_i64(b0) == 4 {
		goto be
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if b1&4294967295 != 4 {
		goto bf
	}
be:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gD
	Fn9070(m, b+1776, 1, b+824, b+808)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	S = gE
	f = i9
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = f
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gK
	ba = 0
	jc = *(*float64)(unsafe.Add(a, uint32(l2)))
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gL == 7 {
		goto bh
	}
	G = ba
bi:
	if G == 0 {
		H = ba
		goto bj
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dV
bj:
	if H == 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[46])))
	if int32(uint32(ae)>>16) != H {
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bb = c + dW
	bc = ae & 65535
	bd = bc << 3
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gM
	jd = *(*float64)(unsafe.Add(a, uint32(bb+bd+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = jd
bk:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b2
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gQ
	Fn10157(m, b+1776, b+776, 125312, 3064056)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b5
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gT
	Fn9870(m, b+1776, b+760, b+744, b+728)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gW
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	h = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	g = b + 1696
	I = b + 712
	d0 = m.G0
	e = d0 - 48
	m.G0 = e
	be = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if be == 6 {
		goto bl
	}
	if be != 33 {
		goto bm
	}
	gX = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gY
	Fn8721(m, e+32, e+16)
	a = m.M
	gZ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = g0
	Fn8779(m, g, e)
	a = m.M
J:
	m.G0 = e + 48
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(b7+-1) {
		goto bn
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto K
	}
	goto d
aM:
	if bT == 0 {
		goto b
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gn
	dL = Fn10003(m, b+936)
	a = m.M
	if dL == 0 {
		goto b
	}
	goto v
ba:
	E = base.I32_trunc_sat_f64_u(i6)
	goto bb
H:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gs
	Fn9162(m, b+1776, b+920, 245536, 3063696)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto bd
bf:
	if b0 == 1 {
		a8 = b + 2000
		goto bo
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gG
	Fn9067(m, b+1776, b+856)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	a8 = b + 1776
bo:
	ja = *(*float64)(unsafe.Add(a, uint32(a8)))
	if b1 == 1 {
		a9 = b + 1984
		goto bp
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gI
	Fn9067(m, b+1712, b+840)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a9 = b + 1712
bp:
	jb = *(*float64)(unsafe.Add(a, uint32(a9)))
	S = 1
	f = base.F64_sub(ja, jb)
	goto bg
bh:
	G = base.I32_trunc_sat_f64_u(jc)
	goto bi
I:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gO
	Fn9162(m, b+1776, b+792, 262288, 3063984)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto bk
bl:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	je = *(*float64)(unsafe.Add(a, uint32(I)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+base.I32_trunc_sat_f64_u(je))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(d3)>>4) & 1)
	goto J
bm:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto J
K:
	Fn9120(m, b+1776, 3)
	a = m.M
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g6
	Fn10157(m, b+1808, b+680, 376, 3064128)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ha
	Fn9306(m, b+1776, b+664, b+648)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	b9 = b8 + -1
	if 3 < uint64(b9) {
		goto g
	}
	switch base.I32_wrap_i64(b9) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto bq
	}
	ca = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ca) {
		goto br
	}
	cb = ca
bs:
	al = cb
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = al
	cc = S + -1
	if 3 < uint64(cc) {
		goto h
	}
	switch base.I32_wrap_i64(cc) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bt
	}
	cd = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cd) {
		goto bu
	}
	ce = cd
bv:
	am = ce
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = am
	cf = b6 + -1
	if 3 < uint64(cf) {
		goto i
	}
	switch base.I32_wrap_i64(cf) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bw
	}
	cg = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cg) {
		goto bx
	}
	ch = cg
by:
	an = ch
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = an
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cj
	he = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cj
	Fn9895(m, b+1792, b+632, b+616, b+600, 3, b+1672)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if d8 == 0 {
		goto a9
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hj
	Fn9166(m, b+1776, b+584, 263248, b+568, 3064200, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
bn:
	if b7 == 0 {
		goto d
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g2
	d4 = Fn10003(m, b+696)
	a = m.M
	if d4 == 0 {
		goto d
	}
	goto K
g:
	al = b8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto L
bq:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bz
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
bz:
	hb = Fn9997(m, i)
	a = m.M
	al = hb
	goto L
br:
	cb = 9221120237041090560
	goto bs
h:
	am = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto M
bt:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
bA:
	hc = Fn9997(m, f)
	a = m.M
	am = hc
	goto M
bu:
	ce = 9221120237041090560
	goto bv
i:
	an = b6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto N
bw:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bB
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
bB:
	hd = Fn9997(m, h)
	a = m.M
	an = hd
	goto N
bx:
	ch = 9221120237041090560
	goto by
aN:
	J = base.I32_trunc_sat_f64_u(jf)
	goto aO
w:
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hn
	Fn9162(m, b+1776, b+552, 45304, 3064272)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto aQ
x:
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hr
	bj = 0
	jh = *(*float64)(unsafe.Add(a, uint32(l2)))
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hs == 7 {
		goto bC
	}
	L = bj
bD:
	if L == 0 {
		N = bj
		goto bE
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = ee
bE:
	if N == 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[47])))
	if int32(uint32(ag)>>16) != N {
		goto O
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bk = c + ef
	bl = ag & 65535
	bm = bl << 3
	ht = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ht
	ji = *(*float64)(unsafe.Add(a, uint32(bk+bm+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = ji
bF:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cn
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(cp+-1) {
		goto bG
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) == 1 {
		goto P
	}
	goto e
aR:
	if base.I32_wrap_i64(cm) != 1 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(cS) != 96 {
		goto y
	}
	goto x
bC:
	L = base.I32_trunc_sat_f64_u(jh)
	goto bD
O:
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hv
	Fn9162(m, b+1776, b+184, 264992, 3064344)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto bF
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	goto F
bG:
	if cp == 0 {
		goto e
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hx
	eh = Fn10003(m, b+168)
	a = m.M
	if eh == 0 {
		goto e
	}
	goto P
G:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hD
	Fn9558(m, b+2032, b+152, b+136)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if ah < 6 {
		goto f
	}
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.B2i32(ah == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jl) == 0) != 0 {
		goto f
	}
	if ah|128 == 195 {
		goto f
	}
	cq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cq
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cr
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	Fn9293(m, b+1776, b+120, b+104)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hH
	goto a8
aS:
	O = base.I32_trunc_sat_f64_u(jm)
	goto aT
z:
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hX
	Fn9162(m, b+1776, b+504, 245536, 3064416)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4607182418800017408
	br = 1
	goto aX
A:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h5
	Fn9558(m, b+2000, b+440, b+424)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto aY
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Q = base.I32_trunc_sat_f64_u(jq)
	goto a1
B:
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ii
	Fn9162(m, b+1776, b+376, 264992, 3064632)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto a3
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	goto a6
a4:
	if cG == 0 {
		goto D
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ik
	eD = Fn10003(m, b+360)
	a = m.M
	if eD == 0 {
		goto D
	}
	goto C
E:
	in = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iq
	Fn9558(m, b+2032, b+344, b+328)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if ak < 6 {
		goto c
	}
	ju = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.B2i32(ak == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ju) == 0) != 0 {
		goto c
	}
	if ak|128 == 195 {
		goto c
	}
	cH = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cH
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cI
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	Fn9293(m, b+1776, b+312, b+296)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iu
	goto a5
}
func Fn8702(m *base.Module, l0 int32) {
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, be, bf, bg, bh, Z, e, aa, x, ab, d, g, bi, y, bj int32
	var bk, bl, bm, ac, k, bn, bo, bp, ad, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, ae, l, bD, bE, bF, af, bG, bH, bI, bJ int32
	var ag, ah, bK, bL, bM, bN, ai, n, bO, bP, bQ, aj, bR, bS, bT, bU int32
	var bV, bW, bX, ak, o, bY, bZ, b0, al, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, am, b9, an, p, ca, cb, cc, ao, cd, ce, ap, aq, H, cf, cg int32
	var ch, ar, ci, cj, ck, I, cl, cm, A, cn, as, at, J, B, co, cp int32
	var cq, cr, w, au, cs, C, ct, cu, cv, cw, cx int32
	var f, av, aw, cy, cz, ax, ay, cA, cB, cC, cD, cE, K, cF, cG, cH int64
	var cI, cJ, q, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, az, aA, c0, aB, c1, c2, c3, c4, c5, L, c6, c7, c8 int64
	var c9, N, da, db, dc, dd, de, r, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, aC, aD, dx, aE, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, s, dO int64
	var O, aF, dP, dQ, P, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, aG, d9, ea, t, eb, Q, aH, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, R, aI, eq, er int64
	var es, et, eu, ev, ew, ex, aJ, u, ey, S, aK, ez, eA, D, eB, eC int64
	var eD, eE, aL, eF, aM, v, eG, T, aN, eH, aO, aP, eI, eJ, aQ, aR int64
	var eK, eL, eM, E, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aS, aT int64
	var eX, eY, eZ, e0, aU, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var aV, e9, F, h, fa, U, fb, fc, aW, aX, aY, i, fd, V, fe, aZ float64
	var c, ff, fg, a0, fh, W, fi, a1, a2, fj, a3, fk, X, fl, a4, a5 float64
	var j, z, a6, fm, a7, fn, Y, fo, fp, a8, fq, G, a9, ba, bb, bc float64
	var fr float64
	_, _, _ = bi, bx, by
	bd = m.G0
	b = bd - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(be-(b+1392)) < 131073 {
		goto r
	}
	Fn8678(m, b+1392)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
r:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = av
	aw = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aw
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aw
	Fn9877(m, b+1360, b+1056, b+1040)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ax
	ay = 4697520424441872384
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ax
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cB
	Fn9644(m, b+1376, b+1024, b+1008)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Z = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Fn10106(m, Z, 2)
	a = m.M
	x = e + aa
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aV = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(l0))) = aV
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	ab = base.I32_trunc_sat_f64_u(e9)
	d = e + ab
	F = base.F64_convert_i32_u(ab)
	g = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	bi = base.B2i32(g != 72)
	y = g & -129
	h = float64(0)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = h
	if g != 72 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	U = base.F64_convert_i32_u(bj)
	K = 1
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = U
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if cF != 1 {
		goto s
	}
	if K != 1 {
		goto s
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.F64_lt(fb, U) == 0 {
		goto b
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = h
	if g != 72 {
		goto S
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto t
	}
	k = base.I32_trunc_sat_f64_u(h)
T:
	if 2147483646 < uint32(k) {
		goto u
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bn) <= uint32(k) {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bo) <= uint32(k) {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+bp+k<<3)))
	if q == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(q) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = q
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aA
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c0
	if base.I32_wrap_i64(aA) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = F
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c1
	Fn9424(m, b+1312, b+848, k)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
V:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c3
k:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if bu != 72 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fc))))
	aW = base.F64_convert_i32_u(bv)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aW
	aY = aW
X:
	if base.F64_eq(aY, float64(2)) != 0 {
		goto b
	}
v:
	h = base.F64_add(h, float64(1))
	goto O
a:
	return
Y:
	bx = base.B2i32(g != 72)
	by = base.B2i32(y != 67)
	i = h
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = i
	if g != 72 {
		goto Z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	V = base.F64_convert_i32_u(bz)
	N = 1
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = V
	da = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if da != 1 {
		goto x
	}
	if N != 1 {
		goto x
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.F64_lt(fe, V) != 0 {
		goto y
	}
ab:
	m.G0 = b + 3488
	return
P:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cD
	Fn9872(m, b+3472, b+992)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	U = fa
	K = cE
	goto Q
b:
	goto Y
s:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cJ
	bl = Fn10149(m, b+976, b+960)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != -1 {
		goto b
	}
	goto R
i:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = az
	goto j
S:
	if y != 67 {
		goto ac
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cR
	Fn9060(m, b+3472, b+912, b+896)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cT
	goto k
t:
	if base.F64_gt(h, float64(0)) != 0 {
		goto ad
	}
	ac = 0
ae:
	k = ac
	goto T
ad:
	ac = -1
	goto ae
u:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cN
	Fn9878(m, b+1328, b+880, b+864)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto k
U:
	if q&4398046511104 != 0 {
		ad = b + 3472
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto j
ac:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cX
	Fn9878(m, b+3472, b+944, b+928)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cZ
	goto k
af:
	if base.I32_wrap_i64(L) != 1 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(aX) == 2 {
		goto b
	}
	goto v
W:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c5
	Fn9872(m, b+3472, b+832)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = L
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c6
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if L != 1 {
		goto af
	}
	aY = aX
	goto X
Z:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c8
	Fn9872(m, b+3472, b+816)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	V = fd
	N = c9
	goto aa
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = i
	if g != 72 {
		goto ag
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto z
	}
	l = base.I32_trunc_sat_f64_u(i)
ah:
	if 2147483646 < uint32(l) {
		goto A
	}
	if base.F64_ne(i, base.F64_convert_i32_u(l)) != 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bD) <= uint32(l) {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bE) <= uint32(l) {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+bF+l<<3)))
	if r == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(r) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = r
m:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aD
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dx
	if base.I32_wrap_i64(aD) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = F
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dy
	Fn9424(m, b+3472, b+672, l)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dA
aj:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dC
n:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dE
	ag = 0
	ah = Fn10106(m, ag, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+ah))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ah)
	aZ = i
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	c = base.F64_add(aZ, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = c
	if g != 72 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bK)
am:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if dJ != 1 {
		goto an
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_lt(c, ff) == 0 {
		goto c
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = c
	if g != 72 {
		goto ap
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto B
	}
	n = base.I32_trunc_sat_f64_u(c)
aq:
	if 2147483646 < uint32(n) {
		goto C
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto C
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bO) <= uint32(n) {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bP) <= uint32(n) {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+bQ+n<<3)))
	if s == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(s) {
		goto ar
	}
	W = base.F64_reinterpret_i64(s)
	P = 1
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = W
o:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bV != 72 {
		goto as
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bW = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fi))))
	a2 = base.F64_convert_i32_u(bW)
at:
	if base.F64_eq(a2, float64(2)) != 0 {
		goto c
	}
E:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = c
	if g != 72 {
		goto au
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto F
	}
	o = base.I32_trunc_sat_f64_u(c)
av:
	if 2147483646 < uint32(o) {
		goto G
	}
	if base.F64_ne(c, base.F64_convert_i32_u(o)) != 0 {
		goto G
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bY) <= uint32(o) {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bZ) <= uint32(o) {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+b0+o<<3)))
	if t == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto aw
	}
	X = base.F64_reinterpret_i64(t)
	R = 1
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = X
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aI
	if b5 != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fl))))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(b6)
ay:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ex
	Fn9873(m, b+3456, b+352, b+336, b+320)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aZ = c
	goto ak
x:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = de
	bB = Fn10149(m, b+800, b+784)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != -1 {
		goto ab
	}
	goto y
l:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aC
	goto m
ag:
	if y != 67 {
		goto az
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = do
	Fn9060(m, b+3472, b+736, b+720)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dq
	goto n
z:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aA
	}
	ae = 0
aB:
	l = ae
	goto ah
aA:
	ae = -1
	goto aB
A:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = di
	Fn9878(m, b+3472, b+704, b+688)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dk
	goto n
ai:
	if r&4398046511104 != 0 {
		af = b + 3472
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
az:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = du
	Fn9878(m, b+3472, b+768, b+752)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dw
	goto n
aC:
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a5 = float64(0)
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	am = base.I32_wrap_i64(aJ)
	j = a5
	z = a5
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	a6 = base.F64_convert_i32_u(b9)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = a6
	if base.F64_lt(j, a6) == 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = j
	if base.F64_gt(j, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto I
	}
	p = base.I32_trunc_sat_f64_u(j)
aF:
	if 2147483646 < uint32(p) {
		goto J
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto J
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ca) <= uint32(p) {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(cb) <= uint32(p) {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+cc+p<<3)))
	if u == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(u) {
		goto aG
	}
	D = 1
	Y = base.F64_reinterpret_i64(u)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = Y
	aM = D
aH:
	ap = base.I32_wrap_i64(aM)
	if ap != 72 {
		goto aI
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aq = base.I32_trunc_sat_f64_u(fo)
	H = e + aq
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if cf == 0 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cg == 0 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)+4))
	v = *(*int64)(unsafe.Add(a, uint32(e+ch)))
	if v == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(v) {
		goto aJ
	}
	a9 = base.F64_reinterpret_i64(v)
aK:
	A = base.B2i32(aJ != 1) | base.F64_ne(a9, a4)
p:
	if A != 0 {
		goto aL
	}
	ba = float64(1)
aM:
	bb = ba
aN:
	j = base.F64_add(j, float64(1))
	z = bb
	goto aD
al:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dG
	Fn9872(m, b+3472, b+656)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dI
	goto am
c:
	goto aC
an:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dN
	bM = Fn10149(m, b+640, b+624)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != -1 {
		goto c
	}
	goto ao
ap:
	if y != 67 {
		goto aO
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dY
	Fn9060(m, b+3472, b+576, b+560)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d0
	goto o
B:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aP
	}
	ai = 0
aQ:
	n = ai
	goto aq
aP:
	ai = -1
	goto aQ
C:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dU
	Fn9878(m, b+1264, b+544, b+528)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto o
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = F
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	Fn9424(m, b+3472, b+512, n)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fh = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	W = fh
	P = dQ
	goto D
ar:
	if s&4398046511104 == 0 {
		goto aR
	}
	aj = b + 3472
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fg = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	a0 = fg
	O = dO
aS:
	if base.I32_wrap_i64(O) != 0 {
		W = a0
		P = O
		goto D
	}
	goto d
aR:
	a0 = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	O = int64(uint64(s)>>43) & 255
	goto aS
aO:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d4
	Fn9878(m, b+3472, b+608, b+592)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d6
	goto o
aT:
	if base.I32_wrap_i64(aG) != 1 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(a1) == 2 {
		goto c
	}
	goto E
as:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	Fn9872(m, b+3472, b+496)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if aG != 1 {
		goto aT
	}
	a2 = a1
	goto at
h:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	X = fk
	R = ep
	goto H
au:
	if y != 67 {
		goto aU
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ek
	Fn9060(m, b+3472, b+448, b+432)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto h
F:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aV
	}
	ak = 0
aW:
	o = ak
	goto av
aV:
	ak = -1
	goto aW
G:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eg
	Fn9878(m, b+3472, b+416, b+400)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto h
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = F
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ec
	Fn9424(m, b+3472, b+384, o)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto h
aw:
	if t&4398046511104 == 0 {
		goto aX
	}
	al = b + 3472
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	a3 = fj
	Q = eb
aY:
	if base.I32_wrap_i64(Q) != 0 {
		X = a3
		R = Q
		goto H
	}
	goto e
aX:
	a3 = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	Q = int64(uint64(t)>>43) & 255
	goto aY
aU:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	Fn9878(m, b+3472, b+480, b+464)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto h
ax:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = er
	Fn9872(m, b+3472, b+368)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ay
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = j
	bc = float64(0)
	if base.F64_gt(z, bc)|base.F64_lt(z, bc) != 0 {
		i = c
		goto w
	}
	cn = 2
	as = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[48]))))
	J = as * 12
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	if uint32(co) <= uint32(B) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49]))) = B + at
	cp = *(*int32)(unsafe.Add(a, _consts[51]))
	cq = 72
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(B)>>4)))) = uint8(cq)
	w = B
a0:
	au = 0
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	C = cs + w
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eW
	Fn10109(m, w, 0, b+304)
	a = m.M
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aS
	aT = 4697520424441872384
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eY
	Fn9799(m, b+1088, b+288, b+272)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e0
	Fn10112(m, w, 1, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(w)
	fr = *(*float64)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aU
	if cu != 72 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	cv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fr))))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(cv)
L:
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e8
	Fn9873(m, b+3456, b+224, b+208, b+192)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	i = c
	goto w
I:
	if base.F64_gt(j, float64(0)) != 0 {
		goto a2
	}
	an = 0
a3:
	p = an
	goto aF
a2:
	an = -1
	goto a3
J:
	eB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eE
	Fn9878(m, b+3472, b+176, b+160)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aL
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eF
	aM = aL
	goto aH
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aV
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ez
	Fn9424(m, b+3472, b+144, p)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fn = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	D = eA
	Y = fn
	goto K
aG:
	if u&4398046511104 == 0 {
		goto a4
	}
	ao = b + 3472
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fm = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	S = ey
	a7 = fm
a5:
	if base.I32_wrap_i64(S) != 0 {
		D = S
		Y = a7
		goto K
	}
	goto f
a4:
	S = int64(uint64(u)>>43) & 255
	a7 = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto a5
a6:
	I = base.I32_wrap_i64(E)
	if I&-129 != 67 {
		goto M
	}
	if am&-129 != 67 {
		goto M
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	cl = Fn10130(m, b+16, b)
	a = m.M
	A = base.B2i32(cl == 0)
	goto p
N:
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = E
	if E != 1 {
		goto a6
	}
	a9 = G
	goto aK
q:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fq = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	E = eM
	G = fq
	goto N
aI:
	if ap&-129 != 67 {
		goto a7
	}
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aP
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	Fn9060(m, b+3472, b+96, b+80)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto q
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aq)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	Fn9424(m, b+3472, b+64, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto q
aJ:
	if v&4398046511104 == 0 {
		goto a8
	}
	ar = b + 3472
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	T = eG
	a8 = fp
a9:
	if base.I32_wrap_i64(T) != 0 {
		E = T
		G = a8
		goto N
	}
	goto g
a8:
	T = int64(uint64(v)>>43) & 255
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto a9
a7:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aR
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9878(m, b+3472, b+128, b+112)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto q
M:
	if I != am {
		bb = z
		goto aN
	}
	if I == 4 {
		eR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = eR
		eS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = eS
		eT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = eT
		eU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = eU
		cm = Fn10146(m, b+48, b+32)
		a = m.M
		A = base.B2i32(cm != 0)
		goto p
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(G) != base.I32_trunc_sat_f64_u(a4))
	goto p
aL:
	ba = z
	goto aM
aZ:
	cr = Fn10019(m, at, 72)
	a = m.M
	w = cr
	goto a0
a1:
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e2
	Fn9872(m, b+3472, b+240)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto L
	goto L
}
