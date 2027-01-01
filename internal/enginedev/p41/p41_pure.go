package p41

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p40"
	"unsafe"
)

func Fn24(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bR, a, bS, bT, bU, bV, bW, l, e, bX, bY, bZ, h, d, b0, b1 int32
	var b2, A, b3, b4, b5, b6, b7, B, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, C, co, cp, cq, D, cr, cs, ct int32
	var cu, cv, E, cw, cx, cy, cz, F, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, s, G, i, H, t, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, n, c7 int32
	var c8, c9, I, J, da, db, dc, dd, de, df, K, dg, dh, di, L, dj int32
	var dk, N, dl, dm, dn, do, O, P, Q, u, q, dp, dq, dr, o, p int32
	var R, S, ds, dt int32
	var c, du, dv, dw, dx, dy, dz, T, U, dA, dB, V, W, X, dC, dD int64
	var dE, dF, dG, Y, dH, dI, dJ, dK, dL, dM, dN, dO, dP, Z, dQ, dR int64
	var aa, ab, dS, dT, ac, dU, dV, dW, dX, ad, dY, dZ, ae, af, d0, d1 int64
	var ag, ah, d2, d3, ai, aj, d4, d5, ak, al, am, d6, d7, an, ao, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, ap, aq, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, ar, as, eq, er, es, et, eu, at, au, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, av, eJ, eK, aw, ax, eL int64
	var eM, ay, az, aA, eN, eO, aB, aC, eP, eQ, aD, eR, eS, aE, aF, aG int64
	var eT, eU, aH, eV, eW, aI, aJ, aK, eX, eY, aL, aM, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, aN, aO, e7, e8, aP, aQ, e9, fa, aR, aS, fb, fc int64
	var fd, fe, ff, fg, aT, fh, fi, aU, aV, aW, fj, fk, aX, aY, fl, fm int64
	var aZ, fn, fo, a0, a1, a2, fp, fq, a3, fr, fs, a4, ft, a5, a6, fu int64
	var fv, fw, fx, fy, fz, fA, j, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, a7, a8, fR, a9, fS, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, ba, f1, f2, bb, bc, bd, f3, f4, be, f5, f6, bf int64
	var bg, bh, f7, f8, bi, bj, f9, ga, gb, gc, gd, ge, gf, gg, v, bk int64
	var gh, gi, bl, bm, bn, bo, gj, gk, gl, gm, gn, gp, bp, bq, gq, gr int64
	var br, bs, gs, gt, gu, gv, gw, gx, bt, gy, gz, gA, bu, bv, gB, gC int64
	var bw, gD, gE, gF, gG, bx, by, bz, gH, gI, bA, bB, gJ, gK, gL, gM int64
	var gN, gO, w, gP, bC, bD, gQ, gR, gS, gT, gU, gV, bE, bF, bG, gW int64
	var gX, gY, gZ, g0, g1, x, g2, g3, g4, g5, g6, g7, bH, g8, g9, ha int64
	var f, bI, hb, hc, hd, bJ int64
	var r, he, hf, hg, hh, k, bK, hi, bL, hj, bM, hk, bN, bO, hl, y float64
	var bP, hm, hn, ho, z, hp, hq, g, bQ float64
	bR = m.G0
	a = bR - 5152
	m.G0 = a
	if 33030144 <= uint32(a+3088) {
		goto l
	}
	bS = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bS-(a+3088)) < 131073 {
		goto l
	}
	Fn1437(m, a+3088)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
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
	du = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dv
	Fn3826(m, a+3056, a+2224, 146200, 1546784)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = dz
	Fn3826(m, a+5136, a+2208, 86568, 1546856)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = T
	dA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = dB
	Fn3826(m, a+5136, a+2192, 158616, 1546928)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 37
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = r
	l = *(*int32)(unsafe.Add(b, _consts[3]))
	e = l + l1
	X = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1216)))
	he = *(*float64)(unsafe.Add(b, uint32(e)+1208))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = he
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = X
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = X
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dG
	Fn2476(m, a+5136, a+2176, a+2160, a+2144)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = r
	Y = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1232)))
	hf = *(*float64)(unsafe.Add(b, uint32(e)+1224))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = Y
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Y
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dL
	Fn2476(m, a+5136, a+2128, a+2112, a+2096)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dP
	Fn758(m, a+5136, l1, a+2080, a+2064)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+3048))
	if h|128 != 195 {
		goto b
	}
	hg = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	d = l + base.I32_trunc_sat_f64_u(hg)
	b0 = *(*int32)(unsafe.Add(b, uint32(d)))
	switch b0 + -3 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	default:
	}
b:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gg
	Fn3826(m, a+5136, a+496, 90728, 1547648)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = v
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bk
	n = base.I32_wrap_i64(v)
	switch n + -1 {
	case 0, 3:
		goto m
	case 1, 2:
		goto c
	default:
	}
	if n == 195 {
		goto m
	}
	if n != 67 {
		goto c
	}
m:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gi
	Fn3826(m, a+5136, a+480, 148600, 1547720)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bl
	if uint32(n) < 6 {
		goto f
	}
	if n != 7 {
		goto B
	}
	hk = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	if base.I32_trunc_sat_f64_u(hk) == 0 {
		goto f
	}
B:
	if (n|128)&255 == 195 {
		goto f
	}
	bn = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bn
	bo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bo
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bo
	Fn1775(m, a+5136, a+464, a+448)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gm
C:
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bp
	bq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gr
	Fn1720(m, a+2368, a+432, a+416)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	br = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	bO = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	if bs != 1 {
		goto D
	}
	if br != 1 {
		goto e
	}
	if base.F64_eq(bN, bO) != 0 {
		goto c
	}
e:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gx
	Fn3826(m, a+5136, a+368, 123176, 1547792)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bt
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gy
	if base.I32_wrap_i64(bt) != 2 {
		goto E
	}
	hl = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	if base.I32_trunc_sat_f64_u(hl) == 1 {
		goto c
	}
E:
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gA
	Fn3826(m, a+5136, a+352, 148600, 1548008)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bu
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gC
	Fn25(m, a+5136, l1, a+336, a+320)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	if 1 < uint64(bw+-1) {
		goto F
	}
	y = float64(0)
	bP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if base.F64_gt(bP, y)|base.F64_lt(bP, y) == 1 {
		goto c
	}
	g = y
d:
	bH = 2
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bH
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = g
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = g8
	bQ = float64(0)
	if base.F64_gt(g, bQ)|base.F64_lt(g, bQ) != 0 {
		goto G
	}
	O = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	P = 72
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(O<<1)+uint32(_consts[5]))))
	u = O * 12
	q = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[6])))
	dp = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[7])))
	if uint32(dp) <= uint32(q) {
		goto H
	}
	*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[6]))) = q + Q
	dq = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(dq+int32(uint32(q)>>4)))) = uint8(P)
	o = q
I:
	p = l + o
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 2
	R = 16
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = o + R
	S = 0
	*(*int32)(unsafe.Add(b, uint32(p))) = S
	g9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ha
	Fn3788(m, o, S, a+64)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(p))) = 2
	*(*int64)(unsafe.Add(b, uint32(p)+24)) = -2234207627640831
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(o)
	bI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	hb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	hc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bI
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a))) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hb
	Fn230(m, a+5136, l1, a+48, a+32, a+R, a)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
G:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(b, uint32(l0))) = bJ
	m.G0 = a + 5152
	return
a:
	return
n:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = r
	goto b
J:
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ba
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f2
	bb = 4676898053070782464
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ba
	c0 = Fn3807(m, a+944, a+928)
	b = m.M
	if c0 == 0 {
		goto K
	}
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bc
	bd = 4680548431674998784
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bc
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = f4
	Fn80(m, a+5136, l1, a+912, a+896)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto b
o:
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = 0
	k = float64(0)
L:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = ft
	a5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = a5
	a6 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+3680)))
	bK = *(*float64)(unsafe.Add(b, uint32(e)+3672))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = a6
	if a6 != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 1
	cO = *(*int32)(unsafe.Add(b, uint32(l+base.I32_trunc_sat_f64_u(bK))))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(cO)
N:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if fw != 1 {
		goto O
	}
	hi = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	if base.F64_lt(k, hi) != 0 {
		goto p
	}
	goto n
P:
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = a3
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fs
	a4 = 4684960222081449984
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = a3
	cN = Fn3807(m, a+1200, a+1184)
	b = m.M
	if cN == 0 {
		goto b
	}
	goto o
g:
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = a1
	a2 = 4684965719639588864
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a1
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fq
	Fn80(m, a+5136, l1, a+624, a+608)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
Q:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aZ
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fo
	a0 = 4684963520616333312
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aZ
	cL = Fn3807(m, a+656, a+640)
	b = m.M
	if cL == 0 {
		goto b
	}
	goto g
R:
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aT
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fi
	aU = 4684962970860519424
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aT
	cI = Fn3807(m, a+592, a+576)
	b = m.M
	if cI == 0 {
		goto b
	}
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aV
	aW = 4684514095238479872
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aV
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = fk
	Fn80(m, a+5136, l1, a+560, a+544)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aX = 4684517943529177088
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aY
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fm
	Fn80(m, a+5136, l1, a+528, a+512)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
