package p139

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p138"
	"unsafe"
)

func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bR, b, bS, bT, bU, bV, bW, bX, bY, V, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, W, e, o, X, b7, b8, b9, Y, ca, cb, cc, cd, ce, cf int32
	var Z, y, d, aa, cg, ch, ci, z, cj, ck, cl, ab, ac, cm, cn, ad int32
	var f, co, ae, cp, cq, cr, cs, g, r, h, ct, af, ag, A, cu, cv int32
	var cw, cx, cy, cz, cA, cB, ah, B, cC, cD, cE, cF, cG, cH, ai, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, s, cU, aj, cV, ak int32
	var C, cW, cX, cY, al, cZ, c0, c1, c2, am, D, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv int32
	var c, an, dw, dx, dy, dz, dA, dB, t, dC, dD, dE, dF, dG, u, dH int64
	var dI, dJ, dK, ao, E, ap, dL, dM, dN, dO, aq, ar, as, at, au, dP int64
	var dQ, dR, dS, dT, dU, dV, av, p, aw, ax, dW, dX, dY, dZ, ay, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, az, aA, v, d9, ea, aB, eb, ec int64
	var ed, aC, aD, ee, ef, eg, eh, ei, ej, aE, aF, ek, aG, el, em, en int64
	var eo, i, ep, eq, j, aH, aI, er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, aK, aL, eT, aM, eU, eV, eW, eX, F, G, aN, eY int64
	var eZ, aO, aP, H, aQ, w, k, I, aR, aS, e0, e1, e2, e3, aT, aU int64
	var e4, e5, e6, e7, e8, e9, aV, aW, fa, fb, fc, fd, aX, aY, fe, aZ int64
	var ff, fg, fh, fi, fj, J, a0, a1, l, a2, a3, fk, fl, fm, fn, a4 int64
	var a5, fo, fp, fq, fr, a6, a7, fs, a8, ft, fu, fv, fw, fx, a9, fy int64
	var fz, fA, fB, ba, fC, fD, bb, bc, fE, fF, bd, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, be, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, bf, K, ga, bg, gb, gc int64
	var bh, bi, L, bj, gd, ge, q, n, gf, N, bk, gg, bl, bm, bn, gh int64
	var gi, bo, bp, gj, gk, gl, bq, br, bs, gm, O, P, gn, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, bt, bu, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, bv, bw, bx, by, gM, gN, gO, gP, gQ, gR int64
	var gS, gT, bz, bA, bB, bC, gU, gV, gW, gX, gY, gZ, g0, g1, bD, bE int64
	var bF, bG, g2, g3, g4, g5 int64
	var g6, Q, g7, R, bH, S, bI, bJ, g8, g9, ha, bK, hb, x, hc, hd float64
	var bL, bM, he, hf, hg, hh, hi, hj, T, hk, hl, hm, bN, hn, ho, hp float64
	var bO, hq, bP, hr, U, bQ float64
	_, _ = bZ, ca
	bR = m.G0
	b = bR - 4224
	m.G0 = b
	if 33030144 <= uint32(b+2160) {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bS-(b+2160)) < 131073 {
		goto r
	}
	Fn8678(m, b+2160)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
r:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if an == c {
		goto s
	}
	if an != 7 {
		goto L
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(g6) == 0 {
		goto s
	}
L:
	dw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dx
	Fn10157(m, b+2128, b+1456, 473040, 4285968)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dB
	Fn10157(m, b+4208, b+1440, 473064, 4286040)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	dC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dD
	Fn10157(m, b+4208, b+1424, 473088, 4286112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	dF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dG
	Fn10157(m, b+4208, b+1408, 473112, 4286184)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	R = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	dH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dI
	Fn10157(m, b+2096, b+1392, 222304, 4286256)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dK
	V = base.I32_trunc_sat_f64_u(Q)
	if V != 0 {
		goto M
	}
	bH = float64(0)
N:
	bZ = base.B2i32(t == 0)
	if t == 0 {
		goto O
	}
	S = Q
P:
	if V != 0 {
		goto Q
	}
	ao = 2
R:
	if t == 0 {
		goto S
	}
	E = t
T:
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ap+-1) {
		goto U
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l5)))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto e
	}
t:
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = av
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = p
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = p
	ax = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	Fn8869(m, b+2000, b+1264, b+1248, b+1232)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dX
	Fn1014(m, b+4208, l1, b+1216)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = S
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dZ
	W = 2
	Fn9120(m, b+2048, W)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	o = e + base.I32_trunc_sat_f64_u(g9)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(dE)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = g7
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = S
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if X != 0 {
		goto V
	}
	b7 = Fn10115(m, 473800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(b7)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d2
	Fn9394(m, b+4208, b+1200, 2290776, b+1184)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
W:
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d8
	Fn1015(m, b+1984, l1, b+1168, b+1152, b+1136)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if az == 0 {
		goto u
	}
	if az != 7 {
		goto X
	}
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(ha) == 0 {
		goto u
	}
X:
	Y = base.I32_trunc_sat_f64_u(R)
	if Y != 0 {
		goto Y
	}
	bK = float64(0)
Z:
	if Y != 0 {
		goto aa
	}
	aA = 2
ab:
	ca = base.B2i32(u == 0)
	if u == 0 {
		goto ac
	}
	v = u
ad:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ea
	Fn10157(m, b+4208, b+1120, 147544, 4296264)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aB
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ed
	hb = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	Fn10157(m, b+4208, b+1104, 437744, 4296336)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aC
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ef
	Fn10157(m, b+1936, b+1088, 473744, 4296408)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ej
	Fn1016(m, b+4208, b+1072)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aF
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ek
	aG = aF & 4294967295
	if aG == 72 {
		goto ae
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = em
	Fn9115(m, b+2064, b+1056)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eo
	Fn10116(m, b+1040)
	a = m.M
ae:
	if u == 0 {
		goto af
	}
	x = R
ag:
	hc = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	Z = base.I32_trunc_sat_f64_u(hc)
	y = e + Z
	d = 0
b:
	if aG != 72 {
		goto ah
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if aa <= d {
		goto f
	}
	if uint32(aa) <= uint32(d) {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(cg) <= uint32(d) {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+ch+d<<3)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
h:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aL
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eT
	if base.I32_wrap_i64(aL) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(Z)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aM
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eU
	Fn9424(m, b+4208, b+912, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eW
aj:
	g = d + 1
	r = b + 2032
i:
	eX = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eX
	F = *(*int64)(unsafe.Add(a, uint32(r)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = F
	T = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = T
	h = base.I32_wrap_i64(F)
	if uint32(h+-80) < 12 {
		I = G
		goto v
	}
	aN = 0
	if h == 72 {
		w = aN
		goto w
	}
	if h == 195 {
		w = aN
		goto w
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eZ
	Fn9115(m, b+4208, b+896)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aO
	Fn10116(m, b+880)
	a = m.M
	hk = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	af = base.I32_trunc_sat_f64_u(hk)
	H = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	aQ = H & 4294967295
	if aQ != 0 {
		goto x
	}
	if af != 0 {
		goto x
	}
	w = H
w:
	if h != 72 {
		I = w
		goto v
	}
	ag = base.I32_trunc_sat_f64_u(T)
	A = e + ag
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	if cu == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cv == 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+cw)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
k:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aY
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fe
	if base.I32_wrap_i64(aY) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(ag)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ff
	Fn9424(m, b+4208, b+864, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fh
al:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fj
	J = w
y:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a0
	if h != 72 {
		goto am
	}
	ah = base.I32_trunc_sat_f64_u(T)
	B = e + ah
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(cC) < 2 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(cD) <= 1 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+cE)+8))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a7
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fs
	if base.I32_wrap_i64(a7) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(ah)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ft
	Fn9424(m, b+1856, b+688, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
ao:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fv
z:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fx
	ai = 0
	a9 = J
ap:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fz
	if a9 != 0 {
		goto aq
	}
	if ai == 0 {
		goto ar
	}
aq:
	Fn10117(m)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fB
	Fn9116(m, b+4208, b+672)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
ar:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if ba == 0 {
		goto A
	}
	if ba != 7 {
		goto as
	}
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(hl) == 0 {
		goto A
	}
as:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fD
	Fn10157(m, b+4208, b+656, 471728, 4298208)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bb
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fF
	Fn10157(m, b+4208, b+640, 471712, 4298280)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bd
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fG
	cL = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	switch cL + -11 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fQ
	Fn10157(m, b+4208, b+592, 293344, 4298352)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fS
B:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 0
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = be
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if fT != be {
		goto av
	}
	hm = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.F64_gt(hm, float64(0)) != 0 {
		goto C
	}
c:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gB
	Fn1012(m, b+1808, l1, b+320, b+304, b+288)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gD
	c7 = Fn10129(m, b+272, 282008, 4)
	a = m.M
	if c7 == 0 {
		goto aw
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if c8 == 0 {
		goto ax
	}
	bt = 4688588473014157312
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bu
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	Fn9166(m, b+4208, b+256, 471824, b+240, 4298568, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 == 0 {
		gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gG
		gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gH
		d = g
		goto b
	}
a:
	return
s:
	Fn10017(m, 42, 96968)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bH = Q
	goto N
O:
	S = bH
	goto P
Q:
	ao = 0
	goto R
S:
	E = ao
	goto T
e:
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dO
	Fn10157(m, b+2080, b+1360, 268120, 4286328)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	Fn10157(m, b+4208, b+1344, 433736, 4286400)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = g8
	as = 4681368117593505792
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = au
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dR
	Fn9870(m, b+2032, b+1328, b+1312, b+1296)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dT
	Fn10157(m, b+2016, b+1280, 368, 4286472)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dV
	goto t
U:
	if ap == 0 {
		goto e
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dM
	b0 = Fn10003(m, b+1376)
	a = m.M
	if b0 != 0 {
		goto t
	}
	goto e
V:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(X)
	goto W
u:
	Fn10017(m, 42, 96968)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bK = R
	goto Z
aa:
	aA = 0
	goto ab
ac:
	v = aA
	goto ad
af:
	x = bK
	goto ag
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 42, 96824)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn10017(m, 42, 96824)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aK
	goto h
f:
	et = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if et != 0 {
		goto aC
	}
	he = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.I32_trunc_sat_f64_u(he) == 0 {
		goto aD
	}
aC:
	Fn10117(m)
	a = m.M
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ev
	Fn9116(m, b+4208, b+992)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
aD:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eD
	ad = 6
	Fn9120(m, b+4208, ad)
	a = m.M
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eF
	hf = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	f = e + base.I32_trunc_sat_f64_u(hf)
	hg = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = hg
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(eG)
	co = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(co)
	hh = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = hh
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = hb
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(eH)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aB)
	hi = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = hi
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(eI)
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = hj
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(eJ)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if ae != 0 {
		goto aE
	}
	cp = Fn10115(m, 474008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cp)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eM
	Fn9394(m, b+4208, b+976, 2290848, b+960)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
aF:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cr == 0 {
		goto aG
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eQ
	Fn10004(m, l0, b+944, b+928)
	a = m.M
aH:
	m.G0 = b + 4224
	return
ah:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eq
	Fn9207(m, b+1888, b+1024)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	z = e + base.I32_trunc_sat_f64_u(hd)
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cj) < 3 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(ck) <= 2 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+cl)+16))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j
o:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(aI+-1) {
		goto aJ
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		g = d
		r = b + 1888
		goto i
	}
	goto f
ai:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
n:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aH
	goto o
aI:
	if j&4398046511104 != 0 {
		ab = b + 1696
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
aJ:
	ac = b + 1888
	if aI == 0 {
		g = d
		r = ac
		goto i
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = es
	cm = Fn10003(m, b+1008)
	a = m.M
	if cm == 0 {
		g = d
		r = ac
		goto i
	}
	goto f
aE:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ae)
	goto aF
aG:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eS
	goto aH
j:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aX
	goto k
x:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e9
	Fn9207(m, b+4208, b+848)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aV
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fb
	Fn9207(m, b+4208, b+832)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fd
	ai = base.B2i32(aQ == 0) | base.B2i32(af != 0)
	a9 = H
	goto ap
v:
	if h&-129 != 67 {
		goto aK
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aS
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	Fn9060(m, b+4208, b+784, b+768)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e3
	J = I
	goto y
ak:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
aK:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aU
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aU
	Fn9878(m, b+4208, b+816, b+800)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e7
	J = I
	goto y
l:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a6
	goto m
am:
	if h&-129 != 67 {
		goto aL
	}
	a2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a3
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a3
	Fn9060(m, b+4208, b+720, b+704)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fn
	goto z
an:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
aL:
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a5
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a5
	Fn9878(m, b+4208, b+752, b+736)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fr
	goto z
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = U
	if O != 0 {
		goto aM
	}
	if D == 0 {
		goto aN
	}
aM:
	Fn10117(m)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gp
	Fn9116(m, b+4208, b+368)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
aN:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if c4 == 0 {
		goto aB
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gt
	Fn9166(m, b+4208, b+352, 368, b+336, 4298496, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gv
	goto c
D:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	hr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	D = am
	O = bs
	U = hr
	P = gm
	goto p
A:
	Fn10017(m, 42, 96968)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fM
	Fn8796(m, b+4208, b+624)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fO
	goto B
au:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fI
	Fn8760(m, b+4208, b+608)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fK
	goto B
C:
	switch base.I32_wrap_i64(bd) + -11 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f7
	Fn10157(m, b+4208, b+512, 293344, 4298424)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f9
E:
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if bf != 1 {
		goto aQ
	}
	if base.F64_eq(bN, float64(0)) != 0 {
		goto F
	}
	goto c
av:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fX
	cP = Fn10149(m, b+576, b+560)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 1 {
		goto c
	}
	goto C
aO:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f3
	Fn8796(m, b+4208, b+544)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f5
	goto E
aP:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fZ
	Fn8760(m, b+4208, b+528)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f1
	goto E
F:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = K
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	s = base.I32_wrap_i64(ga)
	if uint32(s+-80) < 12 {
		bl = K
		goto G
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bg = 0
	if s == 72 {
		q = bg
		goto q
	}
	if s == 195 {
		q = bg
		goto q
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gc
	Fn9115(m, b+4208, b+496)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	Fn10116(m, b+480)
	a = m.M
	ho = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	aj = base.I32_trunc_sat_f64_u(ho)
	L = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	bj = L & 4294967295
	if bj != 0 {
		goto aR
	}
	if aj == 0 {
		q = L
		goto q
	}
aR:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ge
	Fn9207(m, b+4208, b+448)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	am = base.B2i32(bj == 0) | base.B2i32(aj != 0)
	bs = L
	goto D
aQ:
	if base.I32_wrap_i64(bf) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bN) != 0 {
		goto c
	}
	goto F
H:
	D = 0
	O = bq
	U = bP
	P = br
	goto p
G:
	if s&-129 != 67 {
		goto aS
	}
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bn
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	Fn9060(m, b+4208, b+400, b+384)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
aT:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	hq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bq = bl
	bP = hq
	br = gl
	goto H
q:
	if s != 72 {
		bl = q
		goto G
	}
	ak = base.I32_trunc_sat_f64_u(hn)
	C = e + ak
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if cW == 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cX == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+cY)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto aU
	}
	bq = q
	bP = base.F64_reinterpret_i64(n)
	br = 1
	goto H
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(ak)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gg
	al = 0
	Fn9424(m, b+4208, b+464, al)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	am = al
	bs = q
	goto D
aU:
	if n&4398046511104 == 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	hp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bO = hp
	N = gf
aW:
	if base.I32_wrap_i64(N) != 0 {
		D = 0
		O = q
		U = bO
		P = N
		goto p
	}
	goto d
aV:
	bO = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	N = int64(uint64(n)>>43) & 255
	goto aW
aS:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bp
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	Fn9878(m, b+4208, b+432, b+416)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aT
aw:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gJ
	da = Fn10129(m, b+224, 214592, 4)
	a = m.M
	if da == 0 {
		goto I
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gL
	Fn10157(m, b+4208, b+208, 471824, 4298640)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	dc = Fn10129(m, b+192, 165592, 9)
	a = m.M
	if dc == 0 {
		goto I
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if dd == 0 {
		goto aA
	}
	bx = 4691886183263764480
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = by
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	Fn9166(m, b+4208, b+176, 471824, b+160, 4298712, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gP
	d = g
	goto b
I:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gR
	df = Fn10129(m, b+144, 214592, 4)
	a = m.M
	if df == 0 {
		goto J
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gT
	Fn10157(m, b+4208, b+128, 471824, 4298784)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	dh = Fn10129(m, b+112, 6328, 7)
	a = m.M
	if dh == 0 {
		goto J
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if di == 0 {
		goto az
	}
	bB = 4691849761941094400
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bC
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	Fn9166(m, b+4208, b+96, 471824, b+80, 4298856, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gX
	d = g
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	if uint64(v+-1) < 2 {
		goto aX
	}
	if v == 0 {
		d = g
		goto b
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gZ
	dk = Fn10003(m, b+64)
	a = m.M
	if dk == 0 {
		d = g
		goto b
	}
K:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g1
	Fn10157(m, b+4208, b+48, 471824, 4298928)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	dm = Fn10129(m, b+32, 165592, 9)
	a = m.M
	if dm == 0 {
		d = g
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if dn == 0 {
		goto ay
	}
	bF = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bF
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bG
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g3
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn9166(m, b+4208, b+16, 471824, b, 4299000, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g5
	d = g
	goto b
aX:
	bQ = float64(0)
	if base.F64_gt(x, bQ)|base.F64_lt(x, bQ) != 1 {
		d = g
		goto b
	}
	goto K
	goto K
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var by, a, bz, bA, bB, bC, d, f, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var G, k, bL, H, bM, bN, bO, bP, bQ, bR, bS, bT, I, s, bU, bV int32
	var J, o, bW, p, t, bX, K, L, N, bY, bZ, b0, b1, b2, b3, b4 int32
	var O, u, b5, b6, b7, b8, b9, ca, cb, cc, P, h, cd, Q, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, R, i, cq, S, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, T, g, cM, U, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, V, j, cX, W, cY, cZ, X, l, c0, Y, c1, c2, e int32
	var c, c3, c4, c5, c6, v, Z, c7, c8, aa, ab, c9, q, da, db, dc int64
	var dd, de, df, ac, dg, dh, ad, ae, af, ag, di, dj, dk, dl, dm, dn int64
	var ah, ai, aj, ak, do, dp, dq, dr, ds, dt, al, am, du, dv, dw, dx int64
	var dy, dz, dA, dB, w, dC, dD, dE, dF, dG, dH, an, dI, dJ, dK, ao int64
	var ap, r, aq, dL, dM, dN, dO, dP, dQ, dR, dS, ar, as, x, y, at int64
	var au, dT, dU, dV, dW, av, aw, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, ax, ay, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, z, el, em, en, eo, ep, az, aA, aB, aC, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, A, B, aD, aE, eA, eB, eC, eD, aF, aG, aH int64
	var aI, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aJ, aK, eO, eP, eQ int64
	var eR, aL, eS, eT, eU, eV, eW, C, D, aM, aN, eX, eY, aO, eZ, e0 int64
	var e1, e2, E, F, e3, e4, e5, e6, e7, e8, e9, fa, aP, aQ, fb, fc int64
	var fd, fe, aR, ff, fg, fh, fi, fj, aS, aT, fk, fl, aU, fm, fn, fo int64
	var fp, aV, aW, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, aX int64
	var aY, fC, fD, aZ, a0, a1, a2, a3, a4, fE, fF, fG, fH, a5, a6, fI int64
	var fJ, fK, fL, a7, a8, a9, ba, fM, fN, fO, fP, fQ, bb, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, bc, f0, f1, f2, f3, bd, be, f4, f5, bf int64
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bg, bh, gh, gi, gj int64
	var gk, bi, gl, gm, gn, gp, gq, gr, gs, gt, bj, gu, gv, gw, gx, gy int64
	var n, gz, gA, gB, bk, bl, gC, gD, gE, gF, gG, bm, bn, gH, gI, bo float64
	var bp, bq, br, gJ, gK, gL, bs, bt, gM, gN, gO, bu, bv, gP, gQ, gR float64
	var gS, bw, bx, gT, gU, gV, gW, gX float64
	by = m.G0
	a = by - 4352
	m.G0 = a
	if 33030144 <= uint32(a+2304) {
		goto g
	}
	bz = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bz-(a+2304)) < 131073 {
		goto g
	}
	Fn8678(m, a+2304)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	c3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c4
	Fn10157(m, a+2272, a+1728, 214592, 5854128)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c6
	Fn10157(m, a+2256, a+1712, 368, 5854200)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	v = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = v
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = n
	d = *(*int32)(unsafe.Add(b, _consts[3]))
	f = d + l1
	Z = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = v
	gz = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = n
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = Z
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = gz
	aa = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[8]))))
	gA = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = gA
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c8
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[10]))))
	gB = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ab
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = Z
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = q
	da = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = da
	db = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ab
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dd
	Fn9933(m, a+2160, a+1696, a+1680, a+1664, a+1648, a+1632)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	if bE != 6 {
		goto s
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = df
	Fn8778(m, a+1920, a+1536)
	b = m.M
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if 1 < uint64(ac+-1) {
		goto t
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto h
	}
i:
	al = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = al
	du = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dx
	Fn9870(m, a+1904, a+1424, a+1408, a+1392)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dz
u:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dB
v:
	w = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = w
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = dC
	if w == 0 {
		goto w
	}
	if w != 7 {
		goto j
	}
	gC = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	if base.I32_trunc_sat_f64_u(gC) != 0 {
		goto j
	}
w:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = dE
	G = 2
	Fn9120(m, a+1904, G)
	b = m.M
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dG
	gD = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	k = d + base.I32_trunc_sat_f64_u(gD)
	bL = 195
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(bL)
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4693349289642950656
	gE = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	*(*float64)(unsafe.Add(b, uint32(k)+32)) = gE
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*uint8)(unsafe.Add(b, uint32(k)+17)) = uint8(dH)
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(G)
	H = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[12])))
	if H != 0 {
		goto x
	}
	bM = Fn10115(m, 841160)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(bM)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a))) = dK
	Fn9394(m, a+1904, a+16, 2537520, a)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = a + 2256
b:
	gx = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gy
	m.G0 = a + 4352
	return
a:
	return
s:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ah
	Fn10157(m, a+2000, a+1616, 96720, 6313128)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aj
	do = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dt
	Fn9876(m, a+2144, a+1600, a+1584, a+1568, a+1552)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto v
h:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ad
	Fn10157(m, a+2096, a+1504, 96720, 5854272)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = af
	di = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dn
	Fn9876(m, a+2128, a+1488, a+1472, a+1456, a+1440)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto u
t:
	if ac == 0 {
		goto i
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dh
	bF = Fn10003(m, a+1520)
	b = m.M
	if bF == 0 {
		goto i
	}
	goto h
j:
	ao = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = n
	ap = int64(*(*uint8)(unsafe.Add(b, uint32(f)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ap
	gF = *(*float64)(unsafe.Add(b, uint32(f)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = gF
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = n
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = r
	aq = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aq
	gG = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ap
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = r
	dM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dN = *(*int64)(unsafe.Add(b, uint32(l2)))
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dM
	Fn9876(m, a+2192, a+1376, a+1360, a+1344, a+1328)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dQ
	Fn10157(m, a+2176, a+1312, 596736, 5854344)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dS
	Fn10157(m, a+1904, a+1296, 268120, 5854416)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ar
	Fn10157(m, a+1904, a+1280, 317016, 5854488)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = x
	Fn10157(m, a+2112, a+1264, 433120, 5854560)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = at
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dW
	Fn9870(m, a+2064, a+1248, a+1232, a+1216)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	av = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	bn = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if aw != 1 {
		goto y
	}
	if av != 1 {
		goto e
	}
	if base.F64_eq(bm, bn) != 0 {
		goto f
	}
e:
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = d6
	J = 0
	gH = *(*float64)(unsafe.Add(b, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if d7 == 7 {
		goto z
	}
	o = J
A:
	if o == 0 {
		p = J
		goto B
	}
	bW = int32(*(*uint16)(unsafe.Add(b, uint32(d+o)+6)))
	p = bW
B:
	if p == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(b, uint32(d+p<<2&28)+uint32(_consts[15])))
	if int32(uint32(t)>>16) != p {
		goto k
	}
	bX = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	K = d + bX
	L = t & 65535
	N = L << 3
	d8 = int64(*(*uint8)(unsafe.Add(b, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = d8
	gI = *(*float64)(unsafe.Add(b, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = gI
C:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ax
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ec
	Fn10157(m, a+2208, a+384, 183536, 5856504)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eg = *(*int64)(unsafe.Add(b, uint32(l2)))
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ef
	Fn9870(m, a+1952, a+368, a+352, a+336)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ek
	Fn10157(m, a+1904, a+320, 368, 5856576)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = z
	el = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = el
	if 1 < uint64(z+-1) {
		goto D
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto l
	}
c:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eN
	Fn10157(m, a+1904, a+64, 139696, 5857080)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aJ
	P = 3
	Fn9120(m, a+1904, P)
	b = m.M
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = eP
	gJ = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	h = d + base.I32_trunc_sat_f64_u(gJ)
	cd = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(cd)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4681760093488807936
	gK = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = gK
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*uint8)(unsafe.Add(b, uint32(h)+17)) = uint8(eQ)
	gL = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	*(*float64)(unsafe.Add(b, uint32(h)+40)) = gL
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*uint8)(unsafe.Add(b, uint32(h)+18)) = uint8(eR)
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(P)
	Q = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[16])))
	if Q != 0 {
		goto E
	}
	ce = Fn10115(m, 841352)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = base.F64_convert_i32_u(ce)
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aL
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eU
	Fn9394(m, a+1904, a+48, 2537880, a+32)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e = a + 2208
	goto b
x:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(H)
	e = a + 2256
	goto b
f:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eW
	Fn10157(m, a+1904, a+1136, 430584, 5854632)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = C
	Fn10157(m, a+1904, a+1120, 104504, 5854704)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aM
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eY
	Fn9881(m, a+1856, a+1104, a+1088)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	if 1 < uint64(aO+-1) {
		goto F
	}
	bs = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto m
	}
n:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fj
	Fn10157(m, a+1904, a+944, 104688, 5855064)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aS
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fl
	Fn9881(m, a+1824, a+928, a+912)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if 1 < uint64(aU+-1) {
		goto G
	}
	bu = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto o
	}
p:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = fV
	Fn10157(m, a+2224, a+608, 104592, 5856072)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fZ
	Fn9881(m, a+1792, a+592, a+576)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if 1 < uint64(bc+-1) {
		goto H
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto q
	}
r:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gq
	X = 2
	Fn9120(m, a+1904, X)
	b = m.M
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gs
	gW = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	l = d + base.I32_trunc_sat_f64_u(gW)
	c0 = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(c0)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4693623755233034240
	gX = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = gX
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(gt)
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(X)
	Y = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[17])))
	if Y != 0 {
		goto I
	}
	c1 = Fn10115(m, 841320)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_u(c1)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bj
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gw
	Fn9394(m, a+1904, a+432, 2537808, a+416)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e = a + 2192
	goto b
y:
	I = base.I32_wrap_i64(av)
	s = base.I32_wrap_i64(aw)
	if s&-129 != 67 {
		goto J
	}
	if I&-129 == 67 {
		goto K
	}
J:
	if s != I {
		goto e
	}
	if s != 4 {
		goto L
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d0
	bU = Fn10146(m, a+1200, a+1184)
	b = m.M
	if bU == 0 {
		goto f
	}
	goto e
L:
	if base.I32_trunc_sat_f64_u(bm) == base.I32_trunc_sat_f64_u(bn) {
		goto f
	}
	goto e
K:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = d4
	bV = Fn10130(m, a+1168, a+1152)
	b = m.M
	if bV == 0 {
		goto e
	}
	goto f
z:
	o = base.I32_trunc_sat_f64_u(gH)
	goto A
k:
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ea
	Fn9162(m, a+1904, a+400, 593104, 5856432)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto C
l:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ep
	Fn10157(m, a+1904, a+288, 368, 5856648)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = az
	Fn10157(m, a+2224, a+272, 3152, 5856720)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	br = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if aC != 1 {
		goto M
	}
	if aB != 1 {
		goto d
	}
	if base.F64_ne(bq, br) != 0 {
		goto d
	}
	goto c
D:
	if z == 0 {
		goto c
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = en
	b2 = Fn10003(m, a+304)
	b = m.M
	if b2 == 0 {
		goto c
	}
	goto l
d:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ez
	Fn10157(m, a+1904, a+192, 268120, 5856792)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	Fn10157(m, a+1904, a+176, 430568, 5856864)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aD
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eD
	Fn10157(m, a+1904, a+160, 368, 5856936)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aF
	Fn10157(m, a+1904, a+144, 3152, 5857008)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aI
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aI
	Fn9876(m, a+1904, a+128, a+112, a+96, a+80)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
M:
	O = base.I32_wrap_i64(aB)
	u = base.I32_wrap_i64(aC)
	if u&-129 != 67 {
		goto N
	}
	if O&-129 == 67 {
		goto O
	}
N:
	if u != O {
		goto d
	}
	if u != 4 {
		goto P
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = et
	b5 = Fn10146(m, a+256, a+240)
	b = m.M
	if b5 != 0 {
		goto d
	}
	goto c
O:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ex
	b6 = Fn10130(m, a+224, a+208)
	b = m.M
	if b6 != 0 {
		goto c
	}
	goto d
P:
	if base.I32_trunc_sat_f64_u(bq) != base.I32_trunc_sat_f64_u(br) {
		goto d
	}
	goto c
E:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(Q)
	e = a + 2208
	goto b
m:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = e2
	Fn10157(m, a+1904, a+1056, 428544, 5854776)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = F
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = e4
	Fn10157(m, a+2224, a+1040, 214592, 5854848)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(b, uint32(a)+2232))
	if cm != 9 {
		goto Q
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e6
	Fn8799(m, a+2208, a+1008)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
R:
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fa
	Fn10157(m, a+1904, a+992, 3152, 5854992)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aP
	R = 3
	Fn9120(m, a+1904, R)
	b = m.M
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = fc
	gM = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	i = d + base.I32_trunc_sat_f64_u(gM)
	cq = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(cq)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4693623892671987712
	gN = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = gN
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(fd)
	gO = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = gO
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(fe)
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(R)
	S = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[18])))
	if S != 0 {
		goto S
	}
	cr = Fn10115(m, 841192)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(cr)
	aR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aR
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fh
	Fn9394(m, a+1904, a+976, 2537592, a+960)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e = a + 2160
	goto b
F:
	if aO == 0 {
		goto n
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = e0
	cj = Fn10003(m, a+1072)
	b = m.M
	if cj == 0 {
		goto n
	}
	goto m
Q:
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e8
	Fn10157(m, a+2208, a+1024, 46288, 5854920)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto R
S:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(S)
	e = a + 2160
	goto b
o:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fp
	Fn10157(m, a+2224, a+880, 428544, 5855136)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aW
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aV
	Fn10157(m, a+2208, a+864, 214592, 5855208)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(b, uint32(a)+2216))
	if cy != 9 {
		goto T
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ft
	Fn8799(m, a+1904, a+832)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fv
U:
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fB
	Fn10157(m, a+1904, a+816, 3152, 5855352)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aX
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fD
	Fn10157(m, a+1904, a+800, 214592, 5855424)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aZ
	Fn10157(m, a+1904, a+784, 136616, 5855496)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = a1
	Fn10157(m, a+1904, a+768, 97528, 5855568)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a3
	cF = Fn10129(m, a+752, 102208, 10)
	b = m.M
	if cF == 0 {
		goto V
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fF
	Fn10157(m, a+2080, a+736, 214592, 5855640)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fH
	Fn10157(m, a+1904, a+720, 136616, 5855712)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a5
	Fn10157(m, a+1984, a+704, 368, 5855784)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
W:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a9
	T = 4
	Fn9120(m, a+1904, T)
	b = m.M
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fN
	gP = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	g = d + base.I32_trunc_sat_f64_u(gP)
	cM = 195
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(cM)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4681932167058554880
	gQ = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = gQ
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(fO)
	gR = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = gR
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*uint8)(unsafe.Add(b, uint32(g)+18)) = uint8(fP)
	gS = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	*(*float64)(unsafe.Add(b, uint32(g)+48)) = gS
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*uint8)(unsafe.Add(b, uint32(g)+19)) = uint8(fQ)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(T)
	U = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[19])))
	if U != 0 {
		goto X
	}
	cN = Fn10115(m, 841232)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(cN)
	bb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bb
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fT
	Fn9394(m, a+1904, a+640, 2537664, a+624)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e = a + 2000
	goto b
