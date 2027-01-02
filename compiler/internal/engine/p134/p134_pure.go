package p134

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p133"
	"unsafe"
)

func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c6, b, c7, c8, c9, c, q, X, Y, da, db, dc, dd, aD, d, de int32
	var r, Z, df, aE, aF, aG, aH, dg, dh, s, aa, di, aI, aJ, aK, dj int32
	var dk, dl, t, ab, dm, aL, aM, aN, aO, dn, do, u, ac, dp, aP, aQ int32
	var aR, dq, dr, ds, v, ad, dt, aS, aT, aU, du, dv, dw, w, ae, dx int32
	var aV, aW, aX, dy, dz, dA, x, af, dB, aY, aZ, a0, a1, dC, a2, k int32
	var dD, y, ag, dE, a3, a4, a5, dF, dG, dH, z, ah, dI, a6, a7, a8 int32
	var dJ, dK, a9, ba, dL, dM, A, dN, B, ai, dO, bb, bc, bd, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, aj, ak, dZ, be, C, d0, D, al int32
	var d1, bf, bg, bh, d2, d3, d4, d5, d6, d7, d8, am, an, d9, bi, i int32
	var ea, bj, eb, ec, ed, E, ao, ee, bk, bl, bm, bn, ef, bo, l, eg int32
	var F, ap, eh, bp, bq, br, bs, ei, bt, n, ej, G, aq, ek, bu, bv int32
	var bw, bx, el, by, o, em, H, ar, en, bz, bA, bB, bC, eo, bD, p int32
	var ep, I, as, eq, bE, bF, bG, bH, er, bI, bJ, es, et, bK, J, eu int32
	var K, at, ev, bL, bM, bN, ew, ex, ey, bO, bP, bQ, L, ez, N, au int32
	var eA, bR, bS, bT, eB, bU, O, eC, P, av, eD, bV, bW, bX, eE, bY int32
	var h, eF, eG, bZ, eH, eI, eJ, eK, eL, eM, Q, aw, eN, b0, b1, b2 int32
	var b3, eO, b4, R, eP, S, ax, eQ, b5, b6, b7, eR, eS, eT, T, ay int32
	var eU, b8, b9, ca, cb, eV, eW int32
	var e, cc, eX, eY, f, cd, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var ce, cf, j, cg, e9, fa, ch, fb, fc, fd, fe, ff, fg, ci, fh, fi int64
	var fj, fk, az, fl, fm, fn, fo, fp, fq, fr, cj, fs, ft, fu, fv, U int64
	var fw, fx, fy, fz, V, fA, fB, fC, fD, aA, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, ck, fQ, fR, fS, fT, fU, fV, cl, fW, fX int64
	var fY, fZ, cm, f0, f1, f2, cn, f3, f4, co, cp, cq, f5, f6, f7, f8 int64
	var f9, cr, cs, ct, cu, ga, gb, gc, gd, cv, ge, gf, gg, gh, gi, gj int64
	var gk, gl, gm, gn, cw, gp, gq, gr, cx, gs, gt, cy, cz, cA, cB, gu int64
	var gv, gw, gx, cC, cD, cE, cF, gy, gz, gA, gB, gC, cG, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, aB, gL, gM, gN, cH, gO, gP, gQ, cI, gR, gS int64
	var gT, gU, gV, gW, gX, cJ, gY, gZ, g0, g1, g2, cK, g3, g4, g5, g6 int64
	var g7, cL, g8, g9, ha, hb, hc, cM, hd, he, hf, hg, cN, W, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, cO, hr, hs, ht, hu, hv, cP, cQ int64
	var hw, hx, hy, cR, hz, hA, hB, hC, hD, hE, hF, hG, hH, cS, cT, hI int64
	var hJ, cU, hK, hL, hM, hN, hO, hP, hQ, hR, cV, cW, cX, hS, hT, hU int64
	var hV, hW, hX int64
	var cY, cZ, g, hY, hZ, h0, h1, h2, c0, c1, h3, h4, c2, c3, h5, h6 float64
	var h7, h8, c4, c5, h9, ia, aC, ib, ic, id, ie, ig, ih, ii, ij, ik float64
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA float64
	c6 = m.G0
	b = c6 - 3872
	m.G0 = b
	if 33030144 <= uint32(b+1776) {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c7-(b+1776)) < 131073 {
		goto c
	}
	Fn8678(m, b+1776)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e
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
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(cc+-1) {
		goto Q
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 480776)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn10114(m, l1, 1)
	a = m.M
	X = c + q
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(X)+8)) = g
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(f)
	Y = base.I32_wrap_i64(f)
	if uint32(Y) < 3 {
		goto R
	}
	Fn10056(m, q)
	a = m.M
R:
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cd == 0 {
		goto f
	}
	if cd != 7 {
		goto S
	}
	hY = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hY) == 0 {
		goto f
	}
S:
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e0
	Fn10157(m, b+1744, b+1312, 125304, 4323048)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e4
	Fn10157(m, b+1712, b+1296, 317152, 4323120)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e8
	Fn10157(m, b+1680, b+1280, 479936, 4323192)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ce = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ce
	cf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cf
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j
	cg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fa
	Fn9121(m, b+1664, b+1264, b+1248, b+1232)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if Y == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = g
	aD = 0
	if f == 7 {
		goto U
	}
	d = aD
V:
	if d == 0 {
		r = aD
		goto W
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = de
W:
	if r == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[2])))
	if int32(uint32(Z)>>16) != r {
		goto g
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	df = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aE = c + df
	aF = Z & 65535
	aG = 3
	aH = aF << (uint(aG) % 32)
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(aE+aH+Z&65528)+8)) = hZ
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+aH&524224))) = uint8(ch)
	if uint32(base.I32_wrap_i64(ch)) < uint32(aG) {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fg
	if Y == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = ci
	if d != 0 {
		goto Y
	}
	s = 0
Z:
	if s == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[3])))
	if int32(uint32(aa)>>16) != s {
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aI = c + di
	aJ = aa & 65535
	aK = aJ << 3
	*(*int64)(unsafe.Add(a, uint32(aI+aK+aa&65528)+8)) = 0
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))) = uint8(dj)
aa:
	Fn9120(m, b+3856, 2)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = az
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = g
	if d != 0 {
		goto ab
	}
	t = 0
ac:
	if t == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[4])))
	if int32(uint32(ab)>>16) != t {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aL = c + dm
	aM = ab & 65535
	aN = 3
	aO = aM << (uint(aN) % 32)
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(aL+aO+ab&65528)+8)) = h0
	*(*uint8)(unsafe.Add(a, uint32(aL+aM+aO&524224))) = uint8(az)
	if uint32(base.I32_wrap_i64(az)) < uint32(aN) {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cj
	if d != 0 {
		goto ad
	}
	u = 0
ae:
	if u == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[5])))
	if int32(uint32(ac)>>16) != u {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aP = c + dp
	aQ = ac & 65535
	aR = aQ << 3
	*(*int64)(unsafe.Add(a, uint32(aP+aR+ac&65528)+8)) = 0
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))) = uint8(dq)
af:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = U
	if d != 0 {
		goto ag
	}
	v = 0
ah:
	if v == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[6])))
	if int32(uint32(ad)>>16) != v {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aS = c + dt
	aT = ad & 65535
	aU = aT << 3
	*(*int64)(unsafe.Add(a, uint32(aS+aU+ad&65528)+8)) = 0
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))) = uint8(du)
ai:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = V
	if d != 0 {
		goto aj
	}
	w = 0
ak:
	if w == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[7])))
	if int32(uint32(ae)>>16) != w {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aV = c + dx
	aW = ae & 65535
	aX = aW << 3
	*(*int64)(unsafe.Add(a, uint32(aV+aX+ae&65528)+8)) = 0
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))) = uint8(dy)
al:
	Fn9120(m, b+3856, 2)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aA
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = g
	if d != 0 {
		goto am
	}
	x = 0
an:
	if x == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[8])))
	if int32(uint32(af)>>16) != x {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aY = c + dB
	aZ = af & 65535
	a0 = 3
	a1 = aZ << (uint(a0) % 32)
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(aY+a1+af&65528)+8)) = h1
	*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a1&524224))) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < uint32(a0) {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = 0
	a2 = 0
	h2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fL == 7 {
		goto ao
	}
	k = a2
ap:
	if k == 0 {
		y = a2
		goto aq
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	y = dD
aq:
	if y == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[9])))
	if int32(uint32(ag)>>16) != y {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a3 = c + dE
	a4 = ag & 65535
	a5 = a4 << 3
	*(*int64)(unsafe.Add(a, uint32(a3+a5+ag&65528)+8)) = 0
	dF = 195
	*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))) = uint8(dF)
	Fn10056(m, k)
	a = m.M
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = ck
	if d != 0 {
		goto as
	}
	z = 0
at:
	if z == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[10])))
	if int32(uint32(ah)>>16) != z {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a6 = c + dI
	a7 = ah & 65535
	a8 = a7 << 3
	*(*int64)(unsafe.Add(a, uint32(a6+a8+ah&65528)+8)) = 0
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))) = uint8(dJ)
au:
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fV
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	dL = Fn10113(m, ba+4013, q)
	a = m.M
	cl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cl
	c0 = base.F64_convert_i32_u(dL)
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = c0
	dM = Fn10113(m, ba+4014, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cl
	c1 = base.F64_convert_i32_u(dM)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = c1
	h3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fW == 7 {
		goto av
	}
	A = a9
aw:
	if A == 0 {
		B = a9
		goto ax
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dN
ax:
	if B == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[12])))
	if int32(uint32(ai)>>16) != B {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bb = c + dO
	bc = ai & 65535
	bd = bc << 3
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = fX
	h4 = *(*float64)(unsafe.Add(a, uint32(bb+bd+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = h4
ay:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cm
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f0
	if base.I32_wrap_i64(cm) != 6 {
		goto az
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f2
	Fn8778(m, b+1440, b+848)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(cn+-1) {
		goto aA
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) == 1 {
		goto t
	}
u:
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aj = Fn10049(m, dY, 72)
	a = m.M
	ak = c + aj
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aj + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(aj)
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gg
	Fn9302(m, b+3856, b+752, b+736, b+720)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
v:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	be = 0
	h7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gk == 7 {
		goto aB
	}
	C = be
aC:
	if C == 0 {
		D = be
		goto aD
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = d0
aD:
	if D == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[14])))
	if int32(uint32(al)>>16) != D {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bf = c + d1
	bg = al & 65535
	bh = bg << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = gl
	h8 = *(*float64)(unsafe.Add(a, uint32(bf+bh+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = h8
aE:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cw
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gp
	if base.I32_wrap_i64(cw) != 6 {
		goto aF
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gr
	Fn8778(m, b+1408, b+624)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(cx+-1) {
		goto aG
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) == 1 {
		goto x
	}
y:
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	am = Fn10049(m, d8, 72)
	a = m.M
	an = c + am
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am + 16
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(am)
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gF
	Fn9302(m, b+3856, b+528, b+512, b+496)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gJ
aH:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	ia = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aB = gK
	aC = ia
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = aC
	bi = 5
	Fn9120(m, b+3856, bi)
	a = m.M
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gM
	ib = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	i = c + base.I32_trunc_sat_f64_u(ib)
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ic
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(gN)
	ea = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(ea)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = c0
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = c1
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = h6
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = aC
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if bj != 0 {
		goto aJ
	}
	eb = Fn10115(m, 479952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(eb)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gQ
	Fn9394(m, b+3856, b+480, 2293368, b+464)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = g
	if d != 0 {
		goto aL
	}
	E = 0
aM:
	if E == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[16])))
	if int32(uint32(ao)>>16) != E {
		goto z
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	ee = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bk = c + ee
	bl = ao & 65535
	bm = 3
	bn = bl << (uint(bm) % 32)
	id = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(bk+bn+ao&65528)+8)) = id
	*(*uint8)(unsafe.Add(a, uint32(bk+bl+bn&524224))) = uint8(cI)
	if uint32(base.I32_wrap_i64(cI)) < uint32(bm) {
		goto A
	}
	Fn10056(m, d)
	a = m.M
A:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gW
	bo = 0
	ie = *(*float64)(unsafe.Add(a, uint32(l3)))
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gX == 7 {
		goto aN
	}
	l = bo
aO:
	if l == 0 {
		F = bo
		goto aP
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	F = eg
aP:
	if F == 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[17])))
	if int32(uint32(ap)>>16) != F {
		goto B
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bp = c + eh
	bq = ap & 65535
	br = 3
	bs = bq << (uint(br) % 32)
	ig = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(bp+bs+ap&65528)+8)) = ig
	*(*uint8)(unsafe.Add(a, uint32(bp+bq+bs&524224))) = uint8(cJ)
	if uint32(base.I32_wrap_i64(cJ)) < uint32(br) {
		goto C
	}
	Fn10056(m, l)
	a = m.M
C:
	bt = 0
	ih = *(*float64)(unsafe.Add(a, uint32(l3)))
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g2 == 7 {
		goto aQ
	}
	n = bt
aR:
	if n == 0 {
		G = bt
		goto aS
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	G = ej
aS:
	if G == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[18])))
	if int32(uint32(aq)>>16) != G {
		goto D
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	ek = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	bu = c + ek
	bv = aq & 65535
	bw = 3
	bx = bv << (uint(bw) % 32)
	ii = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	*(*float64)(unsafe.Add(a, uint32(bu+bx+aq&65528)+8)) = ii
	*(*uint8)(unsafe.Add(a, uint32(bu+bv+bx&524224))) = uint8(cK)
	if uint32(base.I32_wrap_i64(cK)) < uint32(bw) {
		goto E
	}
	Fn10056(m, n)
	a = m.M
E:
	by = 0
	ij = *(*float64)(unsafe.Add(a, uint32(l3)))
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g7 == 7 {
		goto aT
	}
	o = by
aU:
	if o == 0 {
		H = by
		goto aV
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	H = em
aV:
	if H == 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[19])))
	if int32(uint32(ar)>>16) != H {
		goto F
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	en = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	bz = c + en
	bA = ar & 65535
	bB = 3
	bC = bA << (uint(bB) % 32)
	ik = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(bz+bC+ar&65528)+8)) = ik
	*(*uint8)(unsafe.Add(a, uint32(bz+bA+bC&524224))) = uint8(cL)
	if uint32(base.I32_wrap_i64(cL)) < uint32(bB) {
		goto G
	}
	Fn10056(m, o)
	a = m.M
G:
	bD = 0
	il = *(*float64)(unsafe.Add(a, uint32(l3)))
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hc == 7 {
		goto aW
	}
	p = bD