A:
	if h != 195 {
		goto S
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = cy
T:
	if F != 116 {
		goto b
	}
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aH
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = eW
	aI = 4684386826767564800
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aH
	cA = Fn3807(m, a+2048, a+2032)
	b = m.M
	if cA == 0 {
		goto b
	}
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aJ
	aK = 4684386826767564800
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aJ
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = eY
	Fn68(m, a+5136, l1, a+2016, a+2000)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aL = 4684530587912896512
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aM
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = e0
	Fn80(m, a+5136, l1, a+1984, a+1968)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = e4
	Fn73(m, a+5136, l1, a+1952, a+1936)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = e6
	Fn3826(m, a+5136, a+1920, 3152, 1547432)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aN
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = e8
	Fn3826(m, a+5136, a+1904, 101232, 1547504)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aP
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fa
	Fn3826(m, a+5136, a+1888, 90728, 1547576)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aS
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aS
	Fn447(m, a+5136, l1, a+1872, a+1856, a+1840, a+1824)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
z:
	if h != 195 {
		goto U
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = cu
V:
	if E != 100 {
		goto b
	}
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aD
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = eS
	aE = 4684965169883774976
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aD
	cw = Fn3807(m, a+1808, a+1792)
	b = m.M
	if cw == 0 {
		goto b
	}
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aF
	aG = 4684515194750107648
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aF
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eU
	Fn80(m, a+5136, l1, a+1776, a+1760)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
h:
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = az
	aA = 4680548431674998784
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = az
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eO
	Fn80(m, a+5136, l1, a+1648, a+1632)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aB = 4684965719639588864
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aC
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eQ
	Fn80(m, a+5136, l1, a+1616, a+1600)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
w:
	if h != 195 {
		goto W
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = cp
X:
	if D != 108 {
		goto b
	}
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ax
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eM
	ay = 4684354116296638464
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ax
	cr = Fn3807(m, a+1744, a+1728)
	b = m.M
	if cr == 0 {
		goto b
	}
	goto h
v:
	if h != 195 {
		goto Y
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	C = cm
Z:
	if C != 105 {
		goto b
	}
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = av
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eK
	aw = 4684958297936101376
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = av
	co = Fn3807(m, a+1712, a+1696)
	b = m.M
	if co != 0 {
		goto h
	}
	goto b
x:
	if h != 195 {
		goto aa
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	B = b6
ab:
	switch B&65535 + -97 {
	case 0:
		goto ac
	default:
		goto b
	case 4:
		goto ad
	case 8:
		goto ae
	case 21:
		goto P
	}
y:
	if h != 195 {
		goto af
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	A = b1
ag:
	switch A&65535 + -100 {
	case 0:
		goto R
	default:
		goto b
	case 5:
		goto Q
	case 11:
		goto ah
	case 15:
		goto J
	}
af:
	b2 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	A = b2
	goto ag
ah:
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = Z
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dR
	aa = 4673071752606121984
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Z
	b3 = Fn3807(m, a+752, a+736)
	b = m.M
	if b3 != 0 {
		goto g
	}
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ab
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dT
	ac = 4684962421104705536
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ab
	b4 = Fn3807(m, a+720, a+704)
	b = m.M
	if b4 == 0 {
		goto b
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dX
	Fn70(m, a+5136, l1, a+688, a+672)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
aa:
	b7 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	B = b7
	goto ab
ae:
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ah
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = d3
	ai = 4681657289151610880
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ah
	ca = Fn3807(m, a+1680, a+1664)
	b = m.M
	if ca != 0 {
		goto h
	}
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aj
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = d5
	ak = 4676659459047555072
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aj
	cb = Fn3807(m, a+1584, a+1568)
	b = m.M
	if cb == 0 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = al
	am = 4676659459047555072
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = al
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d7
	Fn68(m, a+5136, l1, a+1552, a+1536)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	an = 4684530587912896512
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ao
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = d9
	Fn80(m, a+5136, l1, a+1520, a+1504)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ed
	Fn69(m, a+5136, l1, a+1488, a+1472)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ef
	Fn3826(m, a+5136, a+1456, 3152, 1547000)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = ap
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = eh
	Fn3826(m, a+2992, a+1440, 101232, 1547072)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = el
	Fn3826(m, a+2960, a+1424, 119456, 1547144)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ep
	Fn3826(m, a+5136, a+1408, 119712, 1547216)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ar
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = er
	Fn3826(m, a+5136, a+1392, 86568, 1547288)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = es
	hh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = hh
	et = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = eu
	Fn3826(m, a+2880, a+1376, 368, 1547360)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	at = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = at
	au = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = au
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = au
	Fn444(m, a+5136, l1, a+1360, a+1344, a+1328, a+1312, a+1296, a+1280, a+1264, a+1248)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
ac:
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = af
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d1
	ag = 4684960771837263872
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = af
	b9 = Fn3807(m, a+1232, a+1216)
	b = m.M
	if b9 != 0 {
		goto o
	}
	goto b
ad:
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ad
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dZ
	ae = 4684961321593077760
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ad
	b8 = Fn3807(m, a+976, a+960)
	b = m.M
	if b8 != 0 {
		goto g
	}
	goto b
Y:
	cn = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	C = cn
	goto Z
W:
	cq = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = cq
	goto X
U:
	cv = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = cv
	goto V
S:
	cz = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = cz
	goto T
M:
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fv
	Fn2475(m, a+2976, a+1168)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto N
p:
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = r
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e)+3680)))
	bL = *(*float64)(unsafe.Add(b, uint32(e)+3672))
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = base.I64_extend_i32_u(s)
	if s != 72 {
		goto ai
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto q
	}
	i = base.I32_trunc_sat_f64_u(k)
aj:
	if 2147483646 < uint32(i) {
		goto r
	}
	if base.F64_ne(k, base.F64_convert_i32_u(i)) != 0 {
		goto r
	}
	H = base.I32_trunc_sat_f64_u(bL)
	t = l + H
	cS = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(cS) <= uint32(i) {
		goto i
	}
	cT = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(cT) <= uint32(i) {
		goto i
	}
	cU = *(*int32)(unsafe.Add(b, uint32(t)+4))
	j = *(*int64)(unsafe.Add(b, uint32(l+cU+i<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = j
j:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a8
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = fR
	if base.I32_wrap_i64(a8) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(H)
	a9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = a9
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fS
	Fn2167(m, a+2912, a+1024, i)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
al:
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = fU
k:
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fY
	Fn80(m, a+5136, l1, a+1008, a+992)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = f0
	hj = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	bM = base.F64_add(hj, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = bM
	k = bM
	goto L
O:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fA
	cQ = Fn3820(m, a+1152, a+1136)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != -1 {
		goto n
	}
	goto p
i:
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = a7
	goto j
ai:
	if s&127 != 67 {
		goto am
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fI
	Fn1689(m, a+5136, a+1088, a+1072)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = fK
	goto k
q:
	if base.F64_gt(k, float64(0)) != 0 {
		goto an
	}
	G = 0
ao:
	i = G
	goto aj
an:
	G = -1
	goto ao
r:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fE
	Fn2481(m, a+2928, a+1056, a+1040)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto k
ak:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
am:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fO
	Fn2481(m, a+5136, a+1120, a+1104)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = fQ
	goto k
K:
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = be
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = f6
	bf = 4684358789221056512
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = be
	c2 = Fn3807(m, a+880, a+864)
	b = m.M
	if c2 == 0 {
		goto b
	}
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bg
	bh = 4684358789221056512
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bg
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f8
	Fn68(m, a+5136, l1, a+848, a+832)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bi = 4684530587912896512
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bj
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ga
	Fn80(m, a+5136, l1, a+816, a+800)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ge
	Fn72(m, a+5136, l1, a+784, a+768)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
ap:
	Fn3714(m, 42, 85048)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gG
	Fn3826(m, a+3008, a+288, 122512, 1548080)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	if bx != 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = 0
s:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gO
	Fn3826(m, a+5136, a+208, 148536, 1548152)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = w
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gP
	if w != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = 0
t:
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gV
	Fn3826(m, a+2944, a+160, 148584, 1548224)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	if bE != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = 0
u:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g1
	Fn3826(m, a+5136, a+112, 148568, 1548296)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = x
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = g2
	z = float64(1)
	if x == 0 {
		g = z
		goto d
	}
	if x != 7 {
		goto at
	}
	hp = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	if base.I32_trunc_sat_f64_u(hp) == 0 {
		g = z
		goto d
	}
at:
	g3 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+3696)))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = g3
	hq = *(*float64)(unsafe.Add(b, uint32(e)+3688))
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = hq
	dn = *(*int32)(unsafe.Add(b, uint32(a)+3080))
	if dn == 0 {
		goto ap
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g7
	Fn1569(m, a+5136, a+96, 153288, a+80, 1548368, 1)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g = z
	goto d
f:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gp
	goto C
D:
	I = base.I32_wrap_i64(br)
	J = base.I32_wrap_i64(bs)
	if J&-129 != 67 {
		goto au
	}
	if I&-129 == 67 {
		goto av
	}
au:
	if J != I {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bN) != base.I32_trunc_sat_f64_u(bO) {
		goto e
	}
	goto c
av:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gv
	da = Fn3807(m, a+400, a+384)
	b = m.M
	if da != 0 {
		goto c
	}
	goto e
F:
	if bw == 0 {
		g = float64(0)
		goto d
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gE
	de = Fn3700(m, a+304)
	b = m.M
	if de != 0 {
		goto c
	}
	g = float64(0)
	goto d
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 2
	hm = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	K = base.B2i32(bx != 7) | base.B2i32(base.I32_trunc_sat_f64_u(hm) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = base.F64_convert_i32_u(K)
	if K != 1 {
		goto s
	}
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = by
	bz = 4684511896215224320
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = by
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gI
	Fn80(m, a+5136, l1, a+272, a+256)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bA = 4684515194750107648
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bB
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gK
	Fn80(m, a+5136, l1, a+240, a+224)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gM
	goto s
ar:
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 2
	hn = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	L = base.B2i32(w != 7) | base.B2i32(base.I32_trunc_sat_f64_u(hn) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = base.F64_convert_i32_u(L)
	if L != 1 {
		goto t
	}
	bC = 4684516844017549312
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bD
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gR
	Fn80(m, a+5136, l1, a+192, a+176)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gT
	goto t
as:
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = 2
	ho = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	N = base.B2i32(bE != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ho) != 0)
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = base.F64_convert_i32_u(N)
	if N != 1 {
		goto u
	}
	bF = 4684574843255914496
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bG
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gX
	Fn80(m, a+5136, l1, a+144, a+128)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gZ
	goto u
H:
	dr = Fn3716(m, Q, P)
	b = m.M
	o = dr
	goto I
}
func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bM, b, bN, bO, i, bP, c, f, bQ, bR, bS, H, bT, bU, bV, bW int32
	var I, bX, l, J, bY, bZ, K, b0, b1, L, b2, b3, b4, N, b5, O int32
	var b6, b7, b8, P, b9, ca, cb, Q, cc, cd, ce, R, cf, cg, ch, ci int32
	var S, cj, T, ck, cl, cm, cn, U, co, cp, cq, V, cr, cs, W, ct int32
	var X, cu, cv, Y, cw, Z, cx, cy, cz, d, j, cA, cB, cC, aa, ab int32
	var cD, ac, cE, cF, cG, cH, ad, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, n, cX, cY, cZ, c0, ae, c1, o, af, c2 int32
	var c3, ag, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, ah, dn, ai, do, dp, dq, dr int32
	var e, aj, ak, ds, dt, du, dv, dw, dx, dy, dz, al, am, dA, dB, p int64
	var dC, dD, dE, dF, an, ao, dG, dH, ap, aq, dI, dJ, q, dK, dL, dM int64
	var dN, ar, as, dO, dP, at, au, dQ, dR, av, aw, dS, dT, ax, ay, dU int64
	var dV, az, aA, dW, dX, aB, aC, dY, dZ, d0, d1, r, d2, d3, d4, s int64
	var d5, aD, d6, d7, d8, d9, aE, ea, eb, ec, ed, ee, ef, eg, eh, aF int64
	var aG, ei, ej, ek, el, em, en, aH, aI, eo, ep, t, eq, er, es, et int64
	var eu, aJ, ev, ew, ex, ey, aK, aL, ez, eA, eB, aM, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, aN, aO, eL, eM, u, aP, aQ, eN, eO, eP, eQ int64
	var eR, aR, eS, eT, v, eU, eV, eW, eX, aS, eY, w, eZ, e0, e1, e2 int64
	var e3, e4, e5, aT, aU, e6, e7, e8, e9, fa, fb, g, aV, aW, fc, fd int64
	var aX, aY, fe, ff, fg, fh, aZ, a0, fi, fj, fk, fl, a1, a2, fm, fn int64
	var a3, fo, fp, fq, fr, fs, ft, fu, a4, a5, a6, fv, fw, fx, fy, a7 int64
	var fz, fA, fB, a8, fC, fD, x, fE, a9, fF, fG, fH, fI, k, fJ, fK int64
	var fL, fM, ba, bb, fN, fO, bc, fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, bd, y, f7, f8, f9, ga, gb int64
	var gc, gd, ge, gf, be, bf, gg, gh, gi, gj, gk, gl, bg, gm, gn, gp int64
	var gq, gr, z, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, A int64
	var B, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, gY, gZ, bh, bi, bj, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, C, hb, hc, hd, he, hf, bk, hg, hh, hi, hj int64
	var bl, bm, hk, hl, bn, h, bo, bp, hm, hn int64
	var ho, hp, bq, hq, hr, hs, ht, hu, br, hv, hw, hx, hy, bs, hz, hA float64
	var bt, bu, hB, bv, bw, bx, by, hC, hD, hE, bz, bA, hF, D, bB, bC float64
	var bD, E, bE, bF, hG, bG, F, bH, bI, hH, bJ, bK, hI, hJ, G, bL float64
	var hK, hL, hM, hN, hO float64
	bM = m.G0
	b = bM - 5264
	m.G0 = b
	if 33030144 <= uint32(b+3200) {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bN-(b+3200)) < 131073 {
		goto i
	}
	Fn1437(m, b+3200)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if i|128 == 195 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	d = bP
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 37
	bs = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = bs
	j = d + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1344)))
	hz = *(*float64)(unsafe.Add(a, uint32(j)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = u
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aP
	Fn3826(m, b+5248, b+1184, 84000, 1683080)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	hA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = hA
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aQ
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eR
	Fn2474(m, b+3152, b+1168, b+1152, b+1136)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if 1 < uint64(aR+-1) {
		goto z
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto j
	}
k:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aX
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aY
	fe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aX
	Fn2481(m, b+2512, b+1024, b+1008)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fh
	cO = Fn3806(m, b+992, 160608, 1)
	a = m.M
	if cO == 0 {
		goto f
	}
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aZ
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = a0
	fi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aZ
	Fn2481(m, b+2480, b+976, b+960)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fl
	cQ = Fn3806(m, b+944, 160624, 1)
	a = m.M
	if cQ == 0 {
		goto f
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a1
	a2 = 4684577042279170048
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = a2
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	Fn2513(m, l6, b+928, b+912)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(a3+-1) {
		goto A
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l6)))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto l
	}
m:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = a4
B:
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a5
	a6 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = a6
	fv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a5
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fy
	Fn2477(m, l7, b+848, b+832, b+816)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = bs
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a7
	hE = *(*float64)(unsafe.Add(a, uint32(j)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = hE
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a7
	Fn2481(m, b+3088, b+800, b+784)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(a8+-1) {
		goto C
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto g
	}
n:
	x = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = x
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fE
	if x == 0 {
		goto D
	}
	if x != 7 {
		goto o
	}
	hF = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(hF) != 0 {
		goto o
	}
D:
	a9 = 7
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	o = 7
	ba = a9
	bB = float64(0)
E:
	if o != 6 {
		goto F
	}
	bC = float64(0)
G:
	if o == 6 {
		goto H
	}
	bD = float64(0)
I:
	af = 0
	bb = ba
	E = bD
	bE = bC
	bF = bB
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = E
	if base.F64_eq(E, float64(0)) != 0 {
		goto K
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fO
	Fn3826(m, b+5248, b+688, 134328, 1262744)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = hG
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fX
	Fn3653(m, b+5248, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ag != 33 {
		goto L
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fZ
	Fn1906(m, b+2400, b+592)
	a = m.M
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f1
	c4 = Fn3806(m, b+576, 26696, 8)
	a = m.M
	F = base.F64_convert_i32_s(c4)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = F
	if base.F64_eq(F, float64(0)) != 0 {
		goto f
	}
	if af == 0 {
		bI = bE
		goto N
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f3
	Fn1906(m, b+2384, b+560)
	a = m.M
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f5
	c5 = Fn3806(m, b+544, 26696, 8)
	a = m.M
	if c5 != 0 {
		goto O
	}
	bH = float64(1)
P:
	bI = bH
N:
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = bI
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = f6
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bd
	hH = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if base.F64_eq(hH, float64(0)) != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(bb) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bF) != 0))
Q:
	y = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = y
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = f7
	if 1 < uint64(y+-1) {
		goto R
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto p
	}
e:
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gD
	Fn3826(m, b+5248, b+288, 134296, 1262960)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gL
	Fn3653(m, b+5248, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
b:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	m.G0 = b + 5264
	return
a:
	return
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	bo = 4684732898052407296
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h
	Fn1519(m, b+2784, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hn
	Fn3712(m, b+1280)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if C == 0 {
		goto b
	}
	if C != 7 {
		goto T
	}
	hN = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hN) == 0 {
		goto b
	}
T:
	ah = base.I32_wrap_i64(C)
	if ah != 33 {
		goto U
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hc
	Fn1906(m, b+2608, b+1856)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = he
	dn = Fn3806(m, b+1840, 26696, 8)
	a = m.M
	ai = base.B2i32(dn == 0)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(ai)
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hf
	bk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bk
	hO = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_eq(hO, float64(0)) != 0 {
		goto W
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hj
	Fn83(m, b+3152, b+1824, b+1808)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
W:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bl
	bm = 4684516844017549312
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bl
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hl
	Fn80(m, b+5248, l1, b+1792, b+1776)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
X:
	Fn3714(m, 42, 85048)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn3714(m, 42, 85048)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g
	aV = 4684738395610546176
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g
	Fn1519(m, b+2704, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fd
	Fn3712(m, b+1440)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = c + l1
	cI = 2
	*(*uint8)(unsafe.Add(a, uint32(ad)+1472)) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(ad)+1464)) = 4607182418800017408
	goto b
Z:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aT
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e7
	Fn1720(m, b+3152, b+1728, b+1712)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fb
	Fn1282(m, b+5248, b+1696, b+1680)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
y:
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	ho = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = c + base.I32_trunc_sat_f64_u(ho)
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bQ + -3 {
	case 0:
		goto aa
	default:
		d = c
		goto c
	case 2:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	case 8:
		goto af
	case 20:
		goto ag
	case 21:
		goto ah
	case 27:
		goto ai
	}
aj:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aN
	aO = 4684343670936174592
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aO
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aN
	cz = Fn3807(m, b+1888, b+1872)
	a = m.M
	if cz != 0 {
		goto S
	}
	d = c
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(Y)
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eB
	aM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aM
	hx = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_eq(hx, float64(0)) != 0 {
		goto ak
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eF
	Fn83(m, b+3152, b+2112, b+2096)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
ak:
	Z = c + l1
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+3696)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eG
	hy = *(*float64)(unsafe.Add(a, uint32(Z)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = hy
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cx == 0 {
		goto X
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eK
	Fn1569(m, b+3104, b+2080, 153288, b+2064, 1262672, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
al:
	Y = base.B2i32(O != 6)
	goto r
am:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aH
	aI = 4684345320203616256
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = aI
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aH
	cs = Fn3807(m, b+2016, b+2000)
	a = m.M
	if cs == 0 {
		d = c
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if t == 0 {
		goto b
	}
	if t != 7 {
		goto an
	}
	hv = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hv) == 0 {
		goto b
	}
an:
	W = base.I32_wrap_i64(t)
	if W != 33 {
		goto ao
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = er
	Fn1906(m, b+2576, b+1984)
	a = m.M
	es = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = et
	ct = Fn3806(m, b+1968, 26696, 8)
	a = m.M
	X = base.B2i32(ct == 0)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(X)
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eu
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aJ
	hw = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_eq(hw, float64(0)) != 0 {
		goto aq
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ey
	Fn83(m, b+3152, b+1952, b+1936)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
aq:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aK
	aL = 4684574843255914496
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aK
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eA
	Fn80(m, b+5248, l1, b+1920, b+1904)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
ar:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aF
	aG = 4680971193895878656
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aG
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aF
	cq = Fn3807(m, b+1760, b+1744)
	a = m.M
	if cq == 0 {
		d = c
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if V&-129 != 67 {
		goto as
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = en
	Fn1282(m, b+5248, b+1664, b+1648)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
s:
	aB = 4684732348296593408
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aC
	dY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aC
	Fn1888(m, b+5248, b+1568, b+1552)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	hr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(hr, float64(0)) != 0 {
		goto h
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d1
	Fn3826(m, b+3184, b+1536, 159848, 1262384)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(l4))) = d2
	if r == 0 {
		goto d
	}
	if r != 7 {
		goto at
	}
	hs = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(hs) == 0 {
		goto d
	}
at:
	d3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d4
	Fn3826(m, b+5248, b+1520, 90728, 1262456)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = s
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d5
	if s == 0 {
		goto au
	}
	if s != 7 {
		goto q
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.I32_trunc_sat_f64_u(ht) != 0 {
		goto q
	}
au:
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if aD == 0 {
		goto t
	}
	if aD != 7 {
		goto av
	}
	hu = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(hu) == 0 {
		goto t
	}
av:
	d6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d7
	Fn3826(m, b+3168, b+1424, 159848, 1262528)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d9
aw:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ed
	U = Fn3824(m, b+1408, b+1392)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	if U != 0 {
		goto ax
	}
	br = float64(1)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = br
	if U != 0 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if co == 0 {
		goto Y
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eh
	Fn1569(m, b+3152, b+1376, 120104, b+1360, 1262600, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto d
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	T = base.B2i32(uint32(l&-5) < 3) | base.B2i32(l&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(T)
	if T != 0 {
		goto h
	}
	goto s
aa:
	if i != 195 {
		goto aA
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	S = ch
aB:
	if S != 114 {
		d = c
		goto c
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = az
	aA = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aA
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = az
	cj = Fn3807(m, b+2336, b+2320)
	a = m.M
	if cj == 0 {
		d = c
		goto c
	}
	goto b
ae:
	if i != 195 {
		goto aC
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	R = cd
aD:
	if R != 105 {
		d = c
		goto c
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = av
	aw = 4682989897244475392
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aw
	dS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = av
	cf = Fn3807(m, b+2304, b+2288)
	a = m.M
	if cf != 0 {
		goto b
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ax
	ay = 4684344220691988480
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ay
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ax
	cg = Fn3807(m, b+2272, b+2256)
	a = m.M
	if cg == 0 {
		d = c
		goto c
	}
	goto b
ah:
	if i != 195 {
		goto aE
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Q = ca
aF:
	if Q != 115 {
		d = c
		goto c
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = at
	au = 4683201003477008384
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = au
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = at
	cc = Fn3807(m, b+2240, b+2224)
	a = m.M
	if cc == 0 {
		d = c
		goto c
	}
	goto b
ai:
	if i != 195 {
		goto aG
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	P = b7
aH:
	if P != 115 {
		d = c
		goto c
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ar
	as = 4683198254697938944
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = as
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ar
	b9 = Fn3807(m, b+2208, b+2192)
	a = m.M
	if b9 == 0 {
		d = c
		goto c
	}
	goto b
ac:
	if i != 195 {
		goto aI
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	N = b3
aJ:
	if N != 111 {
		d = c
		goto c
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ap
	aq = 4684344770447802368
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aq
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ap
	b5 = Fn3807(m, b+2176, b+2160)
	a = m.M
	if b5 == 0 {
		d = c
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if q == 0 {
		goto b
	}
	if q != 7 {
		goto aK
	}
	hq = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hq) == 0 {
		goto b
	}
aK:
	O = base.I32_wrap_i64(q)
	if O != 33 {
		goto al
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dL
	Fn1906(m, b+2544, b+2144)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dN
	b6 = Fn3806(m, b+2128, 26696, 8)
	a = m.M
	Y = base.B2i32(b6 == 0)
	goto r
af:
	if i != 195 {
		goto aL
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	L = b0
aM:
	switch L&65535 + -111 {
	case 0:
		goto am
	default:
		d = c
		goto c
	case 5:
		goto aN
	}
ad:
	if i != 195 {
		goto aO
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	K = bY
aP:
	switch K&65535 + -99 {
	case 0:
		goto ar
	default:
		d = c
		goto c
	case 12:
		goto aj
	}
ag:
	if i != 195 {
		goto aQ
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	I = bV
aR:
	if I != 100 {
		d = c
		goto c
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = al
	am = 4682959660674711552
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = am
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = al
	bX = Fn3807(m, b+1632, b+1616)
	a = m.M
	if bX == 0 {
		d = c
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if p == 0 {
		goto d
	}
	if p != 7 {
		goto aS
	}
	hp = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hp) == 0 {
		goto d
	}
aS:
	l = base.I32_wrap_i64(p)
	if l != 33 {
		goto az
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dD
	Fn1906(m, b+2816, b+1600)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dF
	J = Fn3806(m, b+1584, 26712, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	if J != 0 {
		goto aT
	}
	bq = float64(1)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = bq
	if J != 0 {
		goto s
	}
	goto h
ab:
	if i != 195 {
		goto aV
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	H = bR
aW:
	if H != 115 {
		d = c
		goto c
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aj
	ak = 4681405500988850176
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ak
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aj
	bT = Fn3807(m, b+1264, b+1248)
	a = m.M
	if bT == 0 {
		d = c
		goto c
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dz
	Fn989(m, b+5248, l1, b+1232, b+1216, b+1200)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
aV:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	H = bS
	goto aW
aQ:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	I = bW
	goto aR
aT:
	bq = float64(0)
	goto aU
aO:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	K = bZ
	goto aP
aL:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	L = b1
	goto aM
aN:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = an
	ao = 4684345869959430144
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ao
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = an
	b2 = Fn3807(m, b+2048, b+2032)
	a = m.M
	if b2 == 0 {
		d = c
		goto c
	}
	goto b
aI:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	N = b4
	goto aJ
aG:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	P = b8
	goto aH
aE:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	Q = cb
	goto aF
aC:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	R = ce
	goto aD
aA:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	S = ci
	goto aB
t:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aE
	goto aw
ax:
	br = float64(0)
	goto ay
as:
	switch V + -1 {
	case 0, 3:
		goto Z
	default:
		goto b
	}
ao:
	X = base.B2i32(W != 6)
	goto ap
j:
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if v != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
u:
	w = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = w
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eZ
	if 1 < uint64(w+-1) {
		goto aY
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto v
	}
	goto b
z:
	if aR == 0 {
		goto k
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eT
	cC = Fn3700(m, b+1120)
	a = m.M
	if cC == 0 {
		goto k
	}
	goto j
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	hB = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = base.B2i32(v != 7) | base.B2i32(base.I32_trunc_sat_f64_u(hB) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(aa)
	if aa != 1 {
		goto u
	}
	ab = base.I32_wrap_i64(v)
	if ab != 33 {
		goto aZ
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eV
	Fn1906(m, b+2528, b+1104)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eX
	cD = Fn3806(m, b+1088, 26696, 8)
	a = m.M
	ac = base.B2i32(cD == 0)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ac)
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aS
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = eY
	goto u
aZ:
	ac = base.B2i32(ab != 6)
	goto a0
v:
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e5
	Fn83(m, b+5248, b+1056, b+1040)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
aY:
	if w == 0 {
		goto b
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e1
	cE = Fn3700(m, b+1072)
	a = m.M
	if cE == 0 {
		goto b
	}
	goto v
f:
	dg = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+1472)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(j)+1464)) = 4607182418800017408
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gP
	Fn1888(m, b+5248, b+192, b+176)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	hK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(hK, float64(0)) != 0 {
		goto a1
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gV
	Fn2476(m, b+5248, b+32, b+16, b)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
l:
	cT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cT != 72 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
	hC = *(*float64)(unsafe.Add(a, uint32(l4)))
	cU = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hC))))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(cU)
	n = b + 3120
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	hD = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_add(hD, float64(-7))
	goto B
A:
	if a3 == 0 {
		goto m
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fp
	cS = Fn3700(m, b+896)
	a = m.M
	if cS == 0 {
		goto m
	}
	goto l
a2:
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fr
	Fn2475(m, b+3120, b+880)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if fs == 1 {
		n = b + 3120
		goto w
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fu
	Fn1533(m, b+5248, b+864)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	n = b + 5248
	goto w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 0
	goto n
C:
	if a8 == 0 {
		goto g
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fD
	cZ = Fn3700(m, b+768)
	a = m.M
	if cZ != 0 {
		goto n
	}
	goto g
o:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fI
	Fn2481(m, b+5248, b+752, b+736)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l3))) = D
	ae = base.I32_wrap_i64(k)
	if ae != 33 {
		o = ae
		ba = k
		bB = D
		goto E
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fK
	Fn1906(m, b+2416, b+720)
	a = m.M
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fM
	c1 = Fn3806(m, b+704, 26696, 8)
	a = m.M
	af = 1
	bb = k
	E = base.F64_convert_i32_s(c1)
	bE = float64(1)
	bF = D
	goto J
F:
	bC = float64(1)
	goto G
H:
	bD = float64(1)
	goto I
L:
	if ag == 6 {
		goto a3
	}
	bG = float64(0)
a4:
	F = bG
	goto M
a3:
	bG = float64(1)
	goto a4
O:
	bH = float64(0)
	goto P
p:
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gf
	Fn1888(m, b+5248, b+512, b+496)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.F64_eq(hI, float64(0)) != 0 {
		goto a5
	}
	be = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = be
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	Fn2476(m, b+5248, b+336, b+320, b+304)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto e
R:
	if y == 0 {
		goto e
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f9
	c6 = Fn3700(m, b+528)
	a = m.M
	if c6 == 0 {
		goto e
	}
	goto p
a5:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gl
	Fn3826(m, b+5248, b+480, 161000, 1262816)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = hJ
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gr
	Fn2474(m, b+5248, b+464, b+448, b+432)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	if 1 < uint64(z+-1) {
		goto a6
	}
	bL = float64(0)
	if base.F64_gt(G, bL)|base.F64_lt(G, bL) != 1 {
		goto e
	}
a7:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gv
	Fn3826(m, b+3024, b+400, 149856, 1262888)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gB
	Fn2474(m, b+5248, b+384, b+368, b+352)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto e
a6:
	if z == 0 {
		goto e
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gt
	db = Fn3700(m, b+416)
	a = m.M
	if db == 0 {
		goto e
	}
	goto a7
a1:
	dj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dj != 2 {
		goto x
	}
	hL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hL) != 1 {
		goto x
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gZ
	Fn3826(m, b+5248, b+112, 138280, 1263032)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	hM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = hM
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bh
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bj
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn2479(m, b+3104, b+96, b+80, b+64, b+48)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
x:
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ha
	Fn433(m, b+3104, l1, b+160, b+144, b+128)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
U:
	ai = base.B2i32(ah != 6)
	goto V
}
func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cC, b, aK, aL, cD, cE, cF, t, u, v, h, cG, cH, cI, cJ, aM int32
	var k, aN, cK, cL, w, x, y, cM, c, l, aO, cN, n, aP, cO, cP int32
	var cQ, cR, cS, cT, cU, z, A, B, cV, C, D, E, cW, F, G, H int32
	var cX, I, J, K, cY, L, N, O, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, aQ, aR, df, dg, aS, P, Q, i int32
	var aT, dh, di, aU, dj, aV, dk, aW, aX, aY, dl, dm, dn, do, aZ, dp int32
	var a0, dq, dr, R, S, T, ds, dt, du, U, V, W, dv, dw, dx, X int32
	var Y, Z, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, a1, dI, aa, dJ int32
	var dK, ab, dL, dM, dN, ac, ad, ae, dO, dP, dQ, dR, dS, dT, dU, a2 int32
	var dV, a3, dW, dX, j, dY, af, ag, ah, dZ, d0, d1, d2, d3, ai, aj int32
	var ak, al, d4, d5, d6, am, an, ao, d7, ap, aq, ar, d8, as, at, au int32
	var d9, ea, eb, ec, ed, av, aw, ax, ee, a4, a5, ay, a6, a7, ef, az int32
	var eg int32
	var d, aA, a8, a9, eh, ei, ej, ek, el, em, en, eo, ep, eq, aB, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ba, eD, eE, eF, eG int64
	var bb, eH, eI, eJ, eK, bc, eL, eM, eN, bd, eO, eP, eQ, be, eR, eS int64
	var eT, bf, eU, eV, eW, bg, eX, eY, eZ, bh, bi, e0, e1, e2, e3, bj int64
	var bk, e4, e5, e6, e7, bl, bm, e8, e9, fa, fb, bn, bo, fc, fd, fe int64
	var ff, bp, bq, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, br int64
	var bs, bt, bu, bv, bw, fs, ft, fu, fv, bx, by, bz, fw, bA, fx, fy int64
	var fz, bB, fA, fB, fC, bC, fD, fE, fF, bD, fG, fH, fI, bE, fJ, fK int64
	var fL, fM, fN, bF, bG, fO, fP, bH, bI, fQ, fR, o, fS, fT, fU, fV int64
	var fW, fX, bJ, f, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, bK, bL int64
	var f8, f9, ga, gb, gc, gd, aC, ge, gf, gg, gh, gi, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, p, bM, gu, gv, gw, gx, gy, gz, gA, gB int64
	var q, bN, gC, gD, gE, gF, r, bO, gG, gH, gI, gJ, gK, gL, aD, gM int64
	var gN, gO, gP, gQ, gR, gS, bP, bQ, gT, gU, gV, gW, bR, bS, gX, gY int64
	var bT, bU, gZ, g0, g1, g2, bV, bW, g3, g4, g5, g6, g7, g8, g9, ha int64
	var hb, hc, hd, he, hf, hg, s, bX, hh, hi, bY, bZ, hj, hk, hl, hm int64
	var b0, g, hn, ho, hp, hq, b1, hr, hs, ht, hu, hv, hw, hx, hy, hz int64
	var hA, hB, hC, hD, hE, b2, b3, hF, hG, hH, hI, b4, b5, hJ, hK, hL int64
	var hM, b6, b7, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, b8, b9, hX int64
	var hY, hZ, h0, ca, cb, h1, h2, h3, h4, h5, h6, aE, h7, h8, h9, ia int64
	var ib, ic, id, aF, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int64
	var ir, is int64
	var it, iu, cc, cd, aG, aH, iv, aI, ce, aJ, cf, iw, e, ix, iy, iz float64
	var iA, iB, iC, iD, iE, iF, cg, ch, iG, iH, iI, iJ, iK, iL, ci, iM float64
	var iN, cj, ck, iO, cl, cm, cn, co, cp, cq, cr, cs, iP, iQ, iR, ct float64
	var cu, cv, cw, cx, iS, iT, iU, iV, iW, iX, cy, cz, cA, cB, iY float64
	_, _, _, _, _, _, _ = cG, de, dg, dh, ds, dZ, d1
	cC = m.G0
	b = cC - 5008
	m.G0 = b
	aK = -1
	aL = 0
ac:
	if aK == 1 {
		aY = aL
		goto u
	}
	if 33030144 <= uint32(b+2896) {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cD-(b+2896)) < 131073 {
		goto v
	}
	Fn1437(m, b+2896)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
v:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aA == d {
		goto ad
	}
	if aA != 7 {
		goto w
	}
	it = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(it) != 0 {
		goto w
	}
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cF == 0 {
		goto ae
	}
	a8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ei
	t = b + 192
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto x
	}
	if u&2147483519 == 67 {
		goto x
	}
	iu = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iu) != 0) != 0 {
		v = t
		goto af
	}
x:
	v = b + 176
af:
	ej = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
a:
	m.G0 = b + 5008
	return
ag:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = is
	goto a
b:
	ee = int32(m.ExcTag)
	iq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ee == 0 {
		goto ah
	}
	m.ExcPending = 1
ai:
	return
y:
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ed == 0 {
		goto ag
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = in
	av = b + 224
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw < 6 {
		goto z
	}
	if aw&2147483519 == 67 {
		goto z
	}
	iY = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.B2i32(aw != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iY) != 0) != 0 {
		ax = av
		goto aj
	}
z:
	ax = b + 208
aj:
	io = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ip
	goto a
c:
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h6
	Fn3826(m, b+2864, b+288, 84520, 1147760)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aE
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = h7
	if 1 < uint64(aE+-1) {
		goto ak
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto g
	}
A:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aF
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ie
	if 1 < uint64(aF+-1) {
		goto al
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) != 1 {
		goto h
	}
B:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ij
	goto y
i:
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d8 == 0 {
		goto am
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ca
	cb = 4680660581861031936
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cb
	h1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h2
	as = b + 1872
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if at < 6 {
		goto C
	}
	if at&2147483519 == 67 {
		goto C
	}
	iX = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.B2i32(at != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iX) != 0) != 0 {
		au = as
		goto an
	}
C:
	au = b + 1856
an:
	h3 = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h4
	goto a
j:
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 0 {
		goto ao
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b8
	b9 = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b9
	hX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hY
	ap = b + 1808
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 6 {
		goto D
	}
	if aq&2147483519 == 67 {
		goto D
	}
	iW = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(aq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iW) != 0) != 0 {
		ar = ap
		goto ap
	}
D:
	ar = b + 1792
ap:
	hZ = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h0
	goto a
E:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b6
	b7 = 4680680922826145792
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b7
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b6
	Fn1720(m, b+2800, b+1040, b+1024)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d6 == 0 {
		goto aq
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hS
	am = b + 1008
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an < 6 {
		goto F
	}
	if an&2147483519 == 67 {
		goto F
	}
	iV = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.B2i32(an != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iV) != 0) != 0 {
		ao = am
		goto ar
	}
F:
	ao = b + 992
ar:
	hT = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hU
	goto a
d:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hM
	goto E
G:
	al = *(*int32)(unsafe.Add(a, uint32(b)+2840))
	if al < 6 {
		goto d
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.B2i32(al == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iU) == 0) != 0 {
		goto d
	}
	if al|128 == 195 {
		goto d
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b4
	b5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b5
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b4
	Fn1775(m, b+2816, b+1072, b+1056)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	goto E
k:
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d3 == 0 {
		goto as
	}
	b2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b2
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	hF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hG
	ai = b + 160
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj < 6 {
		goto H
	}
	if aj&2147483519 == 67 {
		goto H
	}
	iT = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iT) != 0) != 0 {
		ak = ai
		goto at
	}
H:
	ak = b + 144
at:
	hH = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hI
	goto a
au:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = d2 + -1
	goto k
av:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hE
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = d0 + -1
	goto a
aw:
	hf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hg
	Fn3826(m, b+2128, b+624, 84520, 1148696)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = s
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = s
	if 1 < uint64(s+-1) {
		goto ax
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) != 1 {
		goto l
	}
I:
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bY
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hk
	dQ = Fn3824(m, b+592, b+576)
	a = m.M
	if dQ != 0 {
		goto ay
	}
	j = b + 2848
m:
	ht = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hu
	dY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dY == 0 {
		goto az
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hy
	af = b + 464
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ag < 6 {
		goto J
	}
	if ag&2147483519 == 67 {
		goto J
	}
	iS = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iS) != 0) != 0 {
		ah = af
		goto aA
	}
J:
	ah = b + 448
aA:
	hz = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hA
	goto a
aB:
	gw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gx
	Fn3826(m, b+2864, b+944, 86520, 1148408)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gB
	Fn3826(m, b+2224, b+928, 84520, 1148480)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = q
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bN
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l5))) = bN
	if 1 < uint64(q+-1) {
		goto aC
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) != 1 {
		goto n
	}
K:
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dN == 0 {
		goto aD
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ha
	ac = b + 688
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad < 6 {
		goto L
	}
	if ad&2147483519 == 67 {
		goto L
	}
	iR = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iR) != 0) != 0 {
		ae = ac
		goto aE
	}
L:
	ae = b + 672
aE:
	hb = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	goto a
aF:
	gq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gr
	Fn3826(m, b+2864, b+1120, 86488, 1148264)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gt
	Fn3826(m, b+2272, b+1104, 84520, 1148336)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = p
	if 1 < uint64(p+-1) {
		goto aG
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) != 1 {
		goto o
	}
	goto G
aH:
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gd
	Fn3826(m, b+2864, b+1216, 84520, 1148192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aC
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ge
	if 1 < uint64(aC+-1) {
		goto aI
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto p
	}
M:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dx == 0 {
		goto aJ
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gk
	X = b + 1184
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 6 {
		goto N
	}
	if Y&2147483519 == 67 {
		goto N
	}
	iO = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iO) != 0) != 0 {
		Z = X
		goto aK
	}
N:
	Z = b + 1168
aK:
	gl = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gm
	goto a
aL:
	du = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if du == 0 {
		goto aM
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bK
	bL = 4680677624291262464
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bL
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f9
	U = b + 1280
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V < 6 {
		goto O
	}
	if V&2147483519 == 67 {
		goto O
	}
	iN = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iN) != 0) != 0 {
		W = U
		goto aN
	}
O:
	W = b + 1264
aN:
	ga = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb
	goto a
u:
	if aY != 0 {
		goto au
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fR
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = o
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fV
	Fn2474(m, b+2032, b+128, b+112, b+96)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fX
	dm = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if dm == 6 {
		goto aO
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[12]))
	aZ = Fn3694(m, dn, 6)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, _consts[3]))
	a0 = aZ + dp
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(a0))) = do + 209
	ci = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = ci
	bJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bJ
aO:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f1
	Fn355(m, b+2832, b+80, l2, b+64, b+48, b+32)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dr == 0 {
		goto av
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f5
	R = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S < 6 {
		goto P
	}
	if S&2147483519 == 67 {
		goto P
	}
	iM = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iM) != 0) != 0 {
		T = R
		goto aP
	}
P:
	T = b
aP:
	f6 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f7
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = dt + -1
	goto a
w:
	h = base.I32_wrap_i64(aA)
	cG = base.B2i32(h != 33)
	if h != 33 {
		goto aQ
	}
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = em
	Fn1906(m, b+2688, b+1936)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eo
	cH = Fn3806(m, b+1920, 26696, 8)
	a = m.M
	cd = base.F64_convert_i32_s(cH)
aR:
	if base.F64_eq(cd, float64(0)) != 0 {
		goto aS
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eq
	Fn3826(m, b+2672, b+336, 86176, 1147688)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = cJ + l2
	aH = *(*float64)(unsafe.Add(a, uint32(aM)+248))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+256)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aH
	if aB != 1 {
		goto aT
	}
	if k != 1 {
		goto c
	}
	if base.F64_ne(aG, aH) != 0 {
		goto c
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 0
	goto y
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aQ:
	if h == 6 {
		goto aU
	}
	cc = float64(0)
aV:
	cd = cc
	goto aR
aU:
	cc = float64(1)
	goto aV
aS:
	if h&-129 != 67 {
		goto aW
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL == 0 {
		goto aX
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ey
	w = b + 368
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x < 6 {
		goto R
	}
	if x&2147483519 == 67 {
		goto R
	}
	iv = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iv) != 0) != 0 {
		y = w
		goto aY
	}
R:
	y = b + 352
aY:
	ez = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eA
	goto a
aT:
	aN = base.I32_wrap_i64(aB)
	if aN&-129 != 67 {
		goto aZ
	}
	if k&127 == 67 {
		goto a0
	}
aZ:
	if aN != k {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aG) == base.I32_trunc_sat_f64_u(aH) {
		goto Q
	}
	goto c
a0:
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eu
	cK = Fn3807(m, b+320, b+304)
	a = m.M
	if cK == 0 {
		goto c
	}
	goto Q
aW:
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	c = cM + l2
	aI = *(*float64)(unsafe.Add(a, uint32(c)+264))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aI
	ce = *(*float64)(unsafe.Add(a, uint32(l5)))
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ba != 1 {
		goto a1
	}
	if l != 1 {
		goto e
	}
	if base.F64_eq(ce, aI) != 0 {
		goto i
	}
e:
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+280))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aJ
	cf = *(*float64)(unsafe.Add(a, uint32(l5)))
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bb != 1 {
		goto a2
	}
	if n != 1 {
		goto f
	}
	if base.F64_eq(cf, aJ) != 0 {
		goto j
	}
f:
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bc
	iw = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = iw
	eL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bc
	cP = Fn3824(m, b+1776, b+1760)
	a = m.M
	if cP != 0 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	e = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bd
	ix = *(*float64)(unsafe.Add(a, uint32(c)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ix
	eO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bd
	cQ = Fn3824(m, b+1712, b+1696)
	a = m.M
	if cQ != 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = e
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = be
	iy = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = iy
	eR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = be
	cR = Fn3824(m, b+1648, b+1632)
	a = m.M
	if cR != 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bf
	iz = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = iz
	eU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bf
	cS = Fn3824(m, b+1584, b+1568)
	a = m.M
	if cS != 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bg
	iA = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iA
	eX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bg
	cT = Fn3824(m, b+1520, b+1504)
	a = m.M
	if cT == 0 {
		goto a7
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cU == 0 {
		goto a8
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bh
	bi = 4680667178930798592
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bi
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e1
	z = b + 1488
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A < 6 {
		goto S
	}
	if A&2147483519 == 67 {
		goto S
	}
	iB = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iB) != 0) != 0 {
		B = z
		goto a9
	}
S:
	B = b + 1472
a9:
	e2 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	goto a
aX:
	eB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
	goto a
a1:
	aO = base.I32_wrap_i64(ba)
	if aO&-129 != 67 {
		goto ba
	}
	if l&127 == 67 {
		goto bb
	}
ba:
	if aO != l {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ce) != base.I32_trunc_sat_f64_u(aI) {
		goto e
	}
	goto i
bb:
	eD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eG
	cN = Fn3807(m, b+1904, b+1888)
	a = m.M
	if cN != 0 {
		goto i
	}
	goto e
a2:
	aP = base.I32_wrap_i64(bb)
	if aP&-129 != 67 {
		goto bc
	}
	if n&127 == 67 {
		goto bd
	}
bc:
	if aP != n {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cf) != base.I32_trunc_sat_f64_u(aJ) {
		goto f
	}
	goto j
bd:
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eK
	cO = Fn3807(m, b+1840, b+1824)
	a = m.M
	if cO != 0 {
		goto j
	}
	goto f
a7:
	if h != 33 {
		goto be
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fl
	Fn1906(m, b+2464, b+1456)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fn
	cZ = Fn3806(m, b+1440, 26712, 6)
	a = m.M
	ch = base.F64_convert_i32_s(cZ)
bf:
	if base.F64_eq(ch, float64(0)) != 0 {
		goto k
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fp
	Fn3826(m, b+2448, b+1424, 86328, 1147904)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if c1 != 1 {
		goto bg
	}
	fq = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fq
	fr = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fr
	Fn3826(m, b+2880, b+1408, 84560, 1147976)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bs
	Fn3826(m, b+2848, b+1392, 84576, 1148048)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bu
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bv
	bw = 4680669377954054144
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bu
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bv
	Fn2474(m, b+2432, b+1376, b+1360, b+1344)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
bg:
	fu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fv
	Fn3826(m, b+2400, b+1328, 86176, 1148120)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = e
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bz
	iG = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = by
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bz
	c6 = Fn3824(m, b+1312, b+1296)
	a = m.M
	if c6 != 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bA
	iH = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = iH
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bA
	c7 = Fn3824(m, b+1248, b+1232)
	a = m.M
	if c7 != 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bB
	iI = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iI
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bB
	c8 = Fn3824(m, b+1152, b+1136)
	a = m.M
	if c8 != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = e
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bC
	iJ = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = iJ
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bC
	c9 = Fn3824(m, b+976, b+960)
	a = m.M
	if c9 != 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = e
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bD
	iK = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = iK
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	da = Fn3824(m, b+656, b+640)
	a = m.M
	if da != 0 {
		goto aw
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bE
	iL = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iL
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bE
	db = Fn3824(m, b+432, b+416)
	a = m.M
	if db == 0 {
		goto k
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fN
	Fn3826(m, b+2064, b+400, 86584, 1148840)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bF
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fP
	Fn3826(m, b+2048, b+384, 86600, 1148912)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bI
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l5))) = bI
	de = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = aR
	df = *(*int32)(unsafe.Add(a, _consts[23]))
	if aQ < df {
		aV = aR
		goto T
	}
	dg = 0
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	if aS <= P {
		aT = P
		goto bh
	}
	Q = P
bi:
	if Q != 0 {
		goto bj
	}
	i = 8
bk:
	if i < aS {
		Q = i
		goto bi
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = i
	aT = i
bh:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[24]))
	aU = Fn1433(m, di, aT*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = aU
	if aU != 0 {
		goto bl
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680667178930798592
	goto a
a6:
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY == 0 {
		goto bm
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bp
	bq = 4680666079419170816
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bq
	fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fh
	L = b + 1552
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N < 6 {
		goto U
	}
	if N&2147483519 == 67 {
		goto U
	}
	iF = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.B2i32(N != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iF) != 0) != 0 {
		O = L
		goto bn
	}
U:
	O = b + 1536
bn:
	fi = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
	goto a
a5:
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cX == 0 {
		goto bo
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bn
	bo = 4680664979907543040
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bo
	fc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fd
	I = b + 1616
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J < 6 {
		goto V
	}
	if J&2147483519 == 67 {
		goto V
	}
	iE = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iE) != 0) != 0 {
		K = I
		goto bp
	}
V:
	K = b + 1600
bp:
	fe = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
	goto a
a4:
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cW == 0 {
		goto bq
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bl
	bm = 4680663880395915264
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bm
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e9
	F = b + 1680
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G < 6 {
		goto W
	}
	if G&2147483519 == 67 {
		goto W
	}
	iD = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iD) != 0) != 0 {
		H = F
		goto br
	}
W:
	H = b + 1664
br:
	fa = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto a
a3:
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cV == 0 {
		goto bs
	}
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bj
	bk = 4680662780884287488
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bk
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e5
	C = b + 1744
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto X
	}
	if D&2147483519 == 67 {
		goto X
	}
	iC = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(iC) != 0) != 0 {
		E = C
		goto bt
	}
X:
	E = b + 1728
bt:
	e6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
	goto a
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680662780884287488
	goto a
bq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680663880395915264
	goto a
bo:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680664979907543040
	goto a
bm:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680666079419170816
	goto a
be:
	if 2 < uint32(h&-5) {
		goto bu
	}
	cg = float64(0)
bv:
	ch = cg
	goto bf
bu:
	cg = float64(1)
	goto bv
T:
	dk = *(*int32)(unsafe.Add(a, _consts[24]))
	aW = dk + aV*164 + -164
	aX = b + 1956
	if aX == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	aY = 0
	goto u
bl:
	dj = *(*int32)(unsafe.Add(a, _consts[11]))
	aV = dj
	goto T
bj:
	i = Q << 1
	goto bk
bw:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680677624291262464
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 4680678723802890240
	goto M
aI:
	if aC == 0 {
		goto p
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gg
	dw = Fn3700(m, b+1200)
	a = m.M
	if dw != 0 {
		goto M
	}
	goto p
aJ:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gp
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 4680678723802890240
	goto d
aG:
	if p == 0 {
		goto o
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gv
	dA = Fn3700(m, b+1088)
	a = m.M
	if dA != 0 {
		goto G
	}
	goto o
n:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gF
	Fn3826(m, b+2208, b+896, 84520, 1148552)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = r
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = r
	if 1 < uint64(r+-1) {
		goto bx
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto q
	}
Y:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aD
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gM
	if 1 < uint64(aD+-1) {
		goto by
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		goto r
	}
Z:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gS
	a1 = 0
	dI = Fn3806(m, b+832, a1, a1)
	a = m.M
	if dI != 0 {
		goto bz
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aa < 6 {
		goto s
	}
	iP = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iP) == 0) != 0 {
		goto s
	}
	if aa|128 == 195 {
		goto s
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bP
	bQ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bQ
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	Fn1775(m, b+2784, b+816, b+800)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
bA:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bR
	bS = 4680683121849401344
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bS
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gY
	Fn1720(m, b+2752, b+784, b+768)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if ab < 6 {
		goto t
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iQ) == 0) != 0 {
		goto t
	}
	if ab|128 == 195 {
		goto t
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bT
	bU = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bU
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	Fn1775(m, b+2736, b+752, b+736)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
bB:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bV
	bW = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bW
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bV
	Fn1720(m, b+2800, b+720, b+704)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
bC:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(l5))) = g6
	goto K
aC:
	if q == 0 {
		goto n
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gD
	dD = Fn3700(m, b+912)
	a = m.M
	if dD != 0 {
		goto K
	}
	goto n
q:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gJ
	Fn3826(m, b+2816, b+864, 368, 1148624)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gL
	goto Y
bx:
	if r == 0 {
		goto q
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gH
	dF = Fn3700(m, b+880)
	a = m.M
	if dF != 0 {
		goto Y
	}
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	goto Z
by:
	if aD == 0 {
		goto r
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gO
	dH = Fn3700(m, b+848)
	a = m.M
	if dH != 0 {
		goto Z
	}
	goto r
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4680684221361029120
	goto bC
s:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gW
	goto bA
t:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = g2
	goto bB
aD:
	hd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = he
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 0
	goto I
ax:
	if s == 0 {
		goto l
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hi
	dP = Fn3700(m, b+608)
	a = m.M
	if dP != 0 {
		goto I
	}
	goto l
ay:
	hl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hm
	Fn3826(m, b+2816, b+560, 86568, 1148768)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if dS == 6 {
		goto bD
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[12]))
	a2 = Fn3694(m, dT, 6)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, _consts[3]))
	a3 = a2 + dV
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(a3))) = dU + 209
	cv = base.F64_convert_i32_u(a2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cv
	b0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b0
bD:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hq
	Fn355(m, b+2800, b+544, l2, b+528, b+512, b+496)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(b1+-1) {
		goto bE
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		j = b + 2800
		goto m
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4680685870628470784
	j = b + 2800
	goto m
bE:
	if b1 == 0 {
		goto aa
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hs
	dX = Fn3700(m, b+480)
	a = m.M
	if dX == 0 {
		goto aa
	}
	j = b + 2800
	goto m
az:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hC
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aq:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hW
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680661681372659712
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680660581861031936
	goto a
g:
	ia = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ib
	Fn3826(m, b+2832, b+256, 368, 1147832)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = id
	goto A
ak:
	if aE == 0 {
		goto g
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h9
	ea = Fn3700(m, b+272)
	a = m.M
	if ea != 0 {
		goto A
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	goto B
al:
	if aF == 0 {
		goto h
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ih
	ec = Fn3700(m, b+240)
	a = m.M
	if ec != 0 {
		goto B
	}
	goto h
ah:
	a4 = int32(iq)
	m.G0 = b
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = b + 1956
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if a7 == 0 {
		goto ab
	}
	if a6 == 0 {
		goto ab
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ef == a6 {
		goto bF
	}
	az = 0
bG:
	if az != 0 {
		goto bH
	}
	Fn21(m, ay, a5)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	aK = az
	aL = a5
	goto ac
ab:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	az = a7
	goto bG
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bW, a, bX, bY, d, p, bZ, b0, V, t, b1, W, b2, b3, b4, X int32
	var u, b5, b6, b7, b8, b9, Y, h, Z, C, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, aa, ab, D, v, co, cp, cq, s int32
	var w, ac, cr, cs, ct, cu, cv, f, cw, cx, cy, cz, cA, cB, ad, i int32
	var ae, E, cC, cD, cE, cF, cG, cH, cI, cJ, cK, af, ag, cL, cM, cN int32
	var ah, ai, cO, cP, cQ, cR, aj, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, ak, al, c5, c6, am, an, c7, x, c8, ao, F, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, ap, dj, dk, aq, j, ar, G int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var c, as, dz, at, au, dA, dB, av, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, aw, dN, dO, dP, dQ, dR, k, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, ax, ay, d8, az, d9, ea int64
	var eb, ec, ed, aA, aB, H, I, y, aC, aD, ee, ef, aE, aF, eg, eh int64
	var aG, aH, aI, aJ, aK, ei, ej, ek, el, em, en, aL, eo, ep, eq, er int64
	var es, et, eu, aM, aN, aO, aP, ev, ew, ex, ey, ez, eA, eB, eC, aQ int64
	var aR, eD, eE, z, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, l, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, aS, aT, e7, aU, e8, e9, fa, fb, fc, aV, aW, fd, fe, ff, fg int64
	var aX, aY, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, aZ, a0, fr, fs int64
	var ft, fu, a1, a2, fv, fw, a3, a4, fx, fy, fz, fA, a5, a6, a7, a8 int64
	var fB, fC, J, fD, fE, fF, K, fG, fH, fI, L, fJ, fK, fL, a9, ba int64
	var N, O, fM, fN, fO, fP, bb, bc, fQ, fR, bd, be, fS, fT, A, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, P, bf, f2, f3, f4, f5, f6, f7, bg int64
	var bh, f8, f9, ga, gb, Q, gc, gd, ge, n, bi, bj, gf, gg, gh, gi int64
	var bk, bl, gj, gk, gl, gm, bm, bn, gn, bo, gp, gq, gr, gs, gt, bp int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, bq int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, br, o, gS, R, bs, gT, gU int64
	var S, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, bt, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, bu, bv, hg, hh, hi, hj, hk, hl, bw int64
	var B, hm, hn, ho, bx int64
	var hp, hq, e, hr, hs, ht, hu, by, bz, bA, g, hv, hw, hx, hy, hz float64
	var bB, bC, hA, bD, bE, bF, bG, hB, bH, bI, bJ, hC, bK, bL, bM, T float64
	var bN, bO, bP, bQ, q, bR, bS, hD, hE, hF, bT, bU, r, hG, hH, bV float64
	var hI, U, hJ float64
	_, _, _ = b5, cw, cx
	bW = m.G0
	a = bW - 4384
	m.G0 = a
	if 33030144 <= uint32(a+2320) {
		goto u
	}
	bX = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bX-(a+2320)) < 131073 {
		goto u
	}
	Fn1437(m, a+2320)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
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
	d = *(*int32)(unsafe.Add(b, _consts[3]))
	p = d + l1
	as = int64(*(*uint8)(unsafe.Add(b, uint32(p)+16)))
	hp = *(*float64)(unsafe.Add(b, uint32(p)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = as
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dz
	Fn3826(m, a+2272, a+1728, 161056, 1496456)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = at
	Fn3826(m, a+2240, a+1712, 195752, 1496528)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = dB
	V = 2
	Fn1521(m, a+2208, V)
	b = m.M
	hq = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	t = d + base.I32_trunc_sat_f64_u(hq)
	*(*uint8)(unsafe.Add(b, uint32(t)+16)) = uint8(V)
	*(*int64)(unsafe.Add(b, uint32(t)+24)) = 4607182418800017408
	b1 = 1
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(b1)
	W = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[25])))
	if W != 0 {
		goto P
	}
	b2 = Fn3794(m, 208112)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(b2)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = av
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dE
	Fn2030(m, a+4368, a+1696, 1081088, a+1680)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
Q:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dK
	Fn2474(m, a+2304, a+1664, a+1648, a+1632)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	u = *(*int32)(unsafe.Add(b, uint32(a)+2312))
	b5 = base.B2i32(u != 72)
	e = float64(0)
R:
	if u != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 1
	hr = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	b6 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hr))))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(b6)
T:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = e
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aw
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	if dN != aw {
		goto U
	}
	hs = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	if base.F64_lt(e, hs) != 0 {
		goto v
	}
V:
	bw = int64(*(*uint8)(unsafe.Add(b, uint32(p)+128)))
	hJ = *(*float64)(unsafe.Add(b, uint32(p)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = hJ
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = B
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = hm
	Fn2485(m, a+4368, a+1568, a+1552)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dy == 0 {
		goto W
	}
	hn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ho
X:
	m.G0 = a + 4384
	return
a:
	return
P:
	*(*uint16)(unsafe.Add(b, uint32(t)+6)) = uint16(W)
	goto Q
Y:
	Fn3714(m, 42, 85048)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn3714(m, 42, 85048)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dM
	Fn2475(m, a+2288, a+1616)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto T
v:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = e
	if u != 72 {
		goto aa
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto w
	}
	h = base.I32_trunc_sat_f64_u(e)
ab:
	if 2147483646 < uint32(h) {
		goto x
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto x
	}
	ht = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	Z = base.I32_trunc_sat_f64_u(ht)
	C = d + Z
	ca = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(ca) <= uint32(h) {
		goto f
	}
	cb = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(cb) <= uint32(h) {
		goto f
	}
	cc = *(*int32)(unsafe.Add(b, uint32(C)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cc+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = k
g:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ay
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d8
	if base.I32_wrap_i64(ay) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(Z)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = az
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d9
	Fn2167(m, a+4368, a+1440, h)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eb
ad:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ed
h:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aA
	Fn3826(m, a+4368, a+1424, 195816, 1496600)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = H
	Fn3826(m, a+4368, a+1408, 135408, 1496672)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = y
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aC
	if y == 0 {
		goto c
	}
	if y != 7 {
		goto ae
	}
	hu = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(hu) == 0 {
		goto c
	}
ae:
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aD
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ef
	aE = 4686391511342907392
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aD
	Fn2492(m, a+1952, a+1392, a+1376)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if 1 < uint64(aF+-1) {
		goto af
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto y
	}
c:
	e = base.F64_add(e, float64(1))
	goto R
U:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dR
	b8 = Fn3820(m, a+1600, a+1584)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != -1 {
		goto V
	}
	goto v
f:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = ax
	goto g
aa:
	if u&-129 != 67 {
		goto ag
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dZ
	Fn1689(m, a+4368, a+1504, a+1488)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d1
	goto h
w:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ah
	}
	Y = 0
ai:
	h = Y
	goto ab
ah:
	Y = -1
	goto ai
x:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dV
	Fn2481(m, a+2256, a+1472, a+1456)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto h
ac:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
ag:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = d5
	Fn2481(m, a+4368, a+1536, a+1520)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d7
	goto h
y:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(l1)
	aG = int64(*(*uint8)(unsafe.Add(b, uint32(p)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aG
	bA = *(*float64)(unsafe.Add(b, uint32(p)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = bA
	if aG != 72 {
		goto aj
	}
	cl = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(bA))+12))
	if cl == 0 {
		goto ak
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aH
	Fn3826(m, a+2144, a+1280, 88560, 1496744)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aJ
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = el
	Fn2474(m, a+2224, a+1264, a+1248, a+1232)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
al:
	et = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eu
am:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = eC
	Fn3826(m, a+4368, a+1168, 208160, 1496816)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aQ
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eE
	Fn2485(m, a+2192, a+1152, a+1136)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4607182418800017408
	f = *(*int32)(unsafe.Add(b, uint32(a)+2200))
	cw = base.B2i32(f&-129 != 67)
	g = float64(0)
an:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = g
	cx = base.B2i32(f != 72)
	if f != 72 {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 1
	hv = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	cy = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hv))))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(cy)
ap:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if eJ != 1 {
		goto z
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if eK != 1 {
		goto z
	}
	hw = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	hx = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	if base.F64_lt(hw, hx) != 0 {
		goto A
	}
B:
	J = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = J
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = fD
	if 1 < uint64(J+-1) {
		goto aq
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto C
	}
i:
	K = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = K
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fG
	if 1 < uint64(K+-1) {
		goto ar
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto D
	}
j:
	L = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = L
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fJ
	if 1 < uint64(L+-1) {
		goto as
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto E
	}
k:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = Q
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = gc
	if 1 < uint64(Q+-1) {
		goto at
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto F
	}
	goto c
af:
	if aF == 0 {
		goto c
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eh
	ck = Fn3700(m, a+1360)
	b = m.M
	if ck == 0 {
		goto c
	}
	goto y
aj:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aM
	Fn3826(m, a+2064, a+1344, 88560, 1695680)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aO
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ey
	Fn2474(m, a+4368, a+1328, a+1312, a+1296)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eA
	goto am
ak:
	aa = 72
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(X<<1)+uint32(_consts[5]))))
	D = X * 12
	v = *(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[6])))
	co = *(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[7])))
	if uint32(co) <= uint32(v) {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[6]))) = v + ab
	cp = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(cp+int32(uint32(v)>>4)))) = uint8(aa)
	s = v
av:
	w = d + s
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = s + 16
	ac = 0
	*(*int32)(unsafe.Add(b, uint32(w))) = ac
	em = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = en
	Fn3788(m, s, ac, a+1216)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(w))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(s)
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aL
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eq
	Fn1784(m, a+4368, a+1200, a+1184)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = es
	goto al
au:
	cq = Fn3716(m, ab, aa)
	b = m.M
	s = cq
	goto av
aw:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 0
	goto B
ao:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eG
	Fn2475(m, a+4368, a+1120)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eI
	goto ap
A:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = g
	if f != 72 {
		goto ax
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto G
	}
	i = base.I32_trunc_sat_f64_u(g)
ay:
	if 2147483646 < uint32(i) {
		goto H
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto H
	}
	hy = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	ae = base.I32_trunc_sat_f64_u(hy)
	E = d + ae
	cC = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(cC) <= uint32(i) {
		goto l
	}
	cD = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(cD) <= uint32(i) {
		goto l
	}
	cE = *(*int32)(unsafe.Add(b, uint32(E)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cE+i<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = l
m:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aT
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = e7
	if base.I32_wrap_i64(aT) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(ae)
	aU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aU
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e8
	Fn2167(m, a+4368, a+976, i)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = fa
aA:
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fc
n:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aV
	Fn3826(m, a+4368, a+960, 120976, 1496888)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fe
	cK = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	if cK != 0 {
		goto I
	}
	hz = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(hz) != 0 {
		goto I
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fg
o:
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fm
	Fn3826(m, a+4368, a+912, 120032, 1496960)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fo
	cN = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	if cN != 0 {
		goto J
	}
	hA = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if base.I32_trunc_sat_f64_u(hA) != 0 {
		goto J
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fq
p:
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = a1
	a2 = 4683049820628189184
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = a2
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a1
	Fn1548(m, a+4368, a+112, a+96)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a3 = 4682984949442150400
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a4
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fy
	Fn1548(m, a+4368, a+80, a+64)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fA
	Fn3826(m, a+4368, a+48, 123320, 1497032)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a5
	aj = Fn3806(m, a+32, 171576, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_s(aj)
	if aj == 0 {
		goto aB
	}
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = a7
	a8 = 4683210899081658368
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = a8
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fC
	*(*int64)(unsafe.Add(b, uint32(a))) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a7
	Fn1548(m, a+4368, a+16, a)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
aB:
	g = base.F64_add(g, float64(1))
	goto an
z:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eO
	cA = Fn3820(m, a+1104, a+1088)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != -1 {
		goto B
	}
	goto A
l:
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = aS
	goto m
ax:
	if f&-129 != 67 {
		goto aC
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eY
	Fn1689(m, a+4368, a+1040, a+1024)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = e0
	goto n
G:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aD
	}
	ad = 0
aE:
	i = ad
	goto ay
aD:
	ad = -1
	goto aE
H:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eS
	Fn2481(m, a+4368, a+1008, a+992)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eU
	goto n
az:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
aC:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = e4
	Fn2481(m, a+4368, a+1072, a+1056)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = e6
	goto n
b:
	goto aw
I:
	bB = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	bC = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if aY != 1 {
		goto aF
	}
	if aX != 1 {
		goto b
	}
	if base.F64_ne(bB, bC) != 0 {
		goto b
	}
	goto o
aF:
	af = base.I32_wrap_i64(aX)
	ag = base.I32_wrap_i64(aY)
	if ag&-129 != 67 {
		goto aG
	}
	if af&-129 == 67 {
		goto aH
	}
aG:
	if ag != af {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bB) == base.I32_trunc_sat_f64_u(bC) {
		goto o
	}
	goto b
aH:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fk
	cL = Fn3807(m, a+944, a+928)
	b = m.M
	if cL == 0 {
		goto b
	}
	goto o
J:
	bD = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if a0 != 1 {
		goto aI
	}
	if aZ != 1 {
		goto b
	}
	if base.F64_ne(bD, bE) != 0 {
		goto b
	}
	goto p
aI:
	ah = base.I32_wrap_i64(aZ)
	ai = base.I32_wrap_i64(a0)
	if ai&-129 != 67 {
		goto aJ
	}
	if ah&-129 == 67 {
		goto aK
	}
aJ:
	if ai != ah {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bD) != base.I32_trunc_sat_f64_u(bE) {
		goto b
	}
	goto p
aK:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fu
	cO = Fn3807(m, a+896, a+880)
	b = m.M
	if cO == 0 {
		goto b
	}
	goto p
C:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 2
	cU = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	hB = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if cU|base.I32_trunc_sat_f64_u(hB) != 0 {
		goto aL
	}
	bH = float64(0)
aM:
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = bH
	goto i
aq:
	if J == 0 {
		goto i
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fF
	cT = Fn3700(m, a+864)
	b = m.M
	if cT == 0 {
		goto i
	}
	goto C
aL:
	bH = float64(1)
	goto aM
D:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 2
	cW = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	hC = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if cW|base.I32_trunc_sat_f64_u(hC) != 0 {
		goto aN
	}
	bK = float64(0)
aO:
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = bK
	goto j
ar:
	if K == 0 {
		goto j
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fI
	cV = Fn3700(m, a+848)
	b = m.M
	if cV == 0 {
		goto j
	}
	goto D
aN:
	bK = float64(1)
	goto aO
E:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a9
	Fn3826(m, a+4368, a+816, 208176, 1497104)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = N
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fP
	Fn2474(m, a+4368, a+800, a+784, a+768)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bb = 4685968749122027520
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bc
	Fn1988(m, a+2128, a+752, -1907177079)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fR
	Fn3826(m, a+4368, a+736, 120928, 1497176)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bd
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fT
	Fn3826(m, a+2032, a+720, 135408, 1497248)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = A
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fZ
	Fn2479(m, a+2096, a+704, a+688, a+672, a+656)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f1
	Fn3826(m, a+4368, a+640, 120976, 1497320)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = P
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = T
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	bN = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if P != 1 {
		goto aP
	}
	bO = float64(1)
	if bf != 1 {
		q = bO
		goto d
	}
	if base.F64_ne(T, bN) != 0 {
		q = bO
		goto d
	}
K:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = f7
	Fn3826(m, a+2016, a+592, 120032, 1497392)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if bh != 1 {
		goto aQ
	}
	x = base.B2i32(bg != 1) | base.F64_ne(bP, bQ)
q:
	q = base.F64_convert_i32_u(x)
d:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = q
	goto k
as:
	if L == 0 {
		goto k
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fL
	cX = Fn3700(m, a+832)
	b = m.M
	if cX == 0 {
		goto k
	}
	goto E
aP:
	ak = base.I32_wrap_i64(bf)
	al = base.I32_wrap_i64(P)
	if al&-129 != 67 {
		goto aR
	}
	if ak&-129 == 67 {
		goto aS
	}
aR:
	if al == ak {
		goto aT
	}
	q = float64(1)
	goto d
aS:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f5
	c5 = Fn3807(m, a+624, a+608)
	b = m.M
	if c5 != 0 {
		goto K
	}
	q = float64(1)
	goto d
aT:
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(bN) {
		goto K
	}
	q = float64(1)
	goto d
aQ:
	am = base.I32_wrap_i64(bg)
	an = base.I32_wrap_i64(bh)
	if an&-129 != 67 {
		goto aU
	}
	if am&-129 == 67 {
		f8 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
		*(*int64)(unsafe.Add(b, uint32(a)+584)) = f8
		f9 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
		*(*int64)(unsafe.Add(b, uint32(a)+576)) = f9
		ga = *(*int64)(unsafe.Add(b, uint32(a)+2112))
		*(*int64)(unsafe.Add(b, uint32(a)+560)) = ga
		gb = *(*int64)(unsafe.Add(b, uint32(a)+2120))
		*(*int64)(unsafe.Add(b, uint32(a)+568)) = gb
		c7 = Fn3807(m, a+576, a+560)
		b = m.M
		x = base.B2i32(c7 == 0)
		goto q
	}
aU:
	if an != am {
		x = 1
		goto q
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(bP) != base.I32_trunc_sat_f64_u(bQ))
	goto q
F:
	if f != 72 {
		goto aV
	}
	hD = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	ao = base.I32_trunc_sat_f64_u(hD)
	F = d + ao
	c9 = *(*int32)(unsafe.Add(b, uint32(F)))
	if c9 == 0 {
		goto r
	}
	da = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if da == 0 {
		goto r
	}
	db = *(*int32)(unsafe.Add(b, uint32(F)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+db)))
	if n == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(n) {
		goto aW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = n
s:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bn
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gn
	if base.I32_wrap_i64(bn) != 0 {
		goto aX
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(ao)
	bo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bo
	gp = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gp
	Fn2167(m, a+4368, a+464, 0)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gr
aX:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gt
L:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bp
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = gu
	if base.I32_wrap_i64(bp) == 0 {
		goto Z
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gy
	Fn1569(m, a+4368, a+448, 120976, a+432, 1497464, 1)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gE
	Fn1569(m, a+4368, a+416, 120032, a+400, 1497536, 1)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gG
	if f == 72 {
		goto aY
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gI
	Fn2475(m, a+4368, a+384)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bq
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = gJ
	if bq == 1 {
		ap = a + 2064
		goto aZ
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gL
	Fn1533(m, a+4368, a+368)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ap = a + 4368
aZ:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 1
	hE = *(*float64)(unsafe.Add(b, uint32(ap)))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_add(hE, float64(-1))
	if f&-129 != 67 {
		goto a0
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gP
	Fn1689(m, a+4368, a+320, a+304)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = gR
t:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bt
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = g7
	if base.I32_wrap_i64(bt) == 0 {
		goto Y
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hb
	Fn1569(m, a+4368, a+240, 120976, a+224, 1497608, 1)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hf
	Fn1569(m, a+4368, a+208, 120032, a+192, 1497680, 1)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bv
	Fn3826(m, a+2000, a+176, 208176, 1497752)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hl
	Fn2474(m, a+4368, a+160, a+144, a+128)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto c
at:
	if Q == 0 {
		goto c
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ge
	c8 = Fn3700(m, a+544)
	b = m.M
	if c8 == 0 {
		goto c
	}
	goto F
r:
	bm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bm
	goto s
aV:
	if f&-129 != 67 {
		goto a1
	}
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bi
	bj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bj
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bj
	Fn1689(m, a+4368, a+496, a+480)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gi
	goto L
aW:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto s
a1:
	bk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bk
	bl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bl
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bl
	Fn2481(m, a+4368, a+528, a+512)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gm
	goto L
a0:
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g4
	Fn2481(m, a+4368, a+352, a+336)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = g6
	goto t
aY:
	br = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = br
	hF = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	dk = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hF))))
	bT = base.F64_convert_i32_u(dk)
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = bT
	bU = float64(-1)
	r = base.F64_add(bT, bU)
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = r
	if base.F64_gt(r, bU) == 0 {
		goto M
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto M
	}
	j = base.I32_trunc_sat_f64_u(r)
a2:
	if 2147483646 < uint32(j) {
		goto N
	}
	if base.F64_ne(r, base.F64_convert_i32_u(j)) != 0 {
		goto N
	}
	hG = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	ar = base.I32_trunc_sat_f64_u(hG)
	G = d + ar
	dl = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(dl) <= uint32(j) {
		goto e
	}
	dm = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(dm) <= uint32(j) {
		goto e
	}
	dn = *(*int32)(unsafe.Add(b, uint32(G)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+dn+j<<3)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto a3
	}
	S = 1
	U = base.F64_reinterpret_i64(o)
O:
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = S
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = U
	goto t
M:
	if base.F64_gt(r, float64(0)) != 0 {
		goto a4
	}
	aq = 0
a5:
	j = aq
	goto a2
a4:
	aq = -1
	goto a5
N:
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gY
	Fn2481(m, a+4368, a+288, a+272)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = g0
	goto t
e:
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_u(ar)
	bs = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bs
	gT = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gT
	Fn2167(m, a+4368, a+256, j)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	hI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	S = gU
	U = hI
	goto O
a3:
	if o&4398046511104 == 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	hH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	R = gS
	bV = hH
a7:
	if base.I32_wrap_i64(R) != 0 {
		S = R
		U = bV
		goto O
	}
	goto e
a6:
	R = int64(uint64(o)>>43) & 255
	bV = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto a7
W:
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bx
	*(*int64)(unsafe.Add(b, uint32(l0))) = bx
	goto X
}
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dM, b, dN, dO, v, c, B, dP, C, aF, dQ, dR, dS, dT, dU, dV int32
	var S, dW, dX, dY, dZ, d0, d1, d2, d3, T, d4, d5, d6, aG, aH, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, aI, aJ, aK, U, D, eh, ei int32
	var ej, q, E, aL, ek, aM, aN, V, F, el, em, en, eo, w, ep, aO int32
	var G, aP, eq, er, aQ, aR, es, H, et, aS, eu, ev, aT, ew, aU, aV int32
	var aW, ex, aX, aY, ey, ez, aZ, eA, a0, a1, eB, a2, a3, I, eC, eD int32
	var a4, eE, eF, eG, eH, eI, a5, eJ, W, a6, a7, eK, a8, eL, X, a9 int32
	var ba, eM, bb, eN, Y, bc, bd, eO, be, eP, Z, bf, bg, eQ, eR, eS int32
	var bh, eT, aa, bi, bj, eU, bk, eV, ab, bl, bm, eW, bn, eX, ac, bo int32
	var bp, eY, bq, eZ, ad, br, bs, e0, bt, bu, bv, ae, J, e1, e2, e3 int32
	var o, K, bw, e4, e5, e6, e7, e8, bx, by, bz, e9, fa, fb, fc, bA int32
	var bB, fd, fe, ff, fg, fh int32
	var d, af, L, fi, fj, N, fk, fl, fm, fn, g, bC, bD, fo, fp, O int64
	var fq, fr, fs, ft, P, fu, fv, bE, Q, fw, fx, fy, fz, fA, bF, fB int64
	var fC, fD, fE, bG, bH, bI, bJ, bK, bL, fF, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, bM, bN, R, fO, fP, fQ, fR, bO, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, z, bP, f0, f1, bQ, f2, f3, bR, bS, ag, ah, bT, bU, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, bV, bW, bX, bY, bZ, b0, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, b1, b2, b3 int64
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, b4, gF, gG, gH int64
	var gI, gJ, gK, gL, ai, b5, gM, gN, gO, gP, gQ, gR, aj, gS, gT, gU int64
	var ak, gV, gW, gX, b6, gY, gZ, g0, g1, g2, g3, g4, al, g5, g6, g7 int64
	var b7, b8, g8, g9, ha, hb, hc, b9, hd, he, ca, hf, hg, hh, hi, hj int64
	var cb, hk, hl, cc, hm, hn, cd, ce, ho, hp, cf, cg, ch, ci, am, cj int64
	var ck, cl, cm, an, cn, co, cp, cq, cr, ao, cs, ct, cu, cv, cw, ap int64
	var hq, hr, hs, ht, hu, hv, hw, hx, cx, cy, hy, cz, cA, cB, cC, aq int64
	var cD, cE, cF, cG, ar, cH, cI, cJ, cK, cL, as, cM, cN, cO, cP, cQ int64
	var at, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, cR, cS, cT, hP, hQ, hR, hS, hT, hU, hV, cU, cV, hW, hX, hY int64
	var hZ, h0, h1, cW, h2, h3, cX, h4, h5, cY, h6, h7, h8, cZ, h9, ia int64
	var ib, ic, id, c0, ie, ig, A, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, h, c1, c2, ir, is int64
	var e, p, i, c3, it, au, c4, iu, c5, c6, iv, iw, c7, c8, av, c9 float64
	var da, db, f, ix, dc, dd, iy, aw, de, ax, df, dg, dh, iz, di, dj float64
	var dk, dl, x, dm, ay, dn, iA, r, do, az, dp, iB, dq, dr, ds, dt float64
	var iC, s, du, aA, dv, iD, t, dw, aB, dx, iE, dy, iF, iG, dz, dA float64
	var j, k, iH, l, n, dB, dC, y, dD, aC, dE, iI, dF, dG, iJ, u float64
	var dH, aD, dI, dJ, aE, dK, dL float64
	dM = m.G0
	b = dM - 4656
	m.G0 = b
	if 33030144 <= uint32(b+2592) {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dN-(b+2592)) < 131073 {
		goto r
	}
	Fn1437(m, b+2592)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	c = v + l1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	e = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = e
	af = base.I64_extend_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = af
	Fn900(m, b+2560, l1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	p = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	L = base.I64_extend_i32_u(C) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	i = base.F64_convert_i32_u(l1)
	aF = C + -1
	if 1 < uint32(aF&255) {
		goto V
	}
	c3 = float64(0)
	if base.F64_gt(p, c3)|base.F64_lt(p, c3) == 1 {
		goto s
	}
t:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = O
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = O
	Fn2485(m, l4, b+1616, b+1600)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	au = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.I64_extend_i32_u(S) & 255
	if 1 < uint32((S+-1)&255) {
		goto W
	}
	c4 = float64(0)
	if base.F64_gt(au, c4)|base.F64_lt(au, c4) != 1 {
		goto e
	}
b:
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	iv = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fH
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = iv
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	iw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(T) & 255
	if 1 < uint32((T+-1)&255) {
		goto X
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) != 1 {
		goto f
	}
u:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fN
	Fn3826(m, b+4640, b+1360, 148144, 1412144)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bN
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fR
	Fn2479(m, b+2176, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(bO+-1) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	av = float64(0)
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	aG = base.F64_gt(c9, av) | base.F64_lt(c9, av)
	if aG != 0 {
		goto Z
	}
	da = float64(1)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = da
	if aG == 0 {
		goto g
	}
v:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fZ
	Fn3826(m, b+4640, b+1232, 157256, 1412288)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = z
	f = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = f
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bP
	ix = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = ix
	if bP != 6 {
		goto ab
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f1
	Fn1937(m, b+2144, b+1104)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(bQ+-1) {
		goto ac
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto w
	}
x:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aJ = 72
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[5]))))
	U = aI * 12
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	eh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	if uint32(eh) <= uint32(D) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6]))) = D + aK
	ei = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ei+int32(uint32(D)>>4)))) = uint8(aJ)
	q = D
ae:
	E = v + q
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q + 16
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gn
	Fn3788(m, q, aL, b+960)
	a = m.M
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gq
	Fn3788(m, q, 1, b+944)
	a = m.M
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gs
	Fn3788(m, q, 2, b+928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 3
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(q)
	b2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b2
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b3
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gv
	Fn1786(m, b+4640, b+912, b+896, b+880)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gx
af:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gz
ag:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gB
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gC
	iy = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = iy
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[5]))))
	V = aM * 12
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	el = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	if uint32(el) <= uint32(F) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6]))) = F + aN
	em = *(*int32)(unsafe.Add(a, _consts[8]))
	en = 72
	*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(F)>>4)))) = uint8(en)
	w = F
ai:
	ep = 0
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	G = aO + w
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	aP = w + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, aO+aP, int32(0), int32(32))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gE
	Fn3788(m, w, 0, b+864)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(w)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b4
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gJ
	Fn1349(m, b+4640, l1, float64(2048), b+848, b+832, b+816)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gL
	Fn3826(m, b+4640, b+800, 188040, 1412432)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aw
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	de = *(*float64)(unsafe.Add(a, uint32(l3)))
	if ai != 1 {
		goto aj
	}
	H = base.B2i32(b5 != 1) | base.F64_ne(aw, de)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	ax = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = ax
	df = float64(0)
	if base.F64_gt(ax, df)|base.F64_lt(ax, df) != 0 {
		goto ak
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gR
ak:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aj
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gS
	if 1 < uint64(aj+-1) {
		goto al
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) != 1 {
		goto i
	}
y:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = al
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(l2))) = g5
	if 1 < uint64(al+-1) {
		goto am
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto z
	}
A:
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	iE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	dy = iE
	b9 = hc
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = dy
	Fn1521(m, b+4640, 2)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = he
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	I = v + base.I32_trunc_sat_f64_u(iF)
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(eC)
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 0
	eD = 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(eD)
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	if a4 != 0 {
		goto ao
	}
	eE = Fn3794(m, 192192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(eE)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ca
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hh
	Fn2030(m, b+4640, b+624, 1074176, b+608)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hj
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	iG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cb
	if cb != 6 {
		goto aq
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hl
	Fn1937(m, b+2032, b+528)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(cc+-1) {
		goto ar
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		goto B
	}
C:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	bu = 72
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[5]))))
	ae = bt * 12
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	if uint32(e1) <= uint32(J) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6]))) = J + bv
	e2 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(e2+int32(uint32(J)>>4)))) = uint8(bu)
	o = J