G:
	if aU == 0 {
		goto p
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fn
	cv = Fn10003(m, a+896)
	b = m.M
	if cv == 0 {
		goto p
	}
	goto o
T:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fx
	Fn10157(m, a+1904, a+848, 46288, 5855280)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fz
	goto U
V:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fJ
	Fn10157(m, a+2080, a+688, 214592, 5855856)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fL
	Fn10157(m, a+1904, a+672, 136616, 5855928)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a7
	Fn10157(m, a+1984, a+656, 3152, 5856000)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto W
X:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(U)
	e = a + 2000
	goto b
q:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = f3
	Fn10157(m, a+2208, a+544, 428544, 5856144)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = be
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bd
	Fn10157(m, a+1904, a+528, 214592, 5856216)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bf
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = f6
	if base.I32_wrap_i64(bf) != 9 {
		goto Y
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f8
	Fn8799(m, a+1904, a+496)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ga
Z:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gg
	Fn10157(m, a+1904, a+480, 3152, 5856360)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bg
	V = 3
	Fn9120(m, a+1904, V)
	b = m.M
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = gi
	gT = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	j = d + base.I32_trunc_sat_f64_u(gT)
	cX = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(cX)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4693624098830417920
	gU = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = gU
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(gj)
	gV = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = gV
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(gk)
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(V)
	W = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[20])))
	if W != 0 {
		goto aa
	}
	cY = Fn10115(m, 841280)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(cY)
	bi = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bi
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gn
	Fn9394(m, a+1904, a+464, 2537736, a+448)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	e = a + 2128
	goto b
H:
	if bc == 0 {
		goto r
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = f1
	cR = Fn10003(m, a+560)
	b = m.M
	if cR == 0 {
		goto r
	}
	goto q
Y:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gc
	Fn10157(m, a+1904, a+512, 46288, 5856288)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ge
	goto Z
aa:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(W)
	e = a + 2128
	goto b
I:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(Y)
	e = a + 2192
	goto b
}
func Fn5575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ca, b, cb, cc, c, f, cd, ce, cf, Z, k, cg, ch, aa, ci, cj int32
	var ck, cl, y, ab, ac, L, ad, ae, cm, af, N, ag, l, ah, cn, co int32
	var cp, cq, O, cr, cs, ct, ai, cu, v, cv, cw, cx, cy, cz, aj, ak int32
	var cA, cB, al, am, cC, cD, cE, cF, cG, z, A, an, ao, cH, cI, cJ int32
	var cK, cL, cM, cN, B, C, ap, cO, cP, cQ, cR, cS, aq, h, cT, cU int32
	var ar, cV, cW, cX, cY, as, g, cZ, at, c0, c1, au, av, P, c2, c3 int32
	var c4, aw, n, c5, c6, ax, c7, c8, ay, az, c9, aA, Q, aB, aC, R int32
	var D, da, db, dc, dd, r, aD, de, E, df, aE, aF, dg, aG, s, aH int32
	var dh, di, F, aI, aJ, aK, aL, e, dj, dk, dl, dm, aM, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, G, dw, aN, dx, dy, aO, aP, i, aQ, dz int32
	var aR, dA, dB, dC, dD, dE, aS, o, dF, dG, aT, dH, dI, dJ, aU, j int32
	var dK, aV, dL, dM int32
	var d, dN, dO, dP, dQ, dR, dS, dT, dU, aW, dV, dW, dX, aX, aY, dY int64
	var dZ, S, aZ, d0, a0, a1, d1, d2, d3, d4, p, d5, T, a2, d6, d7 int64
	var U, d8, d9, V, q, a3, a4, ea, eb, w, ec, ed, ee, ef, eg, a5 int64
	var eh, ei, ej, ek, el, em, en, a6, a7, a8, a9, ba, eo, ep, eq, H int64
	var bb, er, es, et, eu, ev, bc, ew, ex, ey, I, bd, ez, eA, eB, eC int64
	var eD, be, bf, bg, bh, bi, bj, eE, eF, eG, eH, eI, eJ, bk, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, bl, bm, bn, bo, eU, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, bp, e4, e5, e6, e7, e8, bq, br, e9, fa int64
	var fb, fc, bs, bt, fd, fe, ff, fg, bu, bv, fh, fi, bw, fj, fk, fl int64
	var bx, by, t, bz, fm, bA, bB, u, bC, fn, fo, fp, fq, bD, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bE, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, J, fU, bF, bG int64
	var bH, bI, fV, fW, fX, fY, bJ, fZ, f0, f1, f2, x, f3, f4, bK, f5 int64
	var f6, f7, f8, f9, bL, bM, ga, gb, bN, bO, gc, gd, ge, gf, bP, bQ int64
	var gg, gh, gi, gj, gk, gl, gm, bR, gn, gp, gq, gr, gs, gt, bS, bT int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, bU, gH, gI int64
	var gJ, gK, gL, gM, bV, gN, gO, gP, gQ, gR int64
	var W, gS, gT, gU, gV, gW, gX, bW, gY, X, Y, gZ, bX, bY, K, g0 float64
	var g1, bZ, b0, g2, g3, b1, g4, g5, g6, g7, g8, g9, ha, b2, hb, hc float64
	var hd, he, b3, hf, hg, b4, b5, hh, hi, hj, b6, hk, b7, hl, hm, hn float64
	var ho, b8, hp, b9, hq, hr, hs, ht float64
	ca = m.G0
	b = ca - 4496
	m.G0 = b
	if 33030144 <= uint32(b+2400) {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cb-(b+2400)) < 131073 {
		goto g
	}
	Fn8678(m, b+2400)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	W = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	f = c + l1
	gS = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = gS
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dP
	Fn10157(m, b+4480, b+1568, 621792, 4642224)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dT
	Fn2987(m, b+4464, l1, b+1552, b+1536)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	gU = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	Z = 5
	Fn9120(m, b+2112, Z)
	a = m.M
	gV = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	k = c + base.I32_trunc_sat_f64_u(gV)
	cg = 49922
	*(*uint16)(unsafe.Add(a, uint32(k)+18)) = uint16(cg)
	ch = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(dU)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(cf)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = gT
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = gU
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if aa != 0 {
		goto k
	}
	ci = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(ci)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aW
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dX
	Fn9394(m, b+4448, b+1520, 2378112, b+1504)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
l:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aY
	Fn10157(m, b+2368, b+1488, 183536, 4848576)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dZ
	Fn5680(m, b+4480, l1, b+1472)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	y = 0
	ab = 2
	ac = Fn10106(m, y, ab)
	a = m.M
	L = c + ac
	*(*int32)(unsafe.Add(a, uint32(L))) = y
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(ac)
	ad = Fn10106(m, y, ab)
	a = m.M
	ae = c + ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(ad)
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d0
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a0
	a1 = aZ & 4294967295
	if a1 == S {
		goto m
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d2
	Fn9115(m, b+2352, b+1456)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d4
	Fn10116(m, b+1440)
	a = m.M
m:
	gW = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	af = base.I32_trunc_sat_f64_u(gW)
	N = c + af
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	l = 0
h:
	if a1 != 72 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if ah <= l {
		goto c
	}
	if uint32(ah) <= uint32(l) {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cn) <= uint32(l) {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+co+l<<3)))
	if p == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(p) {
		goto o
	}
	X = base.F64_reinterpret_i64(p)
	U = 1