aX:
	if p == 0 {
		I = bD
		goto aY
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	I = ep
aY:
	if I == 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[20])))
	if int32(uint32(as)>>16) != I {
		goto H
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	eq = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bE = c + eq
	bF = as & 65535
	bG = 3
	bH = bF << (uint(bG) % 32)
	im = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(bE+bH+as&65528)+8)) = im
	*(*uint8)(unsafe.Add(a, uint32(bE+bF+bH&524224))) = uint8(cM)
	if uint32(base.I32_wrap_i64(cM)) < uint32(bG) {
		goto I
	}
	Fn10056(m, p)
	a = m.M
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(bI)
	bJ = c + bI
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+32)))
	in = *(*float64)(unsafe.Add(a, uint32(bJ)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = in
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hh
	Fn9881(m, b+1632, b+288, b+272)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hj
	Fn10157(m, b+1616, b+256, 430880, 4324704)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bK = 0
	io = *(*float64)(unsafe.Add(a, uint32(l3)))
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hk == 7 {
		goto aZ
	}
	J = bK
a0:
	if J == 0 {
		K = bK
		goto a1
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eu
a1:
	if K == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[21])))
	if int32(uint32(at)>>16) != K {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bL = c + ev
	bM = at & 65535
	bN = bM << 3
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	bO = bL + bN + at&65528 + 8
	bP = ew
a2:
	bQ = 0
	ip = *(*float64)(unsafe.Add(a, uint32(l3)))
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hn == 7 {
		goto a3
	}
	L = bQ
a4:
	if L == 0 {
		N = bQ
		goto a5
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = ez
a5:
	iq = *(*float64)(unsafe.Add(a, uint32(bO)))
	if N == 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[22])))
	if int32(uint32(au)>>16) != N {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bR = c + eA
	bS = au & 65535
	bT = bS << 3
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ho
	ir = *(*float64)(unsafe.Add(a, uint32(bR+bT+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = ir
a6:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cO
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hr
	bU = 0
	is = *(*float64)(unsafe.Add(a, uint32(l3)))
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hs == 7 {
		goto a7
	}
	O = bU
a8:
	if O == 0 {
		P = bU
		goto a9
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = eC
a9:
	it = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if P == 0 {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[23])))
	if int32(uint32(av)>>16) != P {
		goto L
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bV = c + eD
	bW = av & 65535
	bX = bW << 3
	ht = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ht
	iu = *(*float64)(unsafe.Add(a, uint32(bV+bX+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = iu
ba:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cP
	bY = 5
	Fn9120(m, b+3856, bY)
	a = m.M
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hx
	iv = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	h = c + base.I32_trunc_sat_f64_u(iv)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = iq
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = it
	eF = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(eF)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cO)
	iw = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = iw
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(hy)
	eG = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(eG)
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 4683846416802512896
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if bZ != 0 {
		goto bb
	}
	eH = Fn10115(m, 480008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(eH)
	cR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cR
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hB
	Fn9394(m, b+3856, b+192, 2293440, b+176)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
bc:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hF
	Fn9900(m, b+1536, b+160, b+144)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hH
	Fn10157(m, b+3856, b+128, 289144, 4324992)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cS
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	Fn9881(m, b+1504, b+112, b+96)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = g
	if d != 0 {
		goto bd
	}
	Q = 0
be:
	if Q == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[25])))
	if int32(uint32(aw)>>16) != Q {
		goto M
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	eN = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b0 = c + eN
	b1 = aw & 65535
	b2 = 3
	b3 = b1 << (uint(b2) % 32)
	ix = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(b0+b3+aw&65528)+8)) = ix
	*(*uint8)(unsafe.Add(a, uint32(b0+b1+b3&524224))) = uint8(cU)
	if uint32(base.I32_wrap_i64(cU)) < uint32(b2) {
		goto N
	}
	Fn10056(m, d)
	a = m.M
N:
	b4 = 0
	iy = *(*float64)(unsafe.Add(a, uint32(l3)))
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hO == 7 {
		goto bf
	}
	R = b4
bg:
	if R == 0 {
		S = b4
		goto bh
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = eP
bh:
	if S == 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[26])))
	if int32(uint32(ax)>>16) != S {
		goto O
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	b5 = c + eQ
	b6 = ax & 65535
	b7 = b6 << 3
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(b5+b6+b7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = hP
	iz = *(*float64)(unsafe.Add(a, uint32(b5+b7+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = iz
bi:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
	Fn10157(m, b+1648, b+32, 268120, 4325208)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = g
	if d != 0 {
		goto bj
	}
	T = 0
bk:
	if T == 0 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[27])))
	if int32(uint32(ay)>>16) != T {
		goto P
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	eU = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b8 = c + eU
	b9 = ay & 65535
	ca = 3
	cb = b9 << (uint(ca) % 32)
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(b8+cb+ay&65528)+8)) = iA
	*(*uint8)(unsafe.Add(a, uint32(b8+b9+cb&524224))) = uint8(cX)
	if uint32(base.I32_wrap_i64(cX)) < uint32(ca) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hX
	m.G0 = b + 3872
	return
Q:
	if cc == 0 {
		goto e
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eY
	c9 = Fn10003(m, b+1328)
	a = m.M
	if c9 == 0 {
		goto e
	}
	goto d
X:
	Fn10017(m, 42, 96824)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10017(m, 42, 96824)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96968)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	d = base.I32_trunc_sat_f64_u(g)
	goto V
g:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fe
	Fn9166(m, b+3856, b+1216, 440760, b+1200, 4323264, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto h
Y:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = dh
	goto Z
i:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fk
	Fn9166(m, b+3856, b+1184, 455032, b+1168, 4323336, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aa
ab:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = dl
	goto ac
j:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fp
	Fn9166(m, b+3856, b+1152, 143416, b+1136, 4323408, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto k
ad:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = do
	goto ae
l:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fv
	Fn9166(m, b+3856, b+1120, 430584, b+1104, 4323480, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto af
ag:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = ds
	goto ah
m:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fz
	Fn9166(m, b+3856, b+1088, 317152, b+1072, 4323552, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto ai
aj:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = dw
	goto ak
n:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fD
	Fn9166(m, b+3856, b+1056, 268120, b+1040, 4323624, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto al
am:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = dA
	goto an
o:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fI
	Fn9166(m, b+3856, b+1024, 318152, b+1008, 4323696, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto p
ao:
	k = base.I32_trunc_sat_f64_u(h2)
	goto ap
q:
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fP
	Fn9166(m, b+3856, b+992, 125304, b+976, 4323768, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto ar
as:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	z = dH
	goto at
r:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fT
	Fn9166(m, b+3856, b+960, 479936, b+944, 4323840, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto au
av:
	A = base.I32_trunc_sat_f64_u(h3)
	goto aw
s:
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fZ
	Fn9162(m, b+3856, b+928, 435528, 4324056)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto ay
az:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	Fn10157(m, b+1568, b+912, 207472, 6243000)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ct
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gd
	Fn9870(m, b+3856, b+896, b+880, b+864)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto v
t:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = co
	Fn10157(m, b+3856, b+816, 207472, 4324128)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = h5
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cq
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f9
	Fn9870(m, b+3856, b+800, b+784, b+768)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto v
aA:
	if cn == 0 {
		goto u
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f4
	dQ = Fn10003(m, b+832)
	a = m.M
	if dQ == 0 {
		goto u
	}
	goto t
aB:
	C = base.I32_trunc_sat_f64_u(h7)
	goto aC
w:
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gn
	Fn9162(m, b+3856, b+704, 454800, 4324200)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aE
aF:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	Fn10157(m, b+1520, b+688, 207472, 6243072)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cE
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gB
	Fn9870(m, b+3856, b+672, b+656, b+640)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	aB = gC
	aC = h9
	goto aI
x:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cy
	Fn10157(m, b+1552, b+592, 207472, 4324272)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cB
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gx
	Fn9870(m, b+1584, b+576, b+560, b+544)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aH
aG:
	if cx == 0 {
		goto y
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gt
	d3 = Fn10003(m, b+608)
	a = m.M
	if d3 == 0 {
		goto y
	}
	goto x
aJ:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bj)
	goto aK
aL:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	E = ed
	goto aM
z:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gU
	Fn9166(m, b+3856, b+448, 430896, b+432, 4324344, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto A
aN:
	l = base.I32_trunc_sat_f64_u(ie)
	goto aO
B:
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g1
	Fn9166(m, b+3856, b+416, 455032, b+400, 4324416, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto C
aQ:
	n = base.I32_trunc_sat_f64_u(ih)
	goto aR
D:
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g6
	Fn9166(m, b+3856, b+384, 125304, b+368, 4324488, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto E
aT:
	o = base.I32_trunc_sat_f64_u(ij)
	goto aU
F:
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hb
	Fn9166(m, b+3856, b+352, 317152, b+336, 4324560, 1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto G
aW:
	p = base.I32_trunc_sat_f64_u(il)
	goto aX
H:
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hg
	Fn9166(m, b+3856, b+320, 479936, b+304, 4324632, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto I
aZ:
	J = base.I32_trunc_sat_f64_u(io)
	goto a0
J:
	hl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hm
	Fn9162(m, b+3856, b+240, 430896, 4324776)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	bO = b + 3856
	bP = ey
	goto a2
a3:
	L = base.I32_trunc_sat_f64_u(ip)
	goto a4
K:
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hq
	Fn9162(m, b+3856, b+224, 317152, 4324848)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto a6
a7:
	O = base.I32_trunc_sat_f64_u(is)
	goto a8
L:
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hv
	Fn9162(m, b+3856, b+208, 317152, 4324920)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto ba
bb:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bZ)
	goto bc
bd:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	Q = eM
	goto be
M:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hN
	Fn9166(m, b+3856, b+80, 430584, b+64, 4325064, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto N
bf:
	R = base.I32_trunc_sat_f64_u(iy)
	goto bg
O:
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hR
	Fn9162(m, b+3856, b+48, 430584, 4325136)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto bi
bj:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	T = eT
	goto bk
P:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hV
	Fn9166(m, b+3856, b+16, 268120, b, 4325280, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cH, b, cI, cJ, aw, c, e, cK, f, N, cL, ax, ay, az, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, aA, g, cU, h, O, cV, aB, aC, aD, cW int32
	var cX, i, cY, cZ, c0, c1, c2, c3, c4, aE, j, c5, k, P, c6, aF int32
	var aG, aH, c7, c8, aI, l, c9, n, Q, da, aJ, aK, aL, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, aM, o, dm, p, R, dn, aN, aO int32
	var aP, do, dp, aQ, q, dq, r, S, dr, aR, aS, aT, ds, dt, du, aU int32
	var s, dv, t, T, dw, aV, aW, aX, dx, dy, aY, u, dz, v, U, dA int32
	var aZ, a0, a1, dB, dC, dD, dE, dF, a2, w, dG, x, V, dH, a3, a4 int32
	var a5, dI, dJ, dK, dL, a6, y, dM, z, W, dN, a7, a8, a9, dO, dP int32
	var ba, A, dQ, B, X, dR, bb, bc, bd, dS, dT, dU, dV, dW, be, C int32
	var dX, D, Y, dY, bf, bg, bh, dZ, d0, bi, E, d1, F, Z, d2, bj int32
	var bk, bl, d3, d4, bm, G, d5, H, aa, d6, bn, bo, bp, d7, d8, bq int32
	var I, d9, J, ab, ea, br, bs, bt, eb, ec, ed, bu, K, ee, L, ac int32
	var ef, bv, bw, bx, eg, eh, ei int32
	var d, ej, ek, el, em, en, eo, by, bz, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, bA, eB, eC, bB, bC, eD, eE, bD, bE, ad, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, ae, af, eO, eP, eQ, eR, bF, eS int64
	var bG, eT, eU, eV, bH, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, ag, ah, bI int64
	var bJ, bK, bL, fA, fB, fC, fD, fE, fF, bM, bN, fG, fH, bO, fI, bP int64
	var fJ, fK, fL, bQ, fM, fN, fO, fP, bR, bS, fQ, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, bT, bU, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, ai, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, aj, ak, bV, bW, gu, gv, gw, gx, gy, gz, gA, gB int64
	var bX, bY, gC, gD, bZ, b0, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var al, am, b1, b2, gO, gP, gQ, gR, gS, gT, gU, gV, b3, b4, gW, gX int64
	var b5, b6, gY, gZ, g0, g1, g2, g3, an, g4, g5, g6, g7, g8, g9, ha int64
	var hb, hc, ao, ap, b7, b8, hd, he, hf, hg, aq, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, ar, as, b9, ca, hq, hr, hs, ht, hu, hv, hw, hx int64
	var cb, cc, hy, hz, cd, ce, hA, hB, hC, hD, hE, hF, at, hG, hH, hI int64
	var hJ, hK, hL, hM, cf, cg, hN, hO, hP, hQ, hR, hS, hT, hU, au, av int64
	var ch, ci, hV, hW, hX, hY, hZ, h0, cj, ck, h1, h2, h3, h4, h5, h6 int64
	var h7, h8, cl, cm, h9, ia, cn, co, ib, ic, id, ie, ig, ih, ii, ij int64
	var cp, cq, ik, il, im, in, cr int64
	var io, ip, iq, ir, cs, ct, is, it, cu, iu, cv, cw, iv, iw, ix, iy float64
	var iz, cx, cy, cz, cA, iA, iB, iC, iD, iE, iF, iG, iH, cB, cC, iI float64
	var iJ, cD, cE, iK, iL, iM, iN, cF, cG, iO, iP, iQ, iR, iS, iT, iU float64
	var iV, iW, iX float64
	cH = m.G0
	b = cH - 4112
	m.G0 = b
	if 33030144 <= uint32(b+2064) {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cI-(b+2064)) < 131073 {
		goto g
	}
	Fn8678(m, b+2064)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
g:
	d = 0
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
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ek
	aw = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	io = *(*float64)(unsafe.Add(a, uint32(l3)))
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if el == 7 {
		goto I
	}
	e = aw
J:
	if e == 0 {
		f = aw
		goto K
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = cK
K:
	if f == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(N)>>16) != f {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ax = c + cL
	ay = N & 65535
	az = ay << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = em
	ip = *(*float64)(unsafe.Add(a, uint32(ax+az+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = ip
L:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = by
	ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eq
	Fn10157(m, b+2000, b+1744, 136208, 3953472)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = et
	Fn9870(m, b+1920, b+1728, b+1712, b+1696)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ey
	Fn10157(m, b+2048, b+1680, 130592, 3953544)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eA
	Fn10157(m, b+2032, b+1664, 128032, 3953616)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if bA == 0 {
		goto b
	}
	if bA != 7 {
		goto M
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(iq) == 0 {
		goto b
	}
M:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eC
	Fn10157(m, b+2016, b+1648, 128040, 3953688)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if bB == 0 {
		goto b
	}
	if bB != 7 {
		goto i
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(ir) != 0 {
		goto i
	}
b:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bC
N:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ad
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eF
	if 1 < uint64(ad+-1) {
		goto O
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto j
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	cu = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = cu
	i = c + l1
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	iu = *(*float64)(unsafe.Add(a, uint32(i)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bF
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eS
	Fn10157(m, b+1920, b+1536, 445456, 3953904)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bG
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eT
	if base.I32_wrap_i64(bG) != 6 {
		goto P
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eV
	Fn8778(m, b+1904, b+1440)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(bH+-1) {
		goto Q
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto k
	}
l:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fp
	Fn9870(m, b+1920, b+1328, b+1312, b+1296)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fr
R:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ft
S:
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fv
	aE = 0
	iv = *(*float64)(unsafe.Add(a, uint32(l3)))
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fw == 7 {
		goto T
	}
	j = aE
U:
	if j == 0 {
		k = aE
		goto V
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = c5
V:
	if k == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[29])))
	if int32(uint32(P)>>16) != k {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aF = c + c6
	aG = P & 65535
	aH = aG << 3
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fx
	iw = *(*float64)(unsafe.Add(a, uint32(aF+aH+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iw
W:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ag
	bI = 4688818270944362496
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bJ
	bK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bK
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ah
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bK
	Fn9876(m, b+1920, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aI = 0
	ix = *(*float64)(unsafe.Add(a, uint32(l3)))
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fC == 7 {
		goto X
	}
	l = aI
Y:
	if l == 0 {
		n = aI
		goto Z
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = c9
Z:
	if n == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[30])))
	if int32(uint32(Q)>>16) != n {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aJ = c + da
	aK = Q & 65535
	aL = aK << 3
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fD
	iy = *(*float64)(unsafe.Add(a, uint32(aJ+aL+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iy
aa:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bM
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fH
	Fn9881(m, b+1920, b+1184, b+1168)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = cu
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	iz = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bO
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fI
	Fn10157(m, b+1920, b+1152, 448152, 3954192)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bP
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fJ
	if base.I32_wrap_i64(bP) != 6 {
		goto ab
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fL
	Fn8778(m, b+1856, b+1056)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(bQ+-1) {
		goto ac
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto o
	}
p:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gd
	Fn9870(m, b+1920, b+944, b+928, b+912)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gf
ad:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gh
ae:
	gi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gj
	Fn10157(m, b+1920, b+896, 130528, 3954336)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ai
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gk
	if 1 < uint64(ai+-1) {
		goto af
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto q
	}
r:
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gR
	aY = 0
	iG = *(*float64)(unsafe.Add(a, uint32(l3)))
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gS == 7 {
		goto ag
	}
	u = aY
ah:
	if u == 0 {
		v = aY
		goto ai
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = dz
ai:
	if v == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[31])))
	if int32(uint32(U)>>16) != v {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aZ = c + dA
	a0 = U & 65535
	a1 = a0 << 3
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gT
	iH = *(*float64)(unsafe.Add(a, uint32(aZ+a1+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iH
aj:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b3
	gW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gX
	Fn10157(m, b+1920, b+640, 130592, 3954768)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b6
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g0
	Fn9870(m, b+1920, b+624, b+608, b+592)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
ak:
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g3
	Fn10157(m, b+1920, b+576, 128088, 3954840)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = an
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g4
	if 1 < uint64(an+-1) {
		goto al
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) == 1 {
		goto t
	}
d:
	hf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hg
	Fn10157(m, b+1920, b+480, 143928, 3954984)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aq
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hh
	if 1 < uint64(aq+-1) {
		goto am
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto u
	}
e:
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ht
	ba = 0
	iM = *(*float64)(unsafe.Add(a, uint32(l3)))
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hu == 7 {
		goto an
	}
	A = ba
ao:
	if A == 0 {
		B = ba
		goto ap
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dQ
ap:
	if B == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[32])))
	if int32(uint32(X)>>16) != B {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bb = c + dR
	bc = X & 65535
	bd = bc << 3
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hv
	iN = *(*float64)(unsafe.Add(a, uint32(bb+bd+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iN
aq:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cb
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hz
	Fn10157(m, b+1920, b+368, 127912, 3955200)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ce
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hC
	Fn9870(m, b+1920, b+352, b+336, b+320)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hF
	Fn10157(m, b+1920, b+304, 3152, 3955272)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = at
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hG
	if 1 < uint64(at+-1) {
		goto ar
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto w
	}
f:
	bu = 0
	iW = *(*float64)(unsafe.Add(a, uint32(l3)))
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ig == 7 {
		goto as
	}
	K = bu
at:
	if K == 0 {
		L = bu
		goto au
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = ee
au:
	if L == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[33])))
	if int32(uint32(ac)>>16) != L {
		goto x
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bv = c + ef
	bw = ac & 65535
	bx = bw << 3
	ih = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ih
	iX = *(*float64)(unsafe.Add(a, uint32(bv+bx+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iX
av:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = il
	Fn9881(m, b+1920, b+16, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ei == 0 {
		goto aw
	}
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = in
ax:
	m.G0 = b + 4112
	return
a:
	return
I:
	e = base.I32_trunc_sat_f64_u(io)
	goto J
h:
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eo
	Fn9162(m, b+1920, b+1760, 444960, 3953400)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto L
i:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eE
	Fn10157(m, b+1920, b+1632, 222232, 3953760)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bD
	goto N
j:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eJ
	aA = 0
	is = *(*float64)(unsafe.Add(a, uint32(l3)))
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eK == 7 {
		goto ay
	}
	g = aA
az:
	if g == 0 {
		h = aA
		goto aA
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cU
aA:
	if h == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(O)>>16) != h {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aB = c + cV
	aC = O & 65535
	aD = aC << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eL
	it = *(*float64)(unsafe.Add(a, uint32(aB+aD+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = it
aB:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ae
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eR
	Fn9870(m, b+1920, b+1584, b+1568, b+1552)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
O:
	if ad == 0 {
		goto c
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eH
	cT = Fn10003(m, b+1616)
	a = m.M
	if cT == 0 {
		goto c
	}
	goto j
ay:
	g = base.I32_trunc_sat_f64_u(is)
	goto az
y:
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eN
	Fn9162(m, b+1920, b+1600, 448272, 3953832)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aB
P:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e9
	Fn10157(m, b+1936, b+1520, 96720, 6224640)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fh
	Fn9876(m, b+1920, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fj
	goto S
k:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eZ
	Fn10157(m, b+1952, b+1408, 96720, 3953976)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e7
	Fn9876(m, b+1968, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto R
Q:
	if bH == 0 {
		goto l
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eX
	cZ = Fn10003(m, b+1424)
	a = m.M
	if cZ == 0 {
		goto l
	}
	goto k
T:
	j = base.I32_trunc_sat_f64_u(iv)
	goto U
m:
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fz
	Fn9162(m, b+1920, b+1280, 444072, 3954048)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto W
X:
	l = base.I32_trunc_sat_f64_u(ix)
	goto Y
n:
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fF
	Fn9162(m, b+1920, b+1200, 444040, 3954120)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aa
ab:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fZ
	Fn10157(m, b+1920, b+1136, 96720, 6224712)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bU
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bT
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f5
	Fn9876(m, b+1920, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f7
	goto ae
o:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fP
	Fn10157(m, b+1920, b+1024, 96720, 3954264)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bS
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fV
	Fn9876(m, b+1920, b+1008, b+992, b+976, b+960)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fX
	goto ad
ac:
	if bQ == 0 {
		goto p
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fN
	de = Fn10003(m, b+1040)
	a = m.M
	if de == 0 {
		goto p
	}
	goto o
q:
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gp
	aM = 0
	iA = *(*float64)(unsafe.Add(a, uint32(l3)))
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gq == 7 {
		goto aC
	}
	o = aM
aD:
	if o == 0 {
		p = aM
		goto aE
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dm
aE:
	if p == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[35])))
	if int32(uint32(R)>>16) != p {
		goto z
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aN = c + dn
	aO = R & 65535
	aP = aO << 3
	gr = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gr
	iB = *(*float64)(unsafe.Add(a, uint32(aN+aP+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iB
aF:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aj
	bV = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ak
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bV
	Fn9870(m, b+1920, b+848, b+832, b+816)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gx
	aQ = 0
	iC = *(*float64)(unsafe.Add(a, uint32(l3)))
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gy == 7 {
		goto aG
	}
	q = aQ
aH:
	if q == 0 {
		r = aQ
		goto aI
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dq
aI:
	if r == 0 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[36])))
	if int32(uint32(S)>>16) != r {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aR = c + dr
	aS = S & 65535
	aT = aS << 3
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gz
	iD = *(*float64)(unsafe.Add(a, uint32(aR+aT+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iD
aJ:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bX
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gD
	Fn10157(m, b+1920, b+784, 130592, 3954552)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b0
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gG
	Fn9870(m, b+1920, b+768, b+752, b+736)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gJ
	aU = 0
	iE = *(*float64)(unsafe.Add(a, uint32(l3)))
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gK == 7 {
		goto aK
	}
	s = aU
aL:
	if s == 0 {
		t = aU
		goto aM
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dv
aM:
	if t == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[37])))
	if int32(uint32(T)>>16) != t {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aV = c + dw
	aW = T & 65535
	aX = aW << 3
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gL
	iF = *(*float64)(unsafe.Add(a, uint32(aV+aX+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iF
aN:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = al
	b1 = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b1
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = am
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b1
	Fn9870(m, b+1920, b+704, b+688, b+672)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto ak
af:
	if ai == 0 {
		goto r
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gm
	dl = Fn10003(m, b+880)
	a = m.M
	if dl == 0 {
		goto r
	}
	goto q
aC:
	o = base.I32_trunc_sat_f64_u(iA)
	goto aD
z:
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gt
	Fn9162(m, b+1920, b+864, 444056, 3954408)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aF
aG:
	q = base.I32_trunc_sat_f64_u(iC)
	goto aH
A:
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gB
	Fn9162(m, b+1920, b+800, 443768, 3954480)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aJ
aK:
	s = base.I32_trunc_sat_f64_u(iE)
	goto aL
B:
	gM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gN
	Fn9162(m, b+1920, b+720, 444056, 3954624)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aN
ag:
	u = base.I32_trunc_sat_f64_u(iG)
	goto ah
s:
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gV
	Fn9162(m, b+1920, b+656, 443768, 3954696)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aj
t:
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g8
	a2 = 0
	iI = *(*float64)(unsafe.Add(a, uint32(l3)))
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g9 == 7 {
		goto aO
	}
	w = a2
aP:
	if w == 0 {
		x = a2
		goto aQ
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dG
aQ:
	if x == 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[38])))
	if int32(uint32(V)>>16) != x {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a3 = c + dH
	a4 = V & 65535
	a5 = a4 << 3
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ha
	iJ = *(*float64)(unsafe.Add(a, uint32(a3+a5+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iJ
aR:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ao
	b7 = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b7
	Fn9870(m, b+1920, b+528, b+512, b+496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto d
al:
	if an == 0 {
		goto d
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g6
	dF = Fn10003(m, b+560)
	a = m.M
	if dF == 0 {
		goto d
	}
	goto t
aO:
	w = base.I32_trunc_sat_f64_u(iI)
	goto aP
C:
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hc
	Fn9162(m, b+1920, b+544, 444056, 3954912)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aR
u:
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hl
	a6 = 0
	iK = *(*float64)(unsafe.Add(a, uint32(l3)))
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hm == 7 {
		goto aS
	}
	y = a6
aT:
	if y == 0 {
		z = a6
		goto aU
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dM
aU:
	if z == 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[39])))
	if int32(uint32(W)>>16) != z {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a7 = c + dN
	a8 = W & 65535
	a9 = a8 << 3
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hn
	iL = *(*float64)(unsafe.Add(a, uint32(a7+a9+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iL
aV:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ar
	b9 = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	Fn9870(m, b+1920, b+432, b+416, b+400)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto e
am:
	if aq == 0 {
		goto e
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hj
	dL = Fn10003(m, b+464)
	a = m.M
	if dL == 0 {
		goto e
	}
	goto u
aS:
	y = base.I32_trunc_sat_f64_u(iK)
	goto aT
D:
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hp
	Fn9162(m, b+1920, b+448, 444056, 3955056)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aV
an:
	A = base.I32_trunc_sat_f64_u(iM)
	goto ao
v:
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hx
	Fn9162(m, b+1920, b+384, 443768, 3955128)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aq
w:
	be = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l3)))
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hJ == 7 {
		goto aW
	}
	C = be
aX:
	if C == 0 {
		D = be
		goto aY
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dX
aY:
	if D == 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[40])))
	if int32(uint32(Y)>>16) != D {
		goto E
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bf = c + dY
	bg = Y & 65535
	bh = bg << 3
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hK
	iP = *(*float64)(unsafe.Add(a, uint32(bf+bh+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iP
aZ:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cf
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hO
	Fn9881(m, b+1920, b+256, b+240)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hQ
	bi = 0
	iQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hR == 7 {
		goto a0
	}
	E = bi
a1:
	if E == 0 {
		F = bi
		goto a2
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = d1
a2:
	if F == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[41])))
	if int32(uint32(Z)>>16) != F {
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bj = c + d2
	bk = Z & 65535
	bl = bk << 3
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hS
	iR = *(*float64)(unsafe.Add(a, uint32(bj+bl+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iR
a3:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = au
	ch = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ch
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	hV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	Fn9870(m, b+1920, b+208, b+192, b+176)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bm = 0
	iS = *(*float64)(unsafe.Add(a, uint32(l3)))
	hX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hX == 7 {
		goto a4
	}
	G = bm
a5:
	if G == 0 {
		H = bm
		goto a6
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = d5
a6:
	if H == 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[42])))
	if int32(uint32(aa)>>16) != H {
		goto G
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bn = c + d6
	bo = aa & 65535
	bp = bo << 3
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hY
	iT = *(*float64)(unsafe.Add(a, uint32(bn+bp+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iT
a7:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h2
	Fn9881(m, b+1920, b+144, b+128)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = h4
	bq = 0
	iU = *(*float64)(unsafe.Add(a, uint32(l3)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h5 == 7 {
		goto a8
	}
	I = bq
a9:
	if I == 0 {
		J = bq
		goto ba
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = d9
ba:
	if J == 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[43])))
	if int32(uint32(ab)>>16) != J {
		goto H
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	br = c + ea
	bs = ab & 65535
	bt = bs << 3
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = h6
	iV = *(*float64)(unsafe.Add(a, uint32(br+bt+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = iV
bb:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cl
	h9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ia
	Fn10157(m, b+1920, b+96, 3152, 3955632)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = co
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = id
	Fn9870(m, b+1920, b+80, b+64, b+48)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto f
ar:
	if at == 0 {
		goto f
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hI
	dW = Fn10003(m, b+288)
	a = m.M
	if dW == 0 {
		goto f
	}
	goto w
aW:
	C = base.I32_trunc_sat_f64_u(iO)
	goto aX
E:
	hL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hM
	Fn9162(m, b+1920, b+272, 444040, 3955344)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aZ
a0:
	E = base.I32_trunc_sat_f64_u(iQ)
	goto a1
F:
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hU
	Fn9162(m, b+1920, b+224, 444056, 3955416)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto a3
a4:
	G = base.I32_trunc_sat_f64_u(iS)
	goto a5
G:
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h0
	Fn9162(m, b+1920, b+160, 444040, 3955488)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto a7
a8:
	I = base.I32_trunc_sat_f64_u(iU)
	goto a9
H:
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h8
	Fn9162(m, b+1920, b+112, 443768, 3955560)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto bb
as:
	K = base.I32_trunc_sat_f64_u(iW)
	goto at
x:
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ij
	Fn9162(m, b+1920, b+32, 268064, 3955704)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto av
aw:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto ax
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var N, b, O, P, f, Q, c, e, R, S, T, j, U, V, W, k int32
	var X, Y, Z, aa, l, ab, ac, ad, n, ae, af, ag, o, ah, d, p int32
	var ai, aj, ak, al, am, i, an int32
	var g, q, r, ao, ap, s, t, aq, ar, u, v, as, at, w, x, au int64
	var av, y, z, aw, ax, A, B, ay, az, C, aA, aB, aC, D, E, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, F int64
	var G, aT, aU, aV, aW int64
	var aX, aY, H, I, J, K, h, L float64
	N = m.G0
	b = N - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+560)) < 131073 {
		goto f
	}
	Fn8678(m, b+560)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f|128 == 195 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Q
a:
	p = d + l1
	aY = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aY
	C = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Fn10157(m, b+528, b+160, 376, 3610608)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	Fn8763(m, b+400, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	E = 4687669143854383104
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn9218(m, b+512, b+128, b+112, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
c:
	m.G0 = b + 2608
	return
b:
	return
d:
	H = *(*float64)(unsafe.Add(a, uint32(l6)))
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if F != 1 {
		goto j
	}
	if base.F64_eq(H, float64(64)) != 0 {
		goto g
	}
	h = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = h
	L = float64(0)
	if base.F64_gt(h, L)|base.F64_lt(h, L) != 1 {
		goto k
	}
	an = Fn10115(m, 309688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(an)
k:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4685061926907019264
	goto c
i:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = c + base.I32_trunc_sat_f64_u(aX)
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	switch R + -14 {
	case 0:
		goto m
	case 1:
	default:
		d = c
		goto a
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	}
	if f != 195 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	o = af
r:
	if o != 84 {
		d = c
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	B = 4681734804721369088
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	ah = Fn10130(m, b+368, b+352)
	a = m.M
	if ah != 0 {
		goto d
	}
	d = c
	goto a
p:
	if f != 195 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	n = ac
t:
	if n != 84 {
		d = c
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	z = 4681754595930669056
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	ae = Fn10130(m, b+336, b+320)
	a = m.M
	if ae == 0 {
		d = c
		goto a
	}
	goto d
m:
	if f != 195 {
		goto u
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	l = Z
v:
	if l != 84 {
		d = c
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	x = 4681752946663227392
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	ab = Fn10130(m, b+304, b+288)
	a = m.M
	if ab != 0 {
		goto d
	}
	d = c
	goto a
n:
	if f != 195 {
		goto w
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	k = V
x:
	if k != 84 {
		d = c
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = 4681984393860874240
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	X = Fn10130(m, b+256, b+240)
	a = m.M
	if X != 0 {
		goto l
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	v = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Y = Fn10130(m, b+224, b+208)
	a = m.M
	if Y == 0 {
		d = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683840094610653184
	goto c
o:
	if f != 195 {
		goto y
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	j = S
z:
	if j != 84 {
		d = c
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	r = 4689050267897823232
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	U = Fn10130(m, b+192, b+176)
	a = m.M
	if U == 0 {
		d = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
y:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = T
	goto z
w:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	k = W
	goto x
u:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	l = aa
	goto v
s:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = ad
	goto t
q:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	o = ag
	goto r
g:
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(G+-1) {
		goto A
	}
	J = *(*float64)(unsafe.Add(a, uint32(l5)))
	K = float64(0)
	i = base.F64_gt(J, K) | base.F64_lt(J, K) ^ 1
h:
	h = base.F64_convert_i32_u(i)
	goto e
j:
	I = float64(1)
	if base.I32_wrap_i64(F) != 1 {
		h = I
		goto e
	}
	if base.I32_trunc_sat_f64_u(H) != 64 {
		h = I
		goto e
	}
	goto g
A:
	if base.B2i32(G == 0) != 0 {
		i = 1
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	am = Fn10003(m, b+272)
	a = m.M
	i = base.B2i32(am == 0)
	goto h
}
func Fn4626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bO, b, bP, bQ, bR, bS, G, s, bT, bU, bV, o, d, e, bW, bX int32
	var bY, H, bZ, b0, b1, b2, I, b3, b4, b5, b6, J, b7, b8, K, b9 int32
	var L, ca, cb, cc, t, N, h, cd, ce, O, cf, cg, ch, ci, P, cj int32
	var Q, ck, cl, cm, u, R, i, cn, co, S, cp, cq, T, j, cr, cs int32
	var U, ct, cu, cv, cw, cx, V, v, cy, cz, p, cA, cB, W, cC, cD int32
	var cE, w, X, k, cF, cG, Y, cH, cI, Z, l, cJ, cK, aa, cL, cM int32
	var cN, cO, cP, ab, cQ, cR, ac, cS, ad, n, cT, cU, ae, cV, cW, cX int32
	var cY, cZ, af, c0, c1, c2, c3, ag, c4, c5, c6, c7, c8, c9, da, db int32
	var ah, dc, dd, de, df, dg, dh, di, dj, r, dk, dl, ai, dm, dn, do int32
	var aj, x, dp, dq, q, dr, ak, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC int32
	var c, dD, dE, dF, dG, dH, dI, al, am, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, an, dT, ao, dU, dV, ap, aq, ar, dW, dX, as, dY, dZ int64
	var at, au, av, d0, d1, aw, d2, d3, ax, ay, d4, d5, d6, d7, d8, d9 int64
	var ea, az, aA, eb, ec, ed, aB, ee, ef, aC, aD, eg, eh, ei, ej, ek int64
	var el, em, aE, aF, en, eo, ep, eq, er, aG, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, y, eJ, aH, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aI, eY, eZ, aJ int64
	var aK, e0, e1, e2, e3, e4, e5, e6, aL, aM, e7, e8, e9, fa, fb, aN int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, aO, aP, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, aQ, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, fW, aR, z, fX, fY, fZ, f0, f1, f2, f3, aS, aT, f4, f5, A int64
	var f6, f7, f8, f9, ga, aU, aV, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, B, gl, gm, gn, gp, gq, aW, aX, aY, aZ, gr, gs, a0, a1, f int64
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, a2, gD, gE, a3, gF, gG int64
	var a4, C, gH, gI, gJ, gK, gL, a5, a6, gM, gN, D, gO, a7, gP, gQ int64
	var gR, gS, gT, gU, gV, gW, gX, gY, a8, a9, ba, bb, gZ, g0, bc, bd int64
	var be, bf, E, g1, g2, g3, g4, g5, bg, bh, g6, g7, g8, g9, g, ha int64
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, bi, bj, hs, ht, bk, bl, hu, hv int64
	var bm, bn, hw, hx, hy, hz, hA, bo, hB, bp, bq, hC, hD, br, hE, bs float64
	var hF, hG, bt, hH, bu, bv, bw, bx, by, hI, bz, bA, bB, bC, bD, bE float64
	var bF, bG, bH, bI, F, bJ, bK, bL, bM, bN float64
	_, _ = di, dy
	bO = m.G0
	b = bO - 4672
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bP-(b+2624)) < 131073 {
		goto m
	}
	Fn8678(m, b+2624)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
m:
	c = 0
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
	dD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dE
	Fn10157(m, b+2608, b+2000, 139696, 6164448)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dI
	Fn10157(m, b+2576, b+1984, 139696, 6164520)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	al = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	am = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if am != 1 {
		goto v
	}
	if al != 1 {
		goto d
	}
	if base.F64_ne(bm, bn) != 0 {
		goto d
	}
g:
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dS
	Fn10157(m, b+2368, b+1904, 139696, 6164592)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = an
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dT
	o = base.I32_wrap_i64(an)
	if o|128 != 195 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	e = d + base.I32_trunc_sat_f64_u(hw)
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bW + -3 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	case 5:
		goto z
	case 6:
		goto A
	}
c:
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dl == 0 {
		goto B
	}
	gF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gG
b:
	m.G0 = b + 4672
	return
a:
	return
d:
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dC == 0 {
		goto C
	}
	bk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bk
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	hu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hv
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
v:
	G = base.I32_wrap_i64(al)
	s = base.I32_wrap_i64(am)
	if s&-129 != 67 {
		goto D
	}
	if G&-129 == 67 {
		goto E
	}
D:
	if s != G {
		goto d
	}
	if s != 4 {
		goto F
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dM
	bT = Fn10146(m, b+1968, b+1952)
	a = m.M
	if bT != 0 {
		goto d
	}
	goto g
F:
	if base.I32_trunc_sat_f64_u(bm) != base.I32_trunc_sat_f64_u(bn) {
		goto d
	}
	goto g
E:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dQ
	bU = Fn10130(m, b+1936, b+1920)
	a = m.M
	if bU != 0 {
		goto g
	}
	goto d
G:
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dB == 0 {
		goto H
	}
	bi = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bi
	bj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ht
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto b
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = C
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gH
	if 1 < uint64(C+-1) {
		goto I
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto o
	}
h:
	dA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dA == 0 {
		goto J
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hp
	Fn10004(m, l0, b+944, b+928)
	a = m.M
	goto b
p:
	ai = 0
	goto n
K:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a2
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gE
	a3 = 4693976629746073600
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	dk = Fn10130(m, b+208, b+192)
	a = m.M
	if dk != 0 {
		goto G
	}
	goto c
q:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fG
	Fn10112(m, u, 0, b+1776)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+u))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 72
	bs = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bs
	ad = 3
	Fn9120(m, b+2464, ad)
	a = m.M
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	n = d + base.I32_trunc_sat_f64_u(hF)
	cT = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cT)
	cU = 18439
	*(*uint16)(unsafe.Add(a, uint32(n)+17)) = uint16(cU)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4693977797977178112
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = bs
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if ae != 0 {
		goto L
	}
	cV = Fn10115(m, 898952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(cV)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aQ
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fJ
	Fn9394(m, b+2368, b+1760, 2617080, b+1744)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
M:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fR
	Fn9876(m, b+2368, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fT
	Fn10157(m, b+2592, b+1664, 667232, 6165384)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if cZ != 7 {
		bw = float64(0)
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	hG = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	af = base.I32_trunc_sat_f64_u(hG)
	if af != 0 {
		goto O
	}
	bt = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = bt
	if af != 0 {
		goto Q
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fV
	Fn10157(m, b+2368, b+1648, 667232, 6165456)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fW
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aR
	hH = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.I32_trunc_sat_f64_u(hH) != 0 {
		goto R
	}
	bu = float64(1)
S:
	if base.I32_wrap_i64(aR) == 7 {
		goto T
	}
	bv = float64(0)
U:
	bw = bv
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = bw
Q:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = z
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fX
	if 1 < uint64(z+-1) {
		goto V
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto i
	}
	goto p
W:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(S)
	goto q
X:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aI
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eZ
	aJ = 4693974362003341312
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	cB = Fn10130(m, b+560, b+544)
	a = m.M
	if cB == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(l2)
	W = d + l2
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(W)+1120)))
	hC = *(*float64)(unsafe.Add(a, uint32(W)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aK
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e0
	Fn10157(m, b+2560, b+528, 487464, 6164952)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e4
	Fn10157(m, b+2528, b+512, 139696, 6165024)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e6
	cE = Fn10129(m, b+496, 666728, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_s(cE)
	w = Fn10106(m, 0, 2)
	a = m.M
	X = 3
	Fn9120(m, b+2496, X)
	a = m.M
	hD = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	k = d + base.I32_trunc_sat_f64_u(hD)
	cF = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cF)
	cG = 1799
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(cG)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4688354277037441024
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = aL
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if Y != 0 {
		goto Y
	}
	cH = Fn10115(m, 898832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(cH)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e9
	Fn9394(m, b+2368, b+480, 2616864, b+464)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
Z:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fb
	Fn10112(m, w, 0, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+w))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 72
	br = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = br
	Z = 3
	Fn9120(m, b+2464, Z)
	a = m.M
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	l = d + base.I32_trunc_sat_f64_u(hE)
	cJ = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cJ)
	cK = 18439
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(cK)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695967226828685312
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = br
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if aa != 0 {
		goto aa
	}
	cL = Fn10115(m, 898872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(cL)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fe
	Fn9394(m, b+2368, b+432, 2616936, b+416)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
ab:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fm
	Fn9876(m, b+2368, b+400, b+384, b+368, b+352)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fo
	Fn10157(m, b+2592, b+336, 128032, 6165096)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fs
	Fn10157(m, b+2368, b+320, 128032, 6165168)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aP
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	ab = Fn10151(m, b+304, b+288)
	a = m.M
	if ab != 2 {
		ac = ab
		goto ac
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fy
	cQ = Fn9093(m, b+272, b+256)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ac = cQ
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(ac)
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS == 0 {
		goto ad
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fC
	Fn10004(m, l0, b+240, b+224)
	a = m.M
	goto b
r:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = er
	Fn10112(m, t, 0, b+800)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+t))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 72
	bo = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bo
	T = 3
	Fn9120(m, b+2464, T)
	a = m.M
	hB = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	j = d + base.I32_trunc_sat_f64_u(hB)
	cr = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cr)
	cs = 18439
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(cs)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695967226828685312
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = bo
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if U != 0 {
		goto ae
	}
	ct = Fn10115(m, 898792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(ct)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aG
	es = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eu
	Fn9394(m, b+2368, b+784, 2616792, b+768)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
af:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eC
	Fn9876(m, b+2368, b+752, b+736, b+720, b+704)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE
	Fn10157(m, b+2592, b+688, 666864, 6164808)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eI
	Fn10157(m, b+2368, b+672, 666864, 6164880)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = y
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eJ
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if aH != 1 {
		goto ag
	}
	p = base.B2i32(y == 1) & base.F64_eq(bp, bq)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(p)
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA == 0 {
		goto ah
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eV
	Fn10004(m, l0, b+592, b+576)
	a = m.M
	goto b
ai:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	goto r
aj:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ak:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
A:
	if o != 195 {
		goto al
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	P = ch
am:
	if P != 83 {
		goto c
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aB
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ef
	aC = 4693977660538224640
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aB
	cj = Fn10130(m, b+1888, b+1872)
	a = m.M
	if cj == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(l2)
	Q = d + l2
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+1120)))
	hz = *(*float64)(unsafe.Add(a, uint32(Q)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aD
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eg
	Fn10157(m, b+2560, b+1856, 487464, 6165240)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ek
	Fn10157(m, b+2528, b+1840, 139696, 6165312)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = em
	cm = Fn10129(m, b+1824, 667112, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_s(cm)
	u = Fn10106(m, 0, 2)
	a = m.M
	R = 3
	Fn9120(m, b+2496, R)
	a = m.M
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	i = d + base.I32_trunc_sat_f64_u(hA)
	cn = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cn)
	co = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aE
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if S != 0 {
		goto W
	}
	cp = Fn10115(m, 898912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(cp)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aF
	en = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ep
	Fn9394(m, b+2368, b+1808, 2617008, b+1792)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto q
y:
	if o != 195 {
		goto an
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	K = b7
ao:
	if K != 71 {
		goto c
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aw
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d3
	ax = 4693976492307120128
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aw
	b9 = Fn10130(m, b+912, b+896)
	a = m.M
	if b9 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(l2)
	L = d + l2
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(L)+1120)))
	hx = *(*float64)(unsafe.Add(a, uint32(L)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ay
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d4
	Fn10157(m, b+2560, b+880, 487464, 6164664)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d8
	Fn10157(m, b+2528, b+864, 139696, 6164736)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ea
	cc = Fn10129(m, b+848, 666976, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_s(cc)
	t = Fn10106(m, 0, 2)
	a = m.M
	N = 3
	Fn9120(m, b+2496, N)
	a = m.M
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	h = d + base.I32_trunc_sat_f64_u(hy)
	cd = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cd)
	ce = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(ce)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	az = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = az
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if O != 0 {
		goto ai
	}
	cf = Fn10115(m, 898752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(cf)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ed
	Fn9394(m, b+2368, b+832, 2616720, b+816)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto r
z:
	if o != 195 {
		goto ap
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	J = b5
aq:
	switch J&65535 + -78 {
	case 0:
		goto K
	default:
		goto c
	case 4:
		goto X
	}
w:
	if o != 195 {
		goto ar
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	I = b1
as:
	if I != 82 {
		goto c
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = as
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dZ
	at = 4693974705600724992
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	b3 = Fn10130(m, b+144, b+128)
	a = m.M
	if b3 == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b4 == 0 {
		goto aj
	}
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = au
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d1
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
x:
	if o != 195 {
		goto at
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	H = bX
au:
	if H != 78 {
		goto c
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ao
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dV
	ap = 4693975942551306240
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	bZ = Fn10130(m, b+80, b+64)
	a = m.M
	if bZ == 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 == 0 {
		goto ak
	}
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aq
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
at:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	H = bY
	goto au
ar:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	I = b2
	goto as
ap:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	J = b6
	goto aq
an:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	K = b8
	goto ao
al:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	P = ci
	goto am
ae:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(U)
	goto af
ag:
	V = base.I32_wrap_i64(y)
	v = base.I32_wrap_i64(aH)
	if v&-129 != 67 {
		goto av
	}
	if V&-129 == 67 {
		eK = *(*int64)(unsafe.Add(a, uint32(b)+2600))
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = eK
		eL = *(*int64)(unsafe.Add(a, uint32(b)+2592))
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = eL
		eM = *(*int64)(unsafe.Add(a, uint32(b)+2560))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(b)+2568))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = eN
		cy = Fn10130(m, b+624, b+608)
		a = m.M
		p = cy
		goto e
	}
av:
	if v != V {
		p = 0
		goto e
	}
	if v == 4 {
		eO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = eO
		eP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = eP
		eQ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = eQ
		eR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = eR
		cz = Fn10146(m, b+656, b+640)
		a = m.M
		p = base.B2i32(cz == 0)
		goto e
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(bp) == base.I32_trunc_sat_f64_u(bq))
	goto e
ah:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eX
	goto b
Y:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(Y)
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aa)
	goto ab
ad:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fE
	goto b
L:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ae)
	goto M
O:
	bt = float64(0)
	goto P
R:
	bu = float64(0)
	goto S
T:
	bv = bu
	goto U
i:
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f1
	Fn10157(m, b+2544, b+1616, 667232, 6165528)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if c3 == 7 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4607182418800017408
ax:
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f3
	Fn10157(m, b+2512, b+1600, 667232, 6165600)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aS
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f5
	c5 = Fn10154(m, b+1584, b+1568)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	if c5 != 0 {
		goto ay
	}
	bA = float64(1)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = bA
aA:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = A
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = f6
	if 1 < uint64(A+-1) {
		goto aB
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto s
	}
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = B
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gl
	if 1 < uint64(B+-1) {
		goto aC
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto t
	}
	r = 0
k:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gC
	ai = r
	goto n
V:
	if z == 0 {
		goto i
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fZ
	c1 = Fn10003(m, b+1632)
	a = m.M
	if c1 != 0 {
		goto p
	}
	goto i
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	ag = base.I32_trunc_sat_f64_u(hI)
	if ag != 0 {
		goto aD
	}
	bz = float64(0)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = bz
	if ag == 0 {
		goto aA
	}
	goto ax
aD:
	bz = float64(1)
	goto aE
ay:
	bA = float64(0)
	goto az
s:
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ga
	Fn10157(m, b+2368, b+1536, 667232, 6165672)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aU
	Fn10157(m, b+2480, b+1520, 667240, 6165744)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ge
	Fn10157(m, b+2448, b+1504, 667232, 6165816)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gg
	Fn10157(m, b+2432, b+1488, 667240, 6165888)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gk
	db = Fn10154(m, b+1472, b+1456)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_s(db)
	goto j
aB:
	if A == 0 {
		goto j
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f8
	c6 = Fn10003(m, b+1552)
	a = m.M
	if c6 == 0 {
		goto j
	}
	goto s
t:
	gp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gq
	Fn10157(m, b+2368, b+1424, 667232, 6165960)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aW
	Fn10157(m, b+2368, b+1408, 127960, 6166032)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aY
	gr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gs
	Fn10157(m, b+2368, b+1392, 667232, 6166104)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a0
	Fn10157(m, b+2416, b+1376, 127960, 6166176)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, _consts[11]))
	di = Fn10113(m, dh+8375, l2)
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gy
	Fn4626(m, b+2368, b+1360, l2, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gA
	r = 1
	goto k
aC:
	ah = 0
	if B == 0 {
		r = ah
		goto k
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gn
	dc = Fn10003(m, b+1440)
	a = m.M
	if dc == 0 {
		r = ah
		goto k
	}
	goto t
B:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto b
o:
	gK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gL
	Fn10157(m, b+2368, b+1264, 3152, 6166248)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a5
	gM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gN
	Fn10157(m, b+2368, b+1248, 3152, 6166320)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = D
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gO
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if a7 != 1 {
		goto aF
	}
	q = base.B2i32(D == 1) & base.F64_eq(bH, bI)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	F = base.F64_convert_i32_s(q)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = F
	bJ = float64(0)
	if base.F64_gt(F, bJ)|base.F64_lt(F, bJ) != 0 {
		goto aG
	}
	gX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gY
	Fn10157(m, b+2368, b+1168, 3152, 6166392)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ba
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a8
	ak = Fn10154(m, b+1152, b+1136)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	if ak != 0 {
		goto aH
	}
	bK = float64(1)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bK
	if ak != 0 {
		goto aJ
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g0
	Fn10157(m, b+2368, b+1120, 3152, 6166464)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bd
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = be
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bc
	dt = Fn10154(m, b+1104, b+1088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	if dt != 0 {
		goto aK
	}
	bL = float64(1)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bL
aJ:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = E
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g1
	if 1 < uint64(E+-1) {
		goto aM
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto u
	}
l:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hj
aG:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hl
	goto h
I:
	if C == 0 {
		goto h
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gJ
	dm = Fn10003(m, b+1280)
	a = m.M
	if dm == 0 {
		goto h
	}
	goto o
aF:
	aj = base.I32_wrap_i64(D)
	x = base.I32_wrap_i64(a7)
	if x&-129 != 67 {
		goto aN
	}
	if aj&-129 == 67 {
		gP = *(*int64)(unsafe.Add(a, uint32(b)+2584))
		*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gP
		gQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
		*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gQ
		gR = *(*int64)(unsafe.Add(a, uint32(b)+2544))
		*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gR
		gS = *(*int64)(unsafe.Add(a, uint32(b)+2552))
		*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gS
		dp = Fn10130(m, b+1200, b+1184)
		a = m.M
		q = dp
		goto f
	}
aN:
	if x != aj {
		q = 0
		goto f
	}
	if x == 4 {
		gT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
		*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gT
		gU = *(*int64)(unsafe.Add(a, uint32(b)+2576))
		*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gU
		gV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
		*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gV
		gW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
		*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gW
		dq = Fn10146(m, b+1232, b+1216)
		a = m.M
		q = base.B2i32(dq == 0)
		goto f
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(bH) == base.I32_trunc_sat_f64_u(bI))
	goto f
aH:
	bK = float64(0)
	goto aI
aK:
	bL = float64(0)
	goto aL
u:
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g5
	Fn10157(m, b+2368, b+1056, 3152, 6166536)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bg
	g6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g7
	Fn10157(m, b+2368, b+1040, 3152, 6166608)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g9
	if ai != 0 {
		goto aO
	}
	dx = *(*int32)(unsafe.Add(a, _consts[11]))
	dy = Fn10113(m, dx+8375, l2)
	a = m.M
aO:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hf
	Fn4626(m, b+2368, b+1024, l2, b+1008, b+992, b+976, b+960)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hh
	goto l
aM:
	if E == 0 {
		goto l
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g3
	du = Fn10003(m, b+1072)
	a = m.M
	if du == 0 {
		goto l
	}
	goto u
J:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bY, a, bZ, b0, n, b1, d, g, b2, L, b3, b4, b5, b6, t, ae int32
	var N, e, af, b7, b8, ag, b9, O, ca, cb, cc, ah, cd, ce, ai, aj int32
	var ak, cf, al, cg, ch, ci, cj, ck, am, cl, an, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, ao, o, ap, cy, cz, cA, u, v, cB int32
	var aq, cC, cD, ar, P, cE, cF, cG, as, cH, cI, cJ, at, cK, cL, cM int32
	var au, Q, f, av, cN, cO, aw, cP, R, cQ, cR, cS, ax, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var w, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var c, ay, az, aA, aB, aC, aD, p, aE, aF, dF, dG, dH, dI, aG, aH int64
	var dJ, aI, dK, dL, dM, dN, h, dO, dP, dQ, dR, i, aJ, aK, dS, dT int64
	var dU, dV, dW, aL, dX, dY, dZ, aM, aN, aO, aP, d0, d1, d2, d3, A int64
	var d4, d5, d6, d7, B, d8, aQ, aR, d9, aS, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, C, ej, ek, el, em, en, eo, ep, eq, er, es, aT, et int64
	var eu, aU, aV, ev, aW, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, D, eN, eO, eP, eQ, eR, eS, eT, eU, aX int64
	var aY, aZ, a0, eV, eW, eX, eY, eZ, e0, e1, a1, e2, e3, e4, a2, a3 int64
	var e5, a4, e6, a5, a6, S, T, a7, e7, e8, a8, a9, U, ba, e9, fa int64
	var fb, fc, fd, fe, E, bb, j, bc, bd, ff, be, fg, fh, fi, V, bf int64
	var fj, fk, bg, bh, bi, fl, fm, fn, fo, W, fp, fq, bj, fr, fs, ft int64
	var fu, fv, fw, fx, fy, bk, bl, fz, bm, fA, fB, fC, fD, k, fE, fF int64
	var fG, fH, l, bn, bo, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, q, bp int64
	var bq, br, bs, fR, X, fS, fT, fU, fV, fW, fX, bt, bu, bv, bw, F int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, bx, by, bz, bA int64
	var ga, gb, G, gc, gd, ge, gf, gg, bB, bC, gh, bD, gi, Y, Z, aa int64
	var gj, r, bE, bF, bG, gk, ab, gl, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, H, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, I, gO, gP, gQ, gR, gS, s, bH, bI, bJ, bK, gT int64
	var ac, gU, gV, gW, gX, gY, gZ, bL, bM, bN, bO, J, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, bP, bQ, he, hf, K, hg int64
	var hh, hi, hj, hk int64
	var hl, ad, hm, hn, bR, bS, ho, bT, hp, bU, bV, hq, hr, hs, ht, hu float64
	var hv, bW, bX, hw, x, hx, y, hy, z, hz float64
	bY = m.G0
	a = bY - 4816
	m.G0 = a
	if 33030144 <= uint32(a+2768) {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bZ-(a+2768)) < 131073 {
		goto u
	}
	Fn8678(m, a+2768)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
u:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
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
	n = Fn10114(m, l1, 2)
	b = m.M
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	az = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	aA = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	Fn9121(m, a+2752, a+1848, a+1832, a+1816)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	g = n + d
	hl = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	*(*float64)(unsafe.Add(b, uint32(g)+24)) = hl
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*uint8)(unsafe.Add(b, uint32(g)+32)) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto F
	}
	Fn10056(m, n)
	b = m.M
F:
	aC = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aD
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = p
	aE = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = p
	Fn9121(m, a+2368, a+1800, a+1784, a+1768)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	L = base.I32_wrap_i64(aF)
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(L)
	*(*float64)(unsafe.Add(b, uint32(g)+8)) = ad
	if uint32(L) < 3 {
		goto G
	}
	Fn10056(m, n)
	b = m.M
G:
	dF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dG
	Fn10157(m, a+2736, a+1752, 127048, 4986384)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dI
	Fn10157(m, a+2720, a+1736, 622128, 4986456)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aH
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = dJ
	aI = aH & 4294967295
	if aI == 72 {
		goto H
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dL
	Fn9115(m, a+2688, a+1720)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dN
	Fn10116(m, a+1704)
	b = m.M
H:
	b6 = 0
	t = *(*int32)(unsafe.Add(b, _consts[11]))
	hm = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	ae = base.I32_trunc_sat_f64_u(hm)
	N = d + ae
	e = b6
v:
	if aI != 72 {
		goto I
	}
	af = *(*int32)(unsafe.Add(b, uint32(N)))
	if af <= e {
		goto b
	}
	if uint32(af) <= uint32(e) {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(b7) <= uint32(e) {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(N)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+b8+e<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = h
d:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a3
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = e5
	if base.I32_wrap_i64(a3) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(ae)
	a4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = a4
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = e6
	Fn9424(m, a+2640, a+1096, e)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
K:
	u = e + 1
e:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = a5
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = a6
	S = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = S
	v = base.I32_wrap_i64(S)
	if 11 < uint32(v+-80) {
		goto L
	}
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = T
	V = T
M:
	if v&-129 != 67 {
		goto N
	}
	bf = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bf
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fk
	bg = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bf
	Fn9060(m, l0, a+968, a+952)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	W = V
w:
	fp = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fq
	at = 0
	bj = W
O:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fs
	if bj != 0 {
		goto P
	}
	if at == 0 {
		goto Q
	}
P:
	Fn10117(m)
	b = m.M
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fu
	Fn9116(m, a+2368, a+936)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
Q:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fw
	Fn10157(m, a+2368, a+920, 622176, 4986528)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fy
	bk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bl
	fz = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fz
	bm = bl & 4294967295
	if bm == 72 {
		goto R
	}
	fA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fB
	Fn9115(m, a+2576, a+904)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fD
	Fn10116(m, a+888)
	b = m.M
R:
	hu = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	au = base.I32_trunc_sat_f64_u(hu)
	Q = d + au
	f = 0
x:
	if bm != 72 {
		goto S
	}
	av = *(*int32)(unsafe.Add(b, uint32(Q)))
	if av <= f {
		goto f
	}
	if uint32(av) <= uint32(f) {
		goto g
	}
	cN = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(cN) <= uint32(f) {
		goto g
	}
	cO = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cO+f<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = k
h:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bC
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = gh
	if base.I32_wrap_i64(bC) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(au)
	bD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bD
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gi
	Fn9424(m, a+2544, a+536, f)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
U:
	w = f + 1
i:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Y
	Fn10157(m, a+2368, a+520, 3152, 4986600)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aa
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = gj
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = r
	dd = *(*int32)(unsafe.Add(b, uint32(g)))
	y = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	bE = aa + -1
	if 3 < uint64(bE) {
		goto j
	}
	switch base.I32_wrap_i64(bE) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto V
	}
	bF = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(bF) {
		goto W
	}
	bG = bF
X:
	ab = bG
y:
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ab
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gr
	Fn9927(m, a+2512, 2, t+7350, a+504, dd, a+488, a+472, 1, a+2152)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gt
	Fn9115(m, a+2496, a+456)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gv
	Fn10116(m, a+440)
	b = m.M
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = H
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gx
	dg = Fn9956(m, a+424, a+408, 0)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto Y
	}
Z:
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gz
	Fn9957(m, a+2464, a+392)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gB
	dj = Fn9958(m, a+376)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		goto aa
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gD
	Fn9477(m, a+2368, a+360)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gF
aa:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gJ
	Fn10157(m, a+2448, a+344, 111736, 4987536)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gN
	Fn4579(m, a+2368, n, a+328, a+312, float64(0))
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = I
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gP
	do = Fn9956(m, a+296, a+280, 0)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == 0 {
		goto Z
	}
Y:
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if gQ != 0 {
		goto ab
	}
	hy = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	if base.I32_trunc_sat_f64_u(hy) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	b = m.M
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gS
	Fn9116(m, a+2368, a+264)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
ac:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = s
	dr = *(*int32)(unsafe.Add(b, uint32(g)))
	z = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	bI = bH + -1
	if 3 < uint64(bI) {
		goto k
	}
	switch base.I32_wrap_i64(bI) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ad
	}
	bJ = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(bJ) {
		goto ae
	}
	bK = bJ
af:
	ac = bK
z:
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ac
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gZ
	Fn9927(m, a+2368, 2, t+7349, a+248, dr, a+232, a+216, 1, a+2080)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bL
	Fn9115(m, a+2368, a+200)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bN
	Fn10116(m, a+184)
	b = m.M
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g1
	du = Fn9956(m, a+168, a+152, 0)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto ag
	}
ah:
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g3
	Fn9957(m, a+2480, a+136)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g5
	dx = Fn9958(m, a+120)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto ai
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g7
	Fn9477(m, a+2368, a+104)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = g9
ai:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hd
	Fn10157(m, a+2368, a+88, 111736, 4987608)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bP
	he = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hf
	Fn4579(m, a+2368, n, a+72, a+56, float64(1))
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hh
	dC = Fn9956(m, a+40, a+24, 0)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		goto ah
	}
ag:
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if hi != 0 {
		goto aj
	}
	hz = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	if base.I32_trunc_sat_f64_u(hz) == 0 {
		f = w
		goto x
	}
aj:
	Fn10117(m)
	b = m.M
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hk
	Fn9116(m, a+2368, a+8)
	b = m.M
	dE = m.ExcPending
	if dE == 0 {
		f = w
		goto x
	}
a:
	return
c:
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = a2
	goto d
b:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	if dU != 0 {
		goto ak
	}
	ho = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	if base.I32_trunc_sat_f64_u(ho) == 0 {
		goto al
	}
ak:
	Fn10117(m)
	b = m.M
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dW
	Fn9116(m, a+2368, a+1656)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
al:
	ai = 0
	aj = Fn10106(m, ai, 2)
	b = m.M
	ak = d + aj
	*(*int32)(unsafe.Add(b, uint32(ak))) = ai
	bT = base.F64_convert_i32_u(aj)
	*(*float64)(unsafe.Add(b, uint32(a)+1976)) = bT
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aL
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dZ
	Fn9212(m, a+2368, a+1640, a+1624)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = bT
	al = 0
	cg = Fn10113(m, t+8268, al)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(cg)
	ch = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	if ch == al {
		goto am
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aM
	Fn10157(m, a+2672, a+1608, 129848, 4987896)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aO
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = d3
	Fn9870(m, a+2704, a+1592, a+1576, a+1560)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
an:
	B = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = B
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = d8
	if B == 0 {
		goto A
	}
	hp = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	am = base.I32_trunc_sat_f64_u(hp)
	if B != 7 {
		goto ao
	}
	if am == 0 {
		goto A
	}
ao:
	cl = Fn10113(m, t+8269, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = base.F64_convert_i32_u(cl)
	an = base.I32_wrap_i64(B)
	if an == 81 {
		goto ap
	}
	if an != 72 {
		goto aq
	}
	cm = *(*int32)(unsafe.Add(b, uint32(d+am)+12))
	if cm == 0 {
		goto ar
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aQ
	Fn10157(m, a+2368, a+1352, 97256, 4987968)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d9
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aS
	ea = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eg
	Fn9870(m, a+2368, a+1336, a+1320, a+1304)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ei
as:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = eq
B:
	aX = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aX
	aY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aY
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aZ
	a0 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = a0
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eW
	Fn8869(m, a+2368, a+1176, a+1160, a+1144)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aF
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = ad
	ao = 2
	Fn9120(m, a+2368, ao)
	b = m.M
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(l0))) = e0
	hq = *(*float64)(unsafe.Add(b, uint32(l0)))
	o = d + base.I32_trunc_sat_f64_u(hq)
	hr = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(o)+24)) = hr
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(e1)
	*(*uint8)(unsafe.Add(b, uint32(o)+17)) = uint8(L)
	*(*float64)(unsafe.Add(b, uint32(o)+32)) = ad
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[50])))
	if ap != 0 {
		goto at
	}
	cy = Fn10115(m, 664616)
	b = m.M
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a1
	*(*float64)(unsafe.Add(b, uint32(a)+1864)) = base.F64_convert_i32_u(cy)
	e2 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a1
	Fn9394(m, a+2368, a+1128, 2421456, a+1112)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
au:
	m.G0 = a + 4816
	return
I:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dP
	Fn9207(m, a+2368, a+1688)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = dR
	hn = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	O = d + base.I32_trunc_sat_f64_u(hn)
	ca = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(ca) < 3 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(cb) <= 2 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(b, uint32(O)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+cc)+16))
	if i == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(i) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = i
m:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	if 1 < uint64(aK+-1) {
		goto aw
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) != 1 {
		u = e
		goto e
	}
	goto b
J:
	if h&4398046511104 != 0 {
		ag = a + 2368
		*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
l:
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aJ
	goto m
av:
	if i&4398046511104 != 0 {
		ah = a + 2288
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
aw:
	if aK == 0 {
		u = e
		goto e
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dT
	cd = Fn10003(m, a+1672)
	b = m.M
	if cd == 0 {
		u = e
		goto e
	}
	goto b
am:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = A
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = A
	Fn8724(m, a+2704, a+1544, a+1528, a+1512)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto an
C:
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = eU
	goto B
n:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = D
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = D
	Fn9106(m, a+2368, a+1400, a+1384, a+1368)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eS
	goto C
A:
	Fn10017(m, 42, 97192)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = eG
	Fn10157(m, a+2432, a+1240, 97256, 6276912)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eM
	Fn9870(m, a+2656, a+1224, a+1208, a+1192)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto B
ap:
	er = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = es
	Fn8778(m, a+1928, a+1496)
	b = m.M
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	if 1 < uint64(aT+-1) {
		goto ax
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+1928))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto D
	}
	goto n
ar:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = C
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = C
	Fn8733(m, a+2368, a+1288, a+1272, a+1256)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eo
	goto as
D:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aU
	Fn10157(m, a+2368, a+1464, 97256, 4988040)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ev
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aW
	ew = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eC
	Fn9870(m, a+2368, a+1448, a+1432, a+1416)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eE
	goto C
ax:
	if aT == 0 {
		goto n
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eu
	cq = Fn10003(m, a+1480)
	b = m.M
	if cq == 0 {
		goto n
	}
	goto D
at:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(ap)
	goto au
L:
	hs = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	a7 = 0
	if v == 72 {
		E = a7
		goto o
	}
	if v == 195 {
		E = a7
		goto o
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = e8
	Fn9115(m, a+2368, a+1080)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a8
	Fn10116(m, a+1064)
	b = m.M
	ht = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	aq = base.I32_trunc_sat_f64_u(ht)
	U = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	ba = U & 4294967295
	if ba != 0 {
		goto ay
	}
	if aq == 0 {
		E = U
		goto o
	}
ay:
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fa
	Fn8912(m, a+2368, a+1032)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fe
	Fn9207(m, a+2624, a+1016)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	at = base.B2i32(ba == 0) | base.B2i32(aq != 0)
	bj = U
	goto O
o:
	bb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bb
	if v != 72 {
		V = E
		goto M
	}
	ar = base.I32_trunc_sat_f64_u(hs)
	P = d + ar
	cE = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(cE) < 2 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(cF) <= 1 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(b, uint32(P)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+cG)+8))
	if j == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(j) {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = j
q:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bd
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ff
	if base.I32_wrap_i64(bd) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(ar)
	be = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = be
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fg
	Fn9424(m, a+2592, a+1048, 1)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
aA:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fi
	W = E
	goto w
p:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bc
	goto q
az:
	if j&4398046511104 != 0 {
		as = a + 2368
		*(*int64)(unsafe.Add(b, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto q
N:
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bh
	bi = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bi
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bi
	Fn9878(m, a+2368, a+1000, a+984)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fo
	W = V
	goto w
g:
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bB
	goto h
f:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if fK != 0 {
		goto aB
	}
	hw = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.I32_trunc_sat_f64_u(hw) == 0 {
		goto aC
	}
aB:
	Fn10117(m)
	b = m.M
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fM
	Fn9116(m, a+2368, a+840)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
aC:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fO
	Fn10157(m, a+2368, a+824, 622144, 4987680)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fQ
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = q
	x = *(*float64)(unsafe.Add(b, uint32(l0)))
	cW = *(*int32)(unsafe.Add(b, uint32(g)))
	bp = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto r
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aD
	}
	br = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(br) {
		goto aE
	}
	bs = br
aF:
	X = bs
E:
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = X
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fX
	Fn9927(m, a+2368, 2, t+7374, a+808, cW, a+792, a+776, 1, a+2008)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bt
	Fn9115(m, a+2368, a+760)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bv
	Fn10116(m, a+744)
	b = m.M
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = F
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fZ
	cZ = Fn9956(m, a+728, a+712, 0)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		goto aG
	}
aH:
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f1
	Fn9957(m, a+2560, a+696)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f3
	c2 = Fn9958(m, a+680)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto aI
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f5
	Fn9477(m, a+2368, a+664)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = f7
aI:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f9
	Fn10157(m, a+2368, a+648, 622144, 4987752)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bx
	Fn10157(m, a+2368, a+632, 111736, 4987824)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bz
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gb
	Fn4579(m, a+2368, n, a+616, a+600, float64(0))
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = G
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gd
	c8 = Fn9956(m, a+584, a+568, 0)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto aH
	}
aG:
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if ge != 0 {
		goto aJ
	}
	hx = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.I32_trunc_sat_f64_u(hx) == 0 {
		e = u
		goto v
	}
aJ:
	Fn10117(m)
	b = m.M
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gg
	Fn9116(m, a+2368, a+552)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e = u
	goto v
S:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fF
	Fn9207(m, a+2368, a+872)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fH
	hv = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	R = d + base.I32_trunc_sat_f64_u(hv)
	cQ = *(*int32)(unsafe.Add(b, uint32(R)))
	if uint32(cQ) < 3 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(cR) <= 2 {
		goto s
	}
	cS = *(*int32)(unsafe.Add(b, uint32(R)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cS)+16))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto aK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = l
t:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if 1 < uint64(bo+-1) {
		goto aL
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) != 1 {
		w = f
		goto i
	}
	goto f
T:
	if k&4398046511104 != 0 {
		aw = a + 2368
		*(*int64)(unsafe.Add(b, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
s:
	bn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bn
	goto t
aK:
	if l&4398046511104 != 0 {
		ax = a + 2208
		*(*int64)(unsafe.Add(b, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto t
aL:
	if bo == 0 {
		w = f
		goto i
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fJ
	cT = Fn10003(m, a+856)
	b = m.M
	if cT == 0 {
		w = f
		goto i
	}
	goto f
r:
	X = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto E
aD:
	if base.F64_ge(x, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto r
	}
aM:
	fR = Fn9997(m, x)
	b = m.M
	X = fR
	goto E
aE:
	bs = 9221120237041090560
	goto aF
j:
	ab = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto y
V:
	if base.F64_ge(y, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto j
	}
aN:
	gk = Fn9997(m, y)
	b = m.M
	ab = gk
	goto y
W:
	bG = 9221120237041090560
	goto X
k:
	ac = bH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto z
ad:
	if base.F64_ge(z, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto k
	}
aO:
	gT = Fn9997(m, z)
	b = m.M
	ac = gT
	goto z
ae:
	bK = 9221120237041090560
	goto af
}
func Fn5808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cb, b, cc, cd, ce, cf, cg, f, c, e, ch, ci, cj, P, ck, cl int32
	var cm, Q, R, cn, S, i, co, j, F, cp, T, U, V, cq, cr, W int32
	var cs, ct, cu, X, cv, cw, cx, cy, cz, cA, cB, cC, Y, cD, Z, k int32
	var cE, l, G, cF, aa, ab, ac, cG, cH, cI, cJ, cK, cL, ad, n, cM int32
	var o, H, cN, ae, af, ag, cO, cP, cQ, ah, p, cR, ai, cS, cT, cU int32
	var cV, cW, cX, aj, q, cY, r, I, cZ, ak, al, am, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, an, s, df, t, J int32
	var dg, ao, ap, aq, dh, di, dj, ar, u, dk, as, dl, dm, dn, do, dp int32
	var dq, at, v, dr, w, K, ds, au, av, aw, dt, du, dv, ax, x, dw int32
	var ay, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, az, y int32
	var dK, z, L, dL, aA, aB, aC, dM, dN, dO, dP, dQ, aD, A, dR, B int32
	var N, dS, aE, aF, aG, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, aH, C, ec, aI, ed, ee, ef int32
	var d, aJ, eg, eh, ei, ej, ek, el, em, en, eo, ep, aK, eq, aL, er int64
	var es, aM, aN, et, eu, aO, ev, ew, aP, ex, ey, aQ, aR, ez, eA, aS int64
	var eB, eC, aT, aU, eD, eE, eF, eG, eH, eI, aV, eJ, eK, aW, eL, eM int64
	var eN, eO, aX, aY, eP, eQ, aZ, eR, eS, eT, eU, eV, eW, a0, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, a1, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, a2, a3, a4, a5, fk, fl, fm, fn, fo, fp int64
	var fq, fr, a6, a7, fs, ft, a8, fu, fv, g, a9, ba, bb, bc, fw, O int64
	var fx, fy, fz, fA, fB, fC, bd, be, fD, fE, D, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, bf, bg, bh, bi, bj, fR, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, bk, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, bl, gi, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, bm, bn, gt, gu, bo, gv, gw, gx, gy, gz, gA, gB, gC int64
	var gD, E, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, bp, bq, br int64
	var bs, bt, bu, gP, gQ, bv, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var bw, bx, by, bz, g1, g2, g3, g4, bA, g5, g6, bB, g7, g8, g9, ha int64
	var hb, hc, hd, he, bC, bD, bE, bF, bG, bH, hf, hg, bI, hh, hi, hj int64
	var hk, hl, hm, hn, ho, bJ, bK, bL, bM, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, bN, bO, bP, bQ, bR, bS, bT, bU, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH, hI, bV, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, bW int64
	var hS, hT, hU, hV, hW, hX, bX, bY, bZ, b0, hY, hZ, h0, h1, h2, b1 float64
	var b2, h, b3, b4, h3, h4, h5, b5, b6, h6, h7, h8, h9, b7, b8, ia float64
	var ib, ic, id, b9, ca, ie float64
	cb = m.G0
	b = cb - 4496
	m.G0 = b
	if 33030144 <= uint32(b+2432) {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cc-(b+2432)) < 131073 {
		goto f
	}
	Fn8678(m, b+2432)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
f:
	d = 0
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
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aJ == d {
		goto g
	}
	if aJ != 7 {
		goto D
	}
	hS = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(hS) == 0 {
		goto g
	}
D:
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eh
	Fn10157(m, b+2400, b+1896, 3152, 6114408)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = el
	Fn10157(m, b+2368, b+1880, 594632, 6114480)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ep
	Fn10157(m, b+4480, b+1864, 139696, 6114552)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aK
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eq
	f = base.I32_wrap_i64(aK)
	if f|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	hT = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	e = c + base.I32_trunc_sat_f64_u(hT)
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ch + -9 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	case 5:
		goto I
	}
b:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	m.G0 = b + 4496
	return
a:
	return
d:
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hE
	Fn10155(m, b+2336, b+120, 97256, 6115488, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hG
	Fn10157(m, b+2320, b+104, 183536, 6115560)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hI
	Fn10157(m, b+2304, b+88, 111736, 6115632)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aH = 2
	Fn9120(m, b+2272, aH)
	a = m.M
	ie = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	C = c + base.I32_trunc_sat_f64_u(ie)
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 0
	ec = 1
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ec)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if aI != 0 {
		goto J
	}
	ed = Fn10115(m, 895320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(ed)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hL
	Fn9394(m, b+4480, b+72, 2613552, b+56)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
K:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hR
	Fn9901(m, b+4480, b+40, b+24, b+8)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto b
L:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bA
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g6
	bB = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bA
	dQ = Fn10130(m, b+792, b+776)
	a = m.M
	if dQ == 0 {
		goto b
	}
	aD = 0
	ic = *(*float64)(unsafe.Add(a, uint32(l2)))
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g7 == 7 {
		goto M
	}
	A = aD
N:
	if A == 0 {
		B = aD
		goto O
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dR
O:
	if B == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[54])))
	if int32(uint32(N)>>16) != B {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aE = c + dS
	aF = N & 65535
	aG = aF << 3
	g8 = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = g8
	id = *(*float64)(unsafe.Add(a, uint32(aE+aG+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = id
P:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = he
	Fn10157(m, b+4480, b+744, 3152, 6117792)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bC
	Fn10157(m, b+4480, b+728, 183536, 6117864)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
	Fn10157(m, b+4480, b+712, 111736, 6117936)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bH
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	Fn9900(m, b+2176, b+696, b+680)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(bI+-1) {
		goto Q
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto i
	}
	goto b
j:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gO
	Fn10157(m, b+4480, b+1800, 594416, 6118656)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bp
	Fn10157(m, b+4480, b+1784, 183536, 6118728)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = br
	Fn10157(m, b+4480, b+1768, 111736, 6118800)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bu
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bt
	Fn9900(m, b+2160, b+1752, b+1736)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(bv+-1) {
		goto R
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto k
	}
	goto b
l:
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gK
	Fn9162(m, b+4480, b+1816, 97256, 6118584)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto j
g:
	Fn10017(m, 42, 96968)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fn
	aj = 0
	h1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fo == 7 {
		goto S
	}
	q = aj
T:
	if q == 0 {
		r = aj
		goto U
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cY
U:
	if r == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[55])))
	if int32(uint32(I)>>16) != r {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ak = c + cZ
	al = I & 65535
	am = al << 3
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = fp
	h2 = *(*float64)(unsafe.Add(a, uint32(ak+am+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = h2
V:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a6
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ft
	Fn9900(m, b+2256, b+1400, b+1384)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(a8+-1) {
		goto W
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto o
	}
	goto b
X:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fj
	Fn10157(m, b+4480, b+1464, 111656, 6115992)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a2
	Fn10157(m, b+4480, b+1448, 183536, 6116064)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a4
	Fn10157(m, b+4480, b+1432, 111736, 6116136)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fl
	goto m
p:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eQ
	Fn5660(m, b+2048, l1, b+344, b+328)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(aZ+-1) {
		goto Y
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto q
	}
	goto b
r:
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eO
	Fn9162(m, b+4480, b+360, 316048, 6115128)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto p
E:
	if f != 195 {
		goto Z
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Y = cB
aa:
	if Y != 76 {
		goto b
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aV
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eK
	aW = 4693353069214171136
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aV
	cD = Fn10130(m, b+1848, b+1832)
	a = m.M
	if cD == 0 {
		goto b
	}
	Z = 0
	hW = *(*float64)(unsafe.Add(a, uint32(l2)))
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eL == 7 {
		goto ab
	}
	k = Z
ac:
	if k == 0 {
		l = Z
		goto ad
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cE
ad:
	if l == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[56])))
	if int32(uint32(G)>>16) != l {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aa = c + cF
	ab = G & 65535
	ac = ab << 3
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = eM
	hX = *(*float64)(unsafe.Add(a, uint32(aa+ac+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = hX
	goto j
s:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eC
	Fn10157(m, b+4480, b+1544, 139696, 6115704)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aT
	cx = Fn10129(m, b+1528, 602312, 11)
	a = m.M
	if cx == 0 {
		goto X
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eE
	Fn10157(m, b+2336, b+1512, 3152, 6115776)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eG
	Fn10157(m, b+2320, b+1496, 183536, 6115848)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eI
	Fn10157(m, b+2304, b+1480, 111736, 6115920)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto m
H:
	if f != 195 {
		goto ae
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	X = ct
af:
	if X != 80 {
		goto b
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aR
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eA
	aS = 4693390796206899200
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aR
	cv = Fn10130(m, b+1608, b+1592)
	a = m.M
	if cv == 0 {
		goto b
	}
	goto s
G:
	if f != 195 {
		goto ag
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	W = cq
ah:
	if W != 68 {
		goto b
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aP
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ey
	aQ = 4693421032776663040
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aP
	cs = Fn10130(m, b+1576, b+1560)
	a = m.M
	if cs != 0 {
		goto s
	}
	goto b
t:
	S = 0
	hU = *(*float64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ev == 7 {
		goto ai
	}
	i = S
aj:
	if i == 0 {
		j = S
		goto ak
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = co
ak:
	if j == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[57])))
	if int32(uint32(F)>>16) != j {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	T = c + cp
	U = F & 65535
	V = U << 3
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ew
	hV = *(*float64)(unsafe.Add(a, uint32(T+V+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = hV
	goto p
F:
	if f != 195 {
		goto al
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Q = cl
am:
	R = Q & 65535
	if R == 83 {
		goto L
	}
	if R != 77 {
		goto b
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aN
	et = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eu
	aO = 4693396568642945024
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	cn = Fn10130(m, b+424, b+408)
	a = m.M
	if cn == 0 {
		goto b
	}
	goto t
I:
	if f != 195 {
		goto an
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	P = ci
ao:
	if P != 67 {
		goto b
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aL
	er = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = es
	aM = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	ck = Fn10130(m, b+392, b+376)
	a = m.M
	if ck != 0 {
		goto t
	}
	goto b
an:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	P = cj
	goto ao
al:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	Q = cm
	goto am
ai:
	i = base.I32_trunc_sat_f64_u(hU)
	goto aj
ag:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	W = cr
	goto ah
ae:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	X = cu
	goto af
Z:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	Y = cC
	goto aa
ab:
	k = base.I32_trunc_sat_f64_u(hW)
	goto ac
q:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eU
	Fn10157(m, b+2352, b+296, 183536, 6115200)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eW
	Fn5803(m, b+4480, b, b+280)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if 1 < uint64(a0+-1) {
		goto ap
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto u
	}
	goto d
Y:
	if aZ == 0 {
		goto b
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eS
	cI = Fn10003(m, b+312)
	a = m.M
	if cI == 0 {
		goto b
	}
	goto q
u:
	ad = 0
	hY = *(*float64)(unsafe.Add(a, uint32(l2)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eZ == 7 {
		goto aq
	}
	n = ad
ar:
	if n == 0 {
		o = ad
		goto as
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cM
as:
	if o == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[58])))
	if int32(uint32(H)>>16) != o {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ae = c + cN
	af = H & 65535
	ag = af << 3
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = e0
	hZ = *(*float64)(unsafe.Add(a, uint32(ae+ag+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = hZ
at:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e6
	Fn10157(m, b+2320, b+232, 183536, 6115344)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e8
	Fn10157(m, b+2304, b+216, 111736, 6115416)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ah = 2
	Fn9120(m, b+2272, ah)
	a = m.M
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	p = c + base.I32_trunc_sat_f64_u(h0)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4607182418800017408
	cR = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cR)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if ai != 0 {
		goto au
	}
	cS = Fn10115(m, 895296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(cS)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fb
	Fn9394(m, b+4480, b+200, 2613480, b+184)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
av:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fh
	Fn9901(m, b+4480, b+168, b+152, b+136)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
ap:
	if a0 == 0 {
		goto d
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eY
	cL = Fn10003(m, b+264)
	a = m.M
	if cL == 0 {
		goto d
	}
	goto u
aq:
	n = base.I32_trunc_sat_f64_u(hY)
	goto ar
v:
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e2
	Fn9162(m, b+4480, b+248, 97256, 6115272)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto at
au:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ai)
	goto av
S:
	q = base.I32_trunc_sat_f64_u(h1)
	goto T
n:
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fr
	Fn9162(m, b+4480, b+1416, 97256, 6116208)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto V
o:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g
	c3 = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ba = a9 + -1
	if 3 < uint64(ba) {
		goto e
	}
	switch base.I32_wrap_i64(ba) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aw
	}
	bb = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bb) {
		goto ax
	}
	bc = bb
ay:
	O = bc
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = O
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fC
	Fn9927(m, b+4480, 2, c3+7349, b+1352, l1, b+1336, b+1320, 1, b+1960)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bd
	Fn9115(m, b+2352, b+1304)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fE
	Fn10116(m, b+1288)
	a = m.M
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = D
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fG
	c6 = Fn9956(m, b+1272, b+1256, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto az
	}
aA:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fI
	Fn9957(m, b+4480, b+1240)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fM
	c9 = Fn9958(m, b+1224)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		goto aB
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fO
	Fn9477(m, b+4480, b+1208)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fQ
aB:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bf
	Fn10157(m, b+4480, b+1192, 183536, 6117144)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bh
	Fn5804(m, b+4480, b, b+1176)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if 1 < uint64(bj+-1) {
		goto aC
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto x
	}
y:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gf
	Fn10157(m, b+2288, b+1016, 183536, 6117432)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gh
	Fn5803(m, b+4480, b, b+1000)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if 1 < uint64(bl+-1) {
		goto aD
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto z
	}
c:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = E
	dA = Fn9956(m, b+840, b+824, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		goto aA
	}
az:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if gG != 0 {
		goto aE
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.I32_trunc_sat_f64_u(h9) == 0 {
		goto b
	}
aE:
	Fn10117(m)
	a = m.M
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gI
	Fn9116(m, b+4480, b+808)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
W:
	if a8 == 0 {
		goto b
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fv
	c2 = Fn10003(m, b+1368)
	a = m.M
	if c2 == 0 {
		goto b
	}
	goto o
e:
	O = a9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto w
aw:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
aF:
	fw = Fn9997(m, h)
	a = m.M
	O = fw
	goto w
ax:
	bc = 9221120237041090560
	goto ay
x:
	an = 0
	h3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fT == 7 {
		goto aG
	}
	s = an
aH:
	if s == 0 {
		t = an
		goto aI
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = df
aI:
	if t == 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+6117216+t<<2&28)))
	if int32(uint32(J)>>16) != t {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ao = c + dg
	ap = J & 65535
	aq = ap << 3
	fU = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = fU
	h4 = *(*float64)(unsafe.Add(a, uint32(ao+aq+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = h4
aJ:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f0
	Fn10157(m, b+2272, b+1128, 183536, 6117288)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f2
	Fn10157(m, b+2240, b+1112, 111736, 6117360)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f4
	ar = 2
	Fn9120(m, b+2208, ar)
	a = m.M
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	u = c + base.I32_trunc_sat_f64_u(h5)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 0
	dk = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dk)
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if as != 0 {
		goto aK
	}
	dl = Fn10115(m, 895344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = base.F64_convert_i32_u(dl)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bk
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f7
	Fn9394(m, b+4480, b+1096, 2613624, b+1080)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
aL:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gd
	Fn9901(m, b+4480, b+1064, b+1048, b+1032)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto c
aC:
	if bj == 0 {
		goto y
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fS
	de = Fn10003(m, b+1160)
	a = m.M
	if de == 0 {
		goto y
	}
	goto x
aG:
	s = base.I32_trunc_sat_f64_u(h3)
	goto aH
A:
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fW
	Fn9162(m, b+4480, b+1144, 97256, 6117216)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aJ
aK:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(as)
	goto aL
z:
	at = 0
	h6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gk == 7 {
		goto aM
	}
	v = at
aN:
	if v == 0 {
		w = at
		goto aO
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dr
aO:
	if w == 0 {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+6117504+w<<2&28)))
	if int32(uint32(K)>>16) != w {
		goto B
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	au = c + ds
	av = K & 65535
	aw = av << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gl
	h7 = *(*float64)(unsafe.Add(a, uint32(au+aw+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = h7
aP:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gs
	Fn10157(m, b+4480, b+952, 183536, 6117576)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bm
	Fn10157(m, b+2224, b+936, 111736, 6117648)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gu
	ax = 2
	Fn9120(m, b+2192, ax)
	a = m.M
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	x = c + base.I32_trunc_sat_f64_u(h8)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4607182418800017408
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(dw)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if ay != 0 {
		goto aQ
	}
	dx = Fn10115(m, 895368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(dx)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bo
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gx
	Fn9394(m, b+4480, b+920, 2613696, b+904)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
aR:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gD
	Fn9901(m, b+4480, b+888, b+872, b+856)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
aD:
	if bl == 0 {
		goto c
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gj
	dq = Fn10003(m, b+984)
	a = m.M
	if dq == 0 {
		goto c
	}
	goto z
aM:
	v = base.I32_trunc_sat_f64_u(h6)
	goto aN
B:
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gn
	Fn9162(m, b+4480, b+968, 97256, 6117504)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto aP
aQ:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(ay)
	goto aR
k:
	az = 0
	ia = *(*float64)(unsafe.Add(a, uint32(l2)))
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gT == 7 {
		goto aS
	}
	y = az
aT:
	if y == 0 {
		z = az
		goto aU
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dK
aU:
	if z == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[62])))
	if int32(uint32(L)>>16) != z {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aA = c + dL
	aB = L & 65535
	aC = aB << 3
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gU
	ib = *(*float64)(unsafe.Add(a, uint32(aA+aC+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ib
aV:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g0
	Fn10157(m, b+4480, b+1688, 183536, 6118944)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bw
	Fn10157(m, b+4480, b+1672, 111736, 6119016)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bz
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = by
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g4
	Fn9901(m, b+4480, b+1656, b+1640, b+1624)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
R:
	if bv == 0 {
		goto b
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gS
	dJ = Fn10003(m, b+1720)
	a = m.M
	if dJ == 0 {
		goto b
	}
	goto k
aS:
	y = base.I32_trunc_sat_f64_u(ia)
	goto aT
C:
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gW
	Fn9162(m, b+4480, b+1704, 97256, 6118872)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aV
M:
	A = base.I32_trunc_sat_f64_u(ic)
	goto N
h:
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ha
	Fn9162(m, b+4480, b+760, 97256, 6117720)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto P
i:
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hk
	Fn10155(m, b+4480, b+648, 97256, 6118008, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ho
	Fn10157(m, b+4480, b+632, 183536, 6118080)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	Fn10157(m, b+4480, b+616, 111736, 6118152)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bM
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hs
	Fn9901(m, b+4480, b+600, b+584, b+568)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hu
	Fn10155(m, b+4480, b+552, 97256, 6118224, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hy
	Fn10157(m, b+4480, b+536, 594632, 6118296)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bN
	Fn10157(m, b+4480, b+520, 594416, 6118368)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bP
	Fn10157(m, b+4480, b+504, 183536, 6118440)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
	Fn10157(m, b+4480, b+488, 111736, 6118512)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bU
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hC
	Fn9901(m, b+4480, b+472, b+456, b+440)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
Q:
	if bI == 0 {
		goto b
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hi
	dY = Fn10003(m, b+664)
	a = m.M
	if dY == 0 {
		goto b
	}
	goto i
J:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(aI)
	goto K
}
func Fn8020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var de, b, df, dg, aB, c, t, dh, u, N, di, aC, aD, aE, dj, dk int32
	var dl, aF, aG, aH, aI, dm, aJ, dn, do, dp, aK, aL, aM, aN, v, dq int32
	var w, O, dr, aO, aP, aQ, ds, dt, du, dv, dw, dx, dy, aR, aS, aT int32
	var dz, dA, aU, aV, aW, dB, dC, dD, dE, dF, dG, aX, aY, aZ, dH, dI int32
	var dJ, dK, a0, a1, a2, a3, x, dL, y, P, dM, a4, a5, a6, dN, dO int32
	var dP, a7, a8, a9, ba, z, dQ, A, Q, dR, bb, bc, bd, dS, dT, dU int32
	var dV, dW, R, be, B, dX, C, S, dY, bf, bg, bh, dZ, bi, bj, f int32
	var bk, T, d0, d1, d2, bl, d3, d4, d5, d6, bm, D, d7, E, U, d8 int32
	var bn, bo, bp, d9, ea, eb, ec, ed, ee, ef, eg, eh, V, bq, br, ei int32
	var bs, F, ej, G, W, ek, bt, bu, bv, el, em, en, eo, ep, eq, er int32
	var bw, bx, by, bz, H, es, I, X, et, bA, bB, bC, eu, ev, ew, ex int32
	var ey, ez, eA, eB, bD, bE, bF, bG, J, eC, K, Y, eD, bH, bI, bJ int32
	var eE, eF, eG int32
	var d, eH, eI, eJ, eK, bK, bL, eL, eM, h, Z, eN, eO, eP, eQ, bM int64
	var bN, eR, eS, bO, bP, eT, eU, bQ, bR, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, aa, ab, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, bS, bT, fh, fi, bU, fj, fk, fl, fm, bV, bW, fn, fo, fp, fq int64
	var fr, fs, bX, bY, bZ, ft, fu, fv, fw, fx, fy, fz, fA, ac, fB, fC int64
	var fD, fE, fF, fG, fH, b0, b1, b2, fI, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, b3, b4, fS, fT, fU, fV, b5, b6, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, ad, ae, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, b7, gk, gl, gm, af, gn, b8, gp, gq, b9, gr, gs int64
	var gt, gu, gv, gw, ca, gx, g, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, cb, cc, gQ, cd, gR, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, ag, ah, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, L, ce, he, hf, hg, hh, cf, cg, hi, hj int64
	var ch, hk, hl, ci, cj, hm, hn, ck, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, ai, aj, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, cl, cm, cn, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, hY, hZ, co, cp, ak, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, cq, cr, cs, ib, ic, id, ie, ig, ih, ii, ij, ik, il, ct, cu int64
	var im, in, cv int64
	var io, ip, i, cw, al, cx, j, cy, cz, cA, cB, iq, cC, am, cD, ir float64
	var is, cE, cF, it, k, cG, an, cH, cI, ao, cJ, l, cK, ap, cL, cM float64
	var cN, n, cO, aq, cP, iu, o, cQ, ar, cR, cS, as, cT, iv, iw, p float64
	var cU, at, cV, cW, au, cX, ix, iy, iz, iA, iB, cY, av, e, iC, iD float64
	var iE, iF, iG, iH, cZ, c0, q, c1, aw, c2, iI, iJ, iK, r, c3, ax float64
	var c4, c5, ay, c6, c7, iL, iM, c8, c9, iN, s, da, az, db, dc, aA float64
	var dd, iO, iP float64
	de = m.G0
	b = de - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1968) {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(df-(b+1968)) < 131073 {
		goto m
	}
	Fn8678(m, b+1968)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
m:
	d = 0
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
	aB = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	io = *(*float64)(unsafe.Add(a, uint32(l1)))
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eH == 7 {
		goto F
	}
	t = aB
G:
	if t == 0 {
		u = aB
		goto H
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dh
H:
	if u == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[63])))
	if int32(uint32(N)>>16) != u {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aC = c + di
	aD = N & 65535
	aE = aD << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eI
	ip = *(*float64)(unsafe.Add(a, uint32(aC+aE+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = ip
I:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bK
	eL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eM
	Fn9881(m, b+1952, b+1568, b+1552)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Z = h & 4294967295
	if Z == 4 {
		goto J
	}
	if h == 1 {
		aF = l3
		goto K
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eO
	Fn9067(m, b+1792, b+1536)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aF = b + 1792
K:
	i = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	aI = aH & 8
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(aI)
	if aI != 0 {
		goto d
	}
	if h == 1 {
		aJ = l3
		goto N
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eQ
	Fn9067(m, b+1792, b+1520)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aJ = b + 1792
N:
	j = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	aM = aL & 16
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aM)
	if aM == 0 {
		goto Q
	}
d:
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e0
	aN = 0
	ir = *(*float64)(unsafe.Add(a, uint32(l1)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e1 == 7 {
		goto R
	}
	v = aN
S:
	if v == 0 {
		w = aN
		goto T
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dq
T:
	if w == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[64])))
	if int32(uint32(O)>>16) != w {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aO = c + dr
	aP = O & 65535
	aQ = aP << 3
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e2
	is = *(*float64)(unsafe.Add(a, uint32(aO+aQ+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = is
U:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aa
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e5
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fe
	Fn9924(m, b+1792, b+1408, b+1392, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fg
	Fn10157(m, b+1792, b+1312, 261248, 2984136)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bS
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fi
	Fn9900(m, b+1904, b+1296, b+1280)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(bU+-1) {
		goto V
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) != 1 {
		goto e
	}
p:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fm
	if Z != 4 {
		goto W
	}
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bV
	bW = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bW
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fn
	Fn9070(m, b+1792, 6, b+1232, b+1216)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fq
	it = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	ao = it
X:
	cJ = float64(0)
	if base.F64_gt(ao, cJ)|base.F64_lt(ao, cJ) != 1 {
		goto Y
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if base.I32_wrap_i64(bX) != 4 {
		goto Z
	}
	bY = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bY
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bZ
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bZ
	Fn9070(m, b+1792, 7, b+1184, b+1168)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fw
f:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fR
	Fn10157(m, b+1792, b+1040, 261248, 2984352)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b3
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fS
	Fn9901(m, b+1792, b+1024, b+1008, b+992)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if Z != 4 {
		goto aa
	}
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b5
	b6 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b6
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fW
	Fn9070(m, b+1792, 6, b+960, b+944)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fZ
	iu = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	as = iu
ab:
	cT = float64(0)
	if base.F64_gt(as, cT)|base.F64_lt(as, cT) != 1 {
		goto b
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f3
	a3 = 0
	iv = *(*float64)(unsafe.Add(a, uint32(l1)))
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f4 == 7 {
		goto ac
	}
	x = a3
ad:
	if x == 0 {
		y = a3
		goto ae
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dL
ae:
	if y == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[65])))
	if int32(uint32(P)>>16) != y {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a4 = c + dM
	a5 = P & 65535
	a6 = a5 << 3
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f5
	iw = *(*float64)(unsafe.Add(a, uint32(a4+a6+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = iw
af:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f8
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gd
	Fn9876(m, b+1792, b+912, b+896, b+880, b+864)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
b:
	bz = 0
	iL = *(*float64)(unsafe.Add(a, uint32(l1)))
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hW == 7 {
		goto ag
	}
	H = bz
ah:
	if H == 0 {
		I = bz
		goto ai
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = es
ai:
	if I == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[66])))
	if int32(uint32(X)>>16) != I {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bA = c + et
	bB = X & 65535
	bC = bB << 3
	hX = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hX
	iM = *(*float64)(unsafe.Add(a, uint32(bA+bC+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = iM
aj:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	Fn10157(m, b+1792, b+144, 261352, 2985072)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ak
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = h0
	if 1 < uint64(ak+-1) {
		goto ak
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	c9 = float64(0)
	if base.F64_gt(c8, c9)|base.F64_lt(c8, c9) == 1 {
		goto s
	}
c:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	m.G0 = b + 4016
	return
a:
	return
F:
	t = base.I32_trunc_sat_f64_u(io)
	goto G
n:
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eK
	Fn9162(m, b+1792, b+1584, 261408, 2983992)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto I
al:
	Fn10017(m, 42, 96824)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cX = float64(0)
	if base.F64_gt(au, cX)|base.F64_lt(au, cX) != 1 {
		goto b
	}
	ba = 0
	ix = *(*float64)(unsafe.Add(a, uint32(l1)))
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gg == 7 {
		goto am
	}
	z = ba
an:
	if z == 0 {
		A = ba
		goto ao
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dQ
ao:
	if A == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[67])))
	if int32(uint32(Q)>>16) != A {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bb = c + dR
	bc = Q & 65535
	bd = bc << 3
	gh = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gh
	iy = *(*float64)(unsafe.Add(a, uint32(bb+bd+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = iy
ap:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b7
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gk
	if base.I32_wrap_i64(b7) != 72 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	dT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iz))))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dT)
	R = b + 1888
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	iB = *(*float64)(unsafe.Add(a, uint32(R)))
	cY = base.F64_add(iB, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = cY
	av = cY
ar:
	if base.F64_ge(av, float64(0)) == 0 {
		goto b
	}
	e = av
as:
	be = 0
	iC = *(*float64)(unsafe.Add(a, uint32(l1)))
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gt == 7 {
		goto at
	}
	B = be
au:
	if B == 0 {
		C = be
		goto av
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dX
av:
	if C == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+2984568+C<<2&28)))
	if int32(uint32(S)>>16) != C {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bf = c + dY
	bg = S & 65535
	bh = bg << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gu
	iD = *(*float64)(unsafe.Add(a, uint32(bf+bh+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = iD
aw:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ca
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = e
	bi = base.I32_wrap_i64(ca)
	if bi != 72 {
		goto ax
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto x
	}
	f = base.I32_trunc_sat_f64_u(e)
ay:
	if 2147483646 < uint32(f) {
		goto y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto y
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bk = base.I32_trunc_sat_f64_u(iE)
	T = c + bk
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(d0) <= uint32(f) {
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(d1) <= uint32(f) {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+d2+f<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g
h:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cc
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gQ
	if base.I32_wrap_i64(cc) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bk)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cd
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gR
	Fn9424(m, b+1840, b+624, f)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
aA:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gT
i:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gX
	bm = 0
	iF = *(*float64)(unsafe.Add(a, uint32(l1)))
	gY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gY == 7 {
		goto aB
	}
	D = bm
aC:
	if D == 0 {
		E = bm
		goto aD
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = d7
aD:
	if E == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+2984640+E<<2&28)))
	if int32(uint32(U)>>16) != E {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bn = c + d8
	bo = U & 65535
	bp = bo << 3
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gZ
	iG = *(*float64)(unsafe.Add(a, uint32(bn+bp+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = iG
aE:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g2
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hb
	Fn9924(m, b+1792, b+592, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hd
	Fn10157(m, b+1792, b+496, 261248, 2984712)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = L
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ce
	if L == 0 {
		goto A
	}
	if L != 7 {
		goto aF
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.I32_trunc_sat_f64_u(iH) == 0 {
		goto A
	}
aF:
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hh
	Fn10157(m, b+1792, b+480, 261248, 2984784)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cf
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hj
	Fn9900(m, b+1824, b+464, b+448)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(ch+-1) {
		goto aG
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) != 1 {
		goto j
	}
aH:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if base.I32_wrap_i64(ci) != 4 {
		goto aI
	}
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cj
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hn
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	Fn9070(m, b+1808, 7, b+400, b+384)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
aJ:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hs
	Fn9901(m, b+1792, b+368, b+352, b+336)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hx
	bs = 0
	iI = *(*float64)(unsafe.Add(a, uint32(l1)))
	hy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hy == 7 {
		goto aK
	}
	F = bs
aL:
	if F == 0 {
		G = bs
		goto aM
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = ej
aM:
	if G == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+2984856+G<<2&28)))
	if int32(uint32(W)>>16) != G {
		goto B
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bt = c + ek
	bu = W & 65535
	bv = bu << 3
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hz
	iJ = *(*float64)(unsafe.Add(a, uint32(bt+bv+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = iJ
aN:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	hC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l1)))
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hC
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hH
	Fn9876(m, b+1792, b+304, b+288, b+272, b+256)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if en != 9 {
		goto aO
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hJ
	Fn8798(m, b+1792, b+224)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hL
aP:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if base.I32_wrap_i64(cl) != 4 {
		goto aQ
	}
	cm = 4655046358980362240
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cm
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cn
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	Fn9070(m, b+1792, 6, b+192, b+176)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hT
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	ay = iK
aR:
	c6 = float64(0)
	if base.F64_gt(ay, c6)|base.F64_lt(ay, c6) != 0 {
		goto b
	}
	c7 = base.F64_add(e, float64(-1))
	if base.F64_ge(c7, float64(0)) != 0 {
		e = c7
		goto as
	}
	goto b
Q:
	if h == 1 {
		a7 = l3
		goto aS
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gf
	Fn9067(m, b+1792, b+1504)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a7 = b + 1792
aS:
	p = *(*float64)(unsafe.Add(a, uint32(a7)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	cW = base.F64_convert_i32_u(a9 & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = cW
	au = cW
	goto t
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aK = 0
		goto aV
	}
	cC = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cC)), j)
	if base.F64_lt(am, float64(0)) != 0 {
		goto aW
	}
	cD = am
aX:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
aV:
	aL = aK
	goto P
J:
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bM
	bN = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bN
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bM
	Fn9070(m, b+1936, 6, b+1488, b+1472)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto d
	}
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bO
	bP = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bP
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bO
	Fn9070(m, b+1920, 6, b+1456, b+1440)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto d
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bQ
	bR = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bR
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eV
	Fn9070(m, b+1792, 6, b+848, b+832)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eY
	iq = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	au = iq
	goto t
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aG = 0
		goto aY
	}
	cw = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cw)), i)
	if base.F64_lt(al, float64(0)) != 0 {
		goto aZ
	}
	cx = al
a0:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
aY:
	aH = aG
	goto M
aZ:
	cx = base.F64_add(al, cw)
	goto a0
aW:
	cD = base.F64_add(am, cC)
	goto aX
R:
	v = base.I32_trunc_sat_f64_u(ir)
	goto S
o:
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e4
	Fn9162(m, b+1792, b+1424, 261776, 2984064)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto U
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 0
	goto p
V:
	if bU == 0 {
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fk
	dw = Fn10003(m, b+1264)
	a = m.M
	if dw != 0 {
		goto p
	}
	goto e
W:
	if h == 1 {
		aR = l3
		goto a1
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fs
	Fn9067(m, b+1792, b+1248)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aR = b + 1792
a1:
	k = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto a2
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	cI = base.F64_convert_i32_u(aT & 16)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = cI
	ao = cI
	goto X
a2:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aS = 0
		goto a4
	}
	cG = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cG)), k)
	if base.F64_lt(an, float64(0)) != 0 {
		goto a5
	}
	cH = an
a6:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
a4:
	aT = aS
	goto a3
a5:
	cH = base.F64_add(an, cG)
	goto a6
Y:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fA
	Fn10157(m, b+1792, b+1152, 261264, 2984208)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ac
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fB
	if 1 < uint64(ac+-1) {
		goto a7
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto k
	}
C:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if base.I32_wrap_i64(b0) != 4 {
		goto a8
	}
	b1 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b1
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b2
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b2
	Fn9070(m, b+1792, 7, b+1072, b+1056)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fL
	goto f
Z:
	if bX == 1 {
		aU = b + 1872
		goto a9
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fy
	Fn9067(m, b+1792, b+1200)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aU = b + 1792
a9:
	l = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(aW | 4)
	goto f
ba:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aV = 0
		goto bc
	}
	cK = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cK)), l)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto bd
	}
	cL = ap
be:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
bc:
	aW = aV
	goto bb
bd:
	cL = base.F64_add(ap, cK)
	goto be
k:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if dD == 0 {
		goto al
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fH
	Fn9166(m, b+1888, b+1120, 261264, b+1104, 2984280, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto C
a7:
	if ac == 0 {
		goto k
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fD
	dC = Fn10003(m, b+1136)
	a = m.M
	if dC != 0 {
		goto C
	}
	goto k
a8:
	if b0 == 1 {
		aX = b + 1872
		goto bf
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fN
	Fn9067(m, b+1792, b+1088)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aX = b + 1792
bf:
	n = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(aZ | 2)
	goto f
bg:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aY = 0
		goto bi
	}
	cO = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cO)), n)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto bj
	}
	cP = aq
bk:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
bi:
	aZ = aY
	goto bh
bj:
	cP = base.F64_add(aq, cO)
	goto bk
aa:
	if h == 1 {
		a0 = l3
		goto bl
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f1
	Fn9067(m, b+1792, b+976)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	a0 = b + 1792
bl:
	o = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto bm
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	cS = base.F64_convert_i32_u(a2 & 8)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = cS
	as = cS
	goto ab
bm:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		a1 = 0
		goto bo
	}
	cQ = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cQ)), o)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto bp
	}
	cR = ar
bq:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
bo:
	a2 = a1
	goto bn
bp:
	cR = base.F64_add(ar, cQ)
	goto bq
ac:
	x = base.I32_trunc_sat_f64_u(iv)
	goto ad
q:
	f6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f7
	Fn9162(m, b+1792, b+928, 261808, 2984424)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto af
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		a8 = 0
		goto br
	}
	cU = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cU)), p)
	if base.F64_lt(at, float64(0)) != 0 {
		goto bs
	}
	cV = at
bt:
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
br:
	a9 = a8
	goto aU
bs:
	cV = base.F64_add(at, cU)
	goto bt
am:
	z = base.I32_trunc_sat_f64_u(ix)
	goto an
u:
	gi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gj
	Fn9162(m, b+1792, b+816, 261336, 2984496)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto ap
aq:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gm
	Fn9872(m, b+1792, b+800)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = af
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gn
	if base.I32_wrap_i64(af) != 4 {
		goto bu
	}
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b8
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gq
	b9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b8
	Fn9070(m, b+1856, 1, b+768, b+752)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	av = iA
	goto ar
bu:
	if af == 1 {
		R = b + 1888
		goto v
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gs
	Fn9067(m, b+1792, b+784)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	R = b + 1792
	goto v
at:
	B = base.I32_trunc_sat_f64_u(iC)
	goto au
w:
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gw
	Fn9162(m, b+1792, b+736, 261336, 2984568)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aw
g:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cb
	goto h
ax:
	if bi&-129 != 67 {
		goto bv
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gH
	Fn9060(m, b+1792, b+688, b+672)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gJ
	goto i
x:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bw
	}
	bj = 0
bx:
	f = bj
	goto ay
bw:
	bj = -1
	goto bx
y:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gB
	Fn9878(m, b+1792, b+656, b+640)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gD
	goto i
az:
	if g&4398046511104 != 0 {
		bl = b + 1792
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
bv:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gN
	Fn9878(m, b+1792, b+720, b+704)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gP
	goto i
aB:
	D = base.I32_trunc_sat_f64_u(iF)
	goto aC
z:
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g1
	Fn9162(m, b+1792, b+608, 261776, 2984640)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto aE
l:
	q = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_s(br | 1)
	goto aJ
A:
	Fn10017(m, 42, 97192)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 0
	V = b + 1824
	goto l
aG:
	if ch == 0 {
		goto j
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hl
	ee = Fn10003(m, b+432)
	a = m.M
	if ee != 0 {
		goto aH
	}
	goto j
aI:
	if ci == 1 {
		V = b + 1824
		goto l
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hp
	Fn9067(m, b+1792, b+416)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	V = b + 1792
	goto l
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bq = 0
		goto bA
	}
	c1 = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), c1)), q)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto bB
	}
	c2 = aw
bC:
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c2))
bA:
	br = bq
	goto bz
bB:
	c2 = base.F64_add(aw, c1)
	goto bC
aK:
	F = base.I32_trunc_sat_f64_u(iI)
	goto aL
B:
	hA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hB
	Fn9162(m, b+1792, b+320, 261808, 2984856)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aN
aO:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hN
	Fn10157(m, b+1792, b+240, 46304, 2984928)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hP
	goto aP
aQ:
	if cl == 1 {
		bw = b + 1904
		goto bD
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hV
	Fn9067(m, b+1792, b+208)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bw = b + 1792
bD:
	r = *(*float64)(unsafe.Add(a, uint32(bw)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bE
	}
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	c5 = base.F64_convert_i32_u(by & 1667)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = c5
	ay = c5
	goto aR
bE:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bx = 0
		goto bG
	}
	c3 = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), c3)), r)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bH
	}
	c4 = ax
bI:
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c4))
bG:
	by = bx
	goto bF
bH:
	c4 = base.F64_add(ax, c3)
	goto bI
ag:
	H = base.I32_trunc_sat_f64_u(iL)
	goto ah
r:
	hY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hZ
	Fn9162(m, b+1792, b+160, 221424, 2985000)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aj
s:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if ex != 9 {
		goto bJ
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h4
	Fn8798(m, b+1792, b+96)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = h6
bK:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if base.I32_wrap_i64(cq) != 4 {
		goto bL
	}
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cs
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	Fn9070(m, b+1792, 6, b+64, b+48)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ie
	iN = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aA = iN
bM:
	dd = float64(0)
	if base.F64_gt(aA, dd)|base.F64_lt(aA, dd) != 1 {
		goto c
	}
	bG = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l1)))
	ii = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ii == 7 {
		goto bN
	}
	J = bG
bO:
	if J == 0 {
		K = bG
		goto bP
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eC
bP:
	if K == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[68])))
	if int32(uint32(Y)>>16) != K {
		goto D
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bH = c + eD
	bI = Y & 65535
	bJ = bI << 3
	ij = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ij
	iP = *(*float64)(unsafe.Add(a, uint32(bH+bJ+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = iP
E:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = in
	Fn9905(m, b+1792, b+16, b)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto c
ak:
	if ak == 0 {
		goto c
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h2
	ew = Fn10003(m, b+128)
	a = m.M
	if ew == 0 {
		goto c
	}
	goto s
bJ:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h8
	Fn10157(m, b+1792, b+112, 46304, 2985144)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ia
	goto bK
bL:
	if cq == 1 {
		bD = b + 1904
		goto bQ
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ih
	Fn9067(m, b+1792, b+80)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bD = b + 1792
bQ:
	s = *(*float64)(unsafe.Add(a, uint32(bD)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bR
	}
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	dc = base.F64_convert_i32_u(bF & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = dc
	aA = dc
	goto bM
bR:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bE = 0
		goto bT
	}
	da = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), da)), s)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bU
	}
	db = az
bV:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(db))
bT:
	bF = bE
	goto bS
bU:
	db = base.F64_add(az, da)
	goto bV
bN:
	J = base.I32_trunc_sat_f64_u(iO)
	goto bO
D:
	ik = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = il
	Fn9162(m, b+1792, b+32, 261368, 2985216)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto E
	goto E
}
func Fn8375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cf, b, cg, ch, c, f, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, n, ab, ac, o, cu, p, H, cv, ad, ae, af, cw, ag, I int32
	var ah, cx, cy, cz, cA, cB, cC, cD, cE, ai, q, cF, r, J, cG, aj int32
	var ak, al, cH, cI, cJ, cK, cL, s, t, am, cM, an, u, cN, v, K int32
	var cO, ao, ap, aq, cP, cQ, cR, cS, cT, cU, ar, w, cV, x, L, cW int32
	var as, at, au, cX, cY, cZ, av, y, c0, z, N, c1, aw, ax, ay, c2 int32
	var c3, az, A, c4, B, O, c5, aA, aB, aC, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, aD, C, aE, aF, j, dg, dh, aG, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, aH, ds, P, aI, Q, aJ, R, e, aK, dt int32
	var du, aL, dv, dw, dx, dy, aM, aN, dz, dA, aO, dB, l, D, dC, dD int32
	var dE int32
	var d, aP, dF, dG, aQ, dH, dI, aR, aS, dJ, dK, dL, dM, dN, dO, aT int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aU, aV, d1, d2 int64
	var d3, d4, aW, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, aX, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var aY, ex, ey, aZ, ez, eA, eB, eC, S, eD, eE, eF, a0, eG, eH, eI int64
	var a1, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, a2, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, T, U, e4, e5, e6, e7, a3, a4, a5 int64
	var a6, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, a7, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, V, fr, fs, ft, W, fu, fv, fw, a8, fx, a9 int64
	var fy, fz, fA, ba, fB, fC, bb, bc, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var bd, be, fL, fM, fN, fO, fP, fQ, fR, fS, bf, bg, fT, fU, fV, fW int64
	var bh, bi, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int64
	var bj, bk, gb, gc, gd, ge, gf, gg, gh, gi, bl, gj, bm, gk, gl, gm int64
	var bn, gn, gp, bo, bp, X, Y, gq, gr, gs, gt, gu, gv, bq, br, bs int64
	var bt, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, g, bu, bv, gO, bw, gP, gQ, gR, bx, by, bz, gS, bA int64
	var gT, gU, gV, bB, gW, gX, bC, bD, bE, bF, gY, gZ, g0, g1, g2, g3 int64
	var bG, bH, bI, bJ, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, bK, bL, Z, aa, bM, bN, hi, hj, bO, bP, hk, bQ, hl, hm int64
	var bR, bS, h, hn, ho, i, bT, bU, hp, hq, hr, hs, ht, bV, bW, hu int64
	var bX, hv, hw, hx, E, F, bY, bZ, b0, b1, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH int64
	var G, hI, b2, b3, hJ, hK, hL, hM, hN, hO, b4, k, hP, hQ, hR, hS float64
	var hT, hU, hV, hW, b5, b6, hX, b7, b8, hY, hZ, h0, h1, h2, h3, h4 float64
	var b9, ca, h5, h6, cb, cc, h7, h8, cd, ce float64
	cf = m.G0
	b = cf - 4352
	m.G0 = b
	if 33030144 <= uint32(b+2304) {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cg-(b+2304)) < 131073 {
		goto k
	}
	Fn8678(m, b+2304)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
k:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	G = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = G
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + l1
	hI = *(*float64)(unsafe.Add(a, uint32(f)+88))
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = hI
	if aP != 6 {
		goto D
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dG
	Fn8778(m, b+1968, b+1632)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(aQ+-1) {
		goto E
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto l
	}
m:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ek
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if aX != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 1
	hL = *(*float64)(unsafe.Add(a, uint32(l5)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hL))))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(cr)
G:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eu
	Fn9876(m, b+1952, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ew
	aY = aX
H:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ey
	aZ = aY
I:
	n = 0
	ab = Fn10106(m, n, 2)
	a = m.M
	ac = c + ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ab)
	hM = *(*float64)(unsafe.Add(a, uint32(l3)))
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ez == 7 {
		goto J
	}
	o = n
K:
	if o == 0 {
		p = n
		goto L
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cu
L:
	if p == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[69])))
	if int32(uint32(H)>>16) != p {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ad = c + cv
	ae = H & 65535
	af = ae << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eA
	hN = *(*float64)(unsafe.Add(a, uint32(ad+af+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hN
M:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = S
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eD
	if S == 0 {
		goto o
	}
	if S != 7 {
		goto N
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_trunc_sat_f64_u(hO) == 0 {
		goto o
	}
N:
	ag = 0
	I = Fn10106(m, ag, 3)
	a = m.M
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eF
	Fn10109(m, I, ag, b+1392)
	a = m.M
	ah = c + I
	*(*int32)(unsafe.Add(a, uint32(ah))) = 2
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = -2243003720663040
	b4 = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = b4
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a0
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eI
	Fn9212(m, b+1952, b+1376, b+1360)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = b4
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a1
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eL
	Fn9912(m, b+1952, b+1344, b+1328)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	k = float64(0)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = k
	if aZ != 72 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
	hP = *(*float64)(unsafe.Add(a, uint32(l5)))
	cA = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hP))))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cA)
Q:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if eO != 1 {
		goto R
	}
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.F64_lt(k, hQ) != 0 {
		goto p
	}
S:
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	h4 = *(*float64)(unsafe.Add(a, uint32(f)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bl
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gj
	Fn10157(m, b+1952, b+1264, 455736, 4070472)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bm
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gk
	if base.I32_wrap_i64(bm) != 6 {
		goto T
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gm
	Fn8778(m, b+1856, b+1184)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(bn+-1) {
		goto U
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto q
	}
r:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gF
	Fn9881(m, b+1952, b+1088, b+1072)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gH
V:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gJ
W:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gN
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	aD = base.I32_trunc_sat_f64_u(h5)
	C = c + aD
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE < 1 {
		goto s
	}
	aF = aE
	j = 0
X:
	if uint32(aF) <= uint32(j) {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(dg) <= uint32(j) {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+dh+j<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g
d:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bv
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gO
	if base.I32_wrap_i64(bv) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(aD)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bw
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gP
	Fn9424(m, b+1952, b+1056, j)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gR
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = G
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	h6 = *(*float64)(unsafe.Add(a, uint32(f)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bz
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gS
	Fn10157(m, b+1952, b+1040, 455760, 4070616)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bA
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gT
	if base.I32_wrap_i64(bA) != 6 {
		goto aa
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gV
	Fn8778(m, b+1824, b+960)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bB+-1) {
		goto ab
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto t
	}
u:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hd
	Fn9881(m, b+1952, b+864, b+848)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hf
ac:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hh
ad:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bK
	Fn10157(m, b+1952, b+832, 455776, 4070760)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aa
	bM = 4691574059400429568
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hj
	Fn9870(m, b+1952, b+816, b+800, b+784)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bP
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hk
	aH = 0
	bQ = bP & 4294967295
	if bQ == 72 {
		P = aH
		goto ae
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hm
	Fn9115(m, b+1952, b+768)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bR
	Fn10116(m, b+752)
	a = m.M
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	P = base.I32_trunc_sat_f64_u(h7)
ae:
	aI = j + 1
	Q = c + P
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aJ = base.I32_trunc_sat_f64_u(h8)
	R = c + aJ
	e = aH
af:
	if bQ != 72 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if aK <= e {
		goto e
	}
	if uint32(aK) <= uint32(e) {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(dt) <= uint32(e) {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+du+e<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = h
g:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bW
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hu
	if base.I32_wrap_i64(bW) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(aJ)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hv
	Fn9424(m, b+1952, b+656, e)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hx
ai:
	l = b + 2176
	D = e + 1
h:
	E = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	Fn10157(m, b+2160, b+640, 430240, 4070832)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bY
	bZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b0
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bY
	Fn9876(m, b+1952, b+624, b+608, b+592, b+576)
	a = m.M
	dD = m.ExcPending
	if dD == 0 {
		e = D
		goto af
	}
a:
	return
D:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aU
	Fn10157(m, b+2176, b+1744, 96720, 6229608)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d4
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if aW != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	hK = *(*float64)(unsafe.Add(a, uint32(l5)))
	co = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hK))))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(co)
ak:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eg
	Fn9933(m, b+2256, b+1712, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aZ = aW
	goto I
l:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aR
	Fn10157(m, b+2208, b+1600, 96720, 4069824)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dO
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if aT != 72 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	hJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	ck = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hJ))))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(ck)
am:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d0
	Fn9933(m, b+2240, b+1568, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aY = aT
	goto H
E:
	if aQ == 0 {
		goto m
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dI
	ci = Fn10003(m, b+1616)
	a = m.M
	if ci == 0 {
		goto m
	}
	goto l
al:
	dP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dQ
	Fn9872(m, b+2144, b+1584)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto am
aj:
	d5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d6
	Fn9872(m, b+2080, b+1728)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ak
F:
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = em
	Fn9872(m, b+2192, b+1488)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto G
J:
	o = base.I32_trunc_sat_f64_u(hM)
	goto K
n:
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eC
	Fn9162(m, b+1952, b+1408, 430904, 4069896)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto M
o:
	Fn10017(m, 42, 97192)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eN
	Fn9872(m, b+2272, b+1312)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto Q
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = k
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a2
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eT != a2 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 1
	hR = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_add(k, hR)
ao:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eZ
	ai = 0
	hS = *(*float64)(unsafe.Add(a, uint32(l3)))
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e0 == 7 {
		goto ap
	}
	q = ai
aq:
	if q == 0 {
		r = ai
		goto ar
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cF
ar:
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4069968+r<<2&28)))
	if int32(uint32(J)>>16) != r {
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aj = c + cG
	ak = J & 65535
	al = ak << 3
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e1
	hT = *(*float64)(unsafe.Add(a, uint32(aj+al+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hT
as:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e7
	Fn9870(m, b+2096, b+512, b+496, b+480)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if cJ == 0 {
		goto at
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a4
	a5 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	Fn9303(m, b+2224, b+464, b+448, -378767545)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fd
	Fn9870(m, b+1952, b+432, b+416, b+400)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ff
au:
	an = 0
	hU = *(*float64)(unsafe.Add(a, uint32(l3)))
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fn == 7 {
		goto av
	}
	u = an
aw:
	if u == 0 {
		v = an
		goto ax
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cN
ax:
	if v == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+4070040+v<<2&28)))
	if int32(uint32(K)>>16) != v {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ao = c + cO
	ap = K & 65535
	aq = ap << 3
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fo
	hV = *(*float64)(unsafe.Add(a, uint32(ao+aq+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hV
ay:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = V
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fr
	if V == 0 {
		goto b
	}
	if V != 7 {
		goto az
	}
	hW = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(hW) == 0 {
		goto b
	}
az:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ft
	Fn10157(m, b+1952, b+320, 441984, 4070112)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = W
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fu
	if 1 < uint64(W+-1) {
		goto aA
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto x
	}
b:
	k = base.F64_add(k, float64(1))
	goto O
R:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eS
	cC = Fn10149(m, b+1296, b+1280)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != -1 {
		goto S
	}
	goto p
an:
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eX
	Fn9558(m, b+2112, b+560, b+544)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ao
ap:
	q = base.I32_trunc_sat_f64_u(hS)
	goto aq
v:
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e3
	Fn9162(m, b+1952, b+528, 455704, 4069968)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto as
at:
	s = Fn10049(m, cz, 72)
	a = m.M
	t = c + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	am = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fh
	Fn10109(m, s, am, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(s)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fk
	Fn9301(m, b+1952, b+368, b+352)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fm
	goto au
av:
	u = base.I32_trunc_sat_f64_u(hU)
	goto aw
w:
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fq
	Fn9162(m, b+1952, b+336, 263232, 4070040)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ay
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = G
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	hX = *(*float64)(unsafe.Add(a, uint32(f)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fx
	Fn10157(m, b+1952, b+288, 455720, 4070184)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a9
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fy
	if base.I32_wrap_i64(a9) != 6 {
		goto aB
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fA
	Fn8778(m, b+1872, b+176)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(ba+-1) {
		goto aC
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto y
	}
z:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f6
	az = 0
	h2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f7 == 7 {
		goto aD
	}
	A = az
aE:
	if A == 0 {
		B = az
		goto aF
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = c4
aF:
	if B == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4070400+B<<2&28)))
	if int32(uint32(O)>>16) != B {
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aA = c + c5
	aB = O & 65535
	aC = aB << 3
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f8
	h3 = *(*float64)(unsafe.Add(a, uint32(aA+aC+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = h3
aG:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bk
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ge
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn9870(m, b+1952, b+32, b+16, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gg
aH:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gi
	goto b
aA:
	if W == 0 {
		goto b
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fw
	cR = Fn10003(m, b+304)
	a = m.M
	if cR == 0 {
		goto b
	}
	goto x
aB:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	Fn10157(m, b+2000, b+272, 96720, 6229680)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	av = 0
	h0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fT == 7 {
		goto aI
	}
	y = av
aJ:
	if y == 0 {
		z = av
		goto aK
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = c0
aK:
	if z == 0 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+6229752+z<<2&28)))
	if int32(uint32(N)>>16) != z {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aw = c + c1
	ax = N & 65535
	ay = ax << 3
	fU = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fU
	h1 = *(*float64)(unsafe.Add(a, uint32(aw+ay+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = h1
aL:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bi
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	Fn9876(m, b+1952, b+240, b+224, b+208, b+192)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f4
	goto b
y:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	Fn10157(m, b+1952, b+144, 96720, 4070256)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fG
	ar = 0
	hY = *(*float64)(unsafe.Add(a, uint32(l3)))
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fH == 7 {
		goto aM
	}
	w = ar
aN:
	if w == 0 {
		x = ar
		goto aO
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cV
aO:
	if x == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4070328+x<<2&28)))
	if int32(uint32(L)>>16) != x {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	as = c + cW
	at = L & 65535
	au = at << 3
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fI
	hZ = *(*float64)(unsafe.Add(a, uint32(as+au+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hZ
aP:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = be
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	Fn9876(m, b+1952, b+112, b+96, b+80, b+64)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fS
	goto aH
aC:
	if ba == 0 {
		goto z
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fC
	cT = Fn10003(m, b+160)
	a = m.M
	if cT == 0 {
		goto z
	}
	goto y
aM:
	w = base.I32_trunc_sat_f64_u(hY)
	goto aN
C:
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fK
	Fn9162(m, b+1952, b+128, 263232, 4070328)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aP
aI:
	y = base.I32_trunc_sat_f64_u(h0)
	goto aJ
B:
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fW
	Fn9162(m, b+1952, b+256, 263232, 6229752)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aL
aD:
	A = base.I32_trunc_sat_f64_u(h2)
	goto aE
A:
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ga
	Fn9162(m, b+1952, b+48, 263232, 4070400)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aG
T:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bq
	Fn10157(m, b+1952, b+1248, 96720, 6229824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bs
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gz
	Fn9870(m, b+1952, b+1232, b+1216, b+1200)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gB
	goto W
q:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bo
	Fn10157(m, b+1952, b+1152, 96720, 4070544)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = X
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gt
	Fn9870(m, b+1952, b+1136, b+1120, b+1104)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gv
	goto V
U:
	if bn == 0 {
		goto r
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gp
	da = Fn10003(m, b+1168)
	a = m.M
	if da == 0 {
		goto r
	}
	goto q
s:
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dE == 0 {
		goto aQ
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hF
	Fn10004(m, l0, b+688, b+672)
	a = m.M
aR:
	m.G0 = b + 4352
	return
c:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bu
	goto d
Y:
	if g&4398046511104 != 0 {
		aG = b + 1952
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
aa:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bG
	Fn10157(m, b+1952, b+1024, 96720, 6229896)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bI
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g7
	Fn9870(m, b+1952, b+1008, b+992, b+976)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g9
	goto ad
t:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bC
	Fn10157(m, b+1952, b+928, 96720, 4070688)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bE
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g1
	Fn9870(m, b+1952, b+912, b+896, b+880)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g3
	goto ac
ab:
	if bB == 0 {
		goto u
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gX
	dk = Fn10003(m, b+944)
	a = m.M
	if dk == 0 {
		goto u
	}
	goto t
f:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bV
	goto g
e:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if hr != 0 {
		goto aS
	}
	if P == 0 {
		goto aT
	}
aS:
	Fn10117(m)
	a = m.M
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ht
	Fn9116(m, b+1952, b+704)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
aT:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI < aO {
		aF = aO
		j = aI
		goto X
	}
	goto s
ag:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ho
	Fn9207(m, b+2016, b+736)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(dw) < 3 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(dx) <= 2 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+dy)+16))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = i
j:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(bU+-1) {
		goto aV
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		l = b + 2016
		D = e
		goto h
	}
	goto e
ah:
	if h&4398046511104 != 0 {
		aL = b + 1952
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
i:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bT
	goto j
aU:
	if i&4398046511104 != 0 {
		aM = b + 1776
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
aV:
	aN = b + 2016
	if bU == 0 {
		l = aN
		D = e
		goto h
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hq
	dz = Fn10003(m, b+720)
	a = m.M
	if dz == 0 {
		l = aN
		D = e
		goto h
	}
	goto e
aQ:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hH
	goto aR
}