at:
	K = v + o
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o + 16
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hI
	Fn3788(m, o, bw, b+432)
	a = m.M
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hK
	Fn3788(m, o, 1, b+416)
	a = m.M
	hL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hM
	Fn3788(m, o, 2, b+400)
	a = m.M
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hO
	Fn3788(m, o, 3, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 4
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = base.F64_convert_i32_u(o)
	cS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cS
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cT
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hR
	Fn1786(m, b+4640, b+368, b+352, b+336)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hT
au:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hV
av:
	cU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cU
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	Fn1350(m, b+4640, l1, b+320, b+304, b+288, b+272)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(cW+-1) {
		goto aw
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto D
	}
c:
	ip = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iq
	m.G0 = b + 4656
	return
a:
	return
s:
	dR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dR != 0 {
		goto ax
	}
	it = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(it) == 0 {
		goto ay
	}
ax:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = N
	fk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = N
	Fn2485(m, b+4640, b+1728, b+1712)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fn
	goto b
V:
	if C&255 == 0 {
		goto t
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fj
	dQ = Fn3700(m, b+1744)
	a = m.M
	if dQ == 0 {
		goto t
	}
	goto s
ay:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g
	bC = 4685688923412758528
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bC
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g
	Fn1519(m, b+2336, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fp
	Fn3712(m, b+1632)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = P
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = P
	Fn2485(m, b+2544, b+1568, b+1552)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	iu = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = i
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Q
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fA
	Fn2479(m, b+2496, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(bF+-1) {
		goto az
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) != 1 {
		goto j
	}
	goto b
W:
	if S&255 == 0 {
		goto e
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ft
	dW = Fn3700(m, b+1584)
	a = m.M
	if dW != 0 {
		goto b
	}
	goto e
j:
	fD = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fD
	fE = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fE
	Fn3826(m, b+2480, b+1456, 84560, 1412000)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bG
	Fn3826(m, b+2448, b+1440, 84576, 1412072)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bI = 4685695520482525184
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bK
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fG
	Fn2474(m, b+4640, b+1424, b+1408, b+1392)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = i
	d3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = 4607182418800017408
	goto b
az:
	if bF == 0 {
		goto j
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fC
	dZ = Fn3700(m, b+1472)
	a = m.M
	if dZ != 0 {
		goto b
	}
	goto j
f:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fL
	goto u
X:
	if T&255 == 0 {
		goto f
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fJ
	d4 = Fn3700(m, b+1376)
	a = m.M
	if d4 != 0 {
		goto u
	}
	goto f
aA:
	Fn3714(m, 42, 85048)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if d7 == 0 {
		goto aA
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fX
	Fn1569(m, b+2464, b+1264, 148144, b+1248, 1412216, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	d9 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(d9)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 4607182418800017408
	goto v
Y:
	if bO != 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4607182418800017408
	goto g
Z:
	da = av
	goto aa
aB:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fT
	aH = Fn3700(m, b+1280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	if aH != 0 {
		goto aC
	}
	db = float64(1)
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = db
	if aH != 0 {
		goto v
	}
	goto g
aC:
	db = float64(0)
	goto aD
ab:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bV
	Fn3826(m, b+2416, b+1216, 86128, 1691648)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bX
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bZ
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gl
	Fn2517(m, b+2512, b+1200, b+1184, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto ag
w:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bR
	Fn3826(m, b+4640, b+1072, 86128, 1412360)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ag
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bT
	bU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ag
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gb
	Fn2517(m, b+4640, b+1056, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gd
	goto af
ac:
	if bQ == 0 {
		goto x
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f3
	eb = Fn3700(m, b+1088)
	a = m.M
	if eb == 0 {
		goto x
	}
	goto w
ad:
	ej = Fn3716(m, aK, aJ)
	a = m.M
	q = ej
	goto ae
ah:
	eo = Fn3716(m, aN, 72)
	a = m.M
	w = eo
	goto ai
aj:
	aQ = base.I32_wrap_i64(b5)
	aR = base.I32_wrap_i64(ai)
	if aR&-129 != 67 {
		goto aE
	}
	if aQ&-129 == 67 {
		gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = gM
		gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = gN
		gO = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = gO
		gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = gP
		es = Fn3807(m, b+784, b+768)
		a = m.M
		H = base.B2i32(es == 0)
		goto h
	}
aE:
	if aR != aQ {
		H = 1
		goto h
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(aw) != base.I32_trunc_sat_f64_u(de))
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = i
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	if ak == 7 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	iz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	dk = iz
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gV
	Fn3826(m, b+2432, b+736, 148144, 1412504)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gX
	Fn3826(m, b+4640, b+720, 86328, 1412576)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b6
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = i
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	dl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(aT) & 255
	if b6 == 1 {
		aU = b + 2416
		goto aH
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g0
	Fn1533(m, b+4640, b+704)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	aU = b + 4640
aH:
	x = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
aJ:
	if aT&255 == 1 {
		r = dl
		goto aK
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g2
	Fn1533(m, b+2064, b+688)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	r = iA
aK:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aM:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	iB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.B2i32(ey != 1) | base.F64_ne(iB, base.F64_convert_i32_s(aY&aW)))
aN:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = g4
	goto y
al:
	if aj == 0 {
		goto i
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gU
	et = Fn3700(m, b+752)
	a = m.M
	if et != 0 {
		goto y
	}
	goto i
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	di = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	aS = base.I32_trunc_sat_f64_u(di)
	if aS != 0 {
		goto aO
	}
	dj = float64(0)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = dj
	if aS == 0 {
		goto aN
	}
	dk = di
	goto aG
aO:
	dj = float64(1)
	goto aP
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		aV = 0
		goto aQ
	}
	dm = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), dm)), x)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto aR
	}
	dn = ay
aS:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dn))
aQ:
	aW = aV
	goto aJ
aR:
	dn = base.F64_add(ay, dm)
	goto aS
aL:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aX = 0
		goto aT
	}
	do = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), do)), r)
	if base.F64_lt(az, float64(0)) != 0 {
		goto aU
	}
	dp = az
aV:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dp))
aT:
	aY = aX
	goto aM