i:
	K = X
	w = U
	v = l + 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = K
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	Fn4006(m, b+2288, l1, b+416, b+400, b+384)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if a5 == 0 {
		goto j
	}
	if a5 != 7 {
		goto p
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_trunc_sat_f64_u(g0) == 0 {
		goto j
	}
p:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ei
	Fn10157(m, b+4480, b+368, 622176, 4848648)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ej
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = g1
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = el
	Fn10157(m, b+2240, b+352, 644304, 4848720)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = en
	cy = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cy == 0 {
		goto q
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a7
	a8 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	Fn9303(m, b+2224, b+336, b+320, -378767545)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aj = 0
	ak = Fn10106(m, aj, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ak))) = aj
	bZ = base.F64_convert_i32_u(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = bZ
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eq
	Fn9212(m, b+4480, b+304, b+288)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bZ
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = H
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	er = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ev
	Fn9894(m, b+4480, b+272, b+256, b+240, b+224)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
r:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cE == 0 {
		goto s
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bf
	bg = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	Fn9303(m, b+4480, b+112, b+96, -378767545)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eH
	Fn9870(m, b+4480, b+80, b+64, b+48)
	a = m.M
	cG = m.ExcPending
	if cG == 0 {
		l = v
		goto h
	}
a:
	return
k:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aa)
	goto l
c:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if eN != 0 {
		goto t
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.I32_trunc_sat_f64_u(g2) == 0 {
		goto u
	}
t:
	Fn10117(m)
	a = m.M
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eP
	Fn9116(m, b+4480, b+1392)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
u:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eT
	Fn3905(m, b+2208, l1, b+1376, b+1360)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cL == 0 {
		goto v
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bm
	bn = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bo
	Fn9303(m, b+2304, b+1344, b+1328, -378767545)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eZ
	Fn9870(m, b+4480, b+1312, b+1296, b+1280)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e1
w:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bq
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = br
	Fn5682(m, b+4480, l1, b+1216)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fc
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bt
	Fn3492(m, b+4480, l1, b+1200)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fe
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	g3 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fg
	Fn10157(m, b+4480, b+1184, 594632, 4848864)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bu
	aq = 6
	Fn9120(m, b+2192, aq)
	a = m.M
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	h = c + base.I32_trunc_sat_f64_u(b1)
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = g4
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4663002425118949376
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(fh)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4693520263701069824
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = g3
	cT = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(cT)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(cR)
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = g5
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(fi)
	cU = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(cU)
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if ar != 0 {
		goto x
	}
	cV = Fn10115(m, 644592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(cV)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bw
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fl
	Fn9394(m, b+4480, b+1168, 2397120, b+1152)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
y:
	bx = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bx
	by = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = by
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = t
	bz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = t
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	Fn8869(m, b+2176, b+1136, b+1120, b+1104)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bA = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bA
	bB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bB
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = u
	bC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = u
	Fn8869(m, b+4480, b+1088, b+1072, b+1056)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	as = 6
	Fn9120(m, b+2160, as)
	a = m.M
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	g = c + base.I32_trunc_sat_f64_u(g7)
	cZ = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cZ)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4684135863238524928
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = g8
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(fo)
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = g9
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = b1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(fp)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(fm)
	ha = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = ha
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(fq)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(fn)
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = g6
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if at != 0 {
		goto z
	}
	c0 = Fn10115(m, 644656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(c0)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bD
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ft
	Fn9394(m, b+4480, b+1040, 2397192, b+1024)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = W
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	b2 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = b2
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(au) & 255
	av = 0
	P = Fn10106(m, av, 2)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fx
	Fn10109(m, P, av, b+1008)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+P))) = 1
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fy
	hb = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = hb
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fA
	Fn10157(m, b+4480, b+992, 621792, 4642224)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fE
	Fn2987(m, b+4464, l1, b+976, b+960)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	hd = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	aw = 5
	Fn9120(m, b+2112, aw)
	a = m.M
	he = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	n = c + base.I32_trunc_sat_f64_u(he)
	c5 = 49922
	*(*uint16)(unsafe.Add(a, uint32(n)+18)) = uint16(c5)
	c6 = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(fF)
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(c4)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = hc
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(n)+56)) = hd
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if ax != 0 {
		goto B
	}
	c7 = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(c7)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bE
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fI
	Fn9394(m, b+4448, b+944, 2378112, b+928)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
C:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fK
	ay = 0
	az = Fn10106(m, ay, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+az))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 72
	b3 = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = b3
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fM
	Fn10157(m, b+4480, b+912, 111736, 2397264)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	aA = 2
	Q = Fn10106(m, 0, aA)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[31]))))
	R = aB * 12
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	da = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	if uint32(da) <= uint32(D) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32]))) = D + aC
	db = *(*int32)(unsafe.Add(a, _consts[34]))
	dc = 72
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(D)>>4)))) = uint8(dc)
	r = D
E:
	aD = 0
	de = *(*int32)(unsafe.Add(a, _consts[3]))
	E = de + r
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	Fn10157(m, b+1728, b+896, 111736, 2397336)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fR
	aE = 0
	Fn10112(m, r, aE, b+880)
	a = m.M
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fT
	aF = 1
	Fn10112(m, r, aF, b+864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(r)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fU
	Fn10112(m, Q, aE, b+848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+Q))) = aF
	bF = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bF
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = J
	bH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bH
	bI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fV
	Fn9121(m, b+4480, b+832, b+816, b+800)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	aG = 2
	Fn9120(m, b+4480, aG)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fY
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	s = c + base.I32_trunc_sat_f64_u(b4)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(fN)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(fW)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = hg
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = hf
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if aH != 0 {
		goto F
	}
	dh = Fn10115(m, 644720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(dh)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f1
	Fn9394(m, b+4480, b+784, 2397408, b+768)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
G:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	F = 0
	aI = 2
	aJ = Fn10106(m, F, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aJ))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 72
	b5 = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = b5
	aK = Fn10106(m, F, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aK))) = F
	aL = 14
	Fn9120(m, b+2128, aL)
	a = m.M
	hh = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	e = c + base.I32_trunc_sat_f64_u(hh)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = x
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = x
	dj = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(dj)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4693585959520829440
	dk = 49927
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(dk)
	hi = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = hi
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = base.F64_convert_i32_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(f3)
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = x
	dl = 1864
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(dl)
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = hj
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(f4)
	dm = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+88)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(e)+89)) = uint8(f2)
	*(*int32)(unsafe.Add(a, uint32(e)+90)) = 1212678658
	*(*float64)(unsafe.Add(a, uint32(e)+96)) = b3
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = b4
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = x
	*(*float64)(unsafe.Add(a, uint32(e)+128)) = b5
	*(*float64)(unsafe.Add(a, uint32(e)+136)) = base.F64_convert_i32_u(aK)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if aM != 0 {
		goto H
	}
	dn = Fn10115(m, 644752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(dn)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f7
	Fn9394(m, b+4480, b+752, 2397480, b+736)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
I:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f9
	Fn10157(m, b+4480, b+720, 127048, 2397552)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bL
	Fn5570(m, b+4480, l1, b+704)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gb
	Fn10157(m, b+4480, b+688, 127048, 2397624)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bN
	Fn5746(m, b+4480, l1, b+672)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gd
	Fn5572(m, b+4480, l1, b+656)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gf
	Fn5709(m, b+4480, l1, b+640)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bQ
	Fn3492(m, b+4480, l1, b+624)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gj
	Fn9120(m, b+4480, 2)
	a = m.M
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gl
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	G = c + base.I32_trunc_sat_f64_u(b6)
	hk = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(G)+24)) = hk
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(gm)
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(dw)
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if aN != 0 {
		goto J
	}
	dx = Fn10115(m, 644880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(dx)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gq
	Fn9394(m, b+4480, b+608, 2397696, b+592)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
K:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	b7 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(aO) & 255
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	aP = 6
	Fn9120(m, b+4480, aP)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gt
	hl = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	i = c + base.I32_trunc_sat_f64_u(hl)
	aQ = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aQ)
	dz = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(dz)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(gr)
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(aO)
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bS
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bS
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = b6
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = 4681460476570238976
	*(*float64)(unsafe.Add(a, uint32(i)+64)) = b7
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aP)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if aR != 0 {
		goto L
	}
	dA = Fn10115(m, 644904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(dA)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bT
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gw
	Fn9394(m, b+4480, b+576, 2397768, b+560)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
M:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gy
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	hm = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gB
	Fn10157(m, b+4480, b+544, 621792, 4642224)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gF
	Fn2987(m, b+4464, l1, b+528, b+512)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	ho = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	aS = 5
	Fn9120(m, b+2112, aS)
	a = m.M
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	o = c + base.I32_trunc_sat_f64_u(b8)
	dF = 49922
	*(*uint16)(unsafe.Add(a, uint32(o)+18)) = uint16(dF)
	dG = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(gG)
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(dE)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = hn
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(o)+56)) = ho
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if aT != 0 {
		goto N
	}
	dH = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(dH)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gJ
	Fn9394(m, b+4448, b+496, 2378112, b+480)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	b9 = hp
O:
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	hq = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	aU = 5
	Fn9120(m, b+2144, aU)
	a = m.M
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	j = c + base.I32_trunc_sat_f64_u(hr)
	hs = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = hs
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(gL)
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ht
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	dK = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(dK)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(gM)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(gK)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(dJ)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = b9
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = hq
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if aV != 0 {
		goto P
	}
	dL = Fn10115(m, 644968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(dL)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gP
	Fn9394(m, b+4480, b+464, 2397840, b+448)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
Q:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gR
	m.G0 = b + 4496
	return
R:
	Fn10017(m, 42, 96968)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d9
	Fn9207(m, b+4480, b+1424)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	O = c + base.I32_trunc_sat_f64_u(gZ)
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cr) < 3 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(cs) <= 2 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+ct)+16))
	if q == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(q) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = q
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(a4+-1) {
		goto T
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		K = Y
		w = V
		v = l
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(af)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d6
	Fn9424(m, b+4480, b+432, l)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	gY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	X = gY
	U = d7
	goto i
o:
	if p&4398046511104 == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	gX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	bW = gX
	T = d5
V:
	if base.I32_wrap_i64(T) != 0 {
		X = bW
		U = T
		goto i
	}
	goto b
U:
	bW = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	T = int64(uint64(p)>>43) & 255
	goto V
e:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a3
	goto f
S:
	if q&4398046511104 != 0 {
		ai = b + 2080
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
T:
	if a4 == 0 {
		K = Y
		w = V
		v = l
		goto d
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eb
	cu = Fn10003(m, b+1408)
	a = m.M
	if cu != 0 {
		goto c
	}
	K = Y
	w = V
	v = l
	goto d
j:
	goto R
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4680794722279620608
	al = 0
	am = Fn10106(m, al, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+am))) = al
	b0 = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = b0
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ey
	Fn9212(m, b+4480, b+208, b+192)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = b0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = I
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eD
	Fn9894(m, b+4480, b+176, b+160, b+144, b+128)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto r
s:
	z = Fn10049(m, ag, 72)
	a = m.M
	A = c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	an = 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + an
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eJ
	Fn10109(m, z, ao, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(z)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b))) = eM
	Fn9301(m, b+4480, b+an, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	l = v
	goto h
v:
	B = Fn10049(m, ag, 72)
	a = m.M
	C = c + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B + 16
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e3
	Fn10109(m, B, ap, b+1264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(B)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bp
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e6
	Fn9301(m, b+4480, b+1248, b+1232)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e8
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ar)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(at)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ax)
	goto C
D:
	dd = Fn10019(m, aC, 72)
	a = m.M
	r = dd
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aH)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aM)
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(aN)
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aR)
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aT)
	b9 = b8
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aV)
	goto Q
}
func Fn5734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var b7, a, b8, b9, i, ca, d, e, cb, aa, ab, v, A, cc, f, ac int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ad, ae, I, g int32
	var af, cp, cq, ag, cr, J, cs, ct, cu, ah, cv, cw, cx, w, j, cy int32
	var ai, aj, K, cz, cA, cB, ak, cC, cD, cE, cF, cG, al, L, cH, cI int32
	var cJ, am, cK, cL, cM, an, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, ao, N, h, ap, c6, c7, aq int32
	var c8, O, c9, da, db, ar, as, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, x, B, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var c, at, au, av, aw, ax, r, ay, az, aA, aB, dI, dJ, dK, dL, dM int64
	var aC, dN, dO, dP, dQ, dR, dS, dT, dU, aD, aE, dV, dW, aF, aG, s int64
	var aH, aI, aJ, dX, dY, dZ, d0, aK, aL, d1, aM, d2, d3, aN, aO, k int64
	var d4, d5, d6, d7, l, aP, aQ, d8, d9, ea, eb, ec, aR, aS, ed, aT int64
	var ee, ef, P, aU, aV, eg, eh, aW, aX, Q, aY, C, n, R, aZ, ei int64
	var ej, a0, a1, a2, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var a3, a4, ew, a5, ex, ey, ez, S, a6, a7, o, a8, a9, eA, eB, eC int64
	var eD, ba, bb, eE, eF, eG, eH, bc, bd, eI, be, eJ, eK, eL, eM, eN int64
	var bf, eO, eP, eQ, eR, bg, bh, T, U, eS, eT, eU, eV, eW, eX, bi int64
	var bj, eY, eZ, bk, bl, e0, e1, bm, bn, e2, e3, e4, e5, V, e6, e7 int64
	var e8, e9, fa, bo, fb, fc, bp, bq, br, bs, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, bt, bu, ft, fu, fv, fw int64
	var fx, fy, W, bv, bw, bx, fz, fA, by, bz, p, fB, fC, q, bA, bB int64
	var fD, fE, fF, fG, fH, fI, fJ, X, fK, t, bC, bD, bE, fL, Y, fM int64
	var fN, fO, fP, fQ, fR, bF, bG, bH, bI, D, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, bJ, bK, E, f4, f5, f6, f7, f8, bL, bM int64
	var f9, bN, ga, gb, gc, bO, F, u, bP, bQ, bR, gd, Z, ge, gf, gg int64
	var gh, gi, gj, bS, bT, bU, bV, G, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, gw, H, gx, gy, gz, gA, gB, gC, gD int64
	var gE, gF, gG, gH, bW, bX, gI, gJ, gK, gL, bY, bZ, gM, b0, gN, gO float64
	var b1, b2, b3, b4, gP, gQ, b5, b6, gR, y, gS, z, gT float64
	b7 = m.G0
	a = b7 - 4528
	m.G0 = a
	if 33030144 <= uint32(a+2480) {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(b8-(a+2480)) < 131073 {
		goto u
	}
	Fn8678(m, a+2480)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
u:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	i = Fn10114(m, l1, 4)
	b = m.M
	at = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	av = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	Fn9121(m, a+2128, a+1608, a+1592, a+1576)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	gE = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	d = *(*int32)(unsafe.Add(b, _consts[3]))
	e = i + d
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(aw)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = gE
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto K
	}
	Fn10056(m, i)
	b = m.M
K:
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ax
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = r
	ay = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = r
	az = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = r
	Fn8869(m, a+2464, a+1560, a+1544, a+1528)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	gF = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	*(*float64)(unsafe.Add(b, uint32(e)+40)) = gF
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*uint8)(unsafe.Add(b, uint32(e)+48)) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto L
	}
	Fn10056(m, i)
	b = m.M
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 37
	aa = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(aa)
	ab = d + aa
	aB = int64(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[40]))))
	gG = *(*float64)(unsafe.Add(b, uint32(ab)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aB
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dI
	v = a + 2016
	A = a + 1512
	cc = m.G0
	f = cc - 48
	m.G0 = f
	ac = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if ac == 6 {
		goto M
	}
	if ac != 33 {
		goto N
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(A)+8))
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(A)))
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = dK
	Fn8721(m, f+32, f+16)
	b = m.M
	dL = *(*int64)(unsafe.Add(b, uint32(f)+40))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(f)+32))
	*(*int64)(unsafe.Add(b, uint32(f))) = dM
	Fn8779(m, v, f)
	b = m.M
v:
	m.G0 = f + 48
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if 1 < uint64(aC+-1) {
		goto O
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto w
	}
x:
	Fn10017(m, 42, 243456)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
M:
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	cd = *(*int32)(unsafe.Add(b, _consts[3]))
	gH = *(*float64)(unsafe.Add(b, uint32(A)))
	ce = *(*int32)(unsafe.Add(b, uint32(cd+base.I32_trunc_sat_f64_u(gH))))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(ce)+uint32(_consts[42]))))
	*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_convert_i32_u(int32(uint32(cf)>>4) & 1)
	goto v
N:
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(v))) = 0
	goto v
w:
	Fn9120(m, a+2400, 4)
	b = m.M
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dQ
	Fn10157(m, a+2384, a+1480, 376, 5169696)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dU
	Fn9306(m, a+2128, a+1464, a+1448)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = -2251799813685248
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aE
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aE
	Fn9895(m, a+2448, a+1432, a+1416, a+1400, 0, a+2008)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	gI = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = gI
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(aF)
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto P
	}
	Fn10056(m, i)
	b = m.M
P:
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aG
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = s
	aH = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = s
	aI = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = s
	Fn8869(m, l0, a+1384, a+1368, a+1352)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	gJ = *(*float64)(unsafe.Add(b, uint32(l0)))
	*(*float64)(unsafe.Add(b, uint32(e)+56)) = gJ
	aJ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*uint8)(unsafe.Add(b, uint32(e)+64)) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto Q
	}
	Fn10056(m, i)
	b = m.M
Q:
	dX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dY
	Fn10157(m, a+2432, a+1336, 127048, 5169768)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = d0
	Fn10157(m, a+2416, a+1320, 622128, 5169840)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aL
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d1
	aM = aL & 4294967295
	if aM == 72 {
		goto R
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = d3
	Fn9115(m, a+2128, a+1304)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aN
	Fn10116(m, a+1288)
	b = m.M
R:
	co = 0
	ad = *(*int32)(unsafe.Add(b, _consts[43]))
	gK = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	ae = base.I32_trunc_sat_f64_u(gK)
	I = d + ae
	g = co
y:
	if aM != 72 {
		goto S
	}
	af = *(*int32)(unsafe.Add(b, uint32(I)))
	if af <= g {
		goto c
	}
	if uint32(af) <= uint32(g) {
		goto d
	}
	cp = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(cp) <= uint32(g) {
		goto d
	}
	cq = *(*int32)(unsafe.Add(b, uint32(I)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cq+g<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = k
e:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aS
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ed
	if base.I32_wrap_i64(aS) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1944)) = base.F64_convert_i32_u(ae)
	aT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aT
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ee
	Fn9424(m, a+2352, a+1224, g)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
U:
	w = g + 1
f:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ef
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = P
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aU
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	j = base.I32_wrap_i64(aU)
	if uint32(j+-80) < 12 {
		R = P
		goto z
	}
	aV = 0
	if j == 72 {
		C = aV
		goto A
	}
	if j == 195 {
		C = aV
		goto A
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eh
	Fn9115(m, a+2128, a+1208)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aW
	Fn10116(m, a+1192)
	b = m.M
	gN = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	ai = base.I32_trunc_sat_f64_u(gN)
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	aY = Q & 4294967295
	if aY != 0 {
		goto B
	}
	if ai != 0 {
		goto B
	}
	C = Q
A:
	if j != 72 {
		R = C
		goto z
	}
	aj = base.I32_trunc_sat_f64_u(b0)
	K = d + aj
	cz = *(*int32)(unsafe.Add(b, uint32(K)))
	if cz == 0 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if cA == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(b, uint32(K)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+cB)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = n
h:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = a4
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ew
	if base.I32_wrap_i64(a4) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1912)) = base.F64_convert_i32_u(aj)
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = a5
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ex
	Fn9424(m, a+2288, a+1176, 0)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
W:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ez
	S = C
C:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a6
	if j != 72 {
		goto X
	}
	al = base.I32_trunc_sat_f64_u(b0)
	L = d + al
	cH = *(*int32)(unsafe.Add(b, uint32(L)))
	if uint32(cH) < 2 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(cI) <= 1 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(L)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+cJ)+8))
	if o == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(o) {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = o
j:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bd
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eI
	if base.I32_wrap_i64(bd) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1864)) = base.F64_convert_i32_u(al)
	be = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = be
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eJ
	Fn9424(m, a+2256, a+1000, 1)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
Z:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eL
D:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eN
	an = 0
	bf = S
aa:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = eP
	if bf != 0 {
		goto ab
	}
	if an == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	b = m.M
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eR
	Fn9116(m, a+2128, a+984)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
ac:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bg
	Fn10157(m, a+2128, a+968, 680120, 5169912)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = T
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eV
	Fn9870(m, a+2128, a+952, a+936, a+920)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eX
	Fn10157(m, a+2128, a+904, 680136, 5169984)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bi
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = eZ
	Fn9900(m, a+2224, a+888, a+872)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if bk == 0 {
		goto ad
	}
	if bk != 7 {
		goto E
	}
	gO = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	if base.I32_trunc_sat_f64_u(gO) != 0 {
		goto E
	}
ad:
	bl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bl
ae:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e3
	cT = Fn10129(m, a+840, 680152, 5)
	b = m.M
	if cT == 0 {
		goto b
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e5
	Fn10157(m, a+2128, a+824, 626656, 5170128)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = V
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = e6
	if 1 < uint64(V+-1) {
		goto af
	}
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto F
	}
b:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = fy
	Fn10157(m, a+2128, a+584, 622176, 5170488)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = W
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bv
	bw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bv
	bx = W & 4294967295
	if bx == 72 {
		goto ag
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = fA
	Fn9115(m, a+2128, a+568)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = by
	Fn10116(m, a+552)
	b = m.M
ag:
	gP = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	ao = base.I32_trunc_sat_f64_u(gP)
	N = d + ao
	h = 0
ah:
	if bx != 72 {
		goto ai
	}
	ap = *(*int32)(unsafe.Add(b, uint32(N)))
	if ap <= h {
		goto k
	}
	if uint32(ap) <= uint32(h) {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(c6) <= uint32(h) {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(N)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+c7+h<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = p
m:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bM
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = f9
	if base.I32_wrap_i64(bM) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1784)) = base.F64_convert_i32_u(ao)
	bN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bN
	ga = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ga
	Fn9424(m, a+2128, a+248, h)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gc
ak:
	x = a + 2176
	B = h + 1
n:
	bO = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bO
	F = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = F
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = u
	z = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	dt = *(*int32)(unsafe.Add(b, uint32(e)))
	bP = F + -1
	if 3 < uint64(bP) {
		goto o
	}
	switch base.I32_wrap_i64(bP) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto al
	}
	bQ = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(bQ) {
		goto am
	}
	bR = bQ
an:
	Z = bR
G:
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = Z
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = gj
	Fn9927(m, a+2128, 2, ad+7351, a+232, dt, a+216, a+200, 1, a+1712)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bS
	Fn9115(m, a+2128, a+184)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bU
	Fn10116(m, a+168)
	b = m.M
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gl
	dw = Fn9956(m, a+152, a+136, 0)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		goto ao
	}
ap:
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gn
	Fn9957(m, a+2144, a+120)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = gq
	dz = Fn9958(m, a+104)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz == 0 {
		goto aq
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gs
	Fn9477(m, a+2128, a+88)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gu
aq:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gw
	Fn5735(m, a+2128, i, a+72)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = gy
	dD = Fn9956(m, a+56, a+40, 0)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto ap
	}
ao:
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if gz != 0 {
		goto ar
	}
	gT = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(gT) == 0 {
		goto as
	}
ar:
	Fn10117(m)
	b = m.M
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gB
	Fn9116(m, a+2128, a+24)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
as:
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gD
	Fn5736(m, a+2128, i, a+8)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	h = B
	goto ah
O:
	if aC == 0 {
		goto x
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dO
	cg = Fn10003(m, a+1496)
	b = m.M
	if cg == 0 {
		goto x
	}
	goto w
d:
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aR
	goto e
c:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if ea != 0 {
		goto at
	}
	gM = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.I32_trunc_sat_f64_u(gM) == 0 {
		goto au
	}
at:
	Fn10117(m)
	b = m.M
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ec
	Fn9116(m, a+2128, a+1240)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
au:
	m.G0 = a + 4528
	return
S:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = d5
	Fn9207(m, a+2128, a+1272)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d7
	gL = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	J = d + base.I32_trunc_sat_f64_u(gL)
	cs = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(cs) < 3 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(ct) <= 2 {
		goto p
	}
	cu = *(*int32)(unsafe.Add(b, uint32(J)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cu)+16))
	if l == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(l) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = l
q:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	if 1 < uint64(aQ+-1) {
		goto aw
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+1928))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) != 1 {
		w = g
		goto f
	}
	goto c