aU:
	dp = base.F64_add(az, do)
	goto aV
z:
	b7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = i
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b8
	ds = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = i
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	dt = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(aZ) & 255
	if b8 == 1 {
		s = ds
		goto aW
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g9
	Fn1533(m, b+4640, b+656)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	s = iC
aW:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aX
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aY:
	if aZ&255 == 1 {
		t = dt
		goto aZ
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hb
	Fn1533(m, b+2064, b+640)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	t = iD
aZ:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
a1:
	dy = base.F64_convert_i32_s(a3 | a1)
	b9 = 1
	goto an
am:
	if al == 0 {
		goto A
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g7
	ez = Fn3700(m, b+672)
	a = m.M
	if ez == 0 {
		goto A
	}
	goto z
aX:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		a0 = 0
		goto a2
	}
	du = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), du)), s)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto a3
	}
	dv = aA
a4:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dv))
a2:
	a1 = a0
	goto aY
a3:
	dv = base.F64_add(aA, du)
	goto a4
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		a2 = 0
		goto a5
	}
	dw = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), dw)), t)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto a6
	}
	dx = aB
a7:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dx))
a5:
	a3 = a2
	goto a1
a6:
	dx = base.F64_add(aB, dw)
	goto a7
ao:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(a4)
	goto ap
aq:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cx
	Fn3826(m, b+4640, b+592, 86128, 1691720)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hy
	iH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = iH
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = -2190227162529792
	switch B + -1 {
	case 0:
		goto a8
	default:
	case 3:
		goto a9
	}
ba:
	aq = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aq
	cD = z + -1
	if 3 < uint64(cD) {
		goto k
	}
	switch base.I32_wrap_i64(cD) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bb
	}
	cE = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cE) {
		goto bc
	}
	cF = cE
bd:
	ar = cF
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ar
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cI = cH + -1
	if 3 < uint64(cI) {
		goto l
	}
	switch base.I32_wrap_i64(cI) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto be
	}
	cJ = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cJ) {
		goto bf
	}
	cK = cJ
bg:
	as = cK
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = as
	n = *(*float64)(unsafe.Add(a, uint32(l3)))
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cN = cM + -1
	if 3 < uint64(cN) {
		goto m
	}
	switch base.I32_wrap_i64(cN) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bh
	}
	cO = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cO) {
		goto bi
	}
	cP = cO
bj:
	at = cP
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = at
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hE
	Fn2523(m, b+4640, b+576, b+560, b+544, 5, b+1888)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hG
	goto av
B:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cd
	Fn3826(m, b+2384, b+496, 86128, 1412648)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hp
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = -2190227162529792
	switch B + -1 {
	case 0:
		goto bk
	default:
	case 3:
		goto bl
	}