T:
	if k&4398046511104 != 0 {
		ag = a + 2128
		*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
p:
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aP
	goto q
av:
	if l&4398046511104 != 0 {
		ah = a + 1928
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1928)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto q
aw:
	if aQ == 0 {
		w = g
		goto f
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d9
	cv = Fn10003(m, a+1256)
	b = m.M
	if cv == 0 {
		w = g
		goto f
	}
	goto c
g:
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = a3
	goto h
B:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ep
	Fn9207(m, a+2320, a+1160)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = et
	Fn9207(m, a+2128, a+1144)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ev
	an = base.B2i32(aY == 0) | base.B2i32(ai != 0)
	bf = Q
	goto aa
z:
	if j&-129 != 67 {
		goto ax
	}
	aZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aZ
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ej
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aZ
	Fn9060(m, a+2304, a+1096, a+1080)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	S = R
	goto C
V:
	if n&4398046511104 != 0 {
		ak = a + 2128
		*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
ax:
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a1
	a2 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = a2
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a2
	Fn9878(m, a+2128, a+1128, a+1112)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = en
	S = R
	goto C
i:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bc
	goto j
X:
	if j&-129 != 67 {
		goto ay
	}
	a8 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = a9
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a9
	Fn9060(m, a+2128, a+1032, a+1016)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eD
	goto D
Y:
	if o&4398046511104 != 0 {
		am = a + 2128
		*(*int64)(unsafe.Add(b, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
ay:
	ba = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ba
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bb
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bb
	Fn9878(m, a+2128, a+1064, a+1048)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eH
	goto D
E:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e1
	Fn10157(m, a+2128, a+856, 139696, 5170056)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bm
	goto ae
F:
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fa
	Fn8778(m, a+1816, a+792)
	b = m.M
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	if 1 < uint64(bo+-1) {
		goto az
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+1816))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto H
	}
I:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = fq
	Fn10157(m, a+2240, a+648, 268120, 5170344)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = fs
	Fn10157(m, a+2128, a+632, 111736, 5170416)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bu
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bt
	Fn8871(m, a+2128, a+616, a+600)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fw
	goto b
af:
	if V == 0 {
		goto b
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e8
	cV = Fn10003(m, a+808)
	b = m.M
	if cV == 0 {
		goto b
	}
	goto F
H:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bq
	br = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = br
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bs
	Fn9303(m, a+2208, a+760, a+744, -130334799)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fe
	Fn10157(m, a+2192, a+728, 268120, 5170200)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fg
	Fn10157(m, a+2176, a+712, 111736, 5170272)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fm
	Fn9870(m, a+2128, a+696, a+680, a+664)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fo
	goto b
az:
	if bo == 0 {
		goto I
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fc
	cW = Fn10003(m, a+776)
	b = m.M
	if cW == 0 {
		goto I
	}
	goto H
l:
	bL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bL
	goto m
k:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if fF != 0 {
		goto aA
	}
	gR = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	if base.I32_trunc_sat_f64_u(gR) == 0 {
		goto aB
	}
aA:
	Fn10117(m)
	b = m.M
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = fH
	Fn9116(m, a+2128, a+504)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
aB:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = fJ
	Fn10157(m, a+2128, a+488, 622144, 5171352)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = X
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fK
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = t
	df = *(*int32)(unsafe.Add(b, uint32(e)))
	y = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	bC = X + -1
	if 3 < uint64(bC) {
		goto r
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aC
	}
	bD = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(bD) {
		goto aD
	}
	bE = bD
aE:
	Y = bE
J:
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = Y
	fM = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = fR
	Fn9927(m, a+2128, 2, ad+7374, a+472, df, a+456, a+440, 1, a+1640)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bF
	Fn9115(m, a+2128, a+424)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bH
	Fn10116(m, a+408)
	b = m.M
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = D
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fT
	di = Fn9956(m, a+392, a+376, 0)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		goto aF
	}
aG:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fV
	Fn9957(m, a+2128, a+360)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fZ
	dl = Fn9958(m, a+344)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		goto aH
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f1
	Fn9477(m, a+2128, a+328)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = f3
aH:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bJ
	Fn5735(m, a+2128, i, a+312)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f5
	dp = Fn9956(m, a+296, a+280, 0)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		goto aG
	}
aF:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if f6 != 0 {
		goto aI
	}
	gS = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	if base.I32_trunc_sat_f64_u(gS) == 0 {
		g = w
		goto y
	}
aI:
	Fn10117(m)
	b = m.M
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f8
	Fn9116(m, a+2128, a+264)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	g = w
	goto y
ai:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = fC
	Fn9207(m, a+2160, a+536)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gQ = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	O = d + base.I32_trunc_sat_f64_u(gQ)
	c9 = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(c9) < 3 {
		goto s
	}
	da = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(da) <= 2 {
		goto s
	}
	db = *(*int32)(unsafe.Add(b, uint32(O)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+db)+16))
	if q == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(q) {
		goto aJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = q
t:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	if 1 < uint64(bB+-1) {
		goto aK
	}
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+1768))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		x = a + 2160
		B = h
		goto n
	}
	goto k
aj:
	if p&4398046511104 != 0 {
		aq = a + 2128
		*(*int64)(unsafe.Add(b, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
s:
	bA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bA
	goto t
aJ:
	if q&4398046511104 != 0 {
		ar = a + 1768
		*(*int64)(unsafe.Add(b, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto t
aK:
	as = a + 2160
	if bB == 0 {
		x = as
		B = h
		goto n
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = fE
	dc = Fn10003(m, a+520)
	b = m.M
	if dc == 0 {
		x = as
		B = h
		goto n
	}
	goto k
r:
	Y = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto J
aC:
	if base.F64_ge(y, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto r
	}
aL:
	fL = Fn9997(m, y)
	b = m.M
	Y = fL
	goto J
aD:
	bE = 9221120237041090560
	goto aE
o:
	Z = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto G
al:
	if base.F64_ge(z, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto o
	}
aM:
	gd = Fn9997(m, z)
	b = m.M
	Z = gd
	goto G
am:
	bR = 9221120237041090560
	goto an
}
func Fn6191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bU, b, bV, bW, d, p, f, bX, bY, bZ, b0, ac, ad, b1, ae, af int32
	var ag, b2, b3, b4, C, ah, b5, ai, b6, aj, g, b7, b8, ak, b9, ca int32
	var al, l, cb, am, cc, cd, ce, cf, an, ao, cg, ap, aq, ch, ci, D int32
	var cj, ck, cl, cm, cn, ar, E, as, F, e, r, at, co, cp, cq, G int32
	var cr, cs, ct, au, cu, cv, cw, cx, cy, cz, av, cA, cB, aw, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, ax, cM, ay, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, az, H, cZ, c0, c1, c2, c3, aA, I int32
	var c4, c5, aB, J, c6, c7, c8, c9, da, db, dc, dd, de, K, df, dg int32
	var dh, h, di, dj, dk, dl, dm, aC, dn int32
	var c, aD, do, dp, dq, dr, aE, ds, dt, aF, aG, du, dv, aH, aI, dw int64
	var dx, dy, dz, aJ, dA, dB, dC, aK, aL, aM, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, aN, aO, L, dS, dT, aP, aQ int64
	var dU, dV, dW, dX, dY, dZ, aR, d0, d1, d2, aS, aT, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, aU, eb, ec, ed, s, N, ee, ef, eg, eh, ei, ej int64
	var aV, i, ek, el, em, O, aW, en, aX, eo, ep, aY, aZ, t, n, eq int64
	var er, es, et, o, a0, a1, eu, ev, ew, ex, ey, a2, j, ez, eA, eB int64
	var P, a3, a4, a5, a6, eC, eD, eE, eF, eG, eH, u, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, a7, eS, eT, a8, a9, Q, R, eU, eV, eW int64
	var eX, eY, eZ, ba, bb, S, T, e0, e1, e2, e3, e4, e5, v, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, w, fe, bc, bd, ff, fg, fh, fi, fj, fk int64
	var x, fl, fm, fn, fo, fp, fq, fr, fs, be, ft, fu, bf, bg, fv, fw int64
	var fx, fy, fz, fA, fB, fC, bh, fD, fE, fF, fG, fH, fI, fJ, y, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, bi, bj, fS, fT, fU, bk, bl, z, fV int64
	var fW, U, V, fX, fY, bm, bn, fZ, f0, f1, bo, bp, f2, f3, f4, bq int64
	var br, A, f5, f6, f7, f8, f9, ga, bs, bt, gb, gc, gd, ge, gf, W int64
	var gg, gh, gi, gj, gk, gl, bu, gm, gn, gp, gq, gr, gs, gt, gu, bv int64
	var bw, gv, bx, gw, X, Y, gx, gy, by, gz, gA, k, gB, gC, gD, gE int64
	var gF, gG, gH, gI, Z, gJ, gK, gL, gM, gN int64
	var gO, bz, bA, gP, gQ, gR, gS, gT, gU, gV, gW, aa, ab, bB, gX, q float64
	var gY, bC, bD, gZ, bE, g0, bF, bG, g1, bH, bI, g2, bJ, g3, bK, g4 float64
	var bL, g5, bM, bN, bO, bP, bQ, bR, B, bS, bT float64
	bU = m.G0
	b = bU - 4720
	m.G0 = b
	if 33030144 <= uint32(b+2656) {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bV-(b+2656)) < 131073 {
		goto n
	}
	Fn8678(m, b+2656)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
n:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	p = Fn10114(m, l2, 1)
	a = m.M
	f = d + p
	gO = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = gO
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto D
	}
	Fn10056(m, p)
	a = m.M
D:
	do = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dr
	Fn9886(m, b+2336, b+1840, b+1824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(aE+-1) {
		goto E
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto o
	}
p:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aH
	aI = 4694113312785301504
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aI
	dw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aH
	Fn9901(m, b+4704, b+1760, b+1744, b+1728)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 37
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(ac)
	ad = d + ac
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	gP = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aJ
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dC
	Fn9900(m, b+2640, b+1712, b+1696)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if aK == 0 {
		goto F
	}
	if aK != 7 {
		goto q
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.I32_trunc_sat_f64_u(gQ) != 0 {
		goto q
	}
F:
	aL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aL
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d+ae)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(af)
	ag = d + af
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+1120)))
	gR = *(*float64)(unsafe.Add(a, uint32(ag)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aM
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dD
	Fn10157(m, b+2576, b+1680, 487464, 5199576)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if dG&4294967167 != 67 {
		goto G
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dI
H:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if dN&4294967167 != 67 {
		goto I
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dP
J:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aO
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4694113450224254976
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694113587663208448
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aN
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = L
	Fn10143(m, b+2512, 5, b+2224)
	a = m.M
	C = Fn10106(m, 0, 2)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	b5 = *(*int32)(unsafe.Add(a, uint32(d+ah)))
	ai = d + b5
	gS = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[22]))))
	aj = 3
	Fn9120(m, b+2480, aj)
	a = m.M
	gT = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	g = d + base.I32_trunc_sat_f64_u(gT)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(b6)
	b7 = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(b7)
	b8 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = gS
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aP
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if ak != 0 {
		goto K
	}
	b9 = Fn10115(m, 682952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(b9)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aQ
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dW
	Fn9394(m, b+4704, b+1632, 2440320, b+1616)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
L:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dY
	Fn10112(m, C, 0, b+1600)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+C))) = 1
	al = 3
	Fn9120(m, b+2464, al)
	a = m.M
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	l = d + base.I32_trunc_sat_f64_u(gU)
	gV = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = gV
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dZ)
	cb = 18439
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = base.F64_convert_i32_u(C)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if am != 0 {
		goto M
	}
	cc = Fn10115(m, 682992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(cc)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aR
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d2
	Fn9394(m, b+4704, b+1584, 2440392, b+1568)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
N:
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aT
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aS
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d8
	Fn9876(m, b+4704, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
q:
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ea
	cf = Fn10129(m, b+1488, 683032, 8)
	a = m.M
	if cf == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(an)
	ao = d + an
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+32)))
	gW = *(*float64)(unsafe.Add(a, uint32(ao)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aU
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ed
	Fn9900(m, b+4704, b+1472, b+1456)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if s == 0 {
		goto P
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if s != 7 {
		N = s
		ab = aa
		goto r
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		N = s
		ab = aa
		goto r
	}
P:
	ap = 0
	aq = Fn10106(m, ap, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aq))) = ap
	N = 72
	ab = base.F64_convert_i32_u(aq)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = ab
	D = b + 2576
Q:
	ei = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ej
	cj = *(*int32)(unsafe.Add(a, _consts[48]))
	if cj != 0 {
		bB = float64(87744)
		goto R
	}
	ck = Fn9340(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bB = base.F64_convert_i32_u(ck)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = bB
	aV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aV
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aV
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = i
	em = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = em
	Fn9128(m, b+2448, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = O
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aW
	en = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = en
	aX = aW & 4294967295
	if aX == 72 {
		goto S
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ep
	Fn9115(m, b+4704, b+1344)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aY
	Fn10116(m, b+1328)
	a = m.M
S:
	ar = 0
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	gX = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	as = base.I32_trunc_sat_f64_u(gX)
	F = d + as
	e = ar
	r = ar
	t = 0
	q = float64(0)
b:
	if aX != 72 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if at <= e {
		goto d
	}
	if uint32(at) <= uint32(e) {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(co) <= uint32(e) {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cp+e<<3)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = n
f:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bw
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gv
	if base.I32_wrap_i64(bw) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(as)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gw
	Fn9424(m, b+2560, b+160, e)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
V:
	h = e + 1
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Y
	gx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	gy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gx
	Fn9886(m, b+2080, b+144, b+128)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(by+-1) {
		goto W
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		e = h
		goto b
	}
s:
	if r&1 != 0 {
		B = q
		goto X
	}
	dk = Fn10113(m, E+8179, p)
	a = m.M
	B = base.F64_convert_i32_u(dk)
X:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = k
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	gF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gI
	Fn6191(m, b+2416, b+96, dl, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Z
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gJ
	if 1 < uint64(Z+-1) {
		goto Y
	}
	aC = 1
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == aC {
		e = h
		r = aC
		t = 6
		q = B
		goto b
	}
h:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gN
	e = h
	r = 1
	t = 6
	q = B
	goto b
a:
	return
c:
	m.G0 = b + 4720
	return
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bZ == 0 {
		goto Z
	}
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aF
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dv
	Fn10004(m, l0, b+1792, b+1776)
	a = m.M
	goto c
E:
	if aE == 0 {
		goto p
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dt
	bY = Fn10003(m, b+1808)
	a = m.M
	if bY == 0 {
		goto p
	}
	goto o
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
G:
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dK
	Fn9072(m, b+4704, b+1664)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto H
I:
	dQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dR
	Fn9072(m, b+4704, b+1648)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ak)
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(am)
	goto N
O:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ef
	Fn10157(m, b+2608, b+1440, 142488, 5199648)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eh
	Fn10157(m, b+2592, b+1424, 622760, 5199720)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	D = b + 2592
	goto Q
e:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bv
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = t
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if ew != 0 {
		goto aa
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(gZ) == 0 {
		goto ab
	}
aa:
	Fn10117(m)
	a = m.M
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ey
	Fn9116(m, b+4704, b+1280)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
ab:
	cw = *(*int32)(unsafe.Add(a, _consts[48]))
	if cw != 0 {
		bE = float64(87744)
		goto ac
	}
	cx = Fn9340(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bE = base.F64_convert_i32_u(cx)
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bE
	a2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a2
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a2
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eB
	Fn9128(m, b+2624, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if P == 0 {
		goto ad
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	av = base.I32_trunc_sat_f64_u(g0)
	if P != 7 {
		goto t
	}
	if av != 0 {
		goto t
	}
ad:
	Fn10017(m, 42, 97192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = er
	Fn9207(m, b+4704, b+1312)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = et
	gY = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	G = d + base.I32_trunc_sat_f64_u(gY)
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(cr) < 3 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cs) <= 2 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+ct)+16))
	if o == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(o) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = o
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(a1+-1) {
		goto af
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		h = e
		goto g
	}
	goto d
U:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
i:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a0
	goto j
ae:
	if o&4398046511104 != 0 {
		au = b + 2096
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
af:
	if a1 == 0 {
		h = e
		goto g
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ev
	cu = Fn10003(m, b+1296)
	a = m.M
	if cu == 0 {
		h = e
		goto g
	}
	goto d
t:
	cB = Fn10113(m, E+8180, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(cB)
	aw = base.I32_wrap_i64(P)
	if aw == 81 {
		goto ag
	}
	if aw != 72 {
		goto ah
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d+av)+12))
	if cC == 0 {
		goto ai
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a3
	Fn10157(m, b+2544, b+1056, 129848, 5200008)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eF
	Fn9870(m, b+4704, b+1040, b+1024, b+1008)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eH
aj:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eP
u:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = w
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fe
	if w == 0 {
		goto v
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	ax = base.I32_trunc_sat_f64_u(g1)
	if w != 7 {
		goto ak
	}
	if ax == 0 {
		goto v
	}
ak:
	cM = Fn10113(m, E+8181, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(cM)
	ay = base.I32_wrap_i64(w)
	if ay == 81 {
		goto al
	}
	if ay != 72 {
		goto am
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d+ax)+12))
	if cN == 0 {
		goto an
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	Fn10157(m, b+2496, b+736, 97256, 5200224)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fk
	Fn9870(m, b+2528, b+720, b+704, b+688)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
ao:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fq
w:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fR
	Fn6174(m, b+2384, b+560)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bi = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bi
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bJ
	H = d + az
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	g3 = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fU
	Fn9900(m, b+4704, b+544, b+528)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bl
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = z
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	Fn6190(m, b+2560, c0, b+512, b+496)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fW
	Fn10157(m, b+4704, b+480, 682592, 5200368)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fY
	Fn6173(m, b+2352, b+464, b+448)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bm = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bm
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bK
	I = d + aA
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(I)+64)))
	g4 = *(*float64)(unsafe.Add(a, uint32(I)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bn
	c4 = *(*int32)(unsafe.Add(a, uint32(I)))
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f1
	Fn6192(m, b+4704, c4, b+432, b+416)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bo = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bo
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = base.F64_convert_i32_u(aB)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bL
	J = d + aB
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	g5 = *(*float64)(unsafe.Add(a, uint32(J)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f4
	Fn9900(m, b+4704, b+400, b+384)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = br
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = A
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	Fn6190(m, b+2560, c7, b+368, b+352)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if c9 == 0 {
		goto ap
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f8
	Fn9166(m, b+4704, b+336, 682592, b+320, 5201160, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ga
	bs = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bt
	gb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	Fn9901(m, b+4704, b+304, b+288, b+272)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gf
	W = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = W
	if 1 < uint64(W+-1) {
		goto aq
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto k
	}
x:
	df = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if df == 0 {
		goto ar
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto c
y:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fd
	goto u
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = v
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = v
	Fn9052(m, b+4704, b+1104, b+1088, b+1072)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fb
	goto y
ah:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	Fn10157(m, b+4704, b+944, 129848, 6281376)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = S
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e3
	Fn9870(m, b+4704, b+928, b+912, b+896)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e5
	goto u
ag:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eR
	Fn8778(m, b+1968, b+1200)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(a7+-1) {
		goto as
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto z
	}
	goto l
ai:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = u
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = u
	Fn8724(m, b+4704, b+992, b+976, b+960)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eN
	goto aj
z:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a8
	Fn10157(m, b+4704, b+1168, 129848, 5200080)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Q
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eX
	Fn9870(m, b+4704, b+1152, b+1136, b+1120)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eZ
	goto y
as:
	if a7 == 0 {
		goto l
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eT
	cG = Fn10003(m, b+1184)
	a = m.M
	if cG == 0 {
		goto l
	}
	goto z
A:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fP
	goto w
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = y
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	Fn9106(m, b+2528, b+784, b+768, b+752)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto A
v:
	Fn10017(m, 42, 97192)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fC
	Fn10157(m, b+4704, b+624, 97256, 6281448)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = g2
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fH
	Fn9870(m, b+4704, b+608, b+592, b+576)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fJ
	goto w
al:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fs
	Fn8778(m, b+1920, b+880)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(be+-1) {
		goto at
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto B
	}
	goto m
an:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = x
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	Fn8733(m, b+2528, b+672, b+656, b+640)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto ao
B:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bf
	Fn10157(m, b+2496, b+848, 97256, 5200296)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fA
	Fn9870(m, b+2528, b+832, b+816, b+800)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto A
at:
	if be == 0 {
		goto m
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fu
	cR = Fn10003(m, b+864)
	a = m.M
	if cR == 0 {
		goto m
	}
	goto B
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gl
	Fn6172(m, b+4704, b+240, b+224)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if 1 < uint64(bu+-1) {
		goto au
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	bP = float64(0)
	K = base.F64_gt(bO, bP) | base.F64_lt(bO, bP) ^ 1
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(K)
	goto x
aq:
	if W == 0 {
		goto k
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gh
	dc = Fn10003(m, b+256)
	a = m.M
	if dc != 0 {
		goto x
	}
	goto k
au:
	if base.B2i32(bu == 0) != 0 {
		K = 1
		goto C
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gn
	de = Fn10003(m, b+208)
	a = m.M
	K = base.B2i32(de == 0)
	goto C
ar:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gu
	goto c
W:
	if by == 0 {
		goto s
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gA
	dj = Fn10003(m, b+112)
	a = m.M
	if dj != 0 {
		e = h
		goto b
	}
	goto s
Y:
	if Z == 0 {
		goto h
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b))) = gL
	dn = Fn10003(m, b)
	a = m.M
	if dn != 0 {
		e = h
		r = 1
		t = 6
		q = B
		goto b
	}
	goto h
	goto h
}
func Fn8083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c9, b, da, db, as, c, v, dc, w, I, dd, at, au, av, de, df int32
	var dg, dh, di, dj, aw, ax, ay, az, dk, dl, dm, aA, aB, aC, aD, x int32
	var dn, y, J, do, aE, aF, aG, dp, dq, dr, ds, dt, aH, aI, aJ, du int32
	var aK, dv, dw, dx, dy, dz, aL, aM, aN, aO, dA, aP, dB, dC, aQ, aR int32
	var aS, z, dD, A, K, dE, aT, aU, aV, dF, dG, aW, B, dH, C, L int32
	var dI, aX, aY, aZ, dJ, dK, dL, dM, a0, a1, a2, dN, dO, a3, a4, a5 int32
	var dP, dQ, a6, a7, a8, dR, dS, a9, ba, bb, dT, dU, bc, bd, be, dV int32
	var dW, bf, bg, bh, dX, dY, bi, bj, bk, dZ, d0, d1, d2, d3, bl, bm int32
	var bn, bo, D, d4, E, N, d5, bp, bq, br, d6, d7, bs, d8, F, d9 int32
	var bt, ea, eb, ec, ed, ee, ef, bu, bv, bw, eg, bx, G, eh, H, O int32
	var ei, by, bz, bA, ej, ek int32
	var d, el, em, en, eo, bB, bC, ep, eq, er, es, et, eu, ev, ew, bD int64
	var ex, ey, ez, eA, e, u, eB, eC, bE, bF, eD, eE, eF, eG, bG, bH int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, P, Q, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bI, bJ, e5, e6, bK, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, bL, ff, fg, fh, bM, bN, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, bO int64
	var bP, fA, fB, fC, fD, bQ, bR, fE, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, bS, bT, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, R, S, f4, f5, f6, f7, f8, f9, bU, bV, bW, ga, gb int64
	var gc, gd, ge, gf, gg, gh, bX, bY, gi, gj, gk, gl, gm, gn, bZ, b0 int64
	var b1, gp, gq, gr, gs, gt, gu, gv, gw, b2, b3, gx, gy, gz, gA, gB int64
	var gC, b4, b5, b6, gD, gE, gF, gG, gH, gI, gJ, gK, b7, b8, gL, gM int64
	var gN, gO, gP, gQ, b9, ca, cb, gR, gS, gT, gU, gV, gW, gX, gY, cc int64
	var gZ, g0, g1, g2, cd, ce, g3, g4, g5, g6, T, cf, cg, ch, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, U, V, ci, hh, hi, cj, hj, hk int64
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, ck, hC, hD, cl, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, W, X, hS, hT, hU, hV, hW, hX, cm int64
	var hY, hZ, cn, co, f, cp, Y, cq, cr, cs, h0, g, ct, Z, cu, cv float64
	var aa, cw, h1, h2, h, cx, ab, cy, h3, i, cz, ac, cA, j, cB, cC float64
	var h4, cD, ad, cE, cF, ae, cG, h5, h6, h7, h8, k, cH, af, cI, h9 float64
	var l, cJ, ag, cK, cL, ah, cM, n, cN, ai, cO, ia, o, cP, aj, cQ float64
	var cR, ak, cS, p, cT, al, cU, ib, q, cV, am, cW, cX, an, cY, r float64
	var cZ, ao, c0, c1, c2, ic, s, c3, ap, c4, c5, aq, c6, id, ie, ig float64
	var ih, ii, t, c7, ar, c8, ij, ik float64
	c9 = m.G0
	b = c9 - 4160
	m.G0 = b
	if 33030144 <= uint32(b+2112) {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(da-(b+2112)) < 131073 {
		goto d
	}
	Fn8678(m, b+2112)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
d:
	d = 0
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
	as = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	hY = *(*float64)(unsafe.Add(a, uint32(l2)))
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if el == 7 {
		goto p
	}
	v = as
q:
	if v == 0 {
		w = as
		goto r
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dc
r:
	if w == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[49])))
	if int32(uint32(I)>>16) != w {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	at = c + dd
	au = I & 65535
	av = au << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = em
	hZ = *(*float64)(unsafe.Add(a, uint32(at+av+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = hZ
s:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bB
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eq
	Fn9881(m, b+2096, b+1632, b+1616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = es
	Fn10157(m, b+2080, b+1600, 289520, 3274656)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ew
	Fn9900(m, b+2048, b+1584, b+1568)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(bD+-1) {
		goto t
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) != 1 {
		goto c
	}
f:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eA
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = e & 4294967295
	if u == 4 {
		goto u
	}
	if e == 1 {
		aw = l4
		goto v
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eC
	Fn9067(m, b+1936, b+1536)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aw = b + 1936
v:
	f = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	az = ay & 4096
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(az)
	if az == 0 {
		goto y
	}
z:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	cf = T & 4294967295
	if cf != 4 {
		goto A
	}
	cg = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ch
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ch
	Fn9070(m, b+1936, 6, b+1456, b+1440)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ha
	ic = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	aq = ic
B:
	c6 = float64(0)
	if base.F64_gt(aq, c6)|base.F64_lt(aq, c6) != 1 {
		goto C
	}
	bo = 0
	id = *(*float64)(unsafe.Add(a, uint32(l2)))
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hd == 7 {
		goto D
	}
	D = bo
E:
	if D == 0 {
		E = bo
		goto F
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = d4
F:
	if E == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[50])))
	if int32(uint32(N)>>16) != E {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bp = c + d5
	bq = N & 65535
	br = bq << 3
	he = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = he
	ie = *(*float64)(unsafe.Add(a, uint32(bp+br+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = ie
G:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = U
	Fn10157(m, b+2000, b+1408, 245448, 3274800)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bs = c + l1
	ig = *(*float64)(unsafe.Add(a, uint32(bs)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = ig
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ci
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hh
	Fn10157(m, b+1968, b+1392, 238328, 3274872)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ih = *(*float64)(unsafe.Add(a, uint32(l3)))
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+1952, 2)
	a = m.M
	ii = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	F = c + base.I32_trunc_sat_f64_u(ii)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(hi)
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = ih
	d9 = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(d9)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if bt != 0 {
		goto H
	}
	ea = Fn10115(m, 289592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(ea)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cj
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hl
	Fn9394(m, b+1936, b+1376, 2218848, b+1360)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
I:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hv
	Fn9933(m, b+1936, b+1344, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
C:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hx
	Fn10157(m, b+1936, b+1264, 289520, 3274944)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hB
	if cf != 4 {
		goto J
	}
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ck
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hD
	cl = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ck
	Fn9070(m, b+2016, 7, b+1232, b+1216)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
K:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hI
	Fn9901(m, b+1936, b+1200, b+1184, b+1168)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hN
	bx = 0
	ij = *(*float64)(unsafe.Add(a, uint32(l2)))
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hO == 7 {
		goto L
	}
	G = bx
M:
	if G == 0 {
		H = bx
		goto N
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = eh
N:
	if H == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[52])))
	if int32(uint32(O)>>16) != H {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	by = c + ei
	bz = O & 65535
	bA = bz << 3
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hP
	ik = *(*float64)(unsafe.Add(a, uint32(by+bA+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = ik
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = W
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hS
	hW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hX
	Fn9876(m, b+1936, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
b:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
	m.G0 = b + 4160
	return
a:
	return
p:
	v = base.I32_trunc_sat_f64_u(hY)
	goto q
e:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eo
	Fn9162(m, b+1936, b+1648, 261408, 3274584)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto s
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	goto f
t:
	if bD == 0 {
		goto c
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ey
	di = Fn10003(m, b+1552)
	a = m.M
	if di != 0 {
		goto f
	}
	goto c
j:
	cw = float64(0)
	if base.F64_gt(aa, cw)|base.F64_lt(aa, cw) != 1 {
		goto O
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eO
	aD = 0
	h1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eP == 7 {
		goto P
	}
	x = aD
Q:
	if x == 0 {
		y = aD
		goto R
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dn
R:
	if y == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[53])))
	if int32(uint32(J)>>16) != y {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aE = c + do
	aF = J & 65535
	aG = aF << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eQ
	h2 = *(*float64)(unsafe.Add(a, uint32(aE+aG+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = h2
S:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = P
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eT
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eY
	Fn9876(m, b+1936, b+1024, b+1008, b+992, b+976)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e0
	Fn10157(m, b+1936, b+960, 289520, 3275160)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e4
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if base.I32_wrap_i64(bI) != 4 {
		goto T
	}
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bJ
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e6
	bK = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bJ
	Fn9070(m, b+2016, 7, b+928, b+912)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
U:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fb
	Fn9901(m, b+1936, b+896, b+880, b+864)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
y:
	if e == 1 {
		aA = l4
		goto V
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eM
	Fn9067(m, b+1936, b+1520)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aA = b + 1936
V:
	g = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	cv = base.F64_convert_i32_u(aC & 1024)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cv
	aa = cv
	goto j
u:
	bE = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bF
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bF
	Fn9070(m, b+1936, 6, b+1504, b+1488)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eG
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto z
	}
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bG
	bH = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bH
	eH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eH
	Fn9070(m, b+1936, 6, b+1072, b+1056)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eK
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	aa = h0
	goto j
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ax = 0
		goto Y
	}
	cp = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), cp)), f)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto Z
	}
	cq = Y
aa:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cq))
Y:
	ay = ax
	goto x
Z:
	cq = base.F64_add(Y, cp)
	goto aa
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aB = 0
		goto ab
	}
	ct = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ct)), g)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto ac
	}
	cu = Z
ad:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cu))
ab:
	aC = aB
	goto X
ac:
	cu = base.F64_add(Z, ct)
	goto ad
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(l1)
	aK = c + l1
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+1056)))
	h3 = *(*float64)(unsafe.Add(a, uint32(aK)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ff
	Fn10157(m, b+2032, b+848, 376, 3275232)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fh
	Fn8763(m, b+1824, b+832)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bM
	bN = 4688234017953153024
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bM
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fl
	Fn9218(m, b+2016, b+816, b+800, b+784)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fv
	Fn9933(m, b+1936, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if u == 4 {
		goto ae
	}
	if e == 1 {
		aL = l4
		goto af
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fx
	Fn9067(m, b+1936, b+688)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aL = b + 1936
af:
	i = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	aO = aN & 2
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aO)
	if aO == 0 {
		goto l
	}
	if e == 1 {
		aP = l4
		goto ai
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fz
	Fn9067(m, b+1936, b+672)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aP = b + 1936
ai:
	j = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	cF = base.F64_convert_i32_u(aR & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = cF
	ae = cF
al:
	cG = float64(0)
	if base.F64_gt(ae, cG)|base.F64_lt(ae, cG) != 0 {
		goto am
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fJ
	aS = 0
	h5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fK == 7 {
		goto an
	}
	z = aS
ao:
	if z == 0 {
		A = aS
		goto ap
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dD
ap:
	if A == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[54])))
	if int32(uint32(K)>>16) != A {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aT = c + dE
	aU = K & 65535
	aV = aU << 3
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fL
	h6 = *(*float64)(unsafe.Add(a, uint32(aT+aV+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = h6
aq:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fO
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fX
	Fn9924(m, b+1936, b+576, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fZ
	aW = 0
	h7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f0 == 7 {
		goto ar
	}
	B = aW
as:
	if B == 0 {
		C = aW
		goto at
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dH
at:
	if C == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[55])))
	if int32(uint32(L)>>16) != C {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aX = c + dI
	aY = L & 65535
	aZ = aY << 3
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f1
	h8 = *(*float64)(unsafe.Add(a, uint32(aX+aZ+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = h8
au:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f4
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f9
	Fn9876(m, b+1936, b+464, b+448, b+432, b+416)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
am:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if base.I32_wrap_i64(bU) != 4 {
		goto av
	}
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bW
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bW
	Fn9070(m, b+1936, 7, b+384, b+368)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gd
aw:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gh
	if u != 4 {
		goto l
	}
ax:
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bX
	bY = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bY
	gi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gi
	Fn9070(m, b+1936, 6, b+336, b+320)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gl
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	ah = h9
ay:
	cM = float64(0)
	if base.F64_gt(ah, cM)|base.F64_lt(ah, cM) != 1 {
		goto az
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if base.I32_wrap_i64(bZ) != 4 {
		goto aA
	}
	b0 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b0
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b1
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	Fn9070(m, b+1936, 7, b+288, b+272)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gs
aB:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gw
az:
	if u != 4 {
		goto aC
	}
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b2
	b3 = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b3
	gx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gx
	Fn9070(m, b+1936, 6, b+240, b+224)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gA
	ia = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	ak = ia
aD:
	cS = float64(0)
	if base.F64_gt(ak, cS)|base.F64_lt(ak, cS) != 1 {
		goto aE
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if base.I32_wrap_i64(b4) != 4 {
		goto aF
	}
	b5 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b6
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	Fn9070(m, b+1936, 7, b+192, b+176)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gG
aG:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gK
aE:
	if u != 4 {
		goto aH
	}
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b7
	b8 = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b8
	gL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gL
	Fn9070(m, b+1936, 6, b+144, b+128)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gO
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	an = ib
aI:
	cY = float64(0)
	if base.F64_gt(an, cY)|base.F64_lt(an, cY) != 1 {
		goto aJ
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if base.I32_wrap_i64(b9) != 4 {
		goto aK
	}
	ca = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ca
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cb
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	Fn9070(m, b+1936, 7, b+96, b+80)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gU
aL:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gY
aJ:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(cc+-1) {
		goto aM
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto o
	}
	goto b
P:
	x = base.I32_trunc_sat_f64_u(h1)
	goto Q
k:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eS
	Fn9162(m, b+1936, b+1040, 261808, 3275088)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto S
T:
	if bI == 1 {
		aH = b + 2064
		goto aN
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e8
	Fn9067(m, b+1936, b+944)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aH = b + 1936
aN:
	h = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(aJ | 16)
	goto U
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aI = 0
		goto aQ
	}
	cx = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), cx)), h)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto aR
	}
	cy = ab
aS:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cy))
aQ:
	aJ = aI
	goto aP
aR:
	cy = base.F64_add(ab, cx)
	goto aS
l:
	if e == 1 {
		a3 = l4
		goto aT
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gn
	Fn9067(m, b+1936, b+352)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a3 = b + 1936
aT:
	l = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aU
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	cL = base.F64_convert_i32_u(a5 & 256)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cL
	ah = cL
	goto ay
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aQ = 0
		goto aW
	}
	cD = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cD)), j)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aX
	}
	cE = ad
aY:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cE))
aW:
	aR = aQ
	goto ak
ae:
	bO = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bO
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bP
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bP
	Fn9070(m, b+1936, 6, b+656, b+640)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fD
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) != 1 {
		goto ax
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bQ
	bR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bR
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fE
	Fn9070(m, b+1936, 6, b+624, b+608)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fH
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ae = h4
	goto al
ag:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aM = 0
		goto aZ
	}
	cz = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cz)), i)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto a0
	}
	cA = ac
a1:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cA))
aZ:
	aN = aM
	goto ah
a0:
	cA = base.F64_add(ac, cz)
	goto a1
aX:
	cE = base.F64_add(ad, cD)
	goto aY
an:
	z = base.I32_trunc_sat_f64_u(h5)
	goto ao
m:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fN
	Fn9162(m, b+1936, b+592, 261776, 3275304)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aq
ar:
	B = base.I32_trunc_sat_f64_u(h7)
	goto as
n:
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f3
	Fn9162(m, b+1936, b+480, 261808, 3275376)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto au
av:
	if bU == 1 {
		a0 = b + 2064
		goto a2
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gf
	Fn9067(m, b+1936, b+400)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a0 = b + 1936
a2:
	k = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_s(a2 | 1)
	goto aw
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		a1 = 0
		goto a5
	}
	cH = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cH)), k)
	if base.F64_lt(af, float64(0)) != 0 {
		goto a6
	}
	cI = af
a7:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cI))
a5:
	a2 = a1
	goto a4
a6:
	cI = base.F64_add(af, cH)
	goto a7
aU:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		a4 = 0
		goto a8
	}
	cJ = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cJ)), l)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto a9
	}
	cK = ag