bm:
	am = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = am
	cj = z + -1
	if 3 < uint64(cj) {
		goto n
	}
	switch base.I32_wrap_i64(cj) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bn
	}
	ck = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ck) {
		goto bo
	}
	cl = ck
bp:
	an = cl
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = an
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	co = cn + -1
	if 3 < uint64(co) {
		goto o
	}
	switch base.I32_wrap_i64(co) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bq
	}
	cp = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cp) {
		goto br
	}
	cq = cp
bs:
	ao = cq
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ao
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ct = cs + -1
	if 3 < uint64(ct) {
		goto p
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bt
	}
	cu = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cu) {
		goto bu
	}
	cv = cu
bv:
	ap = cv
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ap
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hv
	Fn2523(m, b+4640, b+480, b+464, b+448, 5, b+1976)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hx
	goto au
ar:
	if cc == 0 {
		goto C
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hn
	eG = Fn3700(m, b+512)
	a = m.M
	if eG == 0 {
		goto C
	}
	goto B
bl:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto bm
	}
bw:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	a7 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
bx:
	am = base.I64_extend_i32_u(a7) | -2212217395085312
	goto I
bk:
	cg = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cg) {
		goto by
	}
	ch = cg
bz:
	am = ch
	goto I
by:
	ch = 9221120237041090560
	goto bz
M:
	eI = 0
	a5 = Fn3694(m, eI, 4)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, _consts[3]))
	W = a5 + eJ
	ci = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(e, float64(0))
	if uint64(ci) < 4294967296 {
		goto bA
	}
	a6 = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a6
	a7 = a5
	goto bx
bA:
	a6 = 1
	goto bB
n:
	an = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto J
bn:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto n
	}
bC:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	ba = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bD:
	an = base.I64_extend_i32_u(ba) | -2212217395085312
	goto J
bo:
	cl = 9221120237041090560
	goto bp
N:
	eK = 0
	a8 = Fn3694(m, eK, 4)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, _consts[3]))
	X = a8 + eL
	cm = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(f, float64(0))
	if uint64(cm) < 4294967296 {
		goto bE
	}
	a9 = 2
bF:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a9
	ba = a8
	goto bD
bE:
	a9 = 1
	goto bF
o:
	ao = cn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto K
bq:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto o
	}
bG:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bH:
	ao = base.I64_extend_i32_u(bd) | -2212217395085312
	goto K
br:
	cq = 9221120237041090560
	goto bs
O:
	eM = 0
	bb = Fn3694(m, eM, 4)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = bb + eN
	cr = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(j, float64(0))
	if uint64(cr) < 4294967296 {
		goto bI
	}
	bc = 2
bJ:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bc
	bd = bb
	goto bH
bI:
	bc = 1
	goto bJ
p:
	ap = cs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto L
bt:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bK
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto p
	}
bK:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	bg = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bL:
	ap = base.I64_extend_i32_u(bg) | -2212217395085312
	goto L
bu:
	cv = 9221120237041090560
	goto bv
P:
	eO = 0
	be = Fn3694(m, eO, 4)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = be + eP
	cw = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(k, float64(0))
	if uint64(cw) < 4294967296 {
		goto bM
	}
	bf = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bf
	bg = be
	goto bL
bM:
	bf = 1
	goto bN
a9:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto ba
	}
bO:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	bj = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
bP:
	aq = base.I64_extend_i32_u(bj) | -2212217395085312
	goto E
a8:
	cA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cA) {
		goto bQ
	}
	cB = cA
bR:
	aq = cB
	goto E
bQ:
	cB = 9221120237041090560
	goto bR
Q:
	eS = 0
	bh = Fn3694(m, eS, 4)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = bh + eT
	cC = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(e, float64(0))
	if uint64(cC) < 4294967296 {
		goto bS
	}
	bi = 2
bT:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bi
	bj = bh
	goto bP
bS:
	bi = 1
	goto bT
k:
	ar = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto F
bb:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bU
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto k
	}
bU:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bm = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bV:
	ar = base.I64_extend_i32_u(bm) | -2212217395085312
	goto F
bc:
	cF = 9221120237041090560
	goto bd
R:
	eU = 0
	bk = Fn3694(m, eU, 4)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = bk + eV
	cG = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(f, float64(0))
	if uint64(cG) < 4294967296 {
		goto bW
	}
	bl = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bl
	bm = bk
	goto bV
bW:
	bl = 1
	goto bX
l:
	as = cH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto G
be:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bY
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto l
	}
bY:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bZ:
	as = base.I64_extend_i32_u(bp) | -2212217395085312
	goto G
bf:
	cK = 9221120237041090560
	goto bg
S:
	eW = 0
	bn = Fn3694(m, eW, 4)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = bn + eX
	cL = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(l, float64(0))
	if uint64(cL) < 4294967296 {
		goto b0
	}
	bo = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bo
	bp = bn
	goto bZ
b0:
	bo = 1
	goto b1
m:
	at = cM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto H
bh:
	if base.F64_ge(n, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto m
	}
b2:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bs = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
b3:
	at = base.I64_extend_i32_u(bs) | -2212217395085312
	goto H
bi:
	cP = 9221120237041090560
	goto bj
T:
	eY = 0
	bq = Fn3694(m, eY, 4)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = bq + eZ
	cQ = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(n, float64(0))
	if uint64(cQ) < 4294967296 {
		goto b4
	}
	br = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = br
	bs = bq
	goto b3
b4:
	br = 1
	goto b5
as:
	e3 = Fn3716(m, bv, bu)
	a = m.M
	o = e3
	goto at
b6:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h
	c1 = 4685697994383687680
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1519(m, b+1824, b+64, b+48, b+32, b+16)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b))) = is
	Fn3712(m, b)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn3714(m, 42, 85048)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if B == 0 {
		goto b7
	}
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cX
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h5
	cY = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	Fn1787(m, b+2368, b+240, b+224, -1554927784)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if h6 == 1 {
		bx = b + 2368
		goto b8
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h8
	Fn1533(m, b+2064, b+208)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bx = b + 2064
b8:
	y = *(*float64)(unsafe.Add(a, uint32(bx)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto b9
	}
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
ca:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_s(bz | 2048)
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cZ
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cZ
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ib
	Fn1569(m, b+4640, b+192, 48512, b+176, 1412720, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	if fa != 7 {
		goto cb
	}
	iI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if base.I32_trunc_sat_f64_u(iI) == 0 {
		goto b6
	}
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	if 1 < uint32(aF&255) {
		goto cc
	}
	dF = float64(0)
	if base.F64_gt(p, dF)|base.F64_lt(p, dF) != 1 {
		goto q
	}
	aE = p
	A = L
U:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = A
	if 1 < uint64(A+-1) {
		goto cd
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dL = float64(0)
	if base.F64_gt(dK, dL)|base.F64_lt(dK, dL) != 1 {
		goto d
	}
	goto c
aw:
	if cW == 0 {
		goto c
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h3
	e6 = Fn3700(m, b+256)
	a = m.M
	if e6 == 0 {
		goto c
	}
	goto D
b9:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		by = 0
		goto ce
	}
	dD = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), dD)), y)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto cf
	}
	dE = aC
cg:
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dE))
ce:
	bz = by
	goto ca
cf:
	dE = base.F64_add(aC, dD)
	goto cg
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = i
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	dG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c0
	if c0 == 1 {
		u = dG
		goto ch
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ig
	Fn1533(m, b+4640, b+144)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	u = iJ
ch:
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ci
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
cj:
	if bB&127 != 0 {
		goto ck
	}
	dJ = float64(0)
cl:
	aE = dJ
	A = 2
	goto U
cc:
	if C&255 == 0 {
		goto q
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = id
	fb = Fn3700(m, b+160)
	a = m.M
	if fb != 0 {
		aE = p
		A = L
		goto U
	}
	goto q
ci:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bA = 0
		goto cm
	}
	dH = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dH)), u)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto cn
	}
	dI = aD
co:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
cm:
	bB = bA
	goto cj
cn:
	dI = base.F64_add(aD, dH)
	goto co
ck:
	dJ = float64(1)
	goto cl
d:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = io
	Fn1351(m, b+4640, l1, b+112, b+96, b+80)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto c
cd:
	if A == 0 {
		goto d
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ii
	fd = Fn3700(m, b+128)
	a = m.M
	if fd != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, l, c, n, G, H, I, i, J, K, L, o, N int32
	var O, p, q, j, g, P, Q, R, S, f, T, r, h, s, k, U int32
	var V, W, X, t, u, Y, Z, v, aa, ab, ac, ad, ae int32
	var af, ag, w, d, x, y, z, ah, ai, aj, ak, al, am, an, ao, ap int64
	var e, A, aq, ar, as, at, B, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, C float64
	D = m.G0
	b = D - 272
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E != 11 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn1581(m, b+256, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	aB = *(*float64)(unsafe.Add(a, uint32(b)+256))
	l = base.I32_trunc_sat_f64_u(aB)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = c + base.I32_trunc_sat_f64_u(aC)
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(c+G)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_sub(base.F64_convert_i32_u(H), base.F64_convert_i32_s(I))
	i = c + l
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(J) < 2 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 < uint32(K) {
		goto i
	}
h:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
b:
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	N = Fn3819(m, b+144, b+128)
	a = m.M
	if N == -1 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn1580(m, b+256, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	aD = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aD))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[5]))))
	j = p * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(P) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + q
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	R = 72
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(R)
	f = g
k:
	T = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	h = r + f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	s = f + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, r+s, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(f)
	k = c + f
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
l:
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn1582(m, b+256, b+96, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ne(aF, float64(0)) != 0 {
		goto m
	}
	C = float64(1)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 272
	return
g:
	Fn3714(m, 42, 58864)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(c+L)+8))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		o = b + 256
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
o:
	Fn3714(m, 42, 54920)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = float64(0)
	goto n
j:
	S = Fn3716(m, q, 72)
	a = m.M
	f = S
	goto k
p:
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn2183(m, b+256, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
m:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if W == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(c+X)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
d:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	if al != 11 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aE))+8))
	if u == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Y = Fn2111(m, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(Y)
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	v = Fn2112(m, b+48, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v == -1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+u+v<<2)))
	if ab != 0 {
		goto l
	}
f:
	goto p
c:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	goto d
q:
	if e&4398046511104 != 0 {
		t = b + 256
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var df, b, dg, dh, di, dj, aC, dk, dl, aD, dm, dn, aE, aF, V, F int32
	var do, dp, dq, dr, g, aG, ds, G, dt, aH, aI, W, H, du, dv, dw int32
	var dx, h, aJ, dy, I, dz, aK, dA, aL, aM, X, J, dB, dC, dD, dE int32
	var i, aN, dF, K, dG, dH, dI, aO, aP, Y, L, dJ, dK, dL, dM, j int32
	var aQ, dN, N, dO, dP, aR, aS, dQ, c, aT, dR, Z, k, O, aU, l int32
	var dS, dT, dU, dV, dW, aV, aW, aa, dX, dY, dZ, d0, d1, d2, aX, n int32
	var d3, d4, d5, d6, d7, aY, aZ, ab, d8, d9, ea, eb, ec, ed, a0, o int32
	var a1, ac, ee, ef, eg, eh, ei, a2, a3, ad, ej, ek, el, em, en, eo int32
	var ep, p, eq, a4, ae, er, es, et, eu, ev, ew, E, ex, a5, af, ey int32
	var ez, eA, eB, eC, eD, a6, a7, eE, a8, ag, eF, eG, eH, eI, eJ, eK int32
	var a9, ah, eL, eM, eN, eO, eP, eQ, ba, bb, eR, bc, ai, eS, eT, eU int32
	var eV, eW, eX, bd, be, aj, eY, eZ, e0, e1, e2, e3, bf, bg, e4, bh int32
	var q, bi, ak, e5, e6, e7, e8, e9, bj, bk, fa, f int32
	var d, fb, fc, fd, fe, ff, fg, bl, bm, fh, fi, bn, fj, fk, bo, fl int64
	var fm, bp, bq, fn, fo, br, bs, fp, fq, fr, fs, P, Q, bt, ft, bu int64
	var bv, fu, fv, fw, fx, bw, bx, by, bz, fy, fz, fA, fB, bA, fC, bB int64
	var bC, fD, fE, fF, fG, bD, bE, fH, fI, fJ, fK, bF, bG, al, fL, r int64
	var fM, am, bH, fN, fO, R, fP, fQ, fR, fS, fT, bI, s, bJ, bK, fU int64
	var fV, bL, bM, fW, fX, fY, bN, an, fZ, bO, f0, f1, bP, bQ, t, f2 int64
	var ao, bR, f3, f4, S, f5, f6, f7, f8, f9, bS, u, bT, bU, ga, gb int64
	var bV, bW, gc, gd, ge, bX, ap, gf, bY, gg, gh, bZ, b0, v, gi, gj int64
	var gk, gl, b1, b2, gm, b3, gn, gp, gq, w, gr, aq, b4, gs, gt, ar int64
	var b5, b6, gu, gv, gw, gx, b7, b8, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, x, b9, gI, gJ, ca, cb, cc, gK, gL, gM, gN, cd, ce, gO int64
	var cf, gP, gQ, gR, gS, gT, gU, gV, y, cg, ch, gW, gX, ci, cj, gY int64
	var gZ, g0, ck, as, g1, cl, g2, cm, g3, cn, T, co, g4, g5, g6, g7 int64
	var z, cp, cq, g8, g9, ha, hb, cr, cs, hc, hd, he, hf, ct, cu, hg int64
	var cv, hh, hi, hj, hk, hl, A, hm, at, cw, hn, ho, au, cx, cy, hp int64
	var hq, hr, hs, cz, cA, ht, hu, hv, hw, cB, cC, hx, hy, hz, hA, B int64
	var cD, cE, hB, hC, hD, hE, cF, cG, hF, hG, hH, hI, cH, cI, hJ, cJ int64
	var hK, hL, hM, hN, hO, hP, hQ, C, hR, av, cK, hS, hT, aw, cL, cM int64
	var hU, hV, hW, hX, cN, cO, hY, hZ, h0, h1, cP, cQ, h2, h3, h4, h5 int64
	var cR, D, cS, cT, h6, cU, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int64
	var ii, ij, ik int64
	var cV, cW, cX, cY, cZ, e, c0, il, c1, im, ax, in, io, ip, c2, iq float64
	var c3, ir, ay, is, it, iu, c4, iv, iw, c5, ix, az, iy, iz, iA, iB float64
	var U, c6, iC, iD, iE, c7, iF, aA, c8, c9, iG, iH, iI, da, iJ, aB float64
	var db, dc, iK, dd, de float64
	_, _ = eq, ex
	df = m.G0
	b = df - 4640
	m.G0 = b
	if 33030144 <= uint32(b+2576) {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dg-(b+2576)) < 131073 {
		goto x
	}
	Fn1437(m, b+2576)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
x:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fg
	Fn2298(m, b+2560, b+1536, b+1520, b+1504)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bl
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bl
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fi
	Fn2481(m, b+2368, b+1488, b+1472)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(bn+-1) {
		goto S
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto y
	}
	f = b + 2560
c:
	ij = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ik
	m.G0 = b + 4640
	return
a:
	return
y:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bo
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fm
	bp = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bo
	Fn2481(m, b+2336, b+1440, b+1424)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(bq+-1) {
		goto T
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto z
	}
	f = b + 2560
	goto c
S:
	aC = b + 2560
	if bn == 0 {
		f = aC
		goto c
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fk
	dk = Fn3700(m, b+1456)
	a = m.M
	if dk == 0 {
		f = aC
		goto c
	}
	goto y
z:
	dn = 3
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[5]))))
	V = aE * 12
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	do = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	if uint32(do) <= uint32(F) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6]))) = F + aF
	dp = *(*int32)(unsafe.Add(a, _consts[8]))
	dq = 72
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(F)>>4)))) = uint8(dq)
	g = F
V:
	aG = 0
	ds = *(*int32)(unsafe.Add(a, _consts[3]))
	G = ds + g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = aG
	dt = 3
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[5]))))
	W = aH * 12
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	du = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	if uint32(du) <= uint32(H) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6]))) = H + aI
	dv = *(*int32)(unsafe.Add(a, _consts[8]))
	dw = 72
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(H)>>4)))) = uint8(dw)
	h = H
X:
	aJ = 0
	dy = *(*int32)(unsafe.Add(a, _consts[3]))
	I = dy + h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = br
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fq
	Fn2481(m, b+2304, b+1392, b+1376)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fs
	aK = 0
	Fn3791(m, h, aK, b+1360)
	a = m.M
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = P
	Fn3791(m, h, 1, b+1344)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = P
	Fn3791(m, h, 2, b+1328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(h)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bt
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ft
	Fn3791(m, g, aK, b+1312)
	a = m.M
	dA = 3
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[5]))))
	X = aL * 12
	J = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	dB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	if uint32(dB) <= uint32(J) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = J + aM
	dC = *(*int32)(unsafe.Add(a, _consts[8]))
	dD = 72
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(J)>>4)))) = uint8(dD)
	i = J
Z:
	aN = 0
	dF = *(*int32)(unsafe.Add(a, _consts[3]))
	K = dF + i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bu
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bu
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fv
	Fn2481(m, b+2224, b+1296, b+1280)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fx
	Fn3791(m, i, 0, b+1264)
	a = m.M
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bw
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bw
	Fn3791(m, i, 1, b+1248)
	a = m.M
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = by
	bz = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = by
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fz
	Fn2481(m, b+2176, b+1232, b+1216)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fB
	Fn3791(m, i, 2, b+1200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(i)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bA
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fC
	Fn3791(m, g, 1, b+1184)
	a = m.M
	dI = 3
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[5]))))
	Y = aO * 12
	L = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	if uint32(dJ) <= uint32(L) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))) = L + aP
	dK = *(*int32)(unsafe.Add(a, _consts[8]))
	dL = 72
	*(*uint8)(unsafe.Add(a, uint32(dK+int32(uint32(L)>>4)))) = uint8(dL)
	j = L
ab:
	aQ = 0
	dN = *(*int32)(unsafe.Add(a, _consts[3]))
	N = dN + j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bB
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fE
	Fn2481(m, b+2128, b+1168, b+1152)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fG
	Fn3791(m, j, 0, b+1136)
	a = m.M
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bD
	bE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bD
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fI
	Fn2481(m, b+2096, b+1120, b+1104)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fK
	Fn3791(m, j, 1, b+1088)
	a = m.M
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bF
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bF
	aR = 2
	Fn3791(m, j, aR, b+1072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(j)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = al
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fL
	Fn3791(m, g, aR, b+1056)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = al
	cZ = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cZ
	aS = b + 2560
	dQ = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = g + c
	dR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dR == dQ {
		f = aS
		goto c
	}
	e = float64(0)
	Z = g
	c0 = cZ
	k = aT
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	O = base.F64_gt(e, float64(-1)) & base.F64_lt(e, float64(4.294967296e+09))
	if O != 1 {
		goto ad
	}
	l = base.I32_trunc_sat_f64_u(e)
ae:
	if 2147483646 < uint32(l) {
		goto A
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto A
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(dS) <= uint32(l) {
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(dT) <= uint32(l) {
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+dU+l<<3)))
	if r == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(r) {
		goto af
	}
	R = 1
	ax = base.F64_reinterpret_i64(r)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = ax
	bI = R
ag:
	aV = base.I32_wrap_i64(bI)
	if aV != 72 {
		goto ah
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aW = base.I32_trunc_sat_f64_u(in)
	aa = c + aW
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dX == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if dY == 0 {
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+dZ)))
	if s == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(s) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = s
k:
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = an
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fZ
	if base.I32_wrap_i64(an) != 0 {
		bP = an
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aW)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bO
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f0
	Fn2167(m, b+2480, b+928, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bP = f1
aj:
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bQ = bP
	c2 = ip
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = e
	if O == 0 {
		goto al
	}
	n = base.I32_trunc_sat_f64_u(e)
am:
	if 2147483646 < uint32(n) {
		goto C
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto C
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(d3) <= uint32(n) {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(d4) <= uint32(n) {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+d5+n<<3)))
	if t == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto an
	}
	S = 1
	ay = base.F64_reinterpret_i64(t)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = ay
	bS = S
ao:
	aY = base.I32_wrap_i64(bS)
	if aY != 72 {
		goto ap
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aZ = base.I32_trunc_sat_f64_u(is)
	ab = c + aZ
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(d8) < 2 {
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(d9) <= 1 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+ea)+8))
	if u == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(u) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = u
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ap
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gf
	if base.I32_wrap_i64(ap) != 0 {
		bZ = ap
		goto ar
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(aZ)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bY
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gg
	Fn2167(m, b+2432, b+800, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	bZ = gh
ar:
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	b0 = bZ
	c4 = iu
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	if O == 0 {
		goto at
	}
	o = base.I32_trunc_sat_f64_u(e)
au:
	if 2147483646 < uint32(o) {
		goto E
	}
	if base.F64_ne(e, base.F64_convert_i32_u(o)) != 0 {
		goto E
	}
	a1 = base.I32_trunc_sat_f64_u(c0)
	ac = c + a1
	ee = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ee) <= uint32(o) {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ef) <= uint32(o) {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+eg+o<<3)))
	if v == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(v) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = v
o:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b2
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gm
	if base.I32_wrap_i64(b2) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(a1)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gn
	Fn2167(m, b+2384, b+752, o)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
aw:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gq
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if a2 != 72 {
		goto ay
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	a3 = base.I32_trunc_sat_f64_u(iv)
	ad = c + a3
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ej) < 3 {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(ek) < 3 {
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	w = *(*int64)(unsafe.Add(a, uint32(c+el)+16))
	if w == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(w) {
		goto az
	}
	ar = 1
	az = base.F64_reinterpret_i64(w)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = az
G:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gH
	Fn2298(m, b+2528, b+656, b+640, b+624)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	eq = base.B2i32(p != 72)
	if p != 72 {
		goto aA
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	a4 = base.I32_trunc_sat_f64_u(iy)
	ae = c + a4
	er = *(*int32)(unsafe.Add(a, uint32(ae)))
	if er == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if es == 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+et)))
	if x == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(x) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = x
q:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ce
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gO
	if base.I32_wrap_i64(ce) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(a4)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cf
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gP
	Fn2167(m, b+4624, b+544, 0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gR
aC:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gT
H:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gV
	E = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	ex = base.B2i32(E != 72)
	if E != 72 {
		goto aD
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	a5 = base.I32_trunc_sat_f64_u(iz)
	af = c + a5
	ey = *(*int32)(unsafe.Add(a, uint32(af)))
	if ey == 0 {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ez == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+eA)))
	if y == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(y) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = y
s:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = as
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g1
	if base.I32_wrap_i64(as) != 0 {
		cn = as
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(a5)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cl
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g2
	Fn2167(m, b+4624, b+464, 0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cm
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g3
	cn = cm
aF:
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	T = cn
	U = iB
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = U
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	co = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if co != 1 {
		goto aH
	}
	if T != 1 {
		goto b
	}
	if base.F64_ne(c6, U) != 0 {
		goto b
	}
I:
	if p != 72 {
		goto aI
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	a8 = base.I32_trunc_sat_f64_u(iC)
	ag = c + a8
	eF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(eF) < 2 {
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(eG) <= 1 {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+eH)+8))
	if z == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(z) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = z
u:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cu
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hg
	if base.I32_wrap_i64(cu) != 0 {
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(a8)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hh
	Fn2167(m, b+2464, b+352, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
aK:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hj
J:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hl
	if E != 72 {
		goto aL
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	a9 = base.I32_trunc_sat_f64_u(iD)
	ah = c + a9
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(eL) < 2 {
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(eM) < 2 {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+eN)+8))
	if A == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(A) {
		goto aM
	}
	au = 1
	aA = base.F64_reinterpret_i64(A)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = aA
L:
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if cC != 1 {
		goto aN
	}
	if cB != 1 {
		goto b
	}
	if base.F64_ne(c8, c9) != 0 {
		goto b
	}
M:
	if p != 72 {
		goto aO
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	bc = base.I32_trunc_sat_f64_u(iG)
	ai = c + bc
	eS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(eS) < 3 {
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(eT) <= 2 {
		goto v
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	B = *(*int64)(unsafe.Add(a, uint32(c+eU)+16))
	if B == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(B) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = B
w:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hJ
	if base.I32_wrap_i64(cI) != 0 {
		goto aQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bc)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hK
	Fn2167(m, b+4624, b+160, 2)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hM
aQ:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hO
N:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hQ
	bd = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if bd != 72 {
		goto aR
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	be = base.I32_trunc_sat_f64_u(iH)
	aj = c + be
	eY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(eY) < 3 {
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(eZ) < 3 {
		goto h
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+e0)+16))
	if C == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(C) {
		goto aS
	}
	aw = 1
	aB = base.F64_reinterpret_i64(C)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = aB
P:
	db = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if cQ != 1 {
		goto aT
	}
	if cP != 1 {
		goto b
	}
	if base.F64_ne(db, dc) != 0 {
		goto b
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	if O == 0 {
		goto aU
	}
	q = base.I32_trunc_sat_f64_u(e)
aV:
	if 2147483646 < uint32(q) {
		goto R
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto R
	}
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	bi = base.I32_trunc_sat_f64_u(iK)
	ak = c + bi
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(e5) <= uint32(q) {
		goto aW
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(q) < uint32(e6) {
		goto aX
	}
aW:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cR
i:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cT
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h6
	if base.I32_wrap_i64(cT) != 0 {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bi)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = h7
	Fn2167(m, b+4624, b, q)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h9
aY:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ib
	f = b + 2464
	goto c
T:
	aD = b + 2560
	if bq == 0 {
		f = aD
		goto c
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fo
	dm = Fn3700(m, b+1408)
	a = m.M
	if dm == 0 {
		f = aD
		goto c
	}
	goto z
U:
	dr = Fn3716(m, aF, 72)
	a = m.M
	g = dr
	goto V
W:
	dx = Fn3716(m, aI, 72)
	a = m.M
	h = dx
	goto X
Y:
	dE = Fn3716(m, aM, 72)
	a = m.M
	i = dE
	goto Z
aa:
	dM = Fn3716(m, aP, 72)
	a = m.M
	j = dM
	goto ab
aZ:
	f = aS
	goto c
ad:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a0
	}
	aU = 0
a1:
	l = aU
	goto ae
a0:
	aU = -1
	goto a1
A:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fS
	Fn1769(m, b+2496, b+1040, b+1024)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	bI = fT
	goto ag
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(Z)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bH
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fN
	Fn2167(m, b+4624, b+1008, l)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	im = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	R = fO
	ax = im
	goto B
af:
	if r&4398046511104 == 0 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	il = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	am = fM
	c1 = il
a3:
	if base.I32_wrap_i64(am) != 0 {
		R = am
		ax = c1
		goto B
	}
	goto d
a2:
	am = int64(uint64(r)>>43) & 255
	c1 = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto a3
j:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bN
	goto k
ah:
	if aV&-129 != 67 {
		goto a4
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bK
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bK
	Fn1689(m, b+4624, b+960, b+944)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
a5:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	io = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	bQ = fY
	c2 = io
	goto ak
ai:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto k
a4:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bM
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bM
	Fn2481(m, b+4624, b+992, b+976)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto a5
al:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a6
	}
	aX = 0
a7:
	n = aX
	goto am
a6:
	aX = -1
	goto a7
C:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f8
	Fn1769(m, b+2448, b+912, b+896)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	bS = f9
	goto ao
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(Z)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bR
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f3
	Fn2167(m, b+4624, b+880, n)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	ir = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	S = f4
	ay = ir
	goto D
an:
	if t&4398046511104 == 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	iq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	ao = f2
	c3 = iq
a9:
	if base.I32_wrap_i64(ao) != 0 {
		S = ao
		ay = c3
		goto D
	}
	goto e
a8:
	ao = int64(uint64(t)>>43) & 255
	c3 = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto a9
l:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bX
	goto m
ap:
	if aY&-129 != 67 {
		goto ba
	}
	bT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bT
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bU
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	Fn1689(m, b+4624, b+832, b+816)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
bb:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	it = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	b0 = ge
	c4 = it
	goto as
aq:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto m
ba:
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bW
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bW
	Fn2481(m, b+4624, b+864, b+848)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto bb
at:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bc
	}
	a0 = 0
bd:
	o = a0
	goto au
bc:
	a0 = -1
	goto bd
n:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = b1
	goto o
E:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gl
	Fn1769(m, b+2400, b+784, b+768)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto ax
av:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto o
ay:
	if a2&-129 != 67 {
		goto be
	}
	b5 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b6
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b6
	Fn1689(m, b+4624, b+704, b+688)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gx
	goto G
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(a3)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b4
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gs
	Fn2167(m, b+4624, b+672, 2)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	ar = gt
	az = ix
	goto F
az:
	if w&4398046511104 == 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	iw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	aq = gr
	c5 = iw
bg:
	if base.I32_wrap_i64(aq) != 0 {
		ar = aq
		az = c5
		goto F
	}
	goto f
bf:
	aq = int64(uint64(w)>>43) & 255
	c5 = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto bg
be:
	b7 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b8
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b8
	Fn2481(m, b+4624, b+736, b+720)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gB
	goto G
p:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cd
	goto q
aA:
	if p&-129 != 67 {
		goto bh
	}
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b9
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gJ
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	Fn1689(m, b+2512, b+576, b+560)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto H
aB:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto q
bh:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cc
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cc
	Fn2481(m, b+4624, b+608, b+592)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gN
	goto H
r:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ck
	goto s
aD:
	if E&-129 != 67 {
		goto bi
	}
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ch
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	Fn1689(m, b+4624, b+496, b+480)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
bj:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	T = g0
	U = iA
	goto aG
aE:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto s
bi:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ci
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cj
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cj
	Fn2481(m, b+4624, b+528, b+512)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto bj
b:
	dd = base.F64_add(e, float64(1))
	de = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	bj = base.I32_trunc_sat_f64_u(de)
	bk = c + bj
	fa = *(*int32)(unsafe.Add(a, uint32(bk)))
	if base.F64_lt(dd, base.F64_convert_i32_u(fa)) != 0 {
		e = dd
		Z = bj
		c0 = de
		k = bk
		goto ac
	}
	goto aZ
aH:
	a6 = base.I32_wrap_i64(T)
	a7 = base.I32_wrap_i64(co)
	if a7&-129 != 67 {
		goto bk
	}
	if a6&-129 == 67 {
		goto bl
	}
bk:
	if a7 != a6 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(c6) == base.I32_trunc_sat_f64_u(U) {
		goto I
	}
	goto b
bl:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g7
	eE = Fn3807(m, b+448, b+432)
	a = m.M
	if eE == 0 {
		goto b
	}
	goto I
t:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ct
	goto u
aI:
	if p&-129 != 67 {
		goto bm
	}
	cp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cp
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cq
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cq
	Fn1689(m, b+4624, b+384, b+368)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hb
	goto J
aJ:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto u
bm:
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cs
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	Fn2481(m, b+4624, b+416, b+400)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hf
	goto J
aL:
	if E&-129 != 67 {
		goto bn
	}
	cx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cx
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cy
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cy
	Fn1689(m, b+4624, b+304, b+288)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hs
	goto L
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(a9)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hn
	Fn2167(m, b+4624, b+272, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	au = ho
	aA = iF
	goto K
aM:
	if A&4398046511104 == 0 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	at = hm
	c7 = iE
bp:
	if base.I32_wrap_i64(at) != 0 {
		au = at
		aA = c7
		goto K
	}
	goto g
bo:
	at = int64(uint64(A)>>43) & 255
	c7 = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto bp
bn:
	cz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cA
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	Fn2481(m, b+4624, b+336, b+320)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hw
	goto L
aN:
	ba = base.I32_wrap_i64(cB)
	bb = base.I32_wrap_i64(cC)
	if bb&-129 != 67 {
		goto bq
	}
	if ba&-129 == 67 {
		goto br
	}
bq:
	if bb != ba {
		goto b
	}
	if base.I32_trunc_sat_f64_u(c8) != base.I32_trunc_sat_f64_u(c9) {
		goto b
	}
	goto M
br:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hA
	eR = Fn3807(m, b+256, b+240)
	a = m.M
	if eR == 0 {
		goto b
	}
	goto M
v:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cH
	goto w
aO:
	if p&-129 != 67 {
		goto bs
	}
	cD = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cE
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cE
	Fn1689(m, b+4624, b+192, b+176)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hE
	goto N
aP:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto w
bs:
	cF = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cF
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cG
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cG
	Fn2481(m, b+4624, b+224, b+208)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hI
	goto N
aR:
	if bd&-129 != 67 {
		goto bt
	}
	cL = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cL
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cM
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	Fn1689(m, b+4624, b+112, b+96)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hX
	goto P
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(be)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hS
	Fn2167(m, b+4624, b+80, 2)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	aw = hT
	aB = iJ
	goto O
aS:
	if C&4398046511104 == 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	av = hR
	da = iI
bv:
	if base.I32_wrap_i64(av) != 0 {
		aw = av
		aB = da
		goto O
	}
	goto h
bu:
	av = int64(uint64(C)>>43) & 255
	da = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto bv
bt:
	cN = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cN
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cO
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cO
	Fn2481(m, b+4624, b+144, b+128)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h1
	goto P
aT:
	bf = base.I32_wrap_i64(cP)
	bg = base.I32_wrap_i64(cQ)
	if bg&-129 != 67 {
		goto bw
	}
	if bf&-129 == 67 {
		goto bx
	}
bw:
	if bg != bf {
		goto b
	}
	if base.I32_trunc_sat_f64_u(db) != base.I32_trunc_sat_f64_u(dc) {
		goto b
	}
	goto Q
bx:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h5
	e4 = Fn3807(m, b+64, b+48)
	a = m.M
	if e4 == 0 {
		goto b
	}
	goto Q
aU:
	if base.F64_gt(e, float64(0)) != 0 {
		goto by
	}
	bh = 0
bz:
	q = bh
	goto aV
by:
	bh = -1
	goto bz
R:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ig
	Fn1769(m, b+4624, b+32, b+16)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ii
	f = b + 2464
	goto c
aX:
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+e7+q<<3)))
	if D == 0 {
		cS = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = cS
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cS
		goto i
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = D
		goto i
	}
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto i
}
func Fn2410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b1, b, b2, b3, av, b4, b5, b6, c, aw, b7, b8, b9, ca, cb, cc int32
	var k, cd, ce, ax, J, cf, cg, ch, O, ay, l, az, P, ci, cj, ck int32
	var aA, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, aB, n int32
	var aC, Q, cy, cz, cA, aD, cB, cC, cD, aE, o, aF, R, cE, cF, cG int32
	var aG, cH, cI, cJ, cK, cL, p, cM, aH, aI, q, aJ, S, cN, cO, cP int32
	var aK, cQ, K, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var aL, r, aM, T, c4, c5, c6, aN, c7, c8, c9, aO, s, aP, U, da int32
	var db, dc, aQ, dd, de, df, aR, t, aS, V, dg, dh, di, aT, dj, dk int32
	var dl, dm, E, dn, aU, u, aV, W, do, dp, dq, aW, dr, ds, dt, du int32
	var dv, dw, dx, aX, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var aY, aZ, dK, a0, dL, dM, a1, dN, dO, dP, dQ, dR, dS, dT, e int32
	var i, a2, dU, dV, dW, dX, v, dY, dZ, d0, d1, d2, d3, a3, a4, d4 int64
	var d5, d6, d7, d8, a5, a6, d9, ea, eb, ec, a7, h, a8, ed, ee, a9 int64
	var ef, ba, eg, eh, ei, ej, ek, w, el, em, en, eo, ep, eq, er, es int64
	var et, eu, bb, bc, ev, ew, ex, ey, bd, be, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, eI, bf, bg, eJ, eK, eL, eM, bh, bi, eN, eO, eP, eQ int64
	var eR, eS, bj, bk, eT, bl, eU, eV, eW, eX, eY, x, eZ, X, bm, e0 int64
	var e1, Y, e2, e3, e4, e5, e6, e7, e8, e9, y, fa, Z, bn, fb, fc int64
	var aa, fd, fe, ff, fg, fh, fi, fj, fk, bo, fl, fm, bp, fn, fo, fp int64
	var fq, bq, L, z, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, br, bs int64
	var fB, fC, fD, fE, bt, bu, fF, fG, fH, fI, bv, bw, fJ, fK, fL, fM int64
	var bx, by, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bz, bA int64
	var fZ, bB, f0, f1, f2, f3, f4, f5, f6, A, f7, ab, bC, f8, f9, ac int64
	var ga, gb, gc, gd, ge, gf, gg, gh, B, gi, ad, bD, gj, gk, ae, gl int64
	var gm, gn, gp, gq, gr, gs, gt, bE, C, gu, af, bF, gv, gw, ag, gx int64
	var gy, gz, gA, gB, gC, ah, gD, gE, gF, gG, gH, gI, ai, gJ, gK, gL int64
	var gM, gN, gO, gP, bG, gQ, gR, gS, gT, D, gU, aj, bH, gV, gW, ak int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, bI, hg, hh, hi, hj, hk, hl, hm, hn, f, ho, hp, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, bJ, hF int64
	var hG, hH, hI, hJ, hK, F, hL, hM, hN, hO, hP, hQ, bK, bL, hR, hS int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, bM int64
	var h8, h9, ia, ib, ic, bN, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, al, ip, bO, j, iq, d, bP, ir, is, it, iu, bQ float64
	var iv, am, iw, ix, bR, iy, an, ao, g, iz, iA, iB, iC, iD, bS, iE float64
	var ap, G, iF, iG, bT, iH, aq, H, iI, iJ, bU, iK, ar, I, iL, iM float64
	var bV, iN, as, iO, bW, iP, iQ, iR, at, bX, bY, iS, N, iT, iU, bZ float64
	var b0, iV, iW, au, iX, iY, iZ float64
	_, _, _, _, _ = cd, cf, cM, cR, dH
	b1 = m.G0
	b = b1 - 3984
	m.G0 = b
	if 33030144 <= uint32(b+1920) {
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b2-(b+1920)) < 131073 {
		goto D
	}
	Fn1437(m, b+1920)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
D:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = i
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if a2 != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	il = *(*float64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(av+base.I32_trunc_sat_f64_u(il))))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(b4)
	c = av
ax:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dX
	v = a2
g:
	im = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = c + base.I32_trunc_sat_f64_u(im)
	in = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1912))
ay:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dZ != 1 {
		goto E
	}
	if dY != 1 {
		goto E
	}
	io = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(io, in) != 0 {
		goto F
	}
	e = b + 1904
c:
	ij = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ik
	m.G0 = b + 3984
	return
a:
	return
aw:
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dV
	Fn2475(m, b+1888, b+1680)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[3]))
	c = b6
	goto ax
G:
	e = b + 1840
	goto c
az:
	iq = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ax = base.I32_wrap_i64(v)
	J = ax & -129
	cf = base.B2i32(J == 67)
	ba = ef
	d = bO
	bP = iq