ba:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
a8:
	a5 = a4
	goto aV
a9:
	cK = base.F64_add(ag, cJ)
	goto ba
aA:
	if bZ == 1 {
		a6 = b + 2064
		goto bb
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gu
	Fn9067(m, b+1936, b+304)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	a6 = b + 1936
bb:
	n = *(*float64)(unsafe.Add(a, uint32(a6)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_s(a8 | 2)
	goto aB
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		a7 = 0
		goto be
	}
	cN = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cN)), n)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bf
	}
	cO = ai
bg:
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
be:
	a8 = a7
	goto bd
bf:
	cO = base.F64_add(ai, cN)
	goto bg
aC:
	if e == 1 {
		a9 = l4
		goto bh
	}
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gC
	Fn9067(m, b+1936, b+256)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	a9 = b + 1936
bh:
	o = *(*float64)(unsafe.Add(a, uint32(a9)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto bi
	}
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	cR = base.F64_convert_i32_u(bb & 512)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cR
	ak = cR
	goto aD
bi:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ba = 0
		goto bk
	}
	cP = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cP)), o)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto bl
	}
	cQ = aj
bm:
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cQ))
bk:
	bb = ba
	goto bj
bl:
	cQ = base.F64_add(aj, cP)
	goto bm
aF:
	if b4 == 1 {
		bc = b + 2064
		goto bn
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gI
	Fn9067(m, b+1936, b+208)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bc = b + 1936
bn:
	p = *(*float64)(unsafe.Add(a, uint32(bc)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto bo
	}
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_s(be | 4)
	goto aG
bo:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bd = 0
		goto bq
	}
	cT = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cT)), p)
	if base.F64_lt(al, float64(0)) != 0 {
		goto br
	}
	cU = al
bs:
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
bq:
	be = bd
	goto bp
br:
	cU = base.F64_add(al, cT)
	goto bs
aH:
	if e == 1 {
		bf = l4
		goto bt
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gQ
	Fn9067(m, b+1936, b+160)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bf = b + 1936
bt:
	q = *(*float64)(unsafe.Add(a, uint32(bf)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bu
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	cX = base.F64_convert_i32_u(bh & 128)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cX
	an = cX
	goto aI
bu:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bg = 0
		goto bw
	}
	cV = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cV)), q)
	if base.F64_lt(am, float64(0)) != 0 {
		goto bx
	}
	cW = am
by:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cW))
bw:
	bh = bg
	goto bv
bx:
	cW = base.F64_add(am, cV)
	goto by
aK:
	if b9 == 1 {
		bi = b + 2064
		goto bz
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gW
	Fn9067(m, b+1936, b+112)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bi = b + 1936
bz:
	r = *(*float64)(unsafe.Add(a, uint32(bi)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_s(bk | 8)
	goto aL
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bj = 0
		goto bC
	}
	cZ = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cZ)), r)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto bD
	}
	c0 = ao
bE:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c0))
bC:
	bk = bj
	goto bB
bD:
	c0 = base.F64_add(ao, cZ)
	goto bE
o:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g2
	Fn10157(m, b+1936, b+48, 289520, 3275448)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g3
	Fn9901(m, b+1936, b+32, b+16, b)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto b
aM:
	if cc == 0 {
		goto b
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g0
	dZ = Fn10003(m, b+64)
	a = m.M
	if dZ == 0 {
		goto b
	}
	goto o
A:
	if T == 1 {
		bl = b + 2064
		goto bF
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hc
	Fn9067(m, b+1936, b+1472)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bl = b + 1936
bF:
	s = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bG
	}
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	c5 = base.F64_convert_i32_u(bn & 32)
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = c5
	aq = c5
	goto B
bG:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bm = 0
		goto bI
	}
	c3 = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), c3)), s)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto bJ
	}
	c4 = ap
bK:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c4))
bI:
	bn = bm
	goto bH
bJ:
	c4 = base.F64_add(ap, c3)
	goto bK
D:
	D = base.I32_trunc_sat_f64_u(id)
	goto E
g:
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hg
	Fn9162(m, b+1936, b+1424, 221424, 3274728)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(bt)
	goto I
J:
	if T == 1 {
		bu = b + 2064
		goto bL
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hF
	Fn9067(m, b+1936, b+1248)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bu = b + 1936
bL:
	t = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bM
	}
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(bw | 32)
	goto K
bM:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bv = 0
		goto bO
	}
	c7 = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), c7)), t)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto bP
	}
	c8 = ar
bQ:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c8))
bO:
	bw = bv
	goto bN
bP:
	c8 = base.F64_add(ar, c7)
	goto bQ
L:
	G = base.I32_trunc_sat_f64_u(ij)
	goto M
h:
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hR
	Fn9162(m, b+1936, b+1152, 261808, 3275016)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ca, b, cb, cc, X, Y, c, e, cd, ce, Z, f, cf, g, D, cg int32
	var aa, ab, ac, ch, ci, ad, h, cj, i, E, ck, ae, af, ag, cl, cm int32
	var cn, co, cp, cq, cr, ah, j, cs, k, F, ct, ai, aj, ak, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, al, l, cI, n int32
	var G, cJ, am, an, ao, cK, cL, cM, cN, cO, o, cP, ap, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, aq, p, c1, q, H, c2, ar, as int32
	var at, c3, c4, c5, c6, au, r, c7, s, I, c8, av, aw, ax, c9, ay int32
	var t, da, u, J, db, az, aA, aB, dc, dd, de, df, dg, dh, di, aC int32
	var v, dj, w, K, dk, aD, aE, aF, dl, dm, dn, aG, x, do, y, L int32
	var dp, aH, aI, aJ, dq, dr, z, A, aK, ds, aL, B, dt, C, N, du int32
	var aM, aN, aO, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var d, aP, aQ, aR, dF, dG, dH, dI, aS, aT, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, O, P, aU, aV, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aW, aX, aY, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, aZ, eq, er, a0 int64
	var a1, a2, a3, es, et, eu, ev, a4, a5, ew, ex, ey, ez, eA, eB, eC int64
	var eD, a6, a7, a8, a9, eE, eF, eG, eH, ba, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, bb, bc, bd, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, be, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, bf, fh, fi, bg, bh, bi, bj, fj, fk, fl, fm, bk, bl, bm, bn int64
	var fn, fo, fp, fq, fr, fs, bo, bp, bq, br, ft, fu, fv, fw, fx, fy int64
	var fz, fA, Q, R, bs, bt, fB, fC, bu, bv, fD, fE, bw, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, bx, by, fP, fQ, fR, fS, bz, bA, bB int64
	var bC, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var f8, f9, ga, bD, bE, gb, gc, gd, ge, gf, gg, S, T, bF, bG, gh int64
	var gi, gj, gk, bH, bI, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, U, V, bJ, bK, gy, gz, gA, gB, gC, gD, gE, gF, bL, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, bM, bN, bO, bP, gP, gQ, bQ, gR, gS int64
	var gT, gU, gV, gW, bR, bS, bT, gX, bU, bV, gY, gZ, bW, bX, bY, bZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7 int64
	var W, g8, g9, ha, hb, hc, hd, he, b0, b1, b2, b3, hf, hg, hh, hi float64
	var hj, b4, b5, hk, hl, b6, b7, hm, hn, ho, hp, hq, hr, hs, ht, hu float64
	var hv, hw, b8, b9, hx float64
	ca = m.G0
	b = ca - 4304
	m.G0 = b
	if 33030144 <= uint32(b+2256) {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cb-(b+2256)) < 131073 {
		goto d
	}
	Fn8678(m, b+2256)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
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
	X = 0
	Y = Fn10106(m, X, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Y)
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = X
	aP = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aQ
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	e = c + l1
	Fn8869(m, b+2240, b+1696, b+1680, b+1664)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	W = base.F64_convert_i32_u(l1)
e:
	Z = 0
	g8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto w
	}
	f = Z
x:
	if f == 0 {
		g = Z
		goto y
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = cf
y:
	if g == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+3475968+g<<2&28)))
	if int32(uint32(D)>>16) != g {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aa = c + cg
	ab = D & 65535
	ac = ab << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dG
	g9 = *(*float64)(unsafe.Add(a, uint32(aa+ac+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = g9
z:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aS
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dK
	Fn9881(m, b+2208, b+1632, b+1616)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dO
	ad = 0
	ha = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto A
	}
	h = ad
B:
	if h == 0 {
		i = ad
		goto C
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cj
C:
	if i == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3476040+i<<2&28)))
	if int32(uint32(E)>>16) != i {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ae = c + ck
	af = E & 65535
	ag = af << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dQ
	hb = *(*float64)(unsafe.Add(a, uint32(ae+ag+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hb
D:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = O
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aU
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = O
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dT
	Fn9870(m, b+2128, b+1584, b+1568, b+1552)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if cn == 0 {
		goto E
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dY
	Fn9166(m, b+2112, b+1536, 130592, b+1520, 3476112, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d0
	Fn10157(m, b+2192, b+1504, 130592, 3476184)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d2
	Fn10157(m, b+2176, b+1488, 368, 3476256)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d4
	cr = Fn10129(m, b+1472, 97528, 4)
	a = m.M
	if cr != 0 {
		goto F
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d6
	ah = 0
	hc = *(*float64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 7 {
		goto G
	}
	j = ah
H:
	if j == 0 {
		k = ah
		goto I
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cs
I:
	if k == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3476328+k<<2&28)))
	if int32(uint32(F)>>16) != k {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ai = c + ct
	aj = F & 65535
	ak = aj << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d8
	hd = *(*float64)(unsafe.Add(a, uint32(ai+ak+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hd
J:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = W
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	he = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aY
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	Fn10157(m, b+2080, b+1440, 236320, 3476400)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ef
	Fn10157(m, b+2048, b+1424, 130592, 3476472)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ei
	Fn9876(m, b+1952, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
F:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ep
	Fn8778(m, b+1920, b+1344)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(aZ+-1) {
		goto K
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto i
	}
j:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eD
	Fn10157(m, b+1952, b+1200, 130592, 3476688)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a6
	Fn10157(m, b+1952, b+1184, 368, 3476760)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a9
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a8
	Fn8803(m, b+1952, b+1168, b+1152)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eH
L:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(ba+-1) {
		goto M
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto k
	}
b:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fg
	Fn8778(m, b+1872, b+928)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(bf+-1) {
		goto N
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto l
	}
m:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fs
	Fn10157(m, b+1952, b+784, 130592, 3477336)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bo
	Fn10157(m, b+1952, b+768, 368, 3477408)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = br
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	Fn8871(m, b+1952, b+752, b+736)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
O:
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fw
	aq = 0
	hk = *(*float64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fx == 7 {
		goto P
	}
	p = aq
Q:
	if p == 0 {
		q = aq
		goto R
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = c1
R:
	if q == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3477480+q<<2&28)))
	if int32(uint32(H)>>16) != q {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ar = c + c2
	as = H & 65535
	at = as << 3
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fy
	hl = *(*float64)(unsafe.Add(a, uint32(ar+at+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hl
S:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Q
	bs = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	Fn9870(m, b+1952, b+704, b+688, b+672)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bu
	bv = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bv
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bv
	Fn9906(m, b+1824, b+656, b+640)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bw+-1) {
		goto T
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto o
	}
p:
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gW
	Fn10155(m, b+1952, b+128, 245448, 3477552, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bS
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	hx = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gX
	Fn10157(m, b+1952, b+112, 236360, 3477624)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bU
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gZ
	Fn10155(m, b+1952, b+96, 245536, 3477696, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	Fn10157(m, b+1952, b+80, 262944, 3477768)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	Fn9876(m, b+1792, b+64, b+48, b+32, b+16)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b))) = g7
	Fn10015(m, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
U:
	Fn10017(m, 42, 96824)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = b + 4304
	return
w:
	f = base.I32_trunc_sat_f64_u(g8)
	goto x
f:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dI
	Fn9162(m, b+1952, b+1648, 244960, 3475968)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto z
A:
	h = base.I32_trunc_sat_f64_u(ha)
	goto B
g:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dS
	Fn9162(m, b+1952, b+1600, 269720, 3476040)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto D
E:
	Fn10017(m, 42, 96824)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	j = base.I32_trunc_sat_f64_u(hc)
	goto H
h:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ea
	Fn9162(m, b+1952, b+1456, 245448, 3476328)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto J
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = a1
	a2 = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a3
	Fn9303(m, b+2160, b+1312, b+1296, -1535856657)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = et
	Fn10157(m, b+2144, b+1280, 130592, 3476544)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ev
	Fn10157(m, b+1952, b+1264, 368, 3476616)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a5
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a4
	Fn9870(m, b+1952, b+1248, b+1232, b+1216)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eB
	goto L
K:
	if aZ == 0 {
		goto j
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = er
	cy = Fn10003(m, b+1328)
	a = m.M
	if cy == 0 {
		goto j
	}
	goto i
k:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eL
	al = 0
	hf = *(*float64)(unsafe.Add(a, uint32(l2)))
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eM == 7 {
		goto W
	}
	l = al
X:
	if l == 0 {
		n = al
		goto Y
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cI
Y:
	if n == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3476832+n<<2&28)))
	if int32(uint32(G)>>16) != n {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	am = c + cJ
	an = G & 65535
	ao = an << 3
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eN
	hg = *(*float64)(unsafe.Add(a, uint32(am+ao+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hg
Z:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = W
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	hh = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bd
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eQ
	Fn10157(m, b+2096, b+1104, 236392, 3476904)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	Fn10157(m, b+2064, b+1088, 130592, 3476976)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eY
	Fn10157(m, b+2032, b+1072, 130592, 3477048)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e0
	Fn10157(m, b+1952, b+1056, 368, 3477120)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	hi = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	Fn9120(m, b+2016, 2)
	a = m.M
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	o = c + base.I32_trunc_sat_f64_u(hj)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(e1)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = hi
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cP)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if ap != 0 {
		goto aa
	}
	cQ = Fn10115(m, 296488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(cQ)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = be
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e4
	Fn9394(m, b+1952, b+1040, 2222376, b+1024)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
ab:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e7
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fe
	Fn9933(m, b+1952, b+1008, b+992, b+976, b+960, b+944)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
M:
	if ba == 0 {
		goto b
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eJ
	cH = Fn10003(m, b+1136)
	a = m.M
	if cH == 0 {
		goto b
	}
	goto k
W:
	l = base.I32_trunc_sat_f64_u(hf)
	goto X
q:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eP
	Fn9162(m, b+1952, b+1120, 245448, 3476832)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ap)
	goto ab
l:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bh
	bi = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bj
	Fn9303(m, b+1952, b+896, b+880, -130334799)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fm
	Fn10157(m, b+1952, b+864, 130592, 3477192)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	Fn10157(m, b+1952, b+848, 368, 3477264)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bn
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	Fn9870(m, b+1952, b+832, b+816, b+800)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto O
N:
	if bf == 0 {
		goto m
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fi
	cT = Fn10003(m, b+912)
	a = m.M
	if cT == 0 {
		goto m
	}
	goto l
P:
	p = base.I32_trunc_sat_f64_u(hk)
	goto Q
n:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fA
	Fn9162(m, b+1952, b+720, 268080, 3477480)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto S
o:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fK
	au = 0
	hm = *(*float64)(unsafe.Add(a, uint32(l2)))
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fL == 7 {
		goto ac
	}
	r = au
ad:
	if r == 0 {
		s = au
		goto ae
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = c7
ae:
	if s == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3477840+s<<2&28)))
	if int32(uint32(I)>>16) != s {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	av = c + c8
	aw = I & 65535
	ax = aw << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fM
	hn = *(*float64)(unsafe.Add(a, uint32(av+ax+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hn
af:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bx
	ay = 0
	ho = *(*float64)(unsafe.Add(a, uint32(l2)))
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fP == 7 {
		goto ag
	}
	t = ay
ah:
	if t == 0 {
		u = ay
		goto ai
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = da
ai:
	if u == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3477912+u<<2&28)))
	if int32(uint32(J)>>16) != u {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	az = c + db
	aA = J & 65535
	aB = aA << 3
	fQ = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fQ
	hp = *(*float64)(unsafe.Add(a, uint32(az+aB+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hp
aj:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	Fn10157(m, b+1952, b+576, 3152, 3477984)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bC
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fV
	Fn9870(m, b+1952, b+560, b+544, b+528)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fY
	df = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if df == 0 {
		goto U
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f2
	Fn9166(m, b+1952, b+512, 3152, b+496, 3478056, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f6
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	dh = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hq))+12))
	if dh == 0 {
		goto ak
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ga
	Fn10157(m, b+1952, b+480, 111680, 3478128)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bD
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gc
	aC = 0
	hr = *(*float64)(unsafe.Add(a, uint32(l2)))
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gd == 7 {
		goto al
	}
	v = aC
am:
	if v == 0 {
		w = aC
		goto an
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dj
an:
	if w == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3478200+w<<2&28)))
	if int32(uint32(K)>>16) != w {
		goto t
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aD = c + dk
	aE = K & 65535
	aF = aE << 3
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ge
	hs = *(*float64)(unsafe.Add(a, uint32(aD+aF+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hs
ao:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = S
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bF
	bG = 4681914574872510464
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gk
	Fn9876(m, b+1952, b+448, b+432, b+416, b+400)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bI
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gn
	Fn9870(m, b+1952, b+384, b+368, b+352)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gr
ap:
	aL = 0
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gL == 7 {
		goto aq
	}
	B = aL
ar:
	if B == 0 {
		C = aL
		goto as
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dt
as:
	if C == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+3475896+C<<2&28)))
	if int32(uint32(N)>>16) != C {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aM = c + du
	aN = N & 65535
	aO = aN << 3
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gM
	hw = *(*float64)(unsafe.Add(a, uint32(aM+aO+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hw
at:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bN
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bO
	bP = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gP
	Fn9870(m, b+1728, b+192, b+176, b+160)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(bQ+-1) {
		goto au
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto e
	}
c:
	goto V
T:
	if bw == 0 {
		goto p
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fG
	c6 = Fn10003(m, b+624)
	a = m.M
	if c6 == 0 {
		goto p
	}
	goto o
ac:
	r = base.I32_trunc_sat_f64_u(hm)
	goto ad
r:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fO
	Fn9162(m, b+1952, b+608, 244248, 3477840)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto af
ag:
	t = base.I32_trunc_sat_f64_u(ho)
	goto ah
s:
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fS
	Fn9162(m, b+1952, b+592, 245536, 3477912)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aj
ak:
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gt
	aG = 0
	ht = *(*float64)(unsafe.Add(a, uint32(l2)))
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gu == 7 {
		goto av
	}
	x = aG
aw:
	if x == 0 {
		y = aG
		goto ax
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = do
ax:
	if y == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3478272+y<<2&28)))
	if int32(uint32(L)>>16) != y {
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aH = c + dp
	aI = L & 65535
	aJ = aI << 3
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gv
	hu = *(*float64)(unsafe.Add(a, uint32(aH+aJ+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hu
ay:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = U
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bJ
	bK = 4681914574872510464
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gB
	Fn9876(m, b+1952, b+320, b+304, b+288, b+272)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gD
	z = Fn10049(m, ce, 72)
	a = m.M
	A = c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gF
	Fn10109(m, z, aK, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(z)
	gG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gH = *(*int64)(unsafe.Add(a, uint32(l0)))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gG
	Fn9301(m, b+1952, b+240, b+224)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gK
	goto ap
al:
	v = base.I32_trunc_sat_f64_u(hr)
	goto am
t:
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gg
	Fn9162(m, b+1952, b+464, 245008, 3478200)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto ao
av:
	x = base.I32_trunc_sat_f64_u(ht)
	goto aw
v:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gx
	Fn9162(m, b+1952, b+336, 245008, 3478272)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ay
aq:
	B = base.I32_trunc_sat_f64_u(hv)
	goto ar
u:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gO
	Fn9162(m, b+1952, b+208, 264544, 3475896)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto at
au:
	if bQ == 0 {
		goto c
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gS
	dx = Fn10003(m, b+144)
	a = m.M
	if dx != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn9303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ez, b, f, eA, eB, eC, eD, bA, eE, eF, eG, eH, eI, aB, bB, d int32
	var u, X, eJ, aC, I, bC, bD, bE, bF, Y, bG, eK, eL, bH, bI, J int32
	var aD, eM, bJ, eN, bK, bL, eO, bM, Z, eP, aE, aF, aa, bN, bO, eQ int32
	var ab, aG, ac, eR, bP, K, bQ, bR, eS, bS, bT, eT, bU, aH, eU, eV int32
	var bV, aI, bW, bX, L, bY, eW, eX, aJ, aK, aL, eY, bZ, eZ, v, e0 int32
	var b0, e1, e2, e3, ad, aM, e4, e5, b1, b2, b3, b4, b5, w, e6, aN int32
	var aO, e7, b6, x, aP, b7, b8, ae, af, aQ, e8, b9, ag, aR, y, e9 int32
	var fa, fb, fc, fd, N, ca, ah, aS, fe, cb, cc, cd, ce, ff, aT, cf int32
	var cg, ch, ci, cj, ck, cl, fg, cm, cn, co, aU, fh, ai, cp, fi, cq int32
	var cr, fj, cs, ct, aV, cu, fk, fl, fm, fn, cv, fo, fp, fq, fr, cw int32
	var fs, ft, fu, fv, cx, fw, fx, fy, c, O, p, fz, aW, aX, fA, fB int32
	var fC, cy, z, h, cz, aY, fD, fE, fF, fG, fH, fI, fJ, cA, cB, aZ int32
	var fK, fL, fM, fN, fO, fP, a0, i, aj, a1, a2, A, cC, cD, cE, cF int32
	var ak, cG, fQ, fR, cH, cI, P, a3, fS, cJ, fT, cK, a4, a5, al, cL int32
	var cM, cN, am, a6, an, fU, cO, Q, cP, cQ, fV, cR, cS, fW, cT, a7 int32
	var fX, fY, cU, a8, cV, cW, R, cX, fZ, f0, a9, ba, bb, f1, cY, f2 int32
	var B, f3, cZ, f4, f5, f6, ao, bc, f7, f8, c0, c1, c2, c3, c4, C int32
	var f9, bd, be, ga, c5, D, bf, c6, c7, ap, aq, bg, gb, c8, ar, bh int32
	var E, gc, gd, ge, gf, gg, S, c9, as, bi, gh, da, db, dc, dd, gi int32
	var bj, de, df, dg, dh, di, dj, dk, gj, dl, dm, dn, bk, gk, at, do int32
	var gl, dp, dq, gm, dr, ds, bl, dt, gn, gp, gq, du, gr, gs, dv, gt int32
	var gu, gv, dw, j, e, q, au, dx, dy, dz, bm, gw, gx, gy, gz, gA int32
	var gB, dA, dB, dC, gC, dD, gD, bn, g, dE, bo, gE, bp, gF, av, dF int32
	var aw, dG, gG, dH, dI, bq, ax, gH, gI, gJ, ay, gK, br, dJ, gL, gM int32
	var gN, gO, dK, dL, gP, dM, dN, gQ, gR, gS, dO, gT, gU, gV, dP, dQ int32
	var T, gW, U, k, gX, V, F, gY, gZ, g0, dR, g1, r, bs, dS, dT float64
	var dU, dV, g2, dW, l, s, G, g3, g4, g5, dX, bt, g6, dY, g7, g8 float64
	var az, g9, ha, hb, hc, hd, he, hf, dZ, d0, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, H, hr, hs, ht, hu, aA, n, d1, hv, hw, hx int64
	var hy, d2, d3, hz, hA, d4, hB, hC, d5, hD, hE, hF, hG, hH, d6, hI int64
	var hJ, d7, d8, hK, hL, hM, hN, hO, hP, hQ, bu, hR, hS, d9, hT, hU int64
	var hV, hW, hX, hY, bv, hZ, h0, h1, ea, t, eb, ec, h2, h3, h4, h5 int64
	var h6, ed, ee, h7, h8, ef, bw, h9, eg, eh, ia, ib, ei, ej, ic, id int64
	var ek, ie, ig, el, em, en, ih, ii, bx, ij, eo, o, ep, ik, il, eq int64
	var im, in, er, io, ip, es, iq, ir, is, it, iu, et, iv, iw, by, ix int64
	var iy, iz, bz, iA, iB, iC, iD, iE, iF, eu, ev, iG, iH, ew, iI, iJ int64
	var iK, iL, W, ex, iM, iN, ey, iO, iP, iQ int64
	ez = m.G0
	b = ez - 928
	m.G0 = b
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_wrap_i64(az)
	switch f + -7 {
	case 0:
		goto X
	case 1:
		goto t
	case 2:
		goto Y
	default:
	}
	if f == 33 {
		goto Z
	}
	if f != 0 {
		goto t
	}
	Fn10017(m, 42, 2872)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 928
	return
u:
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hu
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	aB = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(H) != 7 {
		goto b
	}
	bB = base.I32_trunc_sat_f64_u(U)
	if bB == 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+824))
	k = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	u = d + bB
	X = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if X != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = U
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = eJ * 20
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = aC + I
	if base.I32_wrap_i64(n) != 5 {
		goto ab
	}
	if aC < 1 {
		goto b
	}
	bD = base.I32_trunc_sat_f64_u(k)
	bE = 2147483647
	if uint32(bD) < uint32(bE) {
		goto ac
	}
	bF = bE
ad:
	Y = I
ae:
	bG = d + Y
	eK = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	if eK != bF {
		goto af
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bG+18))))
	if eL&255 == 5 {
		v = Y
		goto g
	}
af:
	bH = Y + 20
	if bH < bC {
		Y = bH
		goto ae
	}
b:
	if aB != 7 {
		goto ag
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d5
	hD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hD
	cu = base.I32_wrap_i64(d5)
	if cu == 7 {
		goto v
	}
	if cu != 33 {
		goto ah
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hF
	Fn9297(m, b+896, b+496)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
w:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hJ
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d7
	if base.I32_wrap_i64(d7) != 0 {
		goto m
	}
	fp = Fn9364(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(fp)
m:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.I32_wrap_i64(d9) != 33 {
		goto ai
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hY
	Fn9294(m, l0, b+32, b+16, b)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto c
x:
	gW = *(*float64)(unsafe.Add(a, uint32(b)+896))
	hq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	U = gW
	H = hq
	goto u
aj:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hp
	Fn8778(m, b+896, b+672)
	a = m.M
	goto x
n:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hn
	Fn9295(m, b+896, b+656)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = T
	if uint32(f+-38) < 11 {
		goto n
	}
	switch f + -6 {
	case 0, 3:
		goto n
	default:
		goto aj
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = T
	goto n
t:
	if 4294967283 < uint32(f+-92) {
		goto h
	}
	if 71 < f {
		goto ak
	}
	if f == 36 {
		goto h
	}
	if f == 67 {
		goto h
	}
	goto y
Y:
	eD = *(*int32)(unsafe.Add(a, _consts[3]))
	bA = eD + base.I32_trunc_sat_f64_u(T)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+20)))
	if eE != 0 {
		goto o
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hf&4294967167 != 67 {
		goto o
	}
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dZ
	d0 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d0
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dZ
	eF = Fn10130(m, b+784, b+768)
	a = m.M
	if eF == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	eG = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(eG)
	goto c
X:
	if base.I32_trunc_sat_f64_u(T) != 0 {
		U = T
		H = az
		goto u
	}
	Fn10017(m, 42, 2872)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = he
	Fn9294(m, l0, b+752, b+736, b+720)
	a = m.M
	eB = m.ExcPending
	if eB == 0 {
		goto c
	}
a:
	return
h:
	hi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hl
	Fn9290(m, l0, b+704, b+688)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto c
ak:
	if f == 195 {
		goto h
	}
	if f != 72 {
		goto y
	}
	goto h
e:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iH
	q = j + -1
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	au = e + base.I32_trunc_sat_f64_u(g6)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(au)+6)))
	if dx != 0 {
		goto al
	}
	dy = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dz = q * 20
	bm = e + dy + dz
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	if gw&1 == 0 {
		goto am
	}
	dA = dz + 8
	dB = dy
an:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 6
	dC = *(*int32)(unsafe.Add(a, uint32(e+dA+dB)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(dC)
	if dC != 0 {
		goto ao
	}
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	goto c
ap:
	j = aM + 1
	e = d
	goto e
z:
	if aV != 0 {
		j = aV
		e = d
		goto e
	}
	goto b
A:
	if base.F64_lt(F, float64(0)) != 0 {
		goto aq
	}
	cs = 2147483647
ar:
	if base.F64_ne(F, F) != 0 {
		goto as
	}
	ct = cs
at:
	aV = ct
	goto z
aa:
	if base.I32_wrap_i64(n) != 5 {
		goto au
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if b0 == 0 {
		goto b
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[57]))
	e3 = *(*int32)(unsafe.Add(a, uint32(d+e2+X*24)+8))
	ad = e3 + d + 17
	aM = e1
av:
	e4 = *(*int32)(unsafe.Add(a, uint32(ad+-5)))
	if e4 != base.I32_trunc_sat_f64_u(k) {
		goto aw
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if e5&255 == 5 {
		goto ap
	}
aw:
	b1 = aM + 1
	if b0 != b1 {
		ad = ad + 12
		aM = b1
		goto av
	}
	goto b
g:
	if v == 0 {
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = base.F64_add(base.F64_div(base.F64_convert_i32_s(v-e0), float64(20)), float64(1))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto A
	}
	aV = base.I32_trunc_sat_f64_s(F)
	goto z
ab:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bI&8 != 0 {
		goto ax
	}
	if aC < 1 {
		goto b
	}
	J = I
ay:
	aD = d + J
	eM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if eM != l3 {
		goto az
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if bJ == base.I32_trunc_sat_f64_u(k) {
		v = J
		goto g
	}
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(aD+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bJ)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d1
	hv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hw
	eN = Fn10130(m, b+560, b+544)
	a = m.M
	if eN != 0 {
		v = J
		goto g
	}
az:
	bK = J + 20
	if bK < bC {
		J = bK
		goto ay
	}
	goto b
ac:
	bF = bD
	goto ad
ax:
	if bI&32 == 0 {
		goto aA
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hy
	bL = b + 912
	eO = 0
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	gX = *(*float64)(unsafe.Add(a, uint32(b+608)))
	Z = bM + base.I32_trunc_sat_f64_u(gX)
	eP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aE = bM + eP
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+19)))
	aa = aF & 31
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	bO = int32(1) << (uint(aF) % 32)
	if bO < 16 {
		ab = eO
		goto B
	}
	if 15 < uint32(aa) {
		goto aB
	}
	V = base.F64_convert_i32_u(int32(5) << (uint(aa) % 32))
aC:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto C
	}
	ab = base.I32_trunc_sat_f64_s(V)
B:
	aG = int32(int64(aE) + int64(int32(20)<<(uint(aF)%32)))
	if ab == 0 {
		goto aD
	}
	base.MemoryFill(m, aG, int32(0), ab)
aD:
	if bN < 1 {
		goto aE
	}
	ac = 0
aF:
	eR = *(*int32)(unsafe.Add(a, uint32(aE+ac*20)))
	bP = eR
aG:
	K = bP & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if bO < 32769 {
		goto aH
	}
	bQ = 2
	bR = aG + int32(uint32(K)>>(uint(bQ)%32))*20 + K<<(uint(bQ)%32)&12
	eS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if eS != 0 {
		goto D
	}
	bS = ac + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	aH = bS
aI:
	if aH != bN {
		ac = aH
		goto aF
	}
aE:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(bL))) = d2
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = d2
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	eV = eU & 223
	*(*uint8)(unsafe.Add(a, uint32(Z)+4)) = uint8(eV)
aA:
	bV = d + I
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+19)))
	bW = int32(int64(bV) + int64(int32(20)<<(uint(aI)%32)))
	bX = l3
aJ:
	L = bX & int32(int64(int32(2)<<(uint(aI)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aI)%32) < 32769 {
		goto aK
	}
	bY = 2
	eW = *(*int32)(unsafe.Add(a, uint32(bW+int32(uint32(L)>>(uint(bY)%32))*20+L<<(uint(bY)%32)&12)))
	aJ = eW
aL:
	if aJ == 0 {
		goto b
	}
	aK = I + -20 + aJ*20
	aL = d + aK
	eY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eY != l3 {
		goto aM
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bZ == base.I32_trunc_sat_f64_u(k) {
		v = aK
		goto g
	}
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bZ)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d3
	hz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hA
	eZ = Fn10130(m, b+592, b+576)
	a = m.M
	if eZ != 0 {
		v = aK
		goto g
	}
aM:
	bX = L + 1
	goto aJ
C:
	eQ = Fn10005(m, V)
	a = m.M
	ab = eQ
	goto B
aB:
	V = base.F64_convert_i32_s(int32(10) << (uint(aa) % 32))
	goto aC
aN:
	bU = ac + 1
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(bU)
	aH = bU
	goto aI
D:
	bP = K + 1
	goto aG
aH:
	bT = aG + K>>3*20 + K<<1&14
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if eT == 0 {
		goto aN
	}
	goto D
aK:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bW+L>>3*20+L<<1&14))))
	aJ = eX
	goto aL
au:
	if X == 1 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[57]))
	b3 = X * 24
	b4 = b2 + b3
	b5 = d + b4
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b5)+6)))
	if 11 < uint32(w) {
		goto aO
	}
	if w == 0 {
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	aN = d + e6 + 8
	aO = 0
aP:
	e7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if e7 == l3 {
		goto aQ
	}
	b6 = aO + 1
	if w != b6 {
		aN = aN + 12
		aO = b6
		goto aP
	}
	goto b
E:
	fi = *(*int32)(unsafe.Add(a, uint32(d+cp+b3)+8))
	cq = d + fi + ai*12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr == base.I32_trunc_sat_f64_u(k) {
		j = ai
		e = d
		goto e
	}
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(cq+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(cr)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d4
	hB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hC
	fj = Fn10130(m, b+640, b+624)
	a = m.M
	if fj == 0 {
		goto b
	}
	j = ai
	e = d
	goto e
aQ:
	ai = aO + 1
	cp = b2
	goto E
aO:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = x + b4
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ae = 32
aR:
	af = ae << 1
	if ae < w<<1 {
		ae = af
		goto aR
	}
	aQ = ae + -1
	if b7 != 0 {
		cf = b7
		goto aS
	}
	if uint32(af) < 8193 {
		goto aT
	}
	e8 = Fn10019(m, af, 0)
	a = m.M
	N = e8
p:
	ca = 2147483647
	if uint32(N) < uint32(ca) {
		goto aU
	}
	ah = ca
aV:
	if w < 1 {
		goto aW
	}
	aS = 0
aX:
	fe = *(*int32)(unsafe.Add(a, uint32(x+b8+8+aS*12)))
	cb = fe
aY:
	cc = cb & aQ
	cd = 1
	ce = x + ah + cc<<(uint(cd)%32)
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if ff != 0 {
		cb = cc + cd
		goto aY
	}
	aT = aS + 1
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(aT)
	if aT < w {
		aS = aT
		goto aX
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ah
	cf = ah
aS:
	cg = x + cf
	ch = l3 & aQ
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(cg+ch<<1))))
	if ci == 0 {
		goto F
	}
	cj = ci
	ck = ch
aZ:
	cl = cj & 65535
	fg = *(*int32)(unsafe.Add(a, uint32(x+b8+-4+cl*12)))
	if fg == l3 {
		goto a0
	}
	cm = 1
	cn = (ck + cm) & aQ
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cg+cn<<(uint(cm)%32)))))
	if co == 0 {
		goto F
	}
	cj = co
	ck = cn
	goto aZ
G:
	if aU == 0 {
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, _consts[57]))
	ai = aU
	cp = fh
	goto E
aT:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>3))+uint32(_consts[58]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[31]))))
	aR = b9 * 12
	y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[32])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[33])))
	if uint32(e9) <= uint32(y) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[32]))) = y + ag
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[34]))
	fc = 254
	*(*uint8)(unsafe.Add(a, uint32(fb+int32(uint32(y)>>4)))) = uint8(fc)
	if ag == fa {
		N = y
		goto p
	}
	base.MemoryFill(m, x+y, int32(0), ag)
	N = y
	goto p
a1:
	fd = Fn10019(m, ag, 0)
	a = m.M
	N = fd
	goto p
aU:
	ah = N
	goto aV
F:
	aU = 0
	goto G
a0:
	aU = cl
	goto G
aq:
	cs = -2147483648
	goto ar
as:
	ct = 0
	goto at