aA:
	if ba != 1 {
		goto H
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if eg != 1 {
		goto H
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.F64_lt(bP, ir) != 0 {
		goto I
	}
J:
	g = d
aB:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fl != 1 {
		goto K
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if fm != 1 {
		goto K
	}
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	iz = *(*float64)(unsafe.Add(a, uint32(l2)))
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.F64_lt(iz, iA) != 0 {
		L = bp
		goto L
	}
	f = bp
r:
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hp
	iP = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = c + base.I32_trunc_sat_f64_u(iP)
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
aC:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if hr != 1 {
		goto M
	}
	if hq != 1 {
		goto M
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_lt(iR, iQ) != 0 {
		goto N
	}
h:
	N = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	F = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	dH = base.B2i32(F != 1)
	if F != 1 {
		goto aD
	}
	if base.F64_eq(N, float64(46)) != 0 {
		goto O
	}
aE:
	if base.F64_eq(N, float64(46)) != 0 {
		goto P
	}
	e = b + 1840
	goto c
F:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v&4294967295 != 195 {
		goto i
	}
	if a3 != 1 {
		goto i
	}
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(al, float64(0)) == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.F64_lt(al, base.F64_convert_i32_s(b9)) == 0 {
		goto i
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(al))+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(ca)
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a4
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d4
Q:
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a7
	ip = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = base.F64_add(ip, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = bO
	j = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	h = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if h != a7 {
		goto aF
	}
	if base.F64_eq(j, float64(46)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(33)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(63)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(12290)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(65281)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(65311)) != 0 {
		goto b
	}
	if base.F64_ne(j, float64(10)) != 0 {
		goto s
	}
b:
	goto az
E:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d3
	b7 = Fn3820(m, b+1664, b+1648)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == -1 {
		goto F
	}
	e = b + 1904
	goto c
i:
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d8
	Fn2472(m, b+3968, b+1632, b+1616)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a5
	if base.I32_wrap_i64(a3) == 1 {
		goto Q
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ea
	Fn1533(m, b+3968, b+1600)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ec
	goto Q
s:
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a8
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ee
	a9 = 4665751753944203264
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a8
	ce = Fn3824(m, b+1584, b+1568)
	a = m.M
	if ce == 0 {
		goto ay
	}
	goto b
aF:
	k = base.I32_trunc_sat_f64_u(j)
	cd = base.B2i32(base.I32_wrap_i64(h) != 1)
	if base.I32_wrap_i64(h) != 1 {
		goto aG
	}
	if k == 46 {
		goto b
	}
aG:
	if base.I32_wrap_i64(h) != 1 {
		goto aH
	}
	if k == 33 {
		goto b
	}
aH:
	if base.I32_wrap_i64(h) != 1 {
		goto aI
	}
	if k == 63 {
		goto b
	}
aI:
	if base.I32_wrap_i64(h) != 1 {
		goto aJ
	}
	if k == 12290 {
		goto b
	}
aJ:
	if base.I32_wrap_i64(h) != 1 {
		goto aK
	}
	if k == 65281 {
		goto b
	}
aK:
	if base.I32_wrap_i64(h) != 1 {
		goto aL
	}
	if k == 65311 {
		goto b
	}
aL:
	if base.I32_wrap_i64(h) != 1 {
		goto s
	}
	if k == 10 {
		goto b
	}
	goto s
I:
	if ax != 72 {
		goto aM
	}
	O = base.F64_gt(d, float64(-1))
	if O == 0 {
		goto R
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto R
	}
	l = base.I32_trunc_sat_f64_u(d)
aN:
	if 2147483646 < uint32(l) {
		goto S
	}
	if base.F64_ne(d, base.F64_convert_i32_u(l)) != 0 {
		goto S
	}
	is = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = base.I32_trunc_sat_f64_u(is)
	P = c + az
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ci) <= uint32(l) {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cj) <= uint32(l) {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)+4))
	w = *(*int64)(unsafe.Add(a, uint32(c+ck+l<<3)))
	if w == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(w) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = w
u:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bk
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eT
	if base.I32_wrap_i64(bk) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(az)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bl
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eU
	Fn2167(m, b+1856, b+1232, l)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
aP:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eW
aQ:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eY
	cx = Fn3806(m, b+1216, 494680, 1)
	a = m.M
	if cx != 0 {
		goto e
	}
	if O == 0 {
		goto T
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto T
	}
	n = base.I32_trunc_sat_f64_u(d)
aR:
	if 2147483646 < uint32(n) {
		goto U
	}
	if base.F64_ne(d, base.F64_convert_i32_u(n)) != 0 {
		goto U
	}
	it = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = base.I32_trunc_sat_f64_u(it)
	Q = c + aC
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cy) <= uint32(n) {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cz) <= uint32(n) {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+cA+n<<3)))
	if x == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(x) {
		goto aS
	}
	Y = 1
	am = base.F64_reinterpret_i64(x)
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = am
aT:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e9
	cD = Fn3806(m, b+1152, 372904, 1)
	a = m.M
	if cD != 0 {
		goto e
	}
	if O == 0 {
		goto W
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto W
	}
	o = base.I32_trunc_sat_f64_u(d)
aU:
	if 2147483646 < uint32(o) {
		goto X
	}
	if base.F64_ne(d, base.F64_convert_i32_u(o)) != 0 {
		goto X
	}
	iw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = base.I32_trunc_sat_f64_u(iw)
	R = c + aF
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cE) <= uint32(o) {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cF) <= uint32(o) {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+cG+o<<3)))
	if y == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(y) {
		goto aV
	}
	aa = 1
	an = base.F64_reinterpret_i64(y)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = an
v:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fk
	cJ = Fn3806(m, b+1088, 494688, 1)
	a = m.M
	if cJ == 0 {
		goto J
	}
e:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bo
	ao = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = ao
	ba = bo
	d = ao
	bP = ao
	goto aA
H:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ek
	cg = Fn3820(m, b+1552, b+1536)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != -1 {
		goto J
	}
	goto I
t:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = bj
	goto u
aM:
	if J == 67 {
		goto aW
	}
	er = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eu
	Fn2481(m, b+3968, b+1520, b+1504)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bb
	cn = Fn3806(m, b+1488, 494680, 1)
	a = m.M
	if cn != 0 {
		goto e
	}
	if J == 67 {
		goto Z
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ey
	Fn2481(m, b+3968, b+1472, b+1456)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bd
	cp = Fn3806(m, b+1440, 372904, 1)
	a = m.M
	if cp != 0 {
		goto e
	}
	if J == 67 {
		goto aa
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eC
	Fn2481(m, b+3968, b+1424, b+1408)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eE
	goto v
R:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aX
	}
	ay = 0
aY:
	l = ay
	goto aN
aX:
	ay = -1
	goto aY
S:
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eo
	Fn2481(m, b+3968, b+1264, b+1248)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eq
	goto aQ
aO:
	if w&4398046511104 != 0 {
		aA = b + 3968
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto u
aa:
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eQ
	Fn1689(m, b+3968, b+1296, b+1280)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eS
	goto v
Z:
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eM
	Fn1689(m, b+3968, b+1344, b+1328)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bh
	cu = Fn3806(m, b+1312, 372904, 1)
	a = m.M
	if cu != 0 {
		goto e
	}
	goto aa
aW:
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eI
	Fn1689(m, b+3968, b+1392, b+1376)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bf
	cs = Fn3806(m, b+1360, 494680, 1)
	a = m.M
	if cs != 0 {
		goto e
	}
	goto Z
T:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aZ
	}
	aB = 0
a0:
	n = aB
	goto aR
aZ:
	aB = -1
	goto a0
U:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e5
	Fn2481(m, b+3968, b+1200, b+1184)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e7
	goto aT
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(aC)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bm
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e0
	Fn2167(m, b+3968, b+1168, n)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iv = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	Y = e1
	am = iv
	goto V
aS:
	if x&4398046511104 == 0 {
		goto a1
	}
	aD = b + 3968
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iu = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	X = eZ
	bQ = iu
a2:
	if base.I32_wrap_i64(X) != 0 {
		Y = X
		am = bQ
		goto V
	}
	goto j
a1:
	X = int64(uint64(x)>>43) & 255
	bQ = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto a2
W:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a3
	}
	aE = 0
a4:
	o = aE
	goto aU
a3:
	aE = -1
	goto a4
X:
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fg
	Fn2481(m, b+3968, b+1136, b+1120)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fi
	goto v
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(aF)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bn
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fb
	Fn2167(m, b+3968, b+1104, o)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iy = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	aa = fc
	an = iy
	goto Y
aV:
	if y&4398046511104 == 0 {
		goto a5
	}
	aG = b + 3968
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	Z = fa
	bR = ix
a6:
	if base.I32_wrap_i64(Z) != 0 {
		aa = Z
		an = bR
		goto Y
	}
	goto k
a5:
	Z = int64(uint64(y)>>43) & 255
	bR = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto a6
L:
	p = base.I32_wrap_i64(L)
	cM = base.B2i32(p != 72)
	if p != 72 {
		goto a7
	}
	aH = base.F64_gt(g, float64(-1))
	if aH == 0 {
		goto ab
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	q = base.I32_trunc_sat_f64_u(g)
a8:
	if 2147483646 < uint32(q) {
		goto ac
	}
	if base.F64_ne(g, base.F64_convert_i32_u(q)) != 0 {
		goto ac
	}
	iB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = base.I32_trunc_sat_f64_u(iB)
	S = c + aJ
	cN = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(cN) <= uint32(q) {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cO) <= uint32(q) {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+cP+q<<3)))
	if z == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(z) {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = z
x:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bA
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fZ
	if base.I32_wrap_i64(bA) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(aJ)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bB
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f0
	Fn2167(m, b+3968, b+752, q)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f2
ba:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f4
bb:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f6
	c3 = Fn3806(m, b+736, 494696, 1)
	a = m.M
	if c3 != 0 {
		goto d
	}
	if aH == 0 {
		goto ad
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	r = base.I32_trunc_sat_f64_u(g)
bc:
	if 2147483646 < uint32(r) {
		goto ae
	}
	if base.F64_ne(g, base.F64_convert_i32_u(r)) != 0 {
		goto ae
	}
	iC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = base.I32_trunc_sat_f64_u(iC)
	T = c + aM
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(c4) <= uint32(r) {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(c5) <= uint32(r) {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+c6+r<<3)))
	if A == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(A) {
		goto bd
	}
	ac = 1
	ap = base.F64_reinterpret_i64(A)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = ap
be:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gh
	c9 = Fn3806(m, b+672, 494704, 1)
	a = m.M
	if c9 != 0 {
		goto d
	}
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	s = base.I32_trunc_sat_f64_u(G)
bf:
	if 2147483646 < uint32(s) {
		goto ah
	}
	if base.F64_ne(G, base.F64_convert_i32_u(s)) != 0 {
		goto ah
	}
	iF = *(*float64)(unsafe.Add(a, uint32(l1)))
	aP = base.I32_trunc_sat_f64_u(iF)
	U = c + aP
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(da) <= uint32(s) {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(db) <= uint32(s) {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	B = *(*int64)(unsafe.Add(a, uint32(c+dc+s<<3)))
	if B == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(B) {
		goto bg
	}
	ae = 1
	aq = base.F64_reinterpret_i64(B)
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = aq
y:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gt
	df = Fn3806(m, b+608, 5032, 1)
	a = m.M
	if df != 0 {
		goto d
	}
	if p != 72 {
		goto bh
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE != 1 {
		ai = bE
		goto z
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	t = base.I32_trunc_sat_f64_u(H)
bi:
	if 2147483646 < uint32(t) {
		goto ak
	}
	if base.F64_ne(H, base.F64_convert_i32_u(t)) != 0 {
		goto ak
	}
	iI = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = base.I32_trunc_sat_f64_u(iI)
	V = c + aS
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(dg) <= uint32(t) {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(dh) <= uint32(t) {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(V)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+di+t<<3)))
	if C == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(C) {
		goto bj
	}
	ag = 1
	ar = base.F64_reinterpret_i64(C)
al:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = ar
	E = 1
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = 4692242699909070848
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	bG = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bG
	if gP&4294967167 != bG {
		goto bk
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gT
	dn = Fn3807(m, b+480, b+464)
	a = m.M
	if dn != 0 {
		goto d
	}
bk:
	if p != 72 {
		goto bl
	}
	if E == 0 {
		goto am
	}
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto an
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto an
	}
	u = base.I32_trunc_sat_f64_u(I)
bm:
	if 2147483646 < uint32(u) {
		goto ao
	}
	if base.F64_ne(I, base.F64_convert_i32_u(u)) != 0 {
		goto ao
	}
	iL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aV = base.I32_trunc_sat_f64_u(iL)
	W = c + aV
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(do) <= uint32(u) {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dp) <= uint32(u) {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+dq+u<<3)))
	if D == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(D) {
		goto bn
	}
	ak = 1
	as = base.F64_reinterpret_i64(D)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = as
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = 4692242837348024320
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	bI = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bI
	if hf&4294967167 != bI {
		f = L
		goto r
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hj
	dv = Fn3807(m, b+336, b+320)
	a = m.M
	if dv == 0 {
		f = L
		goto r
	}
d:
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dw == 1 {
		goto bo
	}
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hl
	Fn1533(m, b+3968, b+304)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(l2))) = hn
bo:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	iO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = base.F64_add(iO, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = bW
	g = bW
	goto aB
K:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fq
	cK = Fn3820(m, b+1072, b+1056)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if cK != -1 {
		f = bq
		goto r
	}
	L = bq
	goto L
w:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = bz
	goto x
a7:
	K = p & -129
	cR = base.B2i32(K == 67)
	if K == 67 {
		goto bp
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fA
	Fn2481(m, b+3968, b+1040, b+1024)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = br
	cT = Fn3806(m, b+1008, 494696, 1)
	a = m.M
	if cT != 0 {
		goto d
	}
	if K == 67 {
		goto aq
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fE
	Fn2481(m, b+3968, b+992, b+976)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bt
	cV = Fn3806(m, b+960, 494704, 1)
	a = m.M
	if cV != 0 {
		goto d
	}
	if K != 67 {
		goto bq
	}
br:
	fT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fW
	Fn1689(m, b+3968, b+816, b+800)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fY
	goto y
ab:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bs
	}
	aI = 0
bt:
	q = aI
	goto a8
bs:
	aI = -1
	goto bt
ac:
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fu
	Fn2481(m, b+3968, b+784, b+768)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fw
	goto bb
a9:
	if z&4398046511104 != 0 {
		aK = b + 3968
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto x
bq:
	fN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fQ
	Fn2481(m, b+3968, b+944, b+928)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fS
	goto y
aq:
	fJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fM
	Fn1689(m, b+3968, b+864, b+848)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bx
	cZ = Fn3806(m, b+832, 494704, 1)
	a = m.M
	if cZ == 0 {
		goto br
	}
	goto d
bp:
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fI
	Fn1689(m, b+3968, b+912, b+896)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bv
	cX = Fn3806(m, b+880, 494696, 1)
	a = m.M
	if cX != 0 {
		goto d
	}
	goto aq
ad:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bu
	}
	aL = 0
bv:
	r = aL
	goto bc
bu:
	aL = -1
	goto bv
ae:
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gd
	Fn2481(m, b+3968, b+720, b+704)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gf
	goto be
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(aM)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f8
	Fn2167(m, b+3968, b+688, r)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	ac = f9
	ap = iE
	goto af
bd:
	if A&4398046511104 == 0 {
		goto bw
	}
	aN = b + 3968
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iD = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	ab = f7
	bS = iD
bx:
	if base.I32_wrap_i64(ab) != 0 {
		ac = ab
		ap = bS
		goto af
	}
	goto l
bw:
	ab = int64(uint64(A)>>43) & 255
	bS = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto bx
ag:
	if base.F64_gt(G, float64(0)) != 0 {
		goto by
	}
	aO = 0
bz:
	s = aO
	goto bf
by:
	aO = -1
	goto bz
ah:
	gl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	Fn2481(m, b+3968, b+656, b+640)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gr
	goto y
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(aP)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gj
	Fn2167(m, b+3968, b+624, s)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iH = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	ae = gk
	aq = iH
	goto ai
bg:
	if B&4398046511104 == 0 {
		goto bA
	}
	aQ = b + 3968
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iG = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	ad = gi
	bT = iG
bB:
	if base.I32_wrap_i64(ad) != 0 {
		ae = ad
		aq = bT
		goto ai
	}
	goto m
bA:
	ad = int64(uint64(B)>>43) & 255
	bT = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto bB
z:
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gM
	Fn2481(m, b+3968, b+560, b+544)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gO
	E = base.B2i32(ai == 1)
	goto A
bh:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&-129 != 67 {
		ai = ah
		goto z
	}
	if ah != 1 {
		ai = ah
		goto z
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gG
	Fn1689(m, b+3968, b+592, b+576)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gI
	E = 1
	goto A
aj:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bC
	}
	aR = 0
bD:
	t = aR
	goto bi
bC:
	aR = -1
	goto bD
ak:
	gx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gA
	Fn2481(m, b+3968, b+528, b+512)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gC
	E = 1
	goto A
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(aS)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gv
	Fn2167(m, b+3968, b+496, t)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	ag = gw
	ar = iK
	goto al
bj:
	if C&4398046511104 == 0 {
		goto bE
	}
	aT = b + 3968
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	af = gu
	bU = iJ
bF:
	if base.I32_wrap_i64(af) != 0 {
		ag = af
		ar = bU
		goto al
	}
	goto n
bE:
	af = int64(uint64(C)>>43) & 255
	bU = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto bF
am:
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hc
	Fn2481(m, b+3968, b+416, b+400)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = he
	goto B
bl:
	if base.B2i32(p&-129 == 67)&E != 1 {
		goto am
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g6
	Fn1689(m, b+3968, b+448, b+432)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g8
	goto B
an:
	if base.F64_gt(I, float64(0)) != 0 {
		goto bG
	}
	aU = 0
bH:
	u = aU
	goto bm
bG:
	aU = -1
	goto bH
ao:
	gX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g0
	Fn2481(m, b+3968, b+384, b+368)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g2
	goto B
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(aV)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gV
	Fn2167(m, b+3968, b+352, u)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	ak = gW
	as = iN
	goto ap
bn:
	if D&4398046511104 == 0 {
		goto bI
	}
	aW = b + 3968
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	iM = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	aj = gU
	bV = iM
bJ:
	if base.I32_wrap_i64(aj) != 0 {
		ak = aj
		as = bV
		goto ap
	}
	goto o
bI:
	aj = int64(uint64(D)>>43) & 255
	bV = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto bJ
N:
	if f != 195 {
		goto p
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if hw != 1 {
		goto p
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_ge(at, float64(0)) == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if base.F64_lt(at, base.F64_convert_i32_s(dA)) == 0 {
		goto p
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(at))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dB)
bK:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hE
	Fn2388(m, b+3968, b+224)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if 1 < uint64(bJ+-1) {
		goto bL
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto h
	}
bM:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if dF == 1 {
		goto bN
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hI
	Fn1533(m, b+3968, b+192)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hK
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 1
	iS = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_add(iS, float64(1))
	goto aC
M:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hv
	dy = Fn3820(m, b+288, b+272)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != -1 {
		goto h
	}
	goto N
p:
	hx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hA
	Fn2472(m, b+3968, b+256, b+240)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hC
	goto bK
bL:
	if bJ == 0 {
		goto h
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hG
	dE = Fn3700(m, b+208)
	a = m.M
	if dE == 0 {
		goto h
	}
	goto bM
P:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if hV != 1 {
		goto ar
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if hW != 1 {
		goto ar
	}
	iV = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.F64_lt(iV, iW) != 0 {
		goto as
	}
	e = b + 1840
	goto c
C:
	a0 = b + 1840
	if base.I32_wrap_i64(F) != 1 {
		e = a0
		goto c
	}
	if base.I32_trunc_sat_f64_u(N) != 46 {
		e = a0
		goto c
	}
	goto P
O:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if hL != 1 {
		goto at
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if hM != 1 {
		goto at
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	iU = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.F64_lt(iT, iU) != 0 {
		goto au
	}
f:
	if F != 1 {
		goto C
	}
	goto aE
aD:
	if base.I32_wrap_i64(F) != 1 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(N) != 46 {
		goto C
	}
	goto O
au:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if bL != 1 {
		goto bO
	}
	if bK != 1 {
		goto f
	}
	if base.F64_eq(b0, bZ) != 0 {
		v = f
		goto g
	}
	goto f
at:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hQ
	dI = Fn3820(m, b+176, b+160)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != -1 {
		goto f
	}
	goto au
bO:
	aY = base.I32_wrap_i64(bK)
	aZ = base.I32_wrap_i64(bL)
	if aZ&-129 != 67 {
		goto bP
	}
	if aY&-129 == 67 {
		goto bQ
	}
bP:
	if aZ != aY {
		goto f
	}
	if base.I32_trunc_sat_f64_u(b0) == base.I32_trunc_sat_f64_u(bZ) {
		v = f
		goto g
	}
	goto f
bQ:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hU
	dK = Fn3807(m, b+144, b+128)
	a = m.M
	if dK != 0 {
		v = f
		goto g
	}
	goto f
as:
	if f != 195 {
		goto q
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if h1 != 1 {
		goto q
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_ge(au, float64(0)) == 0 {
		goto q
	}
	iX = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = c + base.I32_trunc_sat_f64_u(iX)
	dN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if base.F64_lt(au, base.F64_convert_i32_s(dN)) == 0 {
		goto q
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(au))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dO)
bR:
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = 4636526185122103296
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bM
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if h8 != bM {
		goto bS
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.F64_ge(iY, float64(97)) != 0 {
		goto av
	}
	e = b + 1840
	goto c
ar:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h0
	dL = Fn3820(m, b+112, b+96)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == -1 {
		goto as
	}
	e = b + 1840
	goto c
q:
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	Fn2472(m, b+3968, b+80, b+64)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = h7
	goto bR
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = 4638285403726544896
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bN
	id = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if id != bN {
		goto bT
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.F64_le(iZ, float64(122)) != 0 {
		v = f
		goto g
	}
	e = b + 1840
	goto c
bS:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ic
	dQ = Fn3820(m, b+48, b+32)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if uint32(dQ) <= 1 {
		goto av
	}
	e = b + 1840
	goto c
bT:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ii
	dS = Fn3820(m, b+16, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS < 1 {
		v = f
		goto g
	}
	goto G
	goto G
}