ag:
	if H == 0 {
		goto a2
	}
	if H != 7 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto H
	}
a2:
	Fn9435(m, b+864, aB)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto m
v:
	fn = *(*int32)(unsafe.Add(a, _consts[3]))
	gY = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cv = fn + base.I32_trunc_sat_f64_u(gY)
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(cv)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hI
	fo = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(fo)
	goto w
ah:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hH
	Fn9295(m, b+912, b+480)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if fm == 7 {
		goto v
	}
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d6
	goto w
H:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d8
	hK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hK
	cw = base.I32_wrap_i64(d8)
	if cw == 7 {
		goto I
	}
	if cw != 33 {
		goto a3
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hM
	Fn9297(m, b+896, b+528)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	dR = gZ
	bu = hN
a4:
	if base.I32_wrap_i64(bu) == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dR
a5:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hS
	goto m
J:
	Fn9435(m, b+912, aB)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto a5
I:
	fv = *(*int32)(unsafe.Add(a, _consts[3]))
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cx = fv + base.I32_trunc_sat_f64_u(g0)
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(cx)+5)))
	fw = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	dR = base.F64_convert_i32_s(fw)
	bu = hQ
	goto a4
a3:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hP
	Fn9295(m, b+912, b+512)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if fu != 7 {
		goto J
	}
	goto I
ai:
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	r = g1
	bv = d9
a6:
	O = base.I32_wrap_i64(bv)
	if O == 7 {
		eo = bv
		dW = r
		goto K
	}
	if O == 36 {
		goto a7
	}
	if O != 72 {
		goto f
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h0
	p = Fn9209(m, b+352)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if p == -1 {
		goto a8
	}
	aW = base.I32_trunc_sat_f64_u(r)
	aX = c + aW
	fA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(fA) <= uint32(p) {
		goto f
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(fB) <= uint32(p) {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h1 = *(*int64)(unsafe.Add(a, uint32(c+fC+p<<3)))
	if h1 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aW)
	bs = base.F64_convert_i32_s(p)
	if -1 < p {
		z = p
		goto a9
	}
	if base.F64_gt(bs, float64(0)) != 0 {
		goto ba
	}
	cy = 0
bb:
	z = cy
a9:
	if 2147483646 < uint32(z) {
		goto L
	}
	if base.F64_ne(bs, base.F64_convert_i32_u(z)) != 0 {
		goto L
	}
	h = b + 832
	cz = *(*int32)(unsafe.Add(a, _consts[3]))
	aY = cz + aW
	fD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(fD) <= uint32(z) {
		goto bc
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(z) < uint32(fE) {
		goto bd
	}
bc:
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(h))) = ea
i:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h6
	goto c
be:
	j = bc + 1
	e = c
	goto e
q:
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	*(*int64)(unsafe.Add(a, uint32(l0))) = ev
	goto c
K:
	a0 = base.I32_trunc_sat_f64_u(dW)
	if eo != 7 {
		goto bf
	}
	if a0 == 0 {
		goto q
	}
bf:
	if a0 == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+824))
	l = *(*float64)(unsafe.Add(a, uint32(b)+816))
	i = c + a0
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if aj != 0 {
		goto bg
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = a1 * 20
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cC = a2 + A
	if base.I32_wrap_i64(o) != 5 {
		goto bh
	}
	if a2 < 1 {
		goto d
	}
	cD = base.I32_trunc_sat_f64_u(l)
	cE = 2147483647
	if uint32(cD) < uint32(cE) {
		goto bi
	}
	cF = cE
bj:
	ak = A
bk:
	cG = c + ak
	fQ = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	if fQ != cF {
		goto bl
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cG+18))))
	if fR&255 == 5 {
		B = ak
		goto j
	}
bl:
	cH = ak + 20
	if cH < cC {
		ak = cH
		goto bk
	}
d:
	es = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = es
	iq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iq
	dt = base.I32_wrap_i64(es)
	if dt == 7 {
		goto M
	}
	if dt != 33 {
		goto bm
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = is
	Fn9297(m, b+896, b+112)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
N:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iw
	by = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = by
	if base.I32_wrap_i64(by) != 0 {
		bz = by
		goto bn
	}
	Fn9435(m, b+912, O)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iy
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dv = base.I32_trunc_sat_f64_u(r)
	if base.I32_trunc_sat_f64_u(g4) == dv {
		goto bo
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	bz = iz
bn:
	if base.I32_wrap_i64(bz) == 33 {
		goto bp
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dw = base.I32_trunc_sat_f64_u(r)
	bt = g5
	eu = bz
bq:
	if dw != base.I32_trunc_sat_f64_u(bt) {
		r = bt
		bv = eu
		goto a6
	}
	goto q
f:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ii
	Fn9295(m, b+912, b+272)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	ij = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ij
	if bx == 0 {
		goto q
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	eo = bx
	dW = g2
	goto K
a7:
	dT = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 0
	cA = base.I32_trunc_sat_f64_u(r)
	cB = *(*int32)(unsafe.Add(a, uint32(c+cA)))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	aZ = Fn9209(m, b+464)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if aZ == -1 {
		goto br
	}
	if cB <= aZ {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(cA)
	dU = base.F64_convert_i32_s(aZ)
	if O != 195 {
		goto bs
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dU
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eg
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eh
	ia = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eh
	ib = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ib
	Fn9060(m, b+896, b+416, b+400)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
r:
	dV = *(*float64)(unsafe.Add(a, uint32(b)+896))
	en = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(en) != 0 {
		goto bt
	}
	if base.I32_trunc_sat_f64_u(dV) == 0 {
		goto f
	}
bt:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	*(*float64)(unsafe.Add(a, uint32(l0))) = dV
	goto c
a8:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if base.I32_wrap_i64(ed) != 195 {
		goto f
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ed
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dS
	fH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dS))))
	if fH != 6 {
		goto f
	}
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ee
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h8
	ef = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ee
	fI = Fn10130(m, b+304, b+288)
	a = m.M
	if fI == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	fJ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(r))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(fJ)
	goto c
ba:
	cy = -1
	goto bb
L:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bs
	ec = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ec
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ec
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h4
	Fn9290(m, b+832, b+336, b+320)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto i
bd:
	fF = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	t = *(*int64)(unsafe.Add(a, uint32(cz+fF+z<<3)))
	if t == 0 {
		eb = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = eb
		*(*int64)(unsafe.Add(a, uint32(h))) = eb
		goto i
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = t
		goto i
	}
	if t&4398046511104 != 0 {
		Fn9998(m, h, t)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto i
l:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = em
	goto r
br:
	if base.I32_wrap_i64(bw) != 195 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dT
	fN = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dT))))
	if fN != 6 {
		goto l
	}
	ek = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ek
	ie = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ig
	el = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ek
	fO = Fn10130(m, b+384, b+368)
	a = m.M
	if fO == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(cB)
	goto r
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dU
	ei = 67
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ei
	ej = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ej
	ic = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ej
	id = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = id
	Fn9060(m, b+896, b+448, b+432)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto r
O:
	if bl != 0 {
		j = bl
		e = c
		goto e
	}
	goto d
P:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bu
	}
	dr = 2147483647
bv:
	if base.F64_ne(G, G) != 0 {
		goto bw
	}
	ds = dr
bx:
	bl = ds
	goto O
bg:
	if base.I32_wrap_i64(o) != 5 {
		goto by
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cZ == 0 {
		goto d
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[57]))
	f6 = *(*int32)(unsafe.Add(a, uint32(c+f5+aj*24)+8))
	ao = c + 17 + f6
	bc = f4
bz:
	f7 = *(*int32)(unsafe.Add(a, uint32(ao+-5)))
	if f7 != base.I32_trunc_sat_f64_u(l) {
		goto bA
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if f8&255 == 5 {
		goto be
	}
bA:
	c0 = bc + 1
	if cZ != c0 {
		ao = ao + 12
		bc = c0
		goto bz
	}
	goto d
j:
	if B == 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(B-f3), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto P
	}
	bl = base.I32_trunc_sat_f64_s(G)
	goto O
bh:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cI&8 != 0 {
		goto bB
	}
	if a2 < 1 {
		goto d
	}
	P = A
bC:
	a3 = c + P
	fS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if fS != l3 {
		goto bD
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if cJ == base.I32_trunc_sat_f64_u(l) {
		B = P
		goto j
	}
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(a3+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(cJ)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ep
	ik = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = il
	fT = Fn10130(m, b+192, b+176)
	a = m.M
	if fT != 0 {
		B = P
		goto j
	}
bD:
	cK = P + 20
	if cK < cC {
		P = cK
		goto bC
	}
	goto d
bi:
	cF = cD
	goto bj
bB:
	if cI&32 == 0 {
		goto bE
	}
	a4 = c + A
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+19)))
	al = a5 & 31
	cL = int32(1) << (uint(a5) % 32)
	if cL < 16 {
		am = 0
		goto Q
	}
	if 15 < uint32(al) {
		goto bF
	}
	s = base.F64_convert_i32_u(int32(5) << (uint(al) % 32))
bG:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto R
	}
	am = base.I32_trunc_sat_f64_s(s)
Q:
	a6 = int32(int64(a4) + int64(int32(20)<<(uint(a5)%32)))
	if am == 0 {
		goto bH
	}
	base.MemoryFill(m, a6, int32(0), am)
bH:
	if a1 < 1 {
		goto bI
	}
	an = 0
bJ:
	fU = *(*int32)(unsafe.Add(a, uint32(a4+an*20)))
	cO = fU
bK:
	Q = cO & int32(int64(int32(2)<<(uint(al)%32))+int64(int32(-1)))
	if cL < 32769 {
		goto bL
	}
	cP = 2
	cQ = a6 + int32(uint32(Q)>>(uint(cP)%32))*20 + Q<<(uint(cP)%32)&12
	fV = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if fV != 0 {
		goto S
	}
	cR = an + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	a7 = cR
bM:
	if a7 != a1 {
		an = a7
		goto bJ
	}
bI:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	fY = fX & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(fY)
bE:
	cU = c + A
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+19)))
	cV = int32(int64(cU) + int64(int32(20)<<(uint(a8)%32)))
	cW = l3
bN:
	R = cW & int32(int64(int32(2)<<(uint(a8)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a8)%32) < 32769 {
		goto bO
	}
	cX = 2
	fZ = *(*int32)(unsafe.Add(a, uint32(cV+int32(uint32(R)>>(uint(cX)%32))*20+R<<(uint(cX)%32)&12)))
	a9 = fZ
bP:
	if a9 == 0 {
		goto d
	}
	ba = A + -20 + a9*20
	bb = c + ba
	f1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if f1 != l3 {
		goto bQ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cY == base.I32_trunc_sat_f64_u(l) {
		B = ba
		goto j
	}
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(cY)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eq
	im = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = in
	f2 = Fn10130(m, b+224, b+208)
	a = m.M
	if f2 != 0 {
		B = ba
		goto j
	}
bQ:
	cW = R + 1
	goto bN
R:
	if base.F64_lt(s, float64(0)) != 0 {
		goto bR
	}
	cM = 2147483647
bS:
	if base.F64_ne(s, s) != 0 {
		goto bT
	}
	cN = cM
bU:
	am = cN
	goto Q
bF:
	s = base.F64_convert_i32_s(int32(10) << (uint(al) % 32))
	goto bG
bR:
	cM = -2147483648
	goto bS
bT:
	cN = 0
	goto bU
bV:
	cT = an + 1
	*(*uint16)(unsafe.Add(a, uint32(cS))) = uint16(cT)
	a7 = cT
	goto bM
S:
	cO = Q + 1
	goto bK
bL:
	cS = a6 + Q>>3*20 + Q<<1&14
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if fW == 0 {
		goto bV
	}
	goto S
bO:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(cV+R>>3*20+R<<1&14))))
	a9 = f0
	goto bP
by:
	if aj == 1 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[57]))
	c2 = aj * 24
	c3 = c1 + c2
	c4 = c + c3
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c4)+6)))
	if 11 < uint32(C) {
		goto bW
	}
	if C == 0 {
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	bd = c + f9 + 8
	be = 0
bX:
	ga = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ga == l3 {
		goto bY
	}
	c5 = be + 1
	if C != c5 {
		bd = bd + 12
		be = c5
		goto bX
	}
	goto d
T:
	gl = *(*int32)(unsafe.Add(a, uint32(c+do+c2)+8))
	dp = c + gl + at*12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if dq == base.I32_trunc_sat_f64_u(l) {
		j = at
		e = c
		goto e
	}
	er = int64(*(*uint8)(unsafe.Add(a, uint32(dp+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(dq)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = er
	io = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ip
	gm = Fn10130(m, b+256, b+240)
	a = m.M
	if gm == 0 {
		goto d
	}
	j = at
	e = c
	goto e
bY:
	at = be + 1
	do = c1
	goto T
bW:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = D + c3
	c6 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ap = 32
bZ:
	aq = ap << 1
	if ap < C<<1 {
		ap = aq
		goto bZ
	}
	bg = ap + -1
	if c6 != 0 {
		de = c6
		goto b0
	}
	if uint32(aq) < 8193 {
		goto b1
	}
	gb = Fn10019(m, aq, 0)
	a = m.M
	S = gb
s:
	c9 = 2147483647
	if uint32(S) < uint32(c9) {
		goto b2
	}
	as = c9
b3:
	if C < 1 {
		goto b4
	}
	bi = 0
b5:
	gh = *(*int32)(unsafe.Add(a, uint32(D+c7+8+bi*12)))
	da = gh
b6:
	db = da & bg
	dc = 1
	dd = D + as + db<<(uint(dc)%32)
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	if gi != 0 {
		da = db + dc
		goto b6
	}
	bj = bi + 1
	*(*uint16)(unsafe.Add(a, uint32(dd))) = uint16(bj)
	if bj < C {
		bi = bj
		goto b5
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = as
	de = as
b0:
	df = D + de
	dg = l3 & bg
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(df+dg<<1))))
	if dh == 0 {
		goto U
	}
	di = dh
	dj = dg
b7:
	dk = di & 65535
	gj = *(*int32)(unsafe.Add(a, uint32(D+c7+-4+dk*12)))
	if gj == l3 {
		goto b8
	}
	dl = 1
	dm = (dj + dl) & bg
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(df+dm<<(uint(dl)%32)))))
	if dn == 0 {
		goto U
	}
	di = dn
	dj = dm
	goto b7
V:
	if bk == 0 {
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, _consts[57]))
	at = bk
	do = gk
	goto T
b1:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>3))+uint32(_consts[58]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1)+uint32(_consts[31]))))
	bh = c8 * 12
	E = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[32])))
	gc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[33])))
	if uint32(gc) <= uint32(E) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[32]))) = E + ar
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[34]))
	gf = 254
	*(*uint8)(unsafe.Add(a, uint32(ge+int32(uint32(E)>>4)))) = uint8(gf)
	if ar == gd {
		S = E
		goto s
	}
	base.MemoryFill(m, D+E, int32(0), ar)
	S = E
	goto s
b9:
	gg = Fn10019(m, ar, 0)
	a = m.M
	S = gg
	goto s
b2:
	as = S
	goto b3
U:
	bk = 0
	goto V
b8:
	bk = dk
	goto V
bu:
	dr = -2147483648
	goto bv
bw:
	ds = 0
	goto bx
M:
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	du = c + base.I32_trunc_sat_f64_u(g3)
	iv = int64(*(*uint8)(unsafe.Add(a, uint32(du)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iv
	gr = *(*int32)(unsafe.Add(a, uint32(du)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(gr)
	goto N
bm:
	it = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iu
	Fn9295(m, b+912, b+96)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if gq == 7 {
		goto M
	}
	et = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = et
	goto N
bo:
	gu = Fn9364(m)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	dX = base.F64_convert_i32_u(gu)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dX
	dw = dv
	bt = dX
	eu = 7
	goto bq
bp:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iF
	Fn9294(m, l0, b+80, b+64, b+48)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto c
ca:
	gV = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dP = e + gV
	dQ = q << 3
	iQ = int64(*(*uint8)(unsafe.Add(a, uint32(dP+q+dQ&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iQ
	g8 = *(*float64)(unsafe.Add(a, uint32(dP+dQ+q&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g8
	goto c
am:
	dY = *(*float64)(unsafe.Add(a, uint32(bm)+8))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(bm)+17)))
	if W != 58 {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = W
	ex = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	dD = b + 912
	gD = m.G0
	bn = gD - 16
	m.G0 = bn
	g7 = *(*float64)(unsafe.Add(a, uint32(b+128)))
	g = base.I32_trunc_sat_f64_u(g7)
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = g
	dE = *(*int32)(unsafe.Add(a, _consts[3]))
	bo = dE + g
	gE = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dE+gE)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if gF != 0 {
		goto k
	}
	if bp != 0 {
		goto cc
	}
	av = 195
cd:
	dF = *(*int32)(unsafe.Add(a, uint32(bo)))
	aw = dF << (uint(bp) % 32)
	dG = int32(int64(aw) + int64(int32(4)))
	if uint32(dG) < 8193 {
		goto ce
	}
	gG = Fn10019(m, dG, av)
	a = m.M
	ay = gG
W:
	gK = 0
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	dJ = br + ay
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dF
	if aw == gK {
		goto cf
	}
	gL = *(*int32)(unsafe.Add(a, uint32(br+g)+4))
	base.MemoryCopy(m, dJ+4, br+gL+12, aw)
cf:
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gN+g)+8)) = ay
	if g == gM {
		goto k
	}
	gO = 0
	dK = *(*int32)(unsafe.Add(a, _consts[59]))
	if dK == gO {
		goto k
	}
	dL = int32(uint32(g) >> 4)
	if uint32(g) < uint32(dK) {
		goto cg
	}
	gP = *(*int32)(unsafe.Add(a, _consts[60]))
	dM = int32(uint32(g) >> 5)
	dN = gP + dM&134217472 + dM&224
	iM = *(*int64)(unsafe.Add(a, uint32(dN)))
	iN = *(*int64)(unsafe.Add(a, uint32(dN)+16))
	if iM&(int64(1)<<(uint(base.I64_extend_i32_u(dL))%64))&(iN^-1) == 0 {
		goto ch
	}
cg:
	gQ = *(*int32)(unsafe.Add(a, _consts[61]))
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(g)>>9)))) = uint8(gR)
ch:
	gS = *(*int32)(unsafe.Add(a, _consts[34]))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(gS+dL))))
	if dO == 58 {
		goto k
	}
	if dO == 246 {
		goto k
	}
	Fn10053(m, g, 58)
	a = m.M
k:
	if bp != 0 {
		goto ci
	}
	ey = 195
cj:
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = ey
	gT = *(*int32)(unsafe.Add(a, _consts[3]))
	gU = *(*int32)(unsafe.Add(a, uint32(gT+g)+8))
	*(*float64)(unsafe.Add(a, uint32(dD))) = base.F64_convert_i32_u(gU)
	m.G0 = bn + 16
	iO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iP
	goto c
al:
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[57]))
	gz = *(*int32)(unsafe.Add(a, uint32(e+gy+dx*24)+8))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e+gz+q*12+16))))
	if gA&1 == gx {
		goto ca
	}
	gB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dA = q<<3 + q&-8 + 8
	dB = gB
	goto an
ao:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iL
	Fn9881(m, l0, b+160, b+144)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto c
cb:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*float64)(unsafe.Add(a, uint32(l0))) = dY
	goto c
cc:
	av = 67
	goto cd
ce:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aw)+int64(int32(11))))>>3))+uint32(_consts[58]))))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(dH<<1)+uint32(_consts[31]))))
	bq = dH * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	gH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[33])))
	if !(uint32(gH) <= uint32(ax)) {
		*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32]))) = ax + dI
		gI = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(ax)>>4)))) = uint8(av)
		ay = ax
		goto W
	}
	gJ = Fn10019(m, dI, av)
	a = m.M
	ay = gJ
	goto W
ci:
	ey = 67
	goto cj
}
