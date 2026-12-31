package p22

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p21"
	"math"
	"unsafe"
)

func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c7, b, c8, c9, da, db, dc, dd, de, au, av, aw, w, ax, ay, R int32
	var df, dg, az, aA, aB, aC, aD, k, aE, S, dh, di, dj, dk, dl, dm int32
	var dn, x, do, dp, aF, aG, aH, dq, aI, aJ, aK, dr, aL, ds, aM, E int32
	var dt, du, aN, aO, dv, dw, dx, dy, aP, aQ, aR, dz, aS, c, aT, aU int32
	var dA, dB, dC, dD, dE, dF, aV, aW, dG, T, dH, dI, U, aX, aY, dJ int32
	var dK, dL, dM, dN, dO, aZ, a0, dP, dQ, dR, a1, a2, a3, dS, a4, a5 int32
	var dT, a6, a7, dU, dV, dW, a8, dX, dY, y, o, dZ, h, a9, ba, d0 int32
	var F, z, p, d1, i, bb, bc, d2, G, A, q, d3, j, bd, be, d4 int32
	var B, bf, bg, V, W, d5, d6, d7, d8, d9, bh, bi, bj, X, H, ea int32
	var eb, ec, C, I, bk, ed, bl, ee, Y, bm, bn, ef, eg, bo, eh, ei int32
	var ej, ek, el, em, Z, bp, bq, en, eo, ep, eq, er, es int32
	var f, et, eu, ev, ew, ex, ey, br, bs, ez, eA, bt, bu, eB, eC, aa int64
	var bv, eD, eE, bw, J, bx, eF, eG, eH, eI, eJ, l, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, by, bz, e0, bA int64
	var e1, e2, e3, e4, e5, K, e6, e7, e8, e9, fa, fb, fc, fd, ab, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bB, bC, fG, fH, bD int64
	var fI, fJ, fK, bE, fL, fM, fN, fO, fP, bF, ac, fQ, fR, fS, bG, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bH, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, bI, bJ, bK, bL, bM, gf, gg, gh, gi, gj int64
	var gk, bN, gl, gm, ad, gn, gp, gq, bO, L, gr, gs, gt, gu, gv, bP int64
	var bQ, gw, gx, gy, gz, bR, bS, gA, gB, bT, bU, gC, gD, gE, gF, gG int64
	var gH, bV, gI, gJ, gK, bW, gL, gM, gN, gO, gP, gQ, gR, gS, ae, gT int64
	var bX, gU, gV, gW, gX, gY, gZ, bY, N, g0, g1, g2, g3, g4, bZ, af int64
	var g5, g6, b0, b1, g7, g8, g9, ha, hb, ag, hc, hd, b2, b3, he, hf int64
	var hg, hh, hi, ah, hj, hk, b4, b5, hl, hm, hn, ho, hp, hq, b6, hr int64
	var hs, b7, ht, hu, b8, b9, ca, cb, cc, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, cd, ce, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cf, cg int64
	var ch, ci, cj, O, ck, cl, cm, cn, hO, hP, hQ, hR, hS, hT, hU, co int64
	var P, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ai, ig, ih, ii, cp, Q, ij, ik, il, cq, cr int64
	var im, in, io, ip, cs, ct, iq, ir int64
	var r, cu, aj, cv, e, is, it, d, cw, ak, cx, iu, al, s, cy, am float64
	var cz, t, cA, an, cB, iv, iw, cC, cD, u, cE, ao, cF, ap, ix, cG float64
	var iy, aq, cH, iz, cI, cJ, cK, cL, iA, iB, cM, cN, cO, iC, iD, n float64
	var cP, ar, cQ, cR, cS, v, cT, as, cU, cV, D, cW, at, cX, cY, cZ float64
	var iE, c0, iF, c1, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR float64
	var iS, iT, c2, c3, iU, g, iV, iW, c4, c5, c6, iX float64
	_, _ = do, dH
	c7 = m.G0
	b = c7 - 4272
	m.G0 = b
	if 33030144 <= uint32(b+2208) {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c8-(b+2208)) < 131073 {
		goto v
	}
	Fn937(m, b+2208)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
v:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eu
	Fn2649(m, b+2176, b+1648, 90368, 1142000)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ey
	Fn2649(m, b+4256, b+1632, 90392, 1142072)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = br
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eA
	Fn2649(m, b+4256, b+1616, 90512, 1142144)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bt
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eC
	Fn2649(m, b+4256, b+1600, 87520, 1142216)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aa
	if aa == 1 {
		au = b + 2128
		goto O
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eE
	Fn1035(m, b+4256, b+1584)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	au = b + 4256
O:
	r = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
Q:
	e = base.F64_convert_i32_u(l1)
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = aw & -62914561
	if ax < 1 {
		goto w
	}
	ay = w + l1
	R = ax
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(R)
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+640)))
	is = *(*float64)(unsafe.Add(a, uint32(ay)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = is
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = J
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bx
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eG
	Fn1716(m, b+2112, b+1568, b+1552, b+1536)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if eH == 1 {
		az = b + 2112
		goto S
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eJ
	Fn1035(m, b+4256, b+1520)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	az = b + 4256
S:
	it = *(*float64)(unsafe.Add(a, uint32(az)))
	d = base.F64_sub(float64(31), it)
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
U:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = d
	aC = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if aC != 72 {
		goto V
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	k = base.I32_trunc_sat_f64_u(d)
W:
	if 2147483646 < uint32(k) {
		goto y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto y
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aE = base.I32_trunc_sat_f64_u(iu)
	S = w + aE
	dh = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dh) <= uint32(k) {
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(di) <= uint32(k) {
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	l = *(*int64)(unsafe.Add(a, uint32(w+dj+k<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = l
h:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bz
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e0
	if base.I32_wrap_i64(bz) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aE)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bA
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e1
	Fn1617(m, b+4256, b+1408, k)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e3
Y:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e5
i:
	x = int32(1) << (uint(aB) % 32)
	al = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	K = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	do = base.B2i32(K != 1)
	if K != 1 {
		goto z
	}
	if base.F64_ne(al, float64(-1)) != 0 {
		goto z
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if e6 == 1 {
		aF = b + 2192
		goto Z
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e8
	Fn1035(m, b+4256, b+1392)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aF = b + 4256
Z:
	s = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ab:
	if aH&x == 0 {
		goto ac
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if e9 == 1 {
		aI = b + 2160
		goto ad
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fb
	Fn1035(m, b+4256, b+1376)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aI = b + 4256
ad:
	t = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
af:
	if aK&x == 0 {
		goto b
	}
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_s(x)
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fd
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ab
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fg
	Fn233(m, b+4256, b+1360, b+1344)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fi
	aL = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if aL == 72 {
		goto ag
	}
	if aL != 0 {
		goto ah
	}
	Fn2538(m, 42, 67144)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		av = 0
		goto ai
	}
	cu = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cu)), r)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto aj
	}
	cv = aj
ak:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
ai:
	aw = av
	goto Q
aj:
	cv = base.F64_add(aj, cu)
	goto ak
A:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f2
	Fn2649(m, b+4256, b+1072, 90320, 1142648)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f3
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	aq = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(bH) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(iy) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = aq
	cH = float64(0)
	if base.F64_gt(aq, cH)|base.F64_lt(aq, cH) != 0 {
		goto al
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f5
	Fn2649(m, b+4256, b+1056, 90344, 1142720)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	iz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(base.B2i32(f6 != 1) | base.F64_ne(iz, float64(-1)))
al:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gc
	Fn444(m, b+2192, l1, b+1040, b+1024, b+1008)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ge
	Fn2649(m, b+4256, b+992, 90552, 1142792)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bI
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if bK != 1 {
		goto am
	}
	if base.F64_eq(cI, float64(0)) != 0 {
		goto f
	}
am:
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cK = *(*float64)(unsafe.Add(a, uint32(l3)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM != 1 {
		goto an
	}
	if bL != 1 {
		goto c
	}
	if base.F64_eq(cJ, cK) != 0 {
		goto j
	}
c:
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gk
	Fn2649(m, b+4256, b+944, 90320, 1142864)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bN
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gl
	if base.I32_wrap_i64(bN) != 7 {
		goto f
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.I32_trunc_sat_f64_u(iA) == 0 {
		goto ao
	}
f:
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	U = base.I32_trunc_sat_f64_u(iB)
	gm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2168)))
	aX = base.B2i32(gm != 7)
	if aX == 0 {
		goto ap
	}
	aY = base.B2i32(U != 0)
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u((aX | aY) & 1)
ar:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ad
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gn
	if 1 < uint64(ad+-1) {
		goto as
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto B
	}
k:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dL == 0 {
		goto at
	}
	bP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bP
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bQ
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gw
	Fn1565(m, b+4256, b+864, 90552, b+848, 1142936, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gz
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bR
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bS
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gA
	Fn1565(m, b+4256, b+832, 90568, b+816, 1143008, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
l:
	m.G0 = b + 4272
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 0
	goto A
au:
	Fn2538(m, 42, 67144)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	c = w + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	ap = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(l3))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	fQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	ix = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ix
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fQ
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG != 1 {
		goto av
	}
	if ac != 1 {
		goto d
	}
	if base.F64_ne(cG, ap) != 0 {
		goto d
	}
C:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fY
	goto A
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		aA = 0
		goto aw
	}
	cw = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cw)), d)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto ax
	}
	cx = ak
ay:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
aw:
	aB = aA
	goto U
ax:
	cx = base.F64_add(ak, cw)
	goto ay
g:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = by
	goto h
V:
	if aC&-129 != 67 {
		goto az
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eR
	Fn1120(m, b+4256, b+1472, b+1456)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eT
	goto i
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aA
	}
	aD = 0
aB:
	k = aD
	goto W
aA:
	aD = -1
	goto aB
y:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eN
	Fn1717(m, b+2128, b+1440, b+1424)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto i
X:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
az:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eX
	Fn1717(m, b+4256, b+1504, b+1488)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eZ
	goto i
b:
	aS = R & int32(int64(x)^int64(int32(-1)))
	if aS != 0 {
		R = aS
		goto R
	}
	goto w
z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = K
	if K != 1 {
		goto D
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fB != 1 {
		goto D
	}
	iw = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	aN = base.F64_le(al, iw)
	if aN != 0 {
		goto aC
	}
	cC = float64(0)
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cC
	if aN != 0 {
		goto E
	}
	goto b
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aG = 0
		goto aE
	}
	cy = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cy)), s)
	if base.F64_lt(am, float64(0)) != 0 {
		goto aF
	}
	cz = am
aG:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
aE:
	aH = aG
	goto ab
aF:
	cz = base.F64_add(am, cy)
	goto aG
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aJ = 0
		goto aH
	}
	cA = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cA)), t)
	if base.F64_lt(an, float64(0)) != 0 {
		goto aI
	}
	cB = an
aJ:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cB))
aH:
	aK = aJ
	goto af
aI:
	cB = base.F64_add(an, cA)
	goto aJ
ah:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fA
	Fn1160(m, b+2096, b+1264, b+1248, b+1232)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
ag:
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto F
	}
	E = base.I32_trunc_sat_f64_u(d)
aK:
	if 2147483646 < uint32(E) {
		goto G
	}
	if base.F64_ne(d, base.F64_convert_i32_u(E)) != 0 {
		goto G
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fk
	Fn2615(m, base.I32_trunc_sat_f64_u(iv), E, b+1280)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fm
aL:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fu
	goto b
F:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aM
	}
	aM = 0
aN:
	E = aM
	goto aK
aM:
	aM = -1
	goto aN
G:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fs
	Fn1160(m, b+2080, b+1328, b+1312, b+1296)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto aL
E:
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dw == 0 {
		goto au
	}
	bB = 4680957999756345344
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bC
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bC
	Fn1173(m, b+4256, b+1184, b+1168, 917785176)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bD
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fI
	if bD == 1 {
		aP = b + 2080
		goto aO
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fK
	Fn1035(m, b+1920, b+1152)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aP = b + 1920
aO:
	u = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
aQ:
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(int32(int64(aR) | int64(x)))
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bE
	Fn1565(m, b+4256, b+1136, 90536, b+1120, 1142288, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fP
	goto b
D:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fF
	aO = Fn2643(m, b+1216, b+1200)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	if aO < 1 {
		goto aR
	}
	cD = float64(0)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cD
	if 0 < aO {
		goto b
	}
	goto E
aC:
	cC = float64(1)
	goto aD
aR:
	cD = float64(1)
	goto aS
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aQ = 0
		goto aT
	}
	cE = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cE)), u)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto aU
	}
	cF = ao
aV:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
aT:
	aR = aQ
	goto aQ
aU:
	cF = base.F64_add(ao, cE)
	goto aV
av:
	aT = base.I32_wrap_i64(ac)
	aU = base.I32_wrap_i64(bG)
	if aU&-129 != 67 {
		goto aW
	}
	if aT&127 == 67 {
		goto aX
	}
aW:
	if aU != aT {
		goto d
	}
	if base.I32_trunc_sat_f64_u(cG) == base.I32_trunc_sat_f64_u(ap) {
		goto C
	}
	goto d
aX:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fW
	dA = Fn2631(m, b+1104, b+1088)
	a = m.M
	if dA == 0 {
		goto d
	}
	goto C
aY:
	Fn2538(m, 42, 67144)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	Z = base.I32_trunc_sat_f64_u(iW)
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2168)))
	bp = base.B2i32(ie != 7)
	if bp == 0 {
		goto aZ
	}
	bq = base.B2i32(Z != 0)
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u((bp | bq) & 1)
a1:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ai
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ig
	if 1 < uint64(ai+-1) {
		goto a2
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto n
	}
o:
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ep == 0 {
		goto aY
	}
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cq
	cr = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cr
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	in = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = im
	Fn1565(m, b+4256, b+672, 90568, b+656, 1261376, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ip
	cs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cs
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ct
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iq
	Fn1565(m, b+4256, b+640, 90552, b+624, 1261448, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto l
e:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if dW == 7 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4607182418800017408
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = e
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	iF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iF
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g2
	Fn1716(m, b+4256, b+528, b+512, b+496)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
a5:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g4
	Fn79(m, b+2064, b+480)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if bZ != 1 {
		goto a6
	}
	if base.F64_ne(c1, float64(2)) != 0 {
		goto p
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	V = 5072
	W = 5064
I:
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(c+V))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hq
	iS = *(*float64)(unsafe.Add(a, uint32(c+W)))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = iS
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b6
	iT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = iT
	if b6 != 6 {
		goto a7
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hs
	Fn1541(m, b+1792, b+288)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(b7+-1) {
		goto a8
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) == 1 {
		goto J
	}
K:
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bi = 72
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[9]))))
	X = bh * 12
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	ea = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	if uint32(ea) <= uint32(H) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10]))) = H + bj
	eb = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(eb+int32(uint32(H)>>4)))) = uint8(bi)
	C = H
ba:
	I = w + C
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hN
	bk = b + 176
	g = *(*float64)(unsafe.Add(a, uint32(bk)))
	cf = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	cg = cf + -1
	if 3 < uint64(cg) {
		goto q
	}
	switch base.I32_wrap_i64(cg) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bb
	}
	ch = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ch) {
		goto bc
	}
	ci = ch
bd:
	O = ci
L:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[3]))
	bo = eg + C
	*(*int32)(unsafe.Add(a, uint32(bo))) = 1
	if O == 0 {
		goto be
	}
	ck = O
bf:
	*(*int64)(unsafe.Add(a, uint32(bo+ef)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(C)
	cm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cm
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hQ
	Fn1172(m, b+4256, b+160, b+144, b+128)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hS
bg:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hU
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	iV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = co
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hZ
	Fn1723(m, b+4256, b+112, b+96, b+80, b+64)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = h1
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ej == 0 {
		goto bi
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h5
	Fn1565(m, b+4256, b+48, 90568, b+32, 1261232, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ib
	Fn1565(m, b+4256, b+16, 90552, b, 1261304, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = id
	goto l
at:
	Fn2538(m, 42, 67144)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if bK == 1 {
		n = cI
		goto bj
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gD
	Fn1035(m, b+4256, b+800)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	n = iD
bj:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bk
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bl:
	if a0&3 == 0 {
		goto r
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gH
	Fn78(m, b+4256, b+784, b+768)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(bV+-1) {
		goto bm
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto r
	}
	goto m
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	cL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	dH = base.B2i32(T != 1)
	if T != 1 {
		goto bn
	}
	if base.F64_eq(cL, float64(2)) != 0 {
		goto f
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = e
	if T != 1 {
		goto c
	}
	if base.F64_eq(cL, float64(9)) != 0 {
		goto f
	}
	goto c
an:
	aV = base.I32_wrap_i64(bL)
	aW = base.I32_wrap_i64(bM)
	if aW&-129 != 67 {
		goto bo
	}
	if aV&-129 == 67 {
		goto bp
	}
bo:
	if aW != aV {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cJ) == base.I32_trunc_sat_f64_u(cK) {
		goto j
	}
	goto c
bp:
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gi
	dG = Fn2631(m, b+976, b+960)
	a = m.M
	if dG == 0 {
		goto c
	}
	goto j
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	if U != 0 {
		goto bq
	}
	cM = float64(0)
br:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cM
	if U == 0 {
		goto ar
	}
	aY = 1
	goto aq
bq:
	cM = float64(1)
	goto br
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	iC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bO
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gt
	Fn1716(m, b+4256, b+912, b+896, b+880)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gv
	goto k
as:
	if ad == 0 {
		goto k
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gq
	dJ = Fn2524(m, b+928)
	a = m.M
	if dJ == 0 {
		goto k
	}
	goto B
bk:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aZ = 0
		goto bs
	}
	cP = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cP)), n)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto bt
	}
	cQ = ar
bu:
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cQ))
bs:
	a0 = aZ
	goto bl
bt:
	cQ = base.F64_add(ar, cP)
	goto bu
r:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gK
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bW
	if bW == 1 {
		a1 = b + 2176
		goto bv
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gM
	Fn1035(m, b+4256, b+608)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	a1 = b + 4256
bv:
	v = *(*float64)(unsafe.Add(a, uint32(a1)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bx:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gO
	Fn1035(m, b+1920, b+592)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	D = base.F64_neg(cV)
	if base.F64_lt(base.F64_abs(cV), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
bz:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(a5 & a3)
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gS
	Fn2649(m, b+4256, b+576, 90568, 1143080)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ae
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gT
	cY = *(*float64)(unsafe.Add(a, uint32(l3)))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bX != 1 {
		goto bA
	}
	if ae != 1 {
		goto e
	}
	if base.F64_ne(cY, cZ) != 0 {
		goto e
	}
M:
	gY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gZ
	goto l
bm:
	if bV == 0 {
		goto m
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gJ
	dQ = Fn2524(m, b+752)
	a = m.M
	if dQ == 0 {
		goto m
	}
	goto r
bw:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		a2 = 0
		goto bB
	}
	cT = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cT)), v)
	if base.F64_lt(as, float64(0)) != 0 {
		goto bC
	}
	cU = as
bD:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
bB:
	a3 = a2
	goto bx
bC:
	cU = base.F64_add(as, cT)
	goto bD
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		a4 = 0
		goto bE
	}
	cW = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), cW)), D)
	if base.F64_lt(at, float64(0)) != 0 {
		goto bF
	}
	cX = at
bG:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
bE:
	a5 = a4
	goto bz
bF:
	cX = base.F64_add(at, cW)
	goto bG
bA:
	a6 = base.I32_wrap_i64(ae)
	a7 = base.I32_wrap_i64(bX)
	if a7&-129 != 67 {
		goto bH
	}
	if a6&-129 == 67 {
		goto bI
	}
bH:
	if a7 != a6 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cY) == base.I32_trunc_sat_f64_u(cZ) {
		goto M
	}
	goto e
bI:
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gX
	dU = Fn2631(m, b+560, b+544)
	a = m.M
	if dU == 0 {
		goto e
	}
	goto M
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	a8 = base.I32_trunc_sat_f64_u(iE)
	if a8 != 0 {
		goto bJ
	}
	c0 = float64(0)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = c0
	if a8 == 0 {
		goto a5
	}
	goto a4
bJ:
	c0 = float64(1)
	goto bK
p:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = af
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g6
	b0 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	y = b + 464
	o = b + 448
	dZ = m.G0
	h = dZ - 32
	m.G0 = h
	b1 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if b1 != af {
		goto bL
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	iG = *(*float64)(unsafe.Add(a, uint32(y)))
	iH = *(*float64)(unsafe.Add(a, uint32(o)))
	F = base.B2i32(g7 == 1) & base.F64_eq(iG, iH)
s:
	m.G0 = h + 32
	if F != 0 {
		goto H
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ag
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hd
	b2 = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	z = b + 432
	p = b + 416
	d1 = m.G0
	i = d1 - 32
	m.G0 = i
	b3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if b3 != ag {
		goto bM
	}
	he = *(*int64)(unsafe.Add(a, uint32(p)+8))
	iK = *(*float64)(unsafe.Add(a, uint32(z)))
	iL = *(*float64)(unsafe.Add(a, uint32(p)))
	G = base.B2i32(he == 1) & base.F64_eq(iK, iL)
t:
	m.G0 = i + 32
	if G != 0 {
		goto bN
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ah
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hk
	b4 = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	A = b + 400
	q = b + 384
	d3 = m.G0
	j = d3 - 32
	m.G0 = j
	b5 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if b5 != ah {
		goto bO
	}
	hl = *(*int64)(unsafe.Add(a, uint32(q)+8))
	iO = *(*float64)(unsafe.Add(a, uint32(A)))
	iP = *(*float64)(unsafe.Add(a, uint32(q)))
	B = base.B2i32(hl == 1) & base.F64_eq(iO, iP)
u:
	m.G0 = j + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	if B != 0 {
		goto bP
	}
	bf = 4784
bQ:
	if B != 0 {
		goto bR
	}
	bg = 4776
bS:
	V = bf
	W = bg
	goto I
a6:
	if base.I32_wrap_i64(bZ) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(c1) == 2 {
		goto H
	}
	goto p
bL:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = base.I32_wrap_i64(b1)
	if ba&-129 != 67 {
		goto bT
	}
	if a9&-129 == 67 {
		g8 = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = g8
		g9 = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = g9
		ha = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ha
		hb = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = hb
		d0 = Fn2631(m, h+16, h)
		a = m.M
		F = d0
		goto s
	}
bT:
	if ba != a9 {
		F = 0
		goto s
	}
	iI = *(*float64)(unsafe.Add(a, uint32(y)))
	iJ = *(*float64)(unsafe.Add(a, uint32(o)))
	F = base.B2i32(base.I32_trunc_sat_f64_u(iI) == base.I32_trunc_sat_f64_u(iJ))
	goto s
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	V = 4784
	W = 4776
	goto I
bM:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bc = base.I32_wrap_i64(b3)
	if bc&-129 != 67 {
		goto bU
	}
	if bb&-129 == 67 {
		hf = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = hf
		hg = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = hg
		hh = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(i))) = hh
		hi = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = hi
		d2 = Fn2631(m, i+16, i)
		a = m.M
		G = d2
		goto t
	}
bU:
	if bc != bb {
		G = 0
		goto t
	}
	iM = *(*float64)(unsafe.Add(a, uint32(z)))
	iN = *(*float64)(unsafe.Add(a, uint32(p)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(iM) == base.I32_trunc_sat_f64_u(iN))
	goto t
bO:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	be = base.I32_wrap_i64(b5)
	if be&-129 != 67 {
		goto bV
	}
	if bd&-129 == 67 {
		hm = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = hm
		hn = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(j))) = ho
		hp = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = hp
		d4 = Fn2631(m, j+16, j)
		a = m.M
		B = d4
		goto u
	}
bV:
	if be != bd {
		B = 0
		goto u
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(A)))
	iR = *(*float64)(unsafe.Add(a, uint32(q)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(iQ) == base.I32_trunc_sat_f64_u(iR))
	goto u
bP:
	bf = 5088
	goto bQ
bR:
	bg = 5080
	goto bS
a7:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hD
	Fn2649(m, b+2032, b+368, 70448, 1475792)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cd
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hJ
	Fn1723(m, b+4256, b+352, b+336, b+320, b+304)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hL
	goto bh
J:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b8
	Fn2649(m, b+4256, b+256, 70448, 1261160)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = iU
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ca
	cb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hz
	Fn1723(m, b+4256, b+240, b+224, b+208, b+192)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hB
	goto bg
a8:
	if b7 == 0 {
		goto K
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hu
	d5 = Fn2524(m, b+272)
	a = m.M
	if d5 == 0 {
		goto K
	}
	goto J
a9:
	ec = Fn2540(m, bj, bi)
	a = m.M
	C = ec
	goto ba
q:
	O = cf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto L
bb:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto q
	}
bW:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	bn = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bX:
	O = base.I64_extend_i32_u(bn) | -2212217395085312
	goto L
bc:
	ci = 9221120237041090560
	goto bd
N:
	ed = 0
	bl = Fn2518(m, ed, 4)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = bl + ee
	cj = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(g, float64(0))
	if uint64(cj) < 4294967296 {
		goto bY
	}
	bm = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bm
	bn = bl
	goto bX
bY:
	bm = 1
	goto bZ
be:
	ck = -2243003720663040
	goto bf
bi:
	Fn2538(m, 42, 67144)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	if Z != 0 {
		goto b0
	}
	c4 = float64(0)
b1:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = c4
	if Z == 0 {
		goto a1
	}
	bq = 1
	goto a0
b0:
	c4 = float64(1)
	goto b1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	iX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iX
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = il
	Fn1716(m, b+4256, b+720, b+704, b+688)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto o
a2:
	if ai == 0 {
		goto o
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ii
	en = Fn2524(m, b+736)
	a = m.M
	if en == 0 {
		goto o
	}
	goto n
	goto n
}
func Fn134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, b, a4, a5, a6, a7, a8, a9, B, o, ba, bb, C, D, bc, E int32
	var F, G, bd, be, bf, H, I, J, bg, K, L, N, bh, bi, bj, O int32
	var P, Q, bk, R, S, T, bl, bm, U, V, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, W, X, Y, s, p, bK, bL, bM, n, q, Z, bN, aa, bO, t int32
	var ab, ac, bP, bQ, ad, bR, bS, bT int32
	var c, bU, bV, bW, bX, bY, bZ, b0, b1, ae, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, af, ag, ah int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, u, cJ, ai, cK, cL, cM, cN, cO int64
	var cP, aj, cQ, cR, cS, ak, al, cT, cU, am, an, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, ao, c3, c4, c5, c6, c7, c8, ap, c9, da, aq, db, dc int64
	var dd, ar, as, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, at int64
	var dq, au, dr, ds, dt, du, av, aw, dv, dw, dx, dy, dz, dA, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, r, aG, f, aH, aI, aJ, dB, aK, aL int64
	var d, dC, dD int64
	var dE, aM, dF, g, aN, v, aO, h, aP, w, aQ, aR, i, aS, x, aT float64
	var j, aU, y, aV, aW, k, aX, z, aY, l, aZ, A, a0, a1, a2, dG float64
	var dH, e float64
	a3 = m.G0
	b = a3 - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+1136)) < 131073 {
		goto e
	}
	Fn937(m, b+1136)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4607182418800017408
l:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	Fn2649(m, b+1088, b+800, 87720, 1403216)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if a8 == 0 {
		goto m
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b1
	Fn1565(m, b+1072, b+784, 87720, b+768, 1403288, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(l1)
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	o = B + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ae
	aM = *(*float64)(unsafe.Add(a, uint32(o)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aM
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	Fn2649(m, b+1008, b+752, 87840, 1403360)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b5
	if ae == 1 {
		g = aM
		goto o
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b7
	Fn1035(m, b+1008, b+736)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	g = dF
o:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
q:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if b8 == 1 {
		E = b + 1088
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ca
	Fn1035(m, b+992, b+720)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	E = b + 992
r:
	h = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
t:
	aR = base.F64_convert_i32_s(G | D)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2608)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(o)+2600)) = aR
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	Fn2649(m, b+1104, b+704, 87824, 1403432)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if cf == 1 {
		H = b + 1120
		goto u
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ch
	Fn1035(m, b+1008, b+688)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	H = b + 1008
u:
	i = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
w:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ci == 1 {
		K = b + 1104
		goto x
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	Fn1035(m, b+992, b+672)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	K = b + 992
x:
	j = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
z:
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	if N&J != 0 {
		goto f
	}
	if af != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto B
	}
A:
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ah
	Fn109(m, b+1008, l1, b+656, b+640, b+624, b+608)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cu
	Fn2649(m, b+1008, b+592, 87824, 1403504)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if cx == 1 {
		O = b + 1088
		goto C
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	Fn1035(m, b+1008, b+576)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	O = b + 1008
C:
	k = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cA == 1 {
		R = b + 1072
		goto F
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cC
	Fn1035(m, b+992, b+560)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	R = b + 992
F:
	l = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
H:
	if T&Q != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 3184
	return
a:
	return
b:
	W = 72
	X = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[9]))))
	s = X * 12
	p = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	if uint32(bK) <= uint32(p) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = p + Y
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(p)>>4)))) = uint8(W)
	n = p
J:
	q = B + n
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	az = 4639587225493831680
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	Z = b + 480
	e = *(*float64)(unsafe.Add(a, uint32(Z)))
	aB = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto c
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto K
	}
	aD = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aD) {
		goto L
	}
	aE = aD
M:
	r = aE
h:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = bQ + n
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	if r == 0 {
		goto N
	}
	aG = r
O:
	*(*int64)(unsafe.Add(a, uint32(ad+bP)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	aH = 4639587225493831680
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(n)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	dB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dB
	Fn831(m, b+1008, b+464, b+448, b+432, b+416)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aL
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	Fn1018(m, b+880, b+400, b+384, b+368, b+352)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dD
	Fn2536(m, b+336)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2538(m, 42, 67144)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2538(m, 42, 67144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2538(m, 42, 67144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2538(m, 42, 67144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2538(m, 42, 67144)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2538(m, 42, 67144)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto n
	}
	goto l
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		C = 0
		goto U
	}
	aN = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aN)), g)
	if base.F64_lt(v, float64(0)) != 0 {
		goto V
	}
	aO = v
W:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
U:
	D = C
	goto q
V:
	aO = base.F64_add(v, aN)
	goto W
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		F = 0
		goto X
	}
	aP = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aP)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto Y
	}
	aQ = w
Z:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
X:
	G = F
	goto t
Y:
	aQ = base.F64_add(w, aP)
	goto Z
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		I = 0
		goto aa
	}
	aS = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aS)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto ab
	}
	aT = x
ac:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
aa:
	J = I
	goto w
ab:
	aT = base.F64_add(x, aS)
	goto ac
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		L = 0
		goto ad
	}
	aU = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto ae
	}
	aV = y
af:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ad:
	N = L
	goto z
ae:
	aV = base.F64_add(y, aU)
	goto af
f:
	if af != 7 {
		goto ag
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto d
	}
ag:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	Fn2649(m, b+1120, b+544, 87640, 1403576)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	Fn2649(m, b+1008, b+528, 87640, 1403648)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cJ
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if ai != 1 {
		goto ah
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(a1, a2) != 0 {
		goto b
	}
d:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cP
	Fn2649(m, b+1008, b+320, 87640, 1403720)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aj
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cQ
	if base.I32_wrap_i64(aj) != 7 {
		goto ai
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(dG) == 0 {
		goto i
	}
ai:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cS
	Fn2649(m, b+1008, b+304, 87640, 1403792)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = al
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cU
	Fn2649(m, b+1008, b+288, 87704, 1403864)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = an
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn108(m, l4, l1, b+272, b+256)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs == 0 {
		goto T
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	Fn1565(m, b+1008, b+240, 87640, b+224, 1403936, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c2
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if ao == 0 {
		goto S
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	Fn1565(m, b+1008, b+208, 4488, b+192, 1404008, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c8
	ap = ao
aj:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = da
	Fn2649(m, b+1008, b+176, 87608, 1404080)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	db = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = db
	if base.I32_wrap_i64(aq) != 7 {
		goto ak
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(dH) == 0 {
		goto al
	}
ak:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	Fn2649(m, b+1008, b+160, 87608, 1404152)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2))) = as
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	Fn2649(m, b+1056, b+144, 87704, 1404224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	Fn108(m, b+1040, l1, b+128, b+112)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if bz == 0 {
		goto R
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	Fn1565(m, b+1024, b+96, 87608, b+80, 1404296, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = at
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dq
	au = at & 4294967295
	if au == 0 {
		goto Q
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	Fn1565(m, b+1008, b+64, 4488, b+48, 1404368, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = au
	goto aj
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		P = 0
		goto am
	}
	aX = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aX)), k)
	if base.F64_lt(z, float64(0)) != 0 {
		goto an
	}
	aY = z
ao:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
am:
	Q = P
	goto E
an:
	aY = base.F64_add(z, aX)
	goto ao
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		S = 0
		goto ap
	}
	aZ = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aZ)), l)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aq
	}
	a0 = A
ar:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
ap:
	T = S
	goto H
aq:
	a0 = base.F64_add(A, aZ)
	goto ar
ah:
	U = base.I32_wrap_i64(u)
	V = base.I32_wrap_i64(ai)
	if V&-129 != 67 {
		goto as
	}
	if U&-129 == 67 {
		goto at
	}
as:
	if V != U {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a1) == base.I32_trunc_sat_f64_u(a2) {
		goto d
	}
	goto b
at:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	bn = Fn2631(m, b+512, b+496)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto d
i:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dA
	Fn2649(m, b+1008, b, 87640, 1404512)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto g
al:
	if base.I32_wrap_i64(ap) == 0 {
		goto P
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	Fn1565(m, b+1008, b+32, 87608, b+16, 1404440, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dy
	goto i
I:
	bM = Fn2540(m, Y, W)
	a = m.M
	n = bM
	goto J
c:
	r = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
K:
	if base.F64_ge(e, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
au:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	ac = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
av:
	r = base.I64_extend_i32_u(ac) | -2212217395085312
	goto h
L:
	aE = 9221120237041090560
	goto M
j:
	bN = 0
	aa = Fn2518(m, bN, 4)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, _consts[3]))
	t = aa + bO
	aF = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(aF) < 4294967296 {
		goto aw
	}
	ab = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ab
	ac = aa
	goto av
aw:
	ab = 1
	goto ax
N:
	aG = -2243003720663040
	goto O
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d7, b, bE, bF, d8, d9, ea, au, av, aw, y, eb, z, ec, ed, e int32
	var bG, ax, ee, ef, eg, bH, eh, ei, ej, bI, ac, bJ, ek, el, ay, az int32
	var aA, em, c, ad, bK, en, ae, bL, eo, O, A, ep, h, bM, bN, eq int32
	var af, P, B, er, i, bO, bP, es, ag, Q, C, et, j, bQ, bR, eu int32
	var ah, R, D, ev, k, bS, bT, ew, ai, S, E, ex, l, bU, bV, ey int32
	var aj, ez, aB, aC, aD, eA, aE, aF, aG, eB, aH, aI, aJ, eC, aK, aL int32
	var aM, eD, aN, aO, aP, F, eE, eF, f, bW, aQ, eG, eH, eI, bX, eJ int32
	var eK, T, G, eL, n, bY, bZ, eM, ak, U, H, eN, o, b0, b1, eO int32
	var al, V, I, eP, p, b2, b3, eQ, am, W, J, eR, q, b4, b5, eS int32
	var an, X, K, eT, r, b6, b7, eU, ao, Y, L, eV, s, b8, b9, eW int32
	var ap, eX, eY, eZ, ca, cb, e0, e1, cc, aR, aS, Z, cd, e2, e3, ce int32
	var e4, cf, e5, cg, ch, ci, e6, e7, e8, e9, cj, fa, ck, fb, fc, aT int32
	var aU, aV, fd, fe, ff, aW, aX, aY, fg, fh, fi, aZ, a0, a1, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, cl, ft, a2, fu, fv, a3, fw, fx int32
	var fy, a4, a5, a6, fz, fA, aa, N, fB, t, cm, cn, fC, aq, fD, fE int32
	var fF, fG, co, fH, cp, fI, fJ, ab, fK, a7, a8, a9, fL, fM, fN, fO int32
	var fP, ba, bb, bc, bd, fQ, fR, fS, be, bf, bg, fT, bh, bi, bj, fU int32
	var bk, bl, bm, fV, fW, fX, fY, fZ, bn, bo, bp, f0, cq, cr, bq, cs int32
	var ct, f1, br, f2 int32
	var d, bs, cu, cv, f3, f4, f5, f6, f7, f8, cw, w, cx, cy, f9, ga int64
	var gb, gc, gd, ge, gf, bt, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, cz, gt, gu, gv, gw, cA, gx, gy, gz, gA, cB, gB, gC, gD int64
	var cC, gE, gF, gG, gH, gI, cD, gJ, gK, gL, cE, gM, gN, gO, gP, gQ int64
	var cF, gR, gS, gT, cG, gU, gV, gW, gX, gY, cH, gZ, g0, g1, cI, g2 int64
	var g3, g4, g5, g6, cJ, g7, g8, g9, cK, ha, hb, hc, hd, he, cL, cM int64
	var hf, hg, hh, hi, cN, cO, hj, hk, hl, hm, cP, cQ, hn, ho, hp, hq int64
	var cR, cS, hr, hs, ht, hu, cT, cU, hv, hw, hx, hy, hz, hA, cV, x int64
	var cW, cX, hB, hC, hD, hE, hF, hG, hH, cY, cZ, hI, hJ, c0, hK, hL int64
	var hM, hN, hO, c1, hP, hQ, hR, c2, hS, hT, hU, hV, hW, c3, hX, hY int64
	var hZ, c4, h0, h1, h2, h3, h4, c5, h5, h6, h7, c6, h8, h9, ia, ib int64
	var ic, c7, id, ie, ig, c8, ih, ii, ij, ik, il, c9, im, in, io, da int64
	var ip, iq, ir, is, it, iu, iv, db, dc, iw, ix, dd, de, ar, iy, iz int64
	var iA, iB, iC, iD, df, u, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int64
	var dg, dh, iO, iP, iQ, iR, iS, iT, bu, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, bv, i9, ja, jb, jc, jd, je, jf int64
	var jg, jh, as, di, ji, jj, jk, jl, bw, jm, jn, jo, jp, jq, jr, js int64
	var bx, jt, ju, jv, jw, jx, jy, jz, dj, dk, jA, jB, jC, jD, dl, dm int64
	var jE, jF, dn, do, jG, jH, jI, jJ, dp, dq, jK, jL, jM, jN, jO, jP int64
	var jQ, jR, jS, jT, jU, jV, jW, jX, at, dr, jY, jZ, ds, dt, j0, j1 int64
	var du, j2, j3, j4, j5, j6, j7, j8, dv, v, j9, ka, kb, kc, dw, kd int64
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, dx, dy, kr int64
	var ks, kt, ku, dz, dA, kv, kw, kx, ky, dB, dC, kz, kA, kB, kC, kD int64
	var kE, kF, kG, kH, kI, dD, dE, kJ, kK, kL, kM, dF, dG, kN, kO, kP int64
	var kQ, kR, kS, by, kT, kU, kV, kW, kX, kY, kZ, bz, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, k8, k9, la, lb, lc, ld int64
	var le, lf, lg, lh, dH, dI, bA, bB, li, bC, dJ, bD, dK, g, lj, lk float64
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA float64
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, dL, dM float64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l6, l7, l8, l9, ma float64
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, dN float64
	var mq, mr, dO, dP, ms, dQ, dR, dS, dT, dU, dV, dW, dX, mt, mu, mv float64
	var dY, dZ, mw, mx, my, mz, d0, d1, d2, mA, mB, mC, mD, mE, mF, d3 float64
	var d4, d5, d6, mG float64
	_, _, _, _, _, _, _ = eb, eZ, e1, e2, fd, fL, fN
	d7 = m.G0
	b = d7 - 4832
	m.G0 = b
	bE = -1
	bF = 0
as:
	if bE == 1 {
		ci = bF
		goto I
	}
	if 33030144 <= uint32(b+2720) {
		goto J
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d8-(b+2720)) < 131073 {
		goto J
	}
	Fn937(m, b+2720)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
J:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bs == d {
		goto at
	}
	if bs != 7 {
		goto K
	}
	le = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(le) != 0 {
		goto K
	}
at:
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ea == 0 {
		goto au
	}
	cu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cu
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f4
	au = b + 200
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av < 6 {
		goto L
	}
	if av&2147483519 == 67 {
		goto L
	}
	lf = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.B2i32(av != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lf) != 0) != 0 {
		aw = au
		goto av
	}
L:
	aw = b + 184
av:
	f5 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f6
a:
	m.G0 = b + 4832
	return
aw:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ld
	goto a
b:
	f0 = int32(m.ExcTag)
	lb = int64(m.ExcVals[0])
	m.ExcPending = 0
	if f0 == 0 {
		goto ax
	}
	m.ExcPending = 1
ay:
	return
M:
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fZ == 0 {
		goto aw
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k8
	bn = b + 232
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if bo < 6 {
		goto N
	}
	if bo&2147483519 == 67 {
		goto N
	}
	mG = *(*float64)(unsafe.Add(a, uint32(bn)))
	if base.B2i32(bo != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mG) != 0) != 0 {
		bp = bn
		goto az
	}
N:
	bp = b + 216
az:
	k9 = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = la
	goto a
c:
	kR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kS
	Fn2649(m, b+2672, b+296, 91000, 1444616)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = by
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kT
	if 1 < uint64(by+-1) {
		goto aA
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) != 1 {
		goto i
	}
O:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bz
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = k0
	if 1 < uint64(bz+-1) {
		goto aB
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) != 1 {
		goto j
	}
P:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = k4
	goto M
k:
	fU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fU == 0 {
		goto aC
	}
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dF
	dG = 4679558871210000384
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dG
	kN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kO
	bk = b + 1784
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if bl < 6 {
		goto Q
	}
	if bl&2147483519 == 67 {
		goto Q
	}
	mF = *(*float64)(unsafe.Add(a, uint32(bk)))
	if base.B2i32(bl != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mF) != 0) != 0 {
		bm = bk
		goto aD
	}
Q:
	bm = b + 1768
aD:
	kP = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kQ
	goto a
l:
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fT == 0 {
		goto aE
	}
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dD
	dE = 4679559970721628160
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dE
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kK
	bh = b + 1720
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if bi < 6 {
		goto R
	}
	if bi&2147483519 == 67 {
		goto R
	}
	mE = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.B2i32(bi != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mE) != 0) != 0 {
		bj = bh
		goto aF
	}
R:
	bj = b + 1704
aF:
	kL = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kM
	goto a
S:
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dB
	dC = 4682375820000362496
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dC
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dB
	Fn1202(m, b+2640, b+1048, b+1032)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fS == 0 {
		goto aG
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kE
	be = b + 1016
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if bf < 6 {
		goto T
	}
	if bf&2147483519 == 67 {
		goto T
	}
	mD = *(*float64)(unsafe.Add(a, uint32(be)))
	if base.B2i32(bf != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mD) != 0) != 0 {
		bg = be
		goto aH
	}
T:
	bg = b + 1000
aH:
	kF = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kG
	goto a
d:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ky
	goto S
U:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	if bd < 6 {
		goto d
	}
	mC = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.B2i32(bd == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mC) == 0) != 0 {
		goto d
	}
	if bd|128 == 195 {
		goto d
	}
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dz
	dA = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dA
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dz
	Fn1161(m, b+2656, b+1080, b+1064)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto b
	}
	goto S
m:
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fP == 0 {
		goto aI
	}
	dx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dx
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dy
	kr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ks
	ba = b + 168
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bb < 6 {
		goto V
	}
	if bb&2147483519 == 67 {
		goto V
	}
	mB = *(*float64)(unsafe.Add(a, uint32(ba)))
	if base.B2i32(bb != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mB) != 0) != 0 {
		bc = ba
		goto aJ
	}
V:
	bc = b + 152
aJ:
	kt = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ku
	goto a
aK:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = fO + -1
	goto m
aL:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kq
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = fM + -1
	goto a
aM:
	jW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jX
	Fn2649(m, b+2032, b+632, 91000, 1445336)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = at
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = at
	if 1 < uint64(at+-1) {
		goto aN
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) != 1 {
		goto n
	}
W:
	ds = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ds
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dt
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j1
	aa = b + 600
	N = b + 584
	fB = m.G0
	t = fB - 32
	m.G0 = t
	du = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if du != 1 {
		goto aO
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	mw = *(*float64)(unsafe.Add(a, uint32(aa)))
	mx = *(*float64)(unsafe.Add(a, uint32(N)))
	aq = base.B2i32(j2 == 1) & base.F64_eq(mw, mx)
o:
	m.G0 = t + 32
	if aq != 0 {
		goto aP
	}
	ab = b + 2688
p:
	kf = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kg
	fK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fK == 0 {
		goto aQ
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kk
	a7 = b + 472
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if a8 < 6 {
		goto X
	}
	if a8&2147483519 == 67 {
		goto X
	}
	mA = *(*float64)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(a8 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mA) != 0) != 0 {
		a9 = a7
		goto aR
	}
X:
	a9 = b + 456
aR:
	kl = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = km
	goto a
aS:
	jc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jd
	Fn2649(m, b+2704, b+952, 70960, 1445048)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto b
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jh
	Fn2649(m, b+2112, b+936, 91000, 1445120)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = as
	di = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = di
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l5))) = di
	if 1 < uint64(as+-1) {
		goto aT
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dT = float64(0)
	if base.F64_gt(dS, dT)|base.F64_lt(dS, dT) != 1 {
		goto q
	}
Y:
	fy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fy == 0 {
		goto aU
	}
	jO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jR
	a4 = b + 696
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 < 6 {
		goto Z
	}
	if a5&2147483519 == 67 {
		goto Z
	}
	mv = *(*float64)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(a5 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mv) != 0) != 0 {
		a6 = a4
		goto aV
	}
Z:
	a6 = b + 680
aV:
	jS = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jT
	goto a
aW:
	i5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i6
	Fn2649(m, b+2704, b+1128, 70800, 1444904)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i8
	Fn2649(m, b+2688, b+1112, 91000, 1444976)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bv
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i9
	if 1 < uint64(bv+-1) {
		goto aX
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) != 1 {
		goto r
	}
	goto U
aY:
	iS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iT
	Fn2649(m, b+2704, b+1224, 91000, 1444832)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bu
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iU
	if 1 < uint64(bu+-1) {
		goto aZ
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) != 1 {
		goto s
	}
aa:
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fi == 0 {
		goto a0
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i0
	aZ = b + 1192
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if a0 < 6 {
		goto ab
	}
	if a0&2147483519 == 67 {
		goto ab
	}
	ms = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if base.B2i32(a0 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ms) != 0) != 0 {
		a1 = aZ
		goto a1
	}
ab:
	a1 = b + 1176
a1:
	i1 = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
	goto a
a2:
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ff == 0 {
		goto a3
	}
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dg
	dh = 4682373620977106944
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dh
	iO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iP
	aW = b + 1288
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if aX < 6 {
		goto ac
	}
	if aX&2147483519 == 67 {
		goto ac
	}
	mr = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.B2i32(aX != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mr) != 0) != 0 {
		aY = aW
		goto a4
	}
ac:
	aY = b + 1272
a4:
	iQ = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iR
	goto a
I:
	if ci != 0 {
		goto aK
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ar
	iy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iD
	Fn1716(m, b+2688, b+136, b+120, b+104)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if e7 == 6 {
		goto a5
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[18]))
	cj = Fn2518(m, e8, 6)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, _consts[3]))
	ck = cj + fa
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ck))) = e9 + 144
	dN = base.F64_convert_i32_u(cj)
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = dN
	df = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = df
a5:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = u
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iH
	Fn310(m, b+2672, b+88, l2, b+72, b+56, b+40)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fc == 0 {
		goto aL
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iL
	aT = b + 24
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if aU < 6 {
		goto ad
	}
	if aU&2147483519 == 67 {
		goto ad
	}
	mq = *(*float64)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(aU != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mq) != 0) != 0 {
		aV = aT
		goto a6
	}
ad:
	aV = b + 8
a6:
	iM = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iN
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = fe + -1
	goto a
K:
	y = base.I32_wrap_i64(bs)
	eb = base.B2i32(y != 33)
	if y != 33 {
		goto a7
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f8
	z = b + 2512
	ec = 0
	ed = m.G0
	e = ed - 48
	m.G0 = e
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	lg = *(*float64)(unsafe.Add(a, uint32(b+1848)))
	ax = bG + base.I32_trunc_sat_f64_u(lg)
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ee == ec {
		goto a8
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if ef != 0 {
		goto a9
	}
a8:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cw
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cw
e:
	cy = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cy
	f9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f9
	bH = base.I32_wrap_i64(cy)
	if bH == 33 {
		goto ba
	}
	if bH != 6 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665131079630323712
ae:
	m.G0 = e + 48
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gd
	eh = Fn2630(m, b+1832, 7648, 8)
	a = m.M
	dI = base.F64_convert_i32_s(eh)
bc:
	if base.F64_eq(dI, float64(0)) != 0 {
		goto bd
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gf
	Fn2649(m, b+2496, b+344, 69360, 1444544)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	ej = *(*int32)(unsafe.Add(a, _consts[3]))
	bI = ej + l2
	bB = *(*float64)(unsafe.Add(a, uint32(bI)+120))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+128)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.I64_extend_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bB
	if bt != 1 {
		goto be
	}
	if ac != 1 {
		goto c
	}
	if base.F64_ne(bA, bB) != 0 {
		goto c
	}
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	goto M
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
a7:
	if y == 6 {
		goto bf
	}
	dH = float64(0)
bg:
	dI = dH
	goto bc
a9:
	eg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	w = *(*int64)(unsafe.Add(a, uint32(bG+eg)))
	if w == 0 {
		cx = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cx
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cx
		goto e
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
		goto e
	}
	if w&4398046511104 != 0 {
		Fn2519(m, e+32, w)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto e
bb:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665148671816368128
	goto ae
ba:
	ga = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gb
	Fn1317(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	lh = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lh))
	goto ae
bf:
	dH = float64(1)
	goto bg
bd:
	if y&-129 != 67 {
		goto bh
	}
	el = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if el == 0 {
		goto bi
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gn
	ay = b + 376
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < 6 {
		goto ag
	}
	if az&2147483519 == 67 {
		goto ag
	}
	li = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(az != 7)|base.B2i32(base.I32_trunc_sat_f64_u(li) != 0) != 0 {
		aA = ay
		goto bj
	}
ag:
	aA = b + 360
bj:
	gp = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gq
	goto a
be:
	bJ = base.I32_wrap_i64(bt)
	if bJ&-129 != 67 {
		goto bk
	}
	if ac&127 == 67 {
		goto bl
	}
bk:
	if bJ != ac {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bA) == base.I32_trunc_sat_f64_u(bB) {
		goto af
	}
	goto c
bl:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gj
	ek = Fn2631(m, b+328, b+312)
	a = m.M
	if ek == 0 {
		goto c
	}
	goto af
bh:
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	c = em + l2
	bC = *(*float64)(unsafe.Add(a, uint32(c)+136))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.I64_extend_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bC
	dJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cz != 1 {
		goto bm
	}
	if ad != 1 {
		goto f
	}
	if base.F64_eq(dJ, bC) != 0 {
		goto k
	}
f:
	bD = *(*float64)(unsafe.Add(a, uint32(c)+152))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.I64_extend_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bD
	dK = *(*float64)(unsafe.Add(a, uint32(l5)))
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cA != 1 {
		goto bn
	}
	if ae != 1 {
		goto g
	}
	if base.F64_eq(dK, bD) != 0 {
		goto l
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	g = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cB
	lj = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = lj
	gB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cB
	O = b + 1688
	A = b + 1672
	ep = m.G0
	h = ep - 32
	m.G0 = h
	cC = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if cC != 1 {
		goto bo
	}
	gE = *(*int64)(unsafe.Add(a, uint32(A)+8))
	lk = *(*float64)(unsafe.Add(a, uint32(O)))
	ll = *(*float64)(unsafe.Add(a, uint32(A)))
	af = base.B2i32(gE == 1) & base.F64_eq(lk, ll)
t:
	m.G0 = h + 32
	if af != 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = g
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cD
	lo = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = lo
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cD
	P = b + 1624
	B = b + 1608
	er = m.G0
	i = er - 32
	m.G0 = i
	cE = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if cE != 1 {
		goto bq
	}
	gM = *(*int64)(unsafe.Add(a, uint32(B)+8))
	lp = *(*float64)(unsafe.Add(a, uint32(P)))
	lq = *(*float64)(unsafe.Add(a, uint32(B)))
	ag = base.B2i32(gM == 1) & base.F64_eq(lp, lq)
u:
	m.G0 = i + 32
	if ag != 0 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cF
	lt = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = lt
	gR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cF
	Q = b + 1560
	C = b + 1544
	et = m.G0
	j = et - 32
	m.G0 = j
	cG = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if cG != 1 {
		goto bs
	}
	gU = *(*int64)(unsafe.Add(a, uint32(C)+8))
	lu = *(*float64)(unsafe.Add(a, uint32(Q)))
	lv = *(*float64)(unsafe.Add(a, uint32(C)))
	ah = base.B2i32(gU == 1) & base.F64_eq(lu, lv)
v:
	m.G0 = j + 32
	if ah != 0 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cH
	ly = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ly
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cH
	R = b + 1496
	D = b + 1480
	ev = m.G0
	k = ev - 32
	m.G0 = k
	cI = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if cI != 1 {
		goto bu
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	lz = *(*float64)(unsafe.Add(a, uint32(R)))
	lA = *(*float64)(unsafe.Add(a, uint32(D)))
	ai = base.B2i32(g2 == 1) & base.F64_eq(lz, lA)
w:
	m.G0 = k + 32
	if ai != 0 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cJ
	lD = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lD
	g7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cJ
	S = b + 1432
	E = b + 1416
	ex = m.G0
	l = ex - 32
	m.G0 = l
	cK = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if cK != 1 {
		goto bw
	}
	ha = *(*int64)(unsafe.Add(a, uint32(E)+8))
	lE = *(*float64)(unsafe.Add(a, uint32(S)))
	lF = *(*float64)(unsafe.Add(a, uint32(E)))
	aj = base.B2i32(ha == 1) & base.F64_eq(lE, lF)
x:
	m.G0 = l + 32
	if aj == 0 {
		goto bx
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ez == 0 {
		goto by
	}
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cL
	cM = 4679564918523953152
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cM
	hf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hg
	aB = b + 1400
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC < 6 {
		goto ah
	}
	if aC&2147483519 == 67 {
		goto ah
	}
	lI = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(aC != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lI) != 0) != 0 {
		aD = aB
		goto bz
	}
ah:
	aD = b + 1384
bz:
	hh = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hi
	goto a
bi:
	gr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gs
	goto a
bm:
	bK = base.I32_wrap_i64(cz)
	if bK&-129 != 67 {
		goto bA
	}
	if ad&127 == 67 {
		goto bB
	}
bA:
	if bK != ad {
		goto f
	}
	if base.I32_trunc_sat_f64_u(dJ) != base.I32_trunc_sat_f64_u(bC) {
		goto f
	}
	goto k
bB:
	gt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gw
	en = Fn2631(m, b+1816, b+1800)
	a = m.M
	if en != 0 {
		goto k
	}
	goto f
bn:
	bL = base.I32_wrap_i64(cA)
	if bL&-129 != 67 {
		goto bC
	}
	if ae&127 == 67 {
		goto bD
	}
bC:
	if bL != ae {
		goto g
	}
	if base.I32_trunc_sat_f64_u(dK) != base.I32_trunc_sat_f64_u(bD) {
		goto g
	}
	goto l
bD:
	gx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gA
	eo = Fn2631(m, b+1752, b+1736)
	a = m.M
	if eo != 0 {
		goto l
	}
	goto g
bo:
	bM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bN = base.I32_wrap_i64(cC)
	if bN&-129 != 67 {
		goto bE
	}
	if bM&-129 == 67 {
		gF = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = gF
		gG = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = gG
		gH = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(h))) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = gI
		eq = Fn2631(m, h+16, h)
		a = m.M
		af = eq
		goto t
	}
bE:
	if bN != bM {
		af = 0
		goto t
	}
	lm = *(*float64)(unsafe.Add(a, uint32(O)))
	ln = *(*float64)(unsafe.Add(a, uint32(A)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(lm) == base.I32_trunc_sat_f64_u(ln))
	goto t
bx:
	if y != 33 {
		goto bF
	}
	hz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hA
	F = b + 2288
	eE = 0
	eF = m.G0
	f = eF - 48
	m.G0 = f
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	lN = *(*float64)(unsafe.Add(a, uint32(b+1368)))
	aQ = bW + base.I32_trunc_sat_f64_u(lN)
	eG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eG == eE {
		goto bG
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if eH != 0 {
		goto bH
	}
bG:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cV
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cV
h:
	cX = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cX
	hB = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hB
	bX = base.I32_wrap_i64(cX)
	if bX == 33 {
		goto bI
	}
	if bX != 6 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665131079630323712
ai:
	m.G0 = f + 48
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hF
	eJ = Fn2630(m, b+1352, 7664, 6)
	a = m.M
	dM = base.F64_convert_i32_s(eJ)
bK:
	if base.F64_eq(dM, float64(0)) != 0 {
		goto m
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hH
	Fn2649(m, b+2272, b+1336, 69360, 1444760)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cY
	lP = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = lP
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cZ
	lQ = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cY
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cZ
	T = b + 1320
	G = b + 1304
	eL = m.G0
	n = eL - 32
	m.G0 = n
	c0 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if c0 != 1 {
		goto bL
	}
	hK = *(*int64)(unsafe.Add(a, uint32(G)+8))
	lR = *(*float64)(unsafe.Add(a, uint32(T)))
	lS = *(*float64)(unsafe.Add(a, uint32(G)))
	ak = base.B2i32(hK == 1) & base.F64_eq(lR, lS)
y:
	m.G0 = n + 32
	if ak != 0 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = g
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c1
	lV = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = lV
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c1
	U = b + 1256
	H = b + 1240
	eN = m.G0
	o = eN - 32
	m.G0 = o
	c2 = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if c2 != 1 {
		goto bM
	}
	hS = *(*int64)(unsafe.Add(a, uint32(H)+8))
	lW = *(*float64)(unsafe.Add(a, uint32(U)))
	lX = *(*float64)(unsafe.Add(a, uint32(H)))
	al = base.B2i32(hS == 1) & base.F64_eq(lW, lX)
z:
	m.G0 = o + 32
	if al != 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c3
	l6 = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = l6
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c3
	V = b + 1160
	I = b + 1144
	eP = m.G0
	p = eP - 32
	m.G0 = p
	c4 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if c4 != 1 {
		goto bN
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	l7 = *(*float64)(unsafe.Add(a, uint32(V)))
	l8 = *(*float64)(unsafe.Add(a, uint32(I)))
	am = base.B2i32(h0 == 1) & base.F64_eq(l7, l8)
A:
	m.G0 = p + 32
	if am != 0 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c5
	mb = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = mb
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c5
	W = b + 984
	J = b + 968
	eR = m.G0
	q = eR - 32
	m.G0 = q
	c6 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if c6 != 1 {
		goto bO
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	mc = *(*float64)(unsafe.Add(a, uint32(W)))
	md = *(*float64)(unsafe.Add(a, uint32(J)))
	an = base.B2i32(h8 == 1) & base.F64_eq(mc, md)
B:
	m.G0 = q + 32
	if an != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c7
	mg = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = mg
	id = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c7
	X = b + 664
	K = b + 648
	eT = m.G0
	r = eT - 32
	m.G0 = r
	c8 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if c8 != 1 {
		goto bP
	}
	ih = *(*int64)(unsafe.Add(a, uint32(K)+8))
	mh = *(*float64)(unsafe.Add(a, uint32(X)))
	mi = *(*float64)(unsafe.Add(a, uint32(K)))
	ao = base.B2i32(ih == 1) & base.F64_eq(mh, mi)
C:
	m.G0 = r + 32
	if ao != 0 {
		goto aM
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c9
	ml = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = ml
	im = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c9
	Y = b + 440
	L = b + 424
	eV = m.G0
	s = eV - 32
	m.G0 = s
	da = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if da != 1 {
		goto bQ
	}
	ip = *(*int64)(unsafe.Add(a, uint32(L)+8))
	mm = *(*float64)(unsafe.Add(a, uint32(Y)))
	mn = *(*float64)(unsafe.Add(a, uint32(L)))
	ap = base.B2i32(ip == 1) & base.F64_eq(mm, mn)
D:
	m.G0 = s + 32
	if ap == 0 {
		goto m
	}
	iu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iv
	Fn2649(m, b+1968, b+408, 69392, 1445480)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto b
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = db
	iw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ix
	Fn2649(m, b+1952, b+392, 69376, 1445552)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto b
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = de
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(l5))) = de
	eZ = 0
	ca = *(*int32)(unsafe.Add(a, _consts[17]))
	cb = ca + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = cb
	e0 = *(*int32)(unsafe.Add(a, _consts[27]))
	if ca < e0 {
		cf = cb
		goto aj
	}
	e1 = 0
	cc = *(*int32)(unsafe.Add(a, _consts[17]))
	aR = *(*int32)(unsafe.Add(a, _consts[27]))
	if cc <= aR {
		cd = aR
		goto bR
	}
	aS = aR
bS:
	if aS != 0 {
		goto bT
	}
	Z = 8
bU:
	if Z < cc {
		aS = Z
		goto bS
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = Z
	cd = Z
bR:
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[28]))
	ce = Fn933(m, e3, cd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = ce
	if ce != 0 {
		goto bV
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679564918523953152
	goto a
bv:
	eD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eD == 0 {
		goto bW
	}
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cT
	cU = 4679555572675117056
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cU
	hv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hw
	aN = b + 1464
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aO < 6 {
		goto ak
	}
	if aO&2147483519 == 67 {
		goto ak
	}
	lM = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(aO != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lM) != 0) != 0 {
		aP = aN
		goto bX
	}
ak:
	aP = b + 1448
bX:
	hx = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hy
	goto a
bt:
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eC == 0 {
		goto bY
	}
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cR
	cS = 4680976141698203648
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cS
	hr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hs
	aK = b + 1528
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if aL < 6 {
		goto al
	}
	if aL&2147483519 == 67 {
		goto al
	}
	lL = *(*float64)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(aL != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lL) != 0) != 0 {
		aM = aK
		goto bZ
	}
al:
	aM = b + 1512
bZ:
	ht = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hu
	goto a
br:
	eB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eB == 0 {
		goto b0
	}
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cP
	cQ = 4679563819012325376
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cQ
	hn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ho
	aH = b + 1592
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI < 6 {
		goto am
	}
	if aI&2147483519 == 67 {
		goto am
	}
	lK = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(aI != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lK) != 0) != 0 {
		aJ = aH
		goto b1
	}
am:
	aJ = b + 1576
b1:
	hp = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hq
	goto a
bp:
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eA == 0 {
		goto b2
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cN
	cO = 4679562719500697600
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cO
	hj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hk
	aE = b + 1656
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF < 6 {
		goto an
	}
	if aF&2147483519 == 67 {
		goto an
	}
	lJ = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.B2i32(aF != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lJ) != 0) != 0 {
		aG = aE
		goto b3
	}
an:
	aG = b + 1640
b3:
	hl = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hm
	goto a
bq:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bP = base.I32_wrap_i64(cE)
	if bP&-129 != 67 {
		goto b4
	}
	if bO&-129 == 67 {
		gN = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = gN
		gO = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = gO
		gP = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(i))) = gP
		gQ = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = gQ
		es = Fn2631(m, i+16, i)
		a = m.M
		ag = es
		goto u
	}
b4:
	if bP != bO {
		ag = 0
		goto u
	}
	lr = *(*float64)(unsafe.Add(a, uint32(P)))
	ls = *(*float64)(unsafe.Add(a, uint32(B)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(lr) == base.I32_trunc_sat_f64_u(ls))
	goto u
bs:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bR = base.I32_wrap_i64(cG)
	if bR&-129 != 67 {
		goto b5
	}
	if bQ&-129 == 67 {
		gV = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = gV
		gW = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = gW
		gX = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(j))) = gX
		gY = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = gY
		eu = Fn2631(m, j+16, j)
		a = m.M
		ah = eu
		goto v
	}
b5:
	if bR != bQ {
		ah = 0
		goto v
	}
	lw = *(*float64)(unsafe.Add(a, uint32(Q)))
	lx = *(*float64)(unsafe.Add(a, uint32(C)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(lw) == base.I32_trunc_sat_f64_u(lx))
	goto v
bu:
	bS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bT = base.I32_wrap_i64(cI)
	if bT&-129 != 67 {
		goto b6
	}
	if bS&-129 == 67 {
		g3 = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = g3
		g4 = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = g4
		g5 = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(k))) = g5
		g6 = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = g6
		ew = Fn2631(m, k+16, k)
		a = m.M
		ai = ew
		goto w
	}
b6:
	if bT != bS {
		ai = 0
		goto w
	}
	lB = *(*float64)(unsafe.Add(a, uint32(R)))
	lC = *(*float64)(unsafe.Add(a, uint32(D)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(lB) == base.I32_trunc_sat_f64_u(lC))
	goto w
bw:
	bU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bV = base.I32_wrap_i64(cK)
	if bV&-129 != 67 {
		goto b7
	}
	if bU&-129 == 67 {
		hb = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = hb
		hc = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(l))) = hd
		he = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = he
		ey = Fn2631(m, l+16, l)
		a = m.M
		aj = ey
		goto x
	}
b7:
	if bV != bU {
		aj = 0
		goto x
	}
	lG = *(*float64)(unsafe.Add(a, uint32(S)))
	lH = *(*float64)(unsafe.Add(a, uint32(E)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(lG) == base.I32_trunc_sat_f64_u(lH))
	goto x
b2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679562719500697600
	goto a
b0:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679563819012325376
	goto a
bY:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680976141698203648
	goto a
bW:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679555572675117056
	goto a
bF:
	if 2 < uint32(y&-5) {
		goto b8
	}
	dL = float64(0)
b9:
	dM = dL
	goto bK
bH:
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	x = *(*int64)(unsafe.Add(a, uint32(bW+eI)))
	if x == 0 {
		cW = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cW
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cW
		goto h
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
		goto h
	}
	if x&4398046511104 != 0 {
		Fn2519(m, f+32, x)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto h
bJ:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665148671816368128
	goto ai
bI:
	hC = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hD
	Fn1317(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	lO = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(lO))
	goto ai
b8:
	dL = float64(1)
	goto b9
bL:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = base.I32_wrap_i64(c0)
	if bZ&-129 != 67 {
		goto ca
	}
	if bY&-129 == 67 {
		hL = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = hL
		hM = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = hM
		hN = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(n))) = hN
		hO = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = hO
		eM = Fn2631(m, n+16, n)
		a = m.M
		ak = eM
		goto y
	}
ca:
	if bZ != bY {
		ak = 0
		goto y
	}
	lT = *(*float64)(unsafe.Add(a, uint32(T)))
	lU = *(*float64)(unsafe.Add(a, uint32(G)))
	ak = base.B2i32(base.I32_trunc_sat_f64_u(lT) == base.I32_trunc_sat_f64_u(lU))
	goto y
bM:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b1 = base.I32_wrap_i64(c2)
	if b1&-129 != 67 {
		goto cb
	}
	if b0&-129 == 67 {
		hT = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = hT
		hU = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = hU
		hV = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(o))) = hV
		hW = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = hW
		eO = Fn2631(m, o+16, o)
		a = m.M
		al = eO
		goto z
	}
cb:
	if b1 != b0 {
		al = 0
		goto z
	}
	lY = *(*float64)(unsafe.Add(a, uint32(U)))
	lZ = *(*float64)(unsafe.Add(a, uint32(H)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(lY) == base.I32_trunc_sat_f64_u(lZ))
	goto z
bN:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b3 = base.I32_wrap_i64(c4)
	if b3&-129 != 67 {
		goto cc
	}
	if b2&-129 == 67 {
		h1 = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = h1
		h2 = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = h2
		h3 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(p))) = h3
		h4 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = h4
		eQ = Fn2631(m, p+16, p)
		a = m.M
		am = eQ
		goto A
	}
cc:
	if b3 != b2 {
		am = 0
		goto A
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(V)))
	ma = *(*float64)(unsafe.Add(a, uint32(I)))
	am = base.B2i32(base.I32_trunc_sat_f64_u(l9) == base.I32_trunc_sat_f64_u(ma))
	goto A
bO:
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b5 = base.I32_wrap_i64(c6)
	if b5&-129 != 67 {
		goto cd
	}
	if b4&-129 == 67 {
		h9 = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = h9
		ia = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = ia
		ib = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = ib
		ic = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = ic
		eS = Fn2631(m, q+16, q)
		a = m.M
		an = eS
		goto B
	}
cd:
	if b5 != b4 {
		an = 0
		goto B
	}
	me = *(*float64)(unsafe.Add(a, uint32(W)))
	mf = *(*float64)(unsafe.Add(a, uint32(J)))
	an = base.B2i32(base.I32_trunc_sat_f64_u(me) == base.I32_trunc_sat_f64_u(mf))
	goto B
bP:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	b7 = base.I32_wrap_i64(c8)
	if b7&-129 != 67 {
		goto ce
	}
	if b6&-129 == 67 {
		ii = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = ij
		ik = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(r))) = ik
		il = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = il
		eU = Fn2631(m, r+16, r)
		a = m.M
		ao = eU
		goto C
	}
ce:
	if b7 != b6 {
		ao = 0
		goto C
	}
	mj = *(*float64)(unsafe.Add(a, uint32(X)))
	mk = *(*float64)(unsafe.Add(a, uint32(K)))
	ao = base.B2i32(base.I32_trunc_sat_f64_u(mj) == base.I32_trunc_sat_f64_u(mk))
	goto C
bQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b9 = base.I32_wrap_i64(da)
	if b9&-129 != 67 {
		goto cf
	}
	if b8&-129 == 67 {
		iq = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = iq
		ir = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = ir
		is = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(s))) = is
		it = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = it
		eW = Fn2631(m, s+16, s)
		a = m.M
		ap = eW
		goto D
	}
cf:
	if b9 != b8 {
		ap = 0
		goto D
	}
	mo = *(*float64)(unsafe.Add(a, uint32(Y)))
	mp = *(*float64)(unsafe.Add(a, uint32(L)))
	ap = base.B2i32(base.I32_trunc_sat_f64_u(mo) == base.I32_trunc_sat_f64_u(mp))
	goto D
aj:
	e5 = *(*int32)(unsafe.Add(a, _consts[28]))
	cg = e5 + cf*164 + -164
	ch = b + 1868
	if ch == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = 0
	goto I
bV:
	e4 = *(*int32)(unsafe.Add(a, _consts[17]))
	cf = e4
	goto aj
bT:
	Z = aS << 1
	goto bU
cg:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682373620977106944
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4682374720488734720
	goto aa
aZ:
	if bu == 0 {
		goto s
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iW
	fh = Fn2524(m, b+1208)
	a = m.M
	if fh != 0 {
		goto aa
	}
	goto s
a0:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i4
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 4682374720488734720
	goto d
aX:
	if bv == 0 {
		goto r
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jb
	fl = Fn2524(m, b+1096)
	a = m.M
	if fl != 0 {
		goto U
	}
	goto r
q:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jl
	Fn2649(m, b+2688, b+904, 91000, 1445192)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bw
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jm
	if 1 < uint64(bw+-1) {
		goto ch
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) != 1 {
		goto E
	}
ao:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bx
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jt
	if 1 < uint64(bx+-1) {
		goto ci
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) != 1 {
		goto F
	}
ap:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l5))) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jz
	cl = 0
	ft = Fn2630(m, b+840, cl, cl)
	a = m.M
	if ft != 0 {
		goto cj
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if a2 < 6 {
		goto G
	}
	mt = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(a2 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mt) == 0) != 0 {
		goto G
	}
	if a2|128 == 195 {
		goto G
	}
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dj
	dk = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dk
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dj
	Fn1161(m, b+2608, b+824, b+808)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto b
	}
ck:
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dl
	dm = 4682376919511990272
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dm
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jF
	Fn1202(m, b+2576, b+792, b+776)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if a3 < 6 {
		goto H
	}
	mu = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.B2i32(a3 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mu) == 0) != 0 {
		goto H
	}
	if a3|128 == 195 {
		goto H
	}
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dn
	do = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = do
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dn
	Fn1161(m, b+2560, b+760, b+744)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto b
	}
cl:
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dp
	dq = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dq
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dp
	Fn1202(m, b+2640, b+728, b+712)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
cm:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l5))) = jN
	goto Y
aT:
	if as == 0 {
		goto q
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jj
	fo = Fn2524(m, b+920)
	a = m.M
	if fo != 0 {
		goto Y
	}
	goto q
E:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jq
	Fn2649(m, b+2656, b+872, 320, 1445264)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = js
	goto ao
ch:
	if bw == 0 {
		goto E
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jo
	fq = Fn2524(m, b+888)
	a = m.M
	if fq != 0 {
		goto ao
	}
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto ap
ci:
	if bx == 0 {
		goto F
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jv
	fs = Fn2524(m, b+856)
	a = m.M
	if fs != 0 {
		goto ap
	}
	goto F
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4682378019023618048
	goto cm
G:
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jD
	goto ck
H:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jJ
	goto cl
aU:
	jU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jV
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	goto W
aN:
	if at == 0 {
		goto n
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jZ
	fA = Fn2524(m, b+616)
	a = m.M
	if fA != 0 {
		goto W
	}
	goto n
aO:
	cm = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cn = base.I32_wrap_i64(du)
	if cn&-129 != 67 {
		goto cn
	}
	if cm&-129 == 67 {
		j3 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = j3
		j4 = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = j4
		j5 = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(t))) = j5
		j6 = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = j6
		fC = Fn2631(m, t+16, t)
		a = m.M
		aq = fC
		goto o
	}
cn:
	if cn != cm {
		aq = 0
		goto o
	}
	my = *(*float64)(unsafe.Add(a, uint32(aa)))
	mz = *(*float64)(unsafe.Add(a, uint32(N)))
	aq = base.B2i32(base.I32_trunc_sat_f64_u(my) == base.I32_trunc_sat_f64_u(mz))
	goto o
aP:
	j7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j8
	Fn2649(m, b+2656, b+568, 69568, 1445408)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if fE == 6 {
		goto co
	}
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[18]))
	co = Fn2518(m, fF, 6)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, _consts[3]))
	cp = co + fH
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(cp))) = fG + 144
	d0 = base.F64_convert_i32_u(co)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d0
	dv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dv
co:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = v
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kc
	Fn310(m, b+2640, b+552, l2, b+536, b+520, b+504)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(dw+-1) {
		goto cp
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) == 1 {
		ab = b + 2640
		goto p
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4682379118535245824
	ab = b + 2640
	goto p
cp:
	if dw == 0 {
		goto aq
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ke
	fJ = Fn2524(m, b+488)
	a = m.M
	if fJ == 0 {
		goto aq
	}
	ab = b + 2640
	goto p
aQ:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	goto a
aI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aG:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kI
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679559970721628160
	goto a
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679558871210000384
	goto a
i:
	kW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kX
	Fn2649(m, b+2640, b+264, 320, 1444688)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto b
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kZ
	goto O
aA:
	if by == 0 {
		goto i
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kV
	fW = Fn2524(m, b+280)
	a = m.M
	if fW != 0 {
		goto O
	}
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto P
aB:
	if bz == 0 {
		goto j
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k2
	fY = Fn2524(m, b+248)
	a = m.M
	if fY != 0 {
		goto P
	}
	goto j
ax:
	cq = int32(lb)
	m.G0 = b
	cr = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = b + 1868
	ct = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if ct == 0 {
		goto ar
	}
	if cs == 0 {
		goto ar
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if f1 == cs {
		goto cq
	}
	br = 0
cr:
	if br != 0 {
		goto cs
	}
	Fn21(m, bq, cr)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	bE = br
	bF = cr
	goto as
ar:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	br = ct
	goto cr
}
func Fn591(m *base.Module, l0 int32) {
	a := m.M
	var kJ, b, kK, kL, kM, e, cE, cF, bp, W, kN, kO, kP, kQ, c, kR int32
	var X, cG, cH, kS, cI, kT, cJ, bq, kU, kV, cK, kW, d, kX, kY, cL int32
	var kZ, cM, cN, k0, k1, k2, k3, cO, k4, cP, cQ, k5, k6, k7, k8, cR int32
	var k9, cS, cT, la, lb, lc, ld, cU, le, cV, cW, lf, lg, lh, li, cX int32
	var lj, cY, cZ, lk, ll, lm, ln, lo, lp, c0, lq, c1, c2, lr, ls, lt int32
	var f, c3, lu, c4, lv, lw, c5, lx, c6, c7, ly, lz, c8, c9, lA, da int32
	var db, lB, dc, dd, br, Y, lC, lD, lE, lF, Z, lG, lH, aa, de, df int32
	var dg, ab, lI, lJ, dh, lK, lL, v, lM, K, bs, di, bt, lN, lO, lP int32
	var bu, bv, bw, lQ, lR, dj, dk, lS, lT, lU, dl, dm, bx, ac, lV, lW int32
	var lX, lY, j, lZ, ad, dn, do, l1, dp, l2, dq, dr, l3, ae, l4, ds int32
	var l5, dt, du, l6, l7, dv, k, dw, l8, dx, l9, ma, dy, mb, dz, dA int32
	var mc, md, me, dB, mf, dC, mg, dD, dE, by, af, mh, mi, mj, mk, ag int32
	var ml, mm, ah, dF, dG, dH, ai, mn, mo, dI, mp, mq, w, mr, L, bz int32
	var dJ, bA, ms, mt, mu, bB, bC, bD, mv, mw, dK, dL, mx, my, mz, dM int32
	var dN, bE, aj, mA, mB, mC, mD, l, mE, ak, dO, dP, mF, dQ, mG, dR int32
	var dS, mH, al, mI, dT, mJ, dU, dV, mK, mL, dW, dX, mM, dY, mN, mO int32
	var dZ, mP, d0, d1, mQ, mR, d2, d3, mS, d4, mT, d5, d6, bF, am, mU int32
	var mV, mW, mX, an, mY, mZ, ao, d7, d8, d9, ap, m0, m1, ea, m2, m3 int32
	var x, m4, N, bG, eb, bH, m5, m6, m7, bI, bJ, bK, m8, m9, ec, ed int32
	var na, nb, nc, ee, ef, bL, aq, nd, ne, nf, ng, n, nh, ar, eg, eh int32
	var ni, ei, nj, ej, ek, nk, as, nl, el, nm, em, en, nn, no, eo, ep int32
	var np, eq, nq, nr, er, ns, es, et, nt, nu, nv, eu, nw, ev, nx, ew int32
	var ex, bM, at, ny, nz, nA, nB, au, nC, nD, av, ey, ez, eA, aw, nE int32
	var nF, eB, nG, nH, y, nI, O, bN, eC, bO, nJ, nK, nL, bP, bQ, bR int32
	var nM, nN, eD, eE, nO, nP, nQ, eF, eG, bS, ax, nR, nS, nT, nU, o int32
	var nV, ay, eH, eI, nW, eJ, nX, eK, eL, nY, az, nZ, eM, n0, eN, eO int32
	var n1, n2, eP, eQ, n3, eR, n4, n5, eS, n6, eT, eU, n7, n8, n9, eV int32
	var oa, eW, ob, eX, eY, bT, aA, oc, od, oe, of, aB, og, oh, aC, eZ int32
	var e0, e1, aD, oi, oj, e2, ok, ol, z, om, P, bU, e3, bV, on, oo int32
	var op, bW, bX, bY, oq, or, e4, e5, os, ot, ou, e6, e7, bZ, aE, ov int32
	var ow, ox, oy, p, oz, aF, e8, e9, oA, fa, oB, fb, fc, oC, aG, oD int32
	var fd, oE, fe, ff, oF, oG, fg, fh, oH, fi, oI, oJ, fj, oK, fk, fl int32
	var oL, oM, oN, fm, oO, fn, oP, fo, fp, b0, aH, oQ, oR, oS, oT, aI int32
	var oU, oV, aJ, fq, fr, fs, aK, oW, oX, ft, oY, oZ, A, o0, Q, b1 int32
	var fu, b2, o1, o2, o3, b3, b4, b5, o4, o5, fv, fw, o6, o7, o8, fx int32
	var fy, b6, aL, o9, pa, pb, pc, q, pd, aM, fz, fA, pe, fB, pf, fC int32
	var fD, pg, aN, ph, fE, pi, fF, fG, pj, pk, fH, fI, pl, fJ, pm, pn int32
	var fK, po, fL, fM, pp, pq, pr, fN, ps, fO, pt, fP, fQ, b7, aO, pu int32
	var pv, pw, px, aP, py, pz, aQ, fR, fS, fT, aR, pA, pB, fU, pC, pD int32
	var B, pE, R, b8, fV, b9, pF, pG, pH, ca, cb, cc, pI, pJ, fW, fX int32
	var pK, pL, pM, fY, fZ, cd, aS, pN, pO, pP, pQ, r, pR, aT, f0, f1 int32
	var pS, f2, pT, f3, f4, pU, aU, pV, f5, pW, f6, f7, pX, pY, f8, f9 int32
	var pZ, ga, p0, p1, gb, p2, gc, gd, p3, p4, p5, ge, p6, gf, p7, gg int32
	var gh, ce, aV, p8, p9, qa, qb, aW, qc, qd, aX, gi, gj, gk, aY, qe int32
	var qf, gl, qg, qh, C, qi, S, cf, gm, cg, qj, qk, ql, ch, ci, cj int32
	var qm, qn, gn, gp, qo, qp, qq, gq, gr, ck, aZ, qr, qs, qt, qu, s int32
	var qv, a0, gs, gt, qw, gu, qx, gv, gw, qy, a1, qz, gx, qA, gy, gz int32
	var qB, qC, gA, gB, qD, gC, gD, gE, qE, gF, qF, gG, gH, cl, a2, qG int32
	var qH, qI, qJ, a3, qK, qL, a4, gI, gJ, gK, a5, qM, qN, gL, qO, qP int32
	var D, qQ, T, cm, gM, cn, qR, qS, qT, co, cp, cq, qU, qV, gN, gO int32
	var qW, qX, qY, gP, gQ, cr, a6, qZ, q0, q1, q2, t, q3, a7, gR, gS int32
	var q4, gT, q5, gU, gV, q6, a8, q7, gW, q8, gX, gY, q9, ra, gZ, g0 int32
	var rb, g1, rc, rd, g2, re, g3, g4, rf, rg, rh, g5, ri, g6, rj, g7 int32
	var g8, cs, a9, rk, rl, rm, rn, ba, ro, rp, bb, g9, ha, hb, bc, rq int32
	var rr, hc, rs, rt, E, ru, U, ct, hd, cu, rv, rw, rx, cv, cw, cx int32
	var ry, rz, he, hf, rA, rB, rC, hg, hh, cy, bd, rD, rE, rF, rG, u int32
	var rH, be, hi, hj, rI, hk, rJ, hl, hm, rK, bf, rL, hn, rM, ho, hp int32
	var rN, rO, hq, hr, rP, hs, rQ, rR, rS, ht, rT, hu, hv, rU, rV, rW int32
	var rX, rY, hw, rZ, hx, hy, r0, r1, r2, r3, r4, hz, r5, hA, hB, r6 int32
	var r7, hC, hD, r8, hE, r9, sa, sb, sc, V, cz, sd, i, hF, se, hG int32
	var cA, sf, sg, sh, si, sj, sk, sl, sm, hH, hI, sn, so, sp, sq, hJ int32
	var hK, sr, hL, ss, hM, hN, st, hO, su, sv, sw, hP, sx, hQ, hR, sy int32
	var sz, sA, hS, sB, hT, sC, sD, hU, sE, hV, hW, sF, sG, sH, hX, sI int32
	var hY, sJ, sK, sL, hZ, h0, cB, bg, sM, sN, sO, sP, g, h1, sQ, bh int32
	var h2, h3, sR, h4, h5, h6, sS, h7, sT, h8, sU, h9, sV, ia, sW, ib int32
	var sX, sY, sZ, s0, s1, s2, s3, ic, s4, id, ie, ig, s5, ih, ii, ij int32
	var s6, ik, il, im, s7, in, s8, io, s9, ip, ta, iq, tb, ir, tc, is int32
	var td, it, te, tf, tg, iu, iv, cC, bi, th, ti, tj, tk, bj, tl, tm int32
	var bk, iw, ix, iy, tn, iz, to, iA, iB, tp, tq, tr, iC, ts, iD, tt int32
	var iE, tu, iF, tv, tw, tx, ty int32
	var h, iG, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, iH, tJ, iI, tK int64
	var tL, tM, tN, iJ, iK, tO, iL, tP, tQ, tR, iM, iN, tS, tT, tU, tV int64
	var tW, tX, iO, iP, tY, iQ, tZ, t0, t1, iR, iS, t2, t3, t4, t5, t6 int64
	var t7, iT, iU, t8, iV, t9, ua, ub, iW, iX, uc, ud, ue, uf, ug, uh int64
	var iY, iZ, ui, i0, uj, uk, ul, i1, i2, um, un, uo, up, uq, ur, i3 int64
	var i4, us, i5, ut, uu, uv, i6, i7, uw, ux, uy, uz, uA, uB, i8, i9 int64
	var uC, ja, uD, uE, uF, jb, jc, uG, uH, uI, uJ, uK, uL, jd, je, uM int64
	var jf, uN, uO, uP, jg, jh, uQ, uR, uS, uT, uU, uV, ji, jj, uW, jk int64
	var uX, uY, uZ, jl, jm, u0, u1, u2, u3, jn, jo, u4, jp, u5, u6, u7 int64
	var jq, jr, u8, u9, va, vb, vc, vd, js, jt, ve, ju, vf, vg, vh, jv int64
	var jw, vi, vj, bl, vk, vl, F, vm, vn, jx, vo, vp, bm, vq, vr, jy int64
	var jz, G, jA, vs, vt, bn, vu, vv, jB, jC, H, jD, vw, vx, jE, vy int64
	var vz, vA, vB, vC, jF, vD, jG, vE, vF, jH, jI, vG, vH, vI, vJ, jJ int64
	var J, jK, jL, jM, jN, vK, vL, vM, vN, vO, vP, jO, vQ, vR, vS, vT int64
	var vU, vV, vW, vX, vY, vZ, jP, jQ, v0, v1, v2, v3, jR, jS, jT, v4 int64
	var v5, v6, jU, jV, jW, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh int64
	var wi, wj, wk, wl, jX, wm, jY, wn, jZ, wo, j0, wp, wq, wr, j1, j2 int64
	var ws, wt, j3, j4, wu, wv, j5, j6, ww, wx, wy, wz, wA, wB, wC, wD int64
	var wE, wF, wG, wH, j7, wI, bo, j8, wJ, j9, wK, ka, wL, kb, wM, kc int64
	var wN, kd, wO, I, wP, wQ, wR, wS, wT, wU, cD, wV, wW, wX, wY, wZ int64
	var ke, w0, w1, w2, w3, w4, kf, w5, kg int64
	var w6, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv float64
	var kw, kx, ky, kz, kA, kB, w7, w8, w9, kC, kD, kE, xa, xb, kF, kG float64
	var kH, kI, xc, xd, xe float64
	kJ = m.G0
	b = kJ - 6400
	m.G0 = b
	if 33030144 <= uint32(b+2304) {
		goto t
	}
	kK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(kK-(b+2304)) < 131073 {
		goto t
	}
	Fn937(m, b+2304)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
t:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h
	kM = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[9]))))
	bp = cE * 12
	W = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
	kN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[11])))
	if uint32(kN) <= uint32(W) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10]))) = W + cF
	kO = *(*int32)(unsafe.Add(a, _consts[12]))
	kP = 37
	*(*uint8)(unsafe.Add(a, uint32(kO+int32(uint32(W)>>4)))) = uint8(kP)
	c = W
ab:
	kR = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(kR+c))) = kM
	X = c + 32
	cG = 0
ac:
	cH = 0
	kS = *(*int32)(unsafe.Add(a, _consts[3]))
	cI = kS + X
	*(*uint8)(unsafe.Add(a, uint32(cI+-16))) = uint8(cH)
	iG = 0
	*(*int64)(unsafe.Add(a, uint32(cI+-24))) = iG
	kT = *(*int32)(unsafe.Add(a, _consts[3]))
	cJ = kT + X
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(cJ+-8))) = iG
	bq = cG + 2
	if 20 != bq {
		X = X + 32
		cG = bq
		goto ac
	}
	kU = 0
	kV = *(*int32)(unsafe.Add(a, _consts[3]))
	cK = kV + c + bq<<4
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cK)+16)) = uint8(kU)
	kW = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(kW+c)+4)) = 21
	d = e + c
	kX = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(kX)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4678296631861313536
	kY = 0
	cL = *(*int32)(unsafe.Add(a, _consts[30]))
	if cL == kY {
		goto u
	}
	if uint32(c) < uint32(cL) {
		goto ad
	}
	kZ = *(*int32)(unsafe.Add(a, _consts[32]))
	cM = int32(uint32(c) >> 5)
	cN = kZ + cM&134217472 + cM&224
	tz = *(*int64)(unsafe.Add(a, uint32(cN)))
	tA = *(*int64)(unsafe.Add(a, uint32(cN)+16))
	if tz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tA^-1) == 0 {
		goto u
	}
ad:
	k0 = *(*int32)(unsafe.Add(a, _consts[31]))
	k1 = 1
	*(*uint8)(unsafe.Add(a, uint32(k0+int32(uint32(c)>>9)))) = uint8(k1)
u:
	k2 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(k2)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4678298830884569088
	k3 = 0
	cO = *(*int32)(unsafe.Add(a, _consts[30]))
	if cO == k3 {
		goto v
	}
	if uint32(c) < uint32(cO) {
		goto ae
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[32]))
	cP = int32(uint32(c) >> 5)
	cQ = k4 + cP&134217472 + cP&224
	tB = *(*int64)(unsafe.Add(a, uint32(cQ)))
	tC = *(*int64)(unsafe.Add(a, uint32(cQ)+16))
	if tB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tC^-1) == 0 {
		goto v
	}
ae:
	k5 = *(*int32)(unsafe.Add(a, _consts[31]))
	k6 = 1
	*(*uint8)(unsafe.Add(a, uint32(k5+int32(uint32(c)>>9)))) = uint8(k6)
v:
	k7 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(k7)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4678299930396196864
	k8 = 0
	cR = *(*int32)(unsafe.Add(a, _consts[30]))
	if cR == k8 {
		goto w
	}
	if uint32(c) < uint32(cR) {
		goto af
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[32]))
	cS = int32(uint32(c) >> 5)
	cT = k9 + cS&134217472 + cS&224
	tD = *(*int64)(unsafe.Add(a, uint32(cT)))
	tE = *(*int64)(unsafe.Add(a, uint32(cT)+16))
	if tD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tE^-1) == 0 {
		goto w
	}
af:
	la = *(*int32)(unsafe.Add(a, _consts[31]))
	lb = 1
	*(*uint8)(unsafe.Add(a, uint32(la+int32(uint32(c)>>9)))) = uint8(lb)
w:
	lc = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(lc)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4678301029907824640
	ld = 0
	cU = *(*int32)(unsafe.Add(a, _consts[30]))
	if cU == ld {
		goto x
	}
	if uint32(c) < uint32(cU) {
		goto ag
	}
	le = *(*int32)(unsafe.Add(a, _consts[32]))
	cV = int32(uint32(c) >> 5)
	cW = le + cV&134217472 + cV&224
	tF = *(*int64)(unsafe.Add(a, uint32(cW)))
	tG = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if tF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tG^-1) == 0 {
		goto x
	}
ag:
	lf = *(*int32)(unsafe.Add(a, _consts[31]))
	lg = 1
	*(*uint8)(unsafe.Add(a, uint32(lf+int32(uint32(c)>>9)))) = uint8(lg)
x:
	lh = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(lh)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4678302129419452416
	li = 0
	cX = *(*int32)(unsafe.Add(a, _consts[30]))
	if cX == li {
		goto y
	}
	if uint32(c) < uint32(cX) {
		goto ah
	}
	lj = *(*int32)(unsafe.Add(a, _consts[32]))
	cY = int32(uint32(c) >> 5)
	cZ = lj + cY&134217472 + cY&224
	tH = *(*int64)(unsafe.Add(a, uint32(cZ)))
	tI = *(*int64)(unsafe.Add(a, uint32(cZ)+16))
	if tH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tI^-1) == 0 {
		goto y
	}
ah:
	lk = *(*int32)(unsafe.Add(a, _consts[31]))
	ll = 1
	*(*uint8)(unsafe.Add(a, uint32(lk+int32(uint32(c)>>9)))) = uint8(ll)
y:
	lm = Fn1362(m)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(lm)
	iH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iH
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = tJ
	Fn2649(m, b+4352, b+1440, 67040, 1052216)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	w6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(iI)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = w6
	if uint32(base.I32_wrap_i64(iI)) < 3 {
		goto c
	}
	lp = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if c0 == lp {
		goto c
	}
	if uint32(c) < uint32(c0) {
		goto ai
	}
	lq = *(*int32)(unsafe.Add(a, _consts[32]))
	c1 = int32(uint32(c) >> 5)
	c2 = lq + c1&134217472 + c1&224
	tK = *(*int64)(unsafe.Add(a, uint32(c2)))
	tL = *(*int64)(unsafe.Add(a, uint32(c2)+16))
	if tK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tL^-1) == 0 {
		goto c
	}
ai:
	lr = *(*int32)(unsafe.Add(a, _consts[31]))
	ls = 1
	*(*uint8)(unsafe.Add(a, uint32(lr+int32(uint32(c)>>9)))) = uint8(ls)
c:
	lt = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	c3 = Fn2518(m, lt, 6)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, _consts[3]))
	c4 = c3 + lu
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c4))) = f + 4
	lv = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(lv)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(c3)
	lw = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[30]))
	if c5 == lw {
		goto z
	}
	if uint32(c) < uint32(c5) {
		goto aj
	}
	lx = *(*int32)(unsafe.Add(a, _consts[32]))
	c6 = int32(uint32(c) >> 5)
	c7 = lx + c6&134217472 + c6&224
	tM = *(*int64)(unsafe.Add(a, uint32(c7)))
	tN = *(*int64)(unsafe.Add(a, uint32(c7)+16))
	if tM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tN^-1) == 0 {
		goto z
	}
aj:
	ly = *(*int32)(unsafe.Add(a, _consts[31]))
	lz = 1
	*(*uint8)(unsafe.Add(a, uint32(ly+int32(uint32(c)>>9)))) = uint8(lz)
z:
	c8 = 0
	c9 = Fn2518(m, c8, 6)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, _consts[3]))
	da = c9 + lA
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(da))) = f + 7
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	kh = base.F64_convert_i32_u(c9)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kh
	db = b + 2272
	lB = 2
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(dc<<1)+uint32(_consts[9]))))
	br = dc * 12
	Y = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[10])))
	lC = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[11])))
	if uint32(lC) <= uint32(Y) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[10]))) = Y + dd
	lD = *(*int32)(unsafe.Add(a, _consts[12]))
	lE = 7
	*(*uint8)(unsafe.Add(a, uint32(lD+int32(uint32(Y)>>4)))) = uint8(lE)
	Z = Y
al:
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(db))) = base.F64_convert_i32_u(Z)
	lG = 0
	lH = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = lH + Z
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(lB)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(lG)
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = 65536
	de = Z + 16
	df = 2147483647
	if uint32(de) < uint32(df) {
		goto am
	}
	dg = df
an:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = dg
	ki = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	ab = e + base.I32_trunc_sat_f64_u(ki)
	lI = 6
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(lI)
	*(*float64)(unsafe.Add(a, uint32(ab)+24)) = kh
	lJ = 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(lJ)
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if dh != 0 {
		goto ao
	}
	lK = 0
	lL = m.G0
	v = lL - 32
	m.G0 = v
	lM = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[37])))
	bs = Fn2609(m, K, K)
	a = m.M
	di = K << 3
	if di == lK {
		goto ap
	}
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	lN = *(*int32)(unsafe.Add(a, uint32(bt+bs)+4))
	base.MemoryCopy(m, bt+lN, bt+68256, di)
ap:
	if K < 1 {
		goto aq
	}
	lO = 0
	lP = *(*int32)(unsafe.Add(a, _consts[3]))
	bu = 68256
	bv = lO
	bw = lP
ar:
	iJ = *(*int64)(unsafe.Add(a, uint32(bw+bu)))
	if iJ&-8796093022208 != -1618481116086272 {
		dj = bw
		goto as
	}
	lQ = Fn2618(m, base.I32_wrap_i64(iJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(lQ)
	iK = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = iK
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = iK
	tO = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = tO
	Fn2615(m, bs, bv, v)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, _consts[3]))
	dj = lR
as:
	dk = bv + 1
	if K != dk {
		bu = bu + 8
		bv = dk
		bw = dj
		goto ar
	}
aq:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(bs)
	iL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iL
	tP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = tR
	Fn1490(m, b+4352, b+1424, 1052720, b+1408)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
at:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto A
	}
	lT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(lT-(b+4352)) < 131073 {
		goto A
	}
	Fn937(m, b+4352)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
A:
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[9]))))
	bx = dl * 12
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[10])))
	lV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	if uint32(lV) <= uint32(ac) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[10]))) = ac + dm
	lW = *(*int32)(unsafe.Add(a, _consts[12]))
	lX = 37
	*(*uint8)(unsafe.Add(a, uint32(lW+int32(uint32(ac)>>4)))) = uint8(lX)
	j = ac
av:
	lZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(lZ+j))) = c
	ad = j + 32
	dn = 0
aw:
	do = 0
	l1 = *(*int32)(unsafe.Add(a, _consts[3]))
	dp = l1 + ad
	*(*uint8)(unsafe.Add(a, uint32(dp+-16))) = uint8(do)
	iN = 0
	*(*int64)(unsafe.Add(a, uint32(dp+-24))) = iN
	l2 = *(*int32)(unsafe.Add(a, _consts[3]))
	dq = l2 + ad
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(dq+-8))) = iN
	dr = dn + 2
	if 2 != dr {
		ad = ad + 32
		dn = dr
		goto aw
	}
	l3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l3+j)+4)) = 2
	ae = e + j
	*(*uint8)(unsafe.Add(a, uint32(ae)+32)) = uint8(iM)
	*(*float64)(unsafe.Add(a, uint32(ae)+24)) = ki
	if uint32(base.I32_wrap_i64(iM)) < 3 {
		goto d
	}
	l4 = 0
	ds = *(*int32)(unsafe.Add(a, _consts[30]))
	if ds == l4 {
		goto d
	}
	if uint32(j) < uint32(ds) {
		goto ax
	}
	l5 = *(*int32)(unsafe.Add(a, _consts[32]))
	dt = int32(uint32(j) >> 5)
	du = l5 + dt&134217472 + dt&224
	tS = *(*int64)(unsafe.Add(a, uint32(du)))
	tT = *(*int64)(unsafe.Add(a, uint32(du)+16))
	if tS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(tT^-1) == 0 {
		goto d
	}
ax:
	l6 = *(*int32)(unsafe.Add(a, _consts[31]))
	l7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l6+int32(uint32(j)>>9)))) = uint8(l7)
d:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+16)) = uint8(dv)
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 0
	k = f + 3
	dw = Fn2518(m, dv, 6)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, _consts[3]))
	dx = dw + l8
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(dx))) = k
	l9 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(l9)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(dw)
	ma = 0
	dy = *(*int32)(unsafe.Add(a, _consts[30]))
	if dy == ma {
		goto B
	}
	if uint32(c) < uint32(dy) {
		goto ay
	}
	mb = *(*int32)(unsafe.Add(a, _consts[32]))
	dz = int32(uint32(c) >> 5)
	dA = mb + dz&134217472 + dz&224
	tU = *(*int64)(unsafe.Add(a, uint32(dA)))
	tV = *(*int64)(unsafe.Add(a, uint32(dA)+16))
	if tU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tV^-1) == 0 {
		goto B
	}
ay:
	mc = *(*int32)(unsafe.Add(a, _consts[31]))
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(mc+int32(uint32(c)>>9)))) = uint8(md)
B:
	me = 0
	dB = Fn2518(m, me, 6)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, _consts[3]))
	dC = dB + mf
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dC))) = f + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	kj = base.F64_convert_i32_u(dB)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kj
	mg = 2
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(dD<<1)+uint32(_consts[9]))))
	by = dD * 12
	af = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[10])))
	mh = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[11])))
	if uint32(mh) <= uint32(af) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[10]))) = af + dE
	mi = *(*int32)(unsafe.Add(a, _consts[12]))
	mj = 7
	*(*uint8)(unsafe.Add(a, uint32(mi+int32(uint32(af)>>4)))) = uint8(mj)
	ag = af
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(ag)
	ml = 0
	mm = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = mm + ag
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(mg)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(ml)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 65536
	dF = ag + 16
	dG = 2147483647
	if uint32(dF) < uint32(dG) {
		goto aB
	}
	dH = dG
aC:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dH
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = tX
	kk = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	ai = e + base.I32_trunc_sat_f64_u(kk)
	mn = 6
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(mn)
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = kj
	mo = 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(mo)
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if dI != 0 {
		goto aD
	}
	mp = 0
	mq = m.G0
	w = mq - 32
	m.G0 = w
	mr = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[39])))
	bz = Fn2609(m, L, L)
	a = m.M
	dJ = L << 3
	if dJ == mp {
		goto aE
	}
	bA = *(*int32)(unsafe.Add(a, _consts[3]))
	ms = *(*int32)(unsafe.Add(a, uint32(bA+bz)+4))
	base.MemoryCopy(m, bA+ms, bA+68320, dJ)
aE:
	if L < 1 {
		goto aF
	}
	mt = 0
	mu = *(*int32)(unsafe.Add(a, _consts[3]))
	bB = 68320
	bC = mt
	bD = mu
aG:
	iO = *(*int64)(unsafe.Add(a, uint32(bD+bB)))
	if iO&-8796093022208 != -1618481116086272 {
		dK = bD
		goto aH
	}
	mv = Fn2618(m, base.I32_wrap_i64(iO))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(mv)
	iP = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = iP
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = iP
	tY = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = tY
	Fn2615(m, bz, bC, w)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, _consts[3]))
	dK = mw
aH:
	dL = bC + 1
	if L != dL {
		bB = bB + 8
		bC = dL
		bD = dK
		goto aG
	}
aF:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(bz)
	iQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iQ
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = t1
	Fn1490(m, b+4352, b+1392, 1052792, b+1376)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
aI:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto C
	}
	my = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(my-(b+4352)) < 131073 {
		goto C
	}
	Fn937(m, b+4352)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
C:
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(dM<<1)+uint32(_consts[9]))))
	bE = dM * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[10])))
	mA = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[11])))
	if uint32(mA) <= uint32(aj) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[10]))) = aj + dN
	mB = *(*int32)(unsafe.Add(a, _consts[12]))
	mC = 37
	*(*uint8)(unsafe.Add(a, uint32(mB+int32(uint32(aj)>>4)))) = uint8(mC)
	l = aj
aK:
	mE = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(mE+l))) = c
	ak = l + 32
	dO = 0
aL:
	dP = 0
	mF = *(*int32)(unsafe.Add(a, _consts[3]))
	dQ = mF + ak
	*(*uint8)(unsafe.Add(a, uint32(dQ+-16))) = uint8(dP)
	iS = 0
	*(*int64)(unsafe.Add(a, uint32(dQ+-24))) = iS
	mG = *(*int32)(unsafe.Add(a, _consts[3]))
	dR = mG + ak
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(dR+-8))) = iS
	dS = dO + 2
	if 2 != dS {
		ak = ak + 32
		dO = dS
		goto aL
	}
	mH = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(mH+l)+4)) = 2
	al = e + l
	*(*uint8)(unsafe.Add(a, uint32(al)+32)) = uint8(iR)
	*(*float64)(unsafe.Add(a, uint32(al)+24)) = kk
	if uint32(base.I32_wrap_i64(iR)) < 3 {
		goto e
	}
	mI = 0
	dT = *(*int32)(unsafe.Add(a, _consts[30]))
	if dT == mI {
		goto e
	}
	if uint32(l) < uint32(dT) {
		goto aM
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[32]))
	dU = int32(uint32(l) >> 5)
	dV = mJ + dU&134217472 + dU&224
	t2 = *(*int64)(unsafe.Add(a, uint32(dV)))
	t3 = *(*int64)(unsafe.Add(a, uint32(dV)+16))
	if t2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(t3^-1) == 0 {
		goto e
	}
aM:
	mK = *(*int32)(unsafe.Add(a, _consts[31]))
	mL = 1
	*(*uint8)(unsafe.Add(a, uint32(mK+int32(uint32(l)>>9)))) = uint8(mL)
e:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(dW)
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	dX = Fn2518(m, dW, 6)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, _consts[3]))
	dY = dX + mM
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(dY))) = k
	mN = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(mN)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(dX)
	mO = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[30]))
	if dZ == mO {
		goto D
	}
	if uint32(c) < uint32(dZ) {
		goto aN
	}
	mP = *(*int32)(unsafe.Add(a, _consts[32]))
	d0 = int32(uint32(c) >> 5)
	d1 = mP + d0&134217472 + d0&224
	t4 = *(*int64)(unsafe.Add(a, uint32(d1)))
	t5 = *(*int64)(unsafe.Add(a, uint32(d1)+16))
	if t4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(t5^-1) == 0 {
		goto D
	}
aN:
	mQ = *(*int32)(unsafe.Add(a, _consts[31]))
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(mQ+int32(uint32(c)>>9)))) = uint8(mR)
D:
	d2 = 0
	d3 = Fn2518(m, d2, 6)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, _consts[3]))
	d4 = d3 + mS
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(d4))) = f + 33
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	kl = base.F64_convert_i32_u(d3)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kl
	mT = 2
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d5<<1)+uint32(_consts[9]))))
	bF = d5 * 12
	am = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[10])))
	mU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[11])))
	if uint32(mU) <= uint32(am) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[10]))) = am + d6
	mV = *(*int32)(unsafe.Add(a, _consts[12]))
	mW = 7
	*(*uint8)(unsafe.Add(a, uint32(mV+int32(uint32(am)>>4)))) = uint8(mW)
	an = am
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(an)
	mY = 0
	mZ = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = mZ + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(mT)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(mY)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	d7 = an + 16
	d8 = 2147483647
	if uint32(d7) < uint32(d8) {
		goto aQ
	}
	d9 = d8
aR:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = d9
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = t7
	km = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	ap = e + base.I32_trunc_sat_f64_u(km)
	m0 = 6
	*(*uint8)(unsafe.Add(a, uint32(ap)+16)) = uint8(m0)
	*(*float64)(unsafe.Add(a, uint32(ap)+24)) = kl
	m1 = 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(m1)
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	if ea != 0 {
		goto aS
	}
	m2 = 0
	m3 = m.G0
	x = m3 - 32
	m.G0 = x
	m4 = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[41])))
	bG = Fn2609(m, N, N)
	a = m.M
	eb = N << 3
	if eb == m2 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	m5 = *(*int32)(unsafe.Add(a, uint32(bH+bG)+4))
	base.MemoryCopy(m, bH+m5, bH+71760, eb)
aT:
	if N < 1 {
		goto aU
	}
	m6 = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[3]))
	bI = 71760
	bJ = m6
	bK = m7
aV:
	iT = *(*int64)(unsafe.Add(a, uint32(bK+bI)))
	if iT&-8796093022208 != -1618481116086272 {
		ec = bK
		goto aW
	}
	m8 = Fn2618(m, base.I32_wrap_i64(iT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(m8)
	iU = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = iU
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = iU
	t8 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = t8
	Fn2615(m, bG, bJ, x)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ec = m9
aW:
	ed = bJ + 1
	if N != ed {
		bI = bI + 8
		bJ = ed
		bK = ec
		goto aV
	}
aU:
	m.G0 = x + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(bG)
	iV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iV
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ub
	Fn1490(m, b+4352, b+1360, 1054448, b+1344)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
aX:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto E
	}
	nb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(nb-(b+4352)) < 131073 {
		goto E
	}
	Fn937(m, b+4352)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
E:
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ee<<1)+uint32(_consts[9]))))
	bL = ee * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10])))
	nd = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[11])))
	if uint32(nd) <= uint32(aq) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10]))) = aq + ef
	ne = *(*int32)(unsafe.Add(a, _consts[12]))
	nf = 37
	*(*uint8)(unsafe.Add(a, uint32(ne+int32(uint32(aq)>>4)))) = uint8(nf)
	n = aq
aZ:
	nh = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(nh+n))) = c
	ar = n + 32
	eg = 0
a0:
	eh = 0
	ni = *(*int32)(unsafe.Add(a, _consts[3]))
	ei = ni + ar
	*(*uint8)(unsafe.Add(a, uint32(ei+-16))) = uint8(eh)
	iX = 0
	*(*int64)(unsafe.Add(a, uint32(ei+-24))) = iX
	nj = *(*int32)(unsafe.Add(a, _consts[3]))
	ej = nj + ar
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(eh)
	*(*int64)(unsafe.Add(a, uint32(ej+-8))) = iX
	ek = eg + 2
	if 2 != ek {
		ar = ar + 32
		eg = ek
		goto a0
	}
	nk = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(nk+n)+4)) = 2
	as = e + n
	*(*uint8)(unsafe.Add(a, uint32(as)+32)) = uint8(iW)
	*(*float64)(unsafe.Add(a, uint32(as)+24)) = km
	if uint32(base.I32_wrap_i64(iW)) < 3 {
		goto f
	}
	nl = 0
	el = *(*int32)(unsafe.Add(a, _consts[30]))
	if el == nl {
		goto f
	}
	if uint32(n) < uint32(el) {
		goto a1
	}
	nm = *(*int32)(unsafe.Add(a, _consts[32]))
	em = int32(uint32(n) >> 5)
	en = nm + em&134217472 + em&224
	uc = *(*int64)(unsafe.Add(a, uint32(en)))
	ud = *(*int64)(unsafe.Add(a, uint32(en)+16))
	if uc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(ud^-1) == 0 {
		goto f
	}
a1:
	nn = *(*int32)(unsafe.Add(a, _consts[31]))
	no = 1
	*(*uint8)(unsafe.Add(a, uint32(nn+int32(uint32(n)>>9)))) = uint8(no)
f:
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(as)+16)) = uint8(eo)
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 0
	ep = Fn2518(m, eo, 6)
	a = m.M
	np = *(*int32)(unsafe.Add(a, _consts[3]))
	eq = ep + np
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(eq))) = k
	nq = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(nq)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = base.F64_convert_i32_u(ep)
	nr = 0
	er = *(*int32)(unsafe.Add(a, _consts[30]))
	if er == nr {
		goto F
	}
	if uint32(c) < uint32(er) {
		goto a2
	}
	ns = *(*int32)(unsafe.Add(a, _consts[32]))
	es = int32(uint32(c) >> 5)
	et = ns + es&134217472 + es&224
	ue = *(*int64)(unsafe.Add(a, uint32(et)))
	uf = *(*int64)(unsafe.Add(a, uint32(et)+16))
	if ue&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uf^-1) == 0 {
		goto F
	}
a2:
	nt = *(*int32)(unsafe.Add(a, _consts[31]))
	nu = 1
	*(*uint8)(unsafe.Add(a, uint32(nt+int32(uint32(c)>>9)))) = uint8(nu)
F:
	nv = 0
	eu = Fn2518(m, nv, 6)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, _consts[3]))
	ev = eu + nw
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ev))) = f + 102
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	kn = base.F64_convert_i32_u(eu)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kn
	nx = 2
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ew<<1)+uint32(_consts[9]))))
	bM = ew * 12
	at = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[10])))
	ny = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[11])))
	if uint32(ny) <= uint32(at) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[10]))) = at + ex
	nz = *(*int32)(unsafe.Add(a, _consts[12]))
	nA = 7
	*(*uint8)(unsafe.Add(a, uint32(nz+int32(uint32(at)>>4)))) = uint8(nA)
	au = at
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(au)
	nC = 0
	nD = *(*int32)(unsafe.Add(a, _consts[3]))
	av = nD + au
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(nx)
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(nC)
	*(*int64)(unsafe.Add(a, uint32(av)+4)) = 65536
	ey = au + 16
	ez = 2147483647
	if uint32(ey) < uint32(ez) {
		goto a5
	}
	eA = ez
a6:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = eA
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = uh
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aw = e + base.I32_trunc_sat_f64_u(ko)
	nE = 6
	*(*uint8)(unsafe.Add(a, uint32(aw)+16)) = uint8(nE)
	*(*float64)(unsafe.Add(a, uint32(aw)+24)) = kn
	nF = 1
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(nF)
	eB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if eB != 0 {
		goto a7
	}
	nG = 0
	nH = m.G0
	y = nH - 32
	m.G0 = y
	nI = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[43])))
	bN = Fn2609(m, O, O)
	a = m.M
	eC = O << 3
	if eC == nG {
		goto a8
	}
	bO = *(*int32)(unsafe.Add(a, _consts[3]))
	nJ = *(*int32)(unsafe.Add(a, uint32(bO+bN)+4))
	base.MemoryCopy(m, bO+nJ, bO+71816, eC)
a8:
	if O < 1 {
		goto a9
	}
	nK = 0
	nL = *(*int32)(unsafe.Add(a, _consts[3]))
	bP = 71816
	bQ = nK
	bR = nL
ba:
	iY = *(*int64)(unsafe.Add(a, uint32(bR+bP)))
	if iY&-8796093022208 != -1618481116086272 {
		eD = bR
		goto bb
	}
	nM = Fn2618(m, base.I32_wrap_i64(iY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(nM)
	iZ = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = iZ
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = iZ
	ui = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = ui
	Fn2615(m, bN, bQ, y)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, _consts[3]))
	eD = nN
bb:
	eE = bQ + 1
	if O != eE {
		bP = bP + 8
		bQ = eE
		bR = eD
		goto ba
	}
a9:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(bN)
	i0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i0
	uj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ul
	Fn1490(m, b+4352, b+1328, 1054520, b+1312)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
bc:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto G
	}
	nP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(nP-(b+4352)) < 131073 {
		goto G
	}
	Fn937(m, b+4352)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
G:
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(eF<<1)+uint32(_consts[9]))))
	bS = eF * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[10])))
	nR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[11])))
	if uint32(nR) <= uint32(ax) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[10]))) = ax + eG
	nS = *(*int32)(unsafe.Add(a, _consts[12]))
	nT = 37
	*(*uint8)(unsafe.Add(a, uint32(nS+int32(uint32(ax)>>4)))) = uint8(nT)
	o = ax
be:
	nV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(nV+o))) = c
	ay = o + 32
	eH = 0
bf:
	eI = 0
	nW = *(*int32)(unsafe.Add(a, _consts[3]))
	eJ = nW + ay
	*(*uint8)(unsafe.Add(a, uint32(eJ+-16))) = uint8(eI)
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(eJ+-24))) = i2
	nX = *(*int32)(unsafe.Add(a, _consts[3]))
	eK = nX + ay
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(eI)
	*(*int64)(unsafe.Add(a, uint32(eK+-8))) = i2
	eL = eH + 2
	if 2 != eL {
		ay = ay + 32
		eH = eL
		goto bf
	}
	nY = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(nY+o)+4)) = 2
	az = e + o
	*(*uint8)(unsafe.Add(a, uint32(az)+32)) = uint8(i1)
	*(*float64)(unsafe.Add(a, uint32(az)+24)) = ko
	if uint32(base.I32_wrap_i64(i1)) < 3 {
		goto g
	}
	nZ = 0
	eM = *(*int32)(unsafe.Add(a, _consts[30]))
	if eM == nZ {
		goto g
	}
	if uint32(o) < uint32(eM) {
		goto bg
	}
	n0 = *(*int32)(unsafe.Add(a, _consts[32]))
	eN = int32(uint32(o) >> 5)
	eO = n0 + eN&134217472 + eN&224
	um = *(*int64)(unsafe.Add(a, uint32(eO)))
	un = *(*int64)(unsafe.Add(a, uint32(eO)+16))
	if um&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(un^-1) == 0 {
		goto g
	}
bg:
	n1 = *(*int32)(unsafe.Add(a, _consts[31]))
	n2 = 1
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(o)>>9)))) = uint8(n2)
g:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(eP)
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	eQ = Fn2518(m, eP, 6)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, _consts[3]))
	eR = eQ + n3
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(eR))) = k
	n4 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(n4)
	kp = base.F64_convert_i32_u(eQ)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = kp
	n5 = 0
	eS = *(*int32)(unsafe.Add(a, _consts[30]))
	if eS == n5 {
		goto H
	}
	if uint32(c) < uint32(eS) {
		goto bh
	}
	n6 = *(*int32)(unsafe.Add(a, _consts[32]))
	eT = int32(uint32(c) >> 5)
	eU = n6 + eT&134217472 + eT&224
	uo = *(*int64)(unsafe.Add(a, uint32(eU)))
	up = *(*int64)(unsafe.Add(a, uint32(eU)+16))
	if uo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(up^-1) == 0 {
		goto H
	}
bh:
	n7 = *(*int32)(unsafe.Add(a, _consts[31]))
	n8 = 1
	*(*uint8)(unsafe.Add(a, uint32(n7+int32(uint32(c)>>9)))) = uint8(n8)
H:
	n9 = 0
	eV = Fn2518(m, n9, 6)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, _consts[3]))
	eW = eV + oa
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eW))) = f + 103
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	kq = base.F64_convert_i32_u(eV)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kq
	ob = 2
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<1)+uint32(_consts[9]))))
	bT = eX * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[10])))
	oc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[11])))
	if uint32(oc) <= uint32(aA) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[10]))) = aA + eY
	od = *(*int32)(unsafe.Add(a, _consts[12]))
	oe = 7
	*(*uint8)(unsafe.Add(a, uint32(od+int32(uint32(aA)>>4)))) = uint8(oe)
	aB = aA
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(aB)
	og = 0
	oh = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = oh + aB
	*(*uint16)(unsafe.Add(a, uint32(aC)+2)) = uint16(ob)
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(og)
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = 65536
	eZ = aB + 16
	e0 = 2147483647
	if uint32(eZ) < uint32(e0) {
		goto bk
	}
	e1 = e0
bl:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = e1
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ur
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aD = e + base.I32_trunc_sat_f64_u(kr)
	oi = 6
	*(*uint8)(unsafe.Add(a, uint32(aD)+16)) = uint8(oi)
	*(*float64)(unsafe.Add(a, uint32(aD)+24)) = kq
	oj = 1
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(oj)
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if e2 != 0 {
		goto bm
	}
	ok = 0
	ol = m.G0
	z = ol - 32
	m.G0 = z
	om = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[45])))
	bU = Fn2609(m, P, P)
	a = m.M
	e3 = P << 3
	if e3 == ok {
		goto bn
	}
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	on = *(*int32)(unsafe.Add(a, uint32(bV+bU)+4))
	base.MemoryCopy(m, bV+on, bV+73432, e3)
bn:
	if P < 1 {
		goto bo
	}
	oo = 0
	op = *(*int32)(unsafe.Add(a, _consts[3]))
	bW = 73432
	bX = oo
	bY = op
bp:
	i3 = *(*int64)(unsafe.Add(a, uint32(bY+bW)))
	if i3&-8796093022208 != -1618481116086272 {
		e4 = bY
		goto bq
	}
	oq = Fn2618(m, base.I32_wrap_i64(i3))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = base.F64_convert_i32_u(oq)
	i4 = 72
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = i4
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = i4
	us = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = us
	Fn2615(m, bU, bX, z)
	a = m.M
	or = *(*int32)(unsafe.Add(a, _consts[3]))
	e4 = or
bq:
	e5 = bX + 1
	if P != e5 {
		bW = bW + 8
		bX = e5
		bY = e4
		goto bp
	}
bo:
	m.G0 = z + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(bU)
	i5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i5
	ut = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = uv
	Fn1490(m, b+4352, b+1296, 1055240, b+1280)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
br:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto I
	}
	ot = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ot-(b+4352)) < 131073 {
		goto I
	}
	Fn937(m, b+4352)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
I:
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(e6<<1)+uint32(_consts[9]))))
	bZ = e6 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[10])))
	ov = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[11])))
	if uint32(ov) <= uint32(aE) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[10]))) = aE + e7
	ow = *(*int32)(unsafe.Add(a, _consts[12]))
	ox = 37
	*(*uint8)(unsafe.Add(a, uint32(ow+int32(uint32(aE)>>4)))) = uint8(ox)
	p = aE
bt:
	oz = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(oz+p))) = c
	aF = p + 32
	e8 = 0
bu:
	e9 = 0
	oA = *(*int32)(unsafe.Add(a, _consts[3]))
	fa = oA + aF
	*(*uint8)(unsafe.Add(a, uint32(fa+-16))) = uint8(e9)
	i7 = 0
	*(*int64)(unsafe.Add(a, uint32(fa+-24))) = i7
	oB = *(*int32)(unsafe.Add(a, _consts[3]))
	fb = oB + aF
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(e9)
	*(*int64)(unsafe.Add(a, uint32(fb+-8))) = i7
	fc = e8 + 2
	if 2 != fc {
		aF = aF + 32
		e8 = fc
		goto bu
	}
	oC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(oC+p)+4)) = 2
	aG = e + p
	*(*uint8)(unsafe.Add(a, uint32(aG)+32)) = uint8(i6)
	*(*float64)(unsafe.Add(a, uint32(aG)+24)) = kr
	if uint32(base.I32_wrap_i64(i6)) < 3 {
		goto h
	}
	oD = 0
	fd = *(*int32)(unsafe.Add(a, _consts[30]))
	if fd == oD {
		goto h
	}
	if uint32(p) < uint32(fd) {
		goto bv
	}
	oE = *(*int32)(unsafe.Add(a, _consts[32]))
	fe = int32(uint32(p) >> 5)
	ff = oE + fe&134217472 + fe&224
	uw = *(*int64)(unsafe.Add(a, uint32(ff)))
	ux = *(*int64)(unsafe.Add(a, uint32(ff)+16))
	if uw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(ux^-1) == 0 {
		goto h
	}
bv:
	oF = *(*int32)(unsafe.Add(a, _consts[31]))
	oG = 1
	*(*uint8)(unsafe.Add(a, uint32(oF+int32(uint32(p)>>9)))) = uint8(oG)
h:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+16)) = uint8(fg)
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	fh = Fn2518(m, fg, 6)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, _consts[3]))
	fi = fh + oH
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(fi))) = k
	oI = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(oI)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(fh)
	oJ = 0
	fj = *(*int32)(unsafe.Add(a, _consts[30]))
	if fj == oJ {
		goto J
	}
	if uint32(c) < uint32(fj) {
		goto bw
	}
	oK = *(*int32)(unsafe.Add(a, _consts[32]))
	fk = int32(uint32(c) >> 5)
	fl = oK + fk&134217472 + fk&224
	uy = *(*int64)(unsafe.Add(a, uint32(fl)))
	uz = *(*int64)(unsafe.Add(a, uint32(fl)+16))
	if uy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uz^-1) == 0 {
		goto J
	}
bw:
	oL = *(*int32)(unsafe.Add(a, _consts[31]))
	oM = 1
	*(*uint8)(unsafe.Add(a, uint32(oL+int32(uint32(c)>>9)))) = uint8(oM)
J:
	oN = 0
	fm = Fn2518(m, oN, 6)
	a = m.M
	oO = *(*int32)(unsafe.Add(a, _consts[3]))
	fn = fm + oO
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fn))) = f + 122
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	ks = base.F64_convert_i32_u(fm)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ks
	oP = 2
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(fo<<1)+uint32(_consts[9]))))
	b0 = fo * 12
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[10])))
	oQ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[11])))
	if uint32(oQ) <= uint32(aH) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[10]))) = aH + fp
	oR = *(*int32)(unsafe.Add(a, _consts[12]))
	oS = 7
	*(*uint8)(unsafe.Add(a, uint32(oR+int32(uint32(aH)>>4)))) = uint8(oS)
	aI = aH
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(aI)
	oU = 0
	oV = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = oV + aI
	*(*uint16)(unsafe.Add(a, uint32(aJ)+2)) = uint16(oP)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(oU)
	*(*int64)(unsafe.Add(a, uint32(aJ)+4)) = 65536
	fq = aI + 16
	fr = 2147483647
	if uint32(fq) < uint32(fr) {
		goto bz
	}
	fs = fr
bA:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = fs
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = uB
	kt = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aK = e + base.I32_trunc_sat_f64_u(kt)
	oW = 6
	*(*uint8)(unsafe.Add(a, uint32(aK)+16)) = uint8(oW)
	*(*float64)(unsafe.Add(a, uint32(aK)+24)) = ks
	oX = 1
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(oX)
	ft = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	if ft != 0 {
		goto bB
	}
	oY = 0
	oZ = m.G0
	A = oZ - 32
	m.G0 = A
	o0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[47])))
	b1 = Fn2609(m, Q, Q)
	a = m.M
	fu = Q << 3
	if fu == oY {
		goto bC
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	o1 = *(*int32)(unsafe.Add(a, uint32(b2+b1)+4))
	base.MemoryCopy(m, b2+o1, b2+73552, fu)
bC:
	if Q < 1 {
		goto bD
	}
	o2 = 0
	o3 = *(*int32)(unsafe.Add(a, _consts[3]))
	b3 = 73552
	b4 = o2
	b5 = o3
bE:
	i8 = *(*int64)(unsafe.Add(a, uint32(b5+b3)))
	if i8&-8796093022208 != -1618481116086272 {
		fv = b5
		goto bF
	}
	o4 = Fn2618(m, base.I32_wrap_i64(i8))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(o4)
	i9 = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = i9
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = i9
	uC = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = uC
	Fn2615(m, b1, b4, A)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, _consts[3]))
	fv = o5
bF:
	fw = b4 + 1
	if Q != fw {
		b3 = b3 + 8
		b4 = fw
		b5 = fv
		goto bE
	}
bD:
	m.G0 = A + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(b1)
	ja = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ja
	uD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = uF
	Fn1490(m, b+4352, b+1264, 1055384, b+1248)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
bG:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto K
	}
	o7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o7-(b+4352)) < 131073 {
		goto K
	}
	Fn937(m, b+4352)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
K:
	fx = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(fx<<1)+uint32(_consts[9]))))
	b6 = fx * 12
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[10])))
	o9 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[11])))
	if uint32(o9) <= uint32(aL) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[10]))) = aL + fy
	pa = *(*int32)(unsafe.Add(a, _consts[12]))
	pb = 37
	*(*uint8)(unsafe.Add(a, uint32(pa+int32(uint32(aL)>>4)))) = uint8(pb)
	q = aL
bI:
	pd = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(pd+q))) = c
	aM = q + 32
	fz = 0
bJ:
	fA = 0
	pe = *(*int32)(unsafe.Add(a, _consts[3]))
	fB = pe + aM
	*(*uint8)(unsafe.Add(a, uint32(fB+-16))) = uint8(fA)
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(fB+-24))) = jc
	pf = *(*int32)(unsafe.Add(a, _consts[3]))
	fC = pf + aM
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(fC+-8))) = jc
	fD = fz + 2
	if 2 != fD {
		aM = aM + 32
		fz = fD
		goto bJ
	}
	pg = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(pg+q)+4)) = 2
	aN = e + q
	*(*uint8)(unsafe.Add(a, uint32(aN)+32)) = uint8(jb)
	*(*float64)(unsafe.Add(a, uint32(aN)+24)) = kt
	if uint32(base.I32_wrap_i64(jb)) < 3 {
		goto i
	}
	ph = 0
	fE = *(*int32)(unsafe.Add(a, _consts[30]))
	if fE == ph {
		goto i
	}
	if uint32(q) < uint32(fE) {
		goto bK
	}
	pi = *(*int32)(unsafe.Add(a, _consts[32]))
	fF = int32(uint32(q) >> 5)
	fG = pi + fF&134217472 + fF&224
	uG = *(*int64)(unsafe.Add(a, uint32(fG)))
	uH = *(*int64)(unsafe.Add(a, uint32(fG)+16))
	if uG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(uH^-1) == 0 {
		goto i
	}
bK:
	pj = *(*int32)(unsafe.Add(a, _consts[31]))
	pk = 1
	*(*uint8)(unsafe.Add(a, uint32(pj+int32(uint32(q)>>9)))) = uint8(pk)
i:
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(aN)+16)) = uint8(fH)
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	fI = Fn2518(m, fH, 6)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, _consts[3]))
	fJ = fI + pl
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(fJ))) = k
	pm = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(pm)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = base.F64_convert_i32_u(fI)
	pn = 0
	fK = *(*int32)(unsafe.Add(a, _consts[30]))
	if fK == pn {
		goto L
	}
	if uint32(c) < uint32(fK) {
		goto bL
	}
	po = *(*int32)(unsafe.Add(a, _consts[32]))
	fL = int32(uint32(c) >> 5)
	fM = po + fL&134217472 + fL&224
	uI = *(*int64)(unsafe.Add(a, uint32(fM)))
	uJ = *(*int64)(unsafe.Add(a, uint32(fM)+16))
	if uI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uJ^-1) == 0 {
		goto L
	}
bL:
	pp = *(*int32)(unsafe.Add(a, _consts[31]))
	pq = 1
	*(*uint8)(unsafe.Add(a, uint32(pp+int32(uint32(c)>>9)))) = uint8(pq)
L:
	pr = 0
	fN = Fn2518(m, pr, 6)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, _consts[3]))
	fO = fN + ps
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fO))) = f + 124
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	ku = base.F64_convert_i32_u(fN)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ku
	pt = 2
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(fP<<1)+uint32(_consts[9]))))
	b7 = fP * 12
	aO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[10])))
	pu = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	if uint32(pu) <= uint32(aO) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[10]))) = aO + fQ
	pv = *(*int32)(unsafe.Add(a, _consts[12]))
	pw = 7
	*(*uint8)(unsafe.Add(a, uint32(pv+int32(uint32(aO)>>4)))) = uint8(pw)
	aP = aO
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(aP)
	py = 0
	pz = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = pz + aP
	*(*uint16)(unsafe.Add(a, uint32(aQ)+2)) = uint16(pt)
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(py)
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = 65536
	fR = aP + 16
	fS = 2147483647
	if uint32(fR) < uint32(fS) {
		goto bO
	}
	fT = fS
bP:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = fT
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = uL
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aR = e + base.I32_trunc_sat_f64_u(kv)
	pA = 6
	*(*uint8)(unsafe.Add(a, uint32(aR)+16)) = uint8(pA)
	*(*float64)(unsafe.Add(a, uint32(aR)+24)) = ku
	pB = 1
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(pB)
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if fU != 0 {
		goto bQ
	}
	pC = 0
	pD = m.G0
	B = pD - 32
	m.G0 = B
	pE = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[49])))
	b8 = Fn2609(m, R, R)
	a = m.M
	fV = R << 3
	if fV == pC {
		goto bR
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	pF = *(*int32)(unsafe.Add(a, uint32(b9+b8)+4))
	base.MemoryCopy(m, b9+pF, b9+106120, fV)
bR:
	if R < 1 {
		goto bS
	}
	pG = 0
	pH = *(*int32)(unsafe.Add(a, _consts[3]))
	ca = 106120
	cb = pG
	cc = pH
bT:
	jd = *(*int64)(unsafe.Add(a, uint32(cc+ca)))
	if jd&-8796093022208 != -1618481116086272 {
		fW = cc
		goto bU
	}
	pI = Fn2618(m, base.I32_wrap_i64(jd))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = base.F64_convert_i32_u(pI)
	je = 72
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = je
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = je
	uM = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B))) = uM
	Fn2615(m, b8, cb, B)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, _consts[3]))
	fW = pJ
bU:
	fX = cb + 1
	if R != fX {
		ca = ca + 8
		cb = fX
		cc = fW
		goto bT
	}
bS:
	m.G0 = B + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(b8)
	jf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jf
	uN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = uP
	Fn1490(m, b+4352, b+1232, 1068776, b+1216)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
bV:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto M
	}
	pL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(pL-(b+4352)) < 131073 {
		goto M
	}
	Fn937(m, b+4352)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
M:
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY<<1)+uint32(_consts[9]))))
	cd = fY * 12
	aS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[10])))
	pN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[11])))
	if uint32(pN) <= uint32(aS) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[10]))) = aS + fZ
	pO = *(*int32)(unsafe.Add(a, _consts[12]))
	pP = 37
	*(*uint8)(unsafe.Add(a, uint32(pO+int32(uint32(aS)>>4)))) = uint8(pP)
	r = aS
bX:
	pR = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(pR+r))) = c
	aT = r + 32
	f0 = 0
bY:
	f1 = 0
	pS = *(*int32)(unsafe.Add(a, _consts[3]))
	f2 = pS + aT
	*(*uint8)(unsafe.Add(a, uint32(f2+-16))) = uint8(f1)
	jh = 0
	*(*int64)(unsafe.Add(a, uint32(f2+-24))) = jh
	pT = *(*int32)(unsafe.Add(a, _consts[3]))
	f3 = pT + aT
	*(*uint8)(unsafe.Add(a, uint32(f3))) = uint8(f1)
	*(*int64)(unsafe.Add(a, uint32(f3+-8))) = jh
	f4 = f0 + 2
	if 2 != f4 {
		aT = aT + 32
		f0 = f4
		goto bY
	}
	pU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(pU+r)+4)) = 2
	aU = e + r
	*(*uint8)(unsafe.Add(a, uint32(aU)+32)) = uint8(jg)
	*(*float64)(unsafe.Add(a, uint32(aU)+24)) = kv
	if uint32(base.I32_wrap_i64(jg)) < 3 {
		goto j
	}
	pV = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[30]))
	if f5 == pV {
		goto j
	}
	if uint32(r) < uint32(f5) {
		goto bZ
	}
	pW = *(*int32)(unsafe.Add(a, _consts[32]))
	f6 = int32(uint32(r) >> 5)
	f7 = pW + f6&134217472 + f6&224
	uQ = *(*int64)(unsafe.Add(a, uint32(f7)))
	uR = *(*int64)(unsafe.Add(a, uint32(f7)+16))
	if uQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(uR^-1) == 0 {
		goto j
	}
bZ:
	pX = *(*int32)(unsafe.Add(a, _consts[31]))
	pY = 1
	*(*uint8)(unsafe.Add(a, uint32(pX+int32(uint32(r)>>9)))) = uint8(pY)
j:
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU)+16)) = uint8(f8)
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 0
	f9 = Fn2518(m, f8, 6)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, _consts[3]))
	ga = f9 + pZ
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ga))) = k
	p0 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(p0)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(f9)
	p1 = 0
	gb = *(*int32)(unsafe.Add(a, _consts[30]))
	if gb == p1 {
		goto N
	}
	if uint32(c) < uint32(gb) {
		goto b0
	}
	p2 = *(*int32)(unsafe.Add(a, _consts[32]))
	gc = int32(uint32(c) >> 5)
	gd = p2 + gc&134217472 + gc&224
	uS = *(*int64)(unsafe.Add(a, uint32(gd)))
	uT = *(*int64)(unsafe.Add(a, uint32(gd)+16))
	if uS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uT^-1) == 0 {
		goto N
	}
b0:
	p3 = *(*int32)(unsafe.Add(a, _consts[31]))
	p4 = 1
	*(*uint8)(unsafe.Add(a, uint32(p3+int32(uint32(c)>>9)))) = uint8(p4)
N:
	p5 = 0
	ge = Fn2518(m, p5, 6)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, _consts[3]))
	gf = ge + p6
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gf))) = f + 879
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	kw = base.F64_convert_i32_u(ge)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kw
	p7 = 2
	gg = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(gg<<1)+uint32(_consts[9]))))
	ce = gg * 12
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[10])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[11])))
	if uint32(p8) <= uint32(aV) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[10]))) = aV + gh
	p9 = *(*int32)(unsafe.Add(a, _consts[12]))
	qa = 7
	*(*uint8)(unsafe.Add(a, uint32(p9+int32(uint32(aV)>>4)))) = uint8(qa)
	aW = aV
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(aW)
	qc = 0
	qd = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = qd + aW
	*(*uint16)(unsafe.Add(a, uint32(aX)+2)) = uint16(p7)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(qc)
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = 65536
	gi = aW + 16
	gj = 2147483647
	if uint32(gi) < uint32(gj) {
		goto b3
	}
	gk = gj
b4:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = gk
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = uV
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	aY = e + base.I32_trunc_sat_f64_u(kx)
	qe = 6
	*(*uint8)(unsafe.Add(a, uint32(aY)+16)) = uint8(qe)
	*(*float64)(unsafe.Add(a, uint32(aY)+24)) = kw
	qf = 1
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(qf)
	gl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	if gl != 0 {
		goto b5
	}
	qg = 0
	qh = m.G0
	C = qh - 32
	m.G0 = C
	qi = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[51])))
	cf = Fn2609(m, S, S)
	a = m.M
	gm = S << 3
	if gm == qg {
		goto b6
	}
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	qj = *(*int32)(unsafe.Add(a, uint32(cg+cf)+4))
	base.MemoryCopy(m, cg+qj, cg+106184, gm)
b6:
	if S < 1 {
		goto b7
	}
	qk = 0
	ql = *(*int32)(unsafe.Add(a, _consts[3]))
	ch = 106184
	ci = qk
	cj = ql
b8:
	ji = *(*int64)(unsafe.Add(a, uint32(cj+ch)))
	if ji&-8796093022208 != -1618481116086272 {
		gn = cj
		goto b9
	}
	qm = Fn2618(m, base.I32_wrap_i64(ji))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = base.F64_convert_i32_u(qm)
	jj = 72
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = jj
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = jj
	uW = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = uW
	Fn2615(m, cf, ci, C)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, _consts[3]))
	gn = qn
b9:
	gp = ci + 1
	if S != gp {
		ch = ch + 8
		ci = gp
		cj = gn
		goto b8
	}
b7:
	m.G0 = C + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(cf)
	jk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jk
	uX = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = uZ
	Fn1490(m, b+4352, b+1200, 1068920, b+1184)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
ca:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto O
	}
	qp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(qp-(b+4352)) < 131073 {
		goto O
	}
	Fn937(m, b+4352)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
O:
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(gq<<1)+uint32(_consts[9]))))
	ck = gq * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[10])))
	qr = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[11])))
	if uint32(qr) <= uint32(aZ) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[10]))) = aZ + gr
	qs = *(*int32)(unsafe.Add(a, _consts[12]))
	qt = 37
	*(*uint8)(unsafe.Add(a, uint32(qs+int32(uint32(aZ)>>4)))) = uint8(qt)
	s = aZ
cc:
	qv = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(qv+s))) = c
	a0 = s + 32
	gs = 0
cd:
	gt = 0
	qw = *(*int32)(unsafe.Add(a, _consts[3]))
	gu = qw + a0
	*(*uint8)(unsafe.Add(a, uint32(gu+-16))) = uint8(gt)
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(gu+-24))) = jm
	qx = *(*int32)(unsafe.Add(a, _consts[3]))
	gv = qx + a0
	*(*uint8)(unsafe.Add(a, uint32(gv))) = uint8(gt)
	*(*int64)(unsafe.Add(a, uint32(gv+-8))) = jm
	gw = gs + 2
	if 2 != gw {
		a0 = a0 + 32
		gs = gw
		goto cd
	}
	qy = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(qy+s)+4)) = 2
	a1 = e + s
	*(*uint8)(unsafe.Add(a, uint32(a1)+32)) = uint8(jl)
	*(*float64)(unsafe.Add(a, uint32(a1)+24)) = kx
	if uint32(base.I32_wrap_i64(jl)) < 3 {
		goto k
	}
	qz = 0
	gx = *(*int32)(unsafe.Add(a, _consts[30]))
	if gx == qz {
		goto k
	}
	if uint32(s) < uint32(gx) {
		goto ce
	}
	qA = *(*int32)(unsafe.Add(a, _consts[32]))
	gy = int32(uint32(s) >> 5)
	gz = qA + gy&134217472 + gy&224
	u0 = *(*int64)(unsafe.Add(a, uint32(gz)))
	u1 = *(*int64)(unsafe.Add(a, uint32(gz)+16))
	if u0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(s)>>4)))%64))&(u1^-1) == 0 {
		goto k
	}
ce:
	qB = *(*int32)(unsafe.Add(a, _consts[31]))
	qC = 1
	*(*uint8)(unsafe.Add(a, uint32(qB+int32(uint32(s)>>9)))) = uint8(qC)
k:
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(a1)+16)) = uint8(gA)
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 0
	gB = Fn2518(m, gA, 6)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, _consts[3]))
	gC = gB + qD
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(gC))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(gB)
	gD = 0
	gE = Fn2518(m, gD, 6)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, _consts[3]))
	gF = gE + qE
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(gF))) = f + 881
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	ky = base.F64_convert_i32_u(gE)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ky
	qF = 2
	gG = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG<<1)+uint32(_consts[9]))))
	cl = gG * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[10])))
	qG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[11])))
	if uint32(qG) <= uint32(a2) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[10]))) = a2 + gH
	qH = *(*int32)(unsafe.Add(a, _consts[12]))
	qI = 7
	*(*uint8)(unsafe.Add(a, uint32(qH+int32(uint32(a2)>>4)))) = uint8(qI)
	a3 = a2
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(a3)
	qK = 0
	qL = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = qL + a3
	*(*uint16)(unsafe.Add(a, uint32(a4)+2)) = uint16(qF)
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(qK)
	*(*int64)(unsafe.Add(a, uint32(a4)+4)) = 65536
	gI = a3 + 16
	gJ = 2147483647
	if uint32(gI) < uint32(gJ) {
		goto ch
	}
	gK = gJ
ci:
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = gK
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = u3
	kz = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	a5 = e + base.I32_trunc_sat_f64_u(kz)
	qM = 6
	*(*uint8)(unsafe.Add(a, uint32(a5)+16)) = uint8(qM)
	*(*float64)(unsafe.Add(a, uint32(a5)+24)) = ky
	qN = 1
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(qN)
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if gL != 0 {
		goto cj
	}
	qO = 0
	qP = m.G0
	D = qP - 32
	m.G0 = D
	qQ = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[53])))
	cm = Fn2609(m, T, T)
	a = m.M
	gM = T << 3
	if gM == qO {
		goto ck
	}
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	qR = *(*int32)(unsafe.Add(a, uint32(cn+cm)+4))
	base.MemoryCopy(m, cn+qR, cn+106344, gM)
ck:
	if T < 1 {
		goto cl
	}
	qS = 0
	qT = *(*int32)(unsafe.Add(a, _consts[3]))
	co = 106344
	cp = qS
	cq = qT
cm:
	jn = *(*int64)(unsafe.Add(a, uint32(cq+co)))
	if jn&-8796093022208 != -1618481116086272 {
		gN = cq
		goto cn
	}
	qU = Fn2618(m, base.I32_wrap_i64(jn))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(D)+16)) = base.F64_convert_i32_u(qU)
	jo = 72
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = jo
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = jo
	u4 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = u4
	Fn2615(m, cm, cp, D)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, _consts[3]))
	gN = qV
cn:
	gO = cp + 1
	if T != gO {
		co = co + 8
		cp = gO
		cq = gN
		goto cm
	}
cl:
	m.G0 = D + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(cm)
	jp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jp
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u7
	Fn1490(m, b+4352, b+1168, 1069064, b+1152)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
co:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto P
	}
	qX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(qX-(b+4352)) < 131073 {
		goto P
	}
	Fn937(m, b+4352)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
P:
	gP = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(gP<<1)+uint32(_consts[9]))))
	cr = gP * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[10])))
	qZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[11])))
	if uint32(qZ) <= uint32(a6) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[10]))) = a6 + gQ
	q0 = *(*int32)(unsafe.Add(a, _consts[12]))
	q1 = 37
	*(*uint8)(unsafe.Add(a, uint32(q0+int32(uint32(a6)>>4)))) = uint8(q1)
	t = a6
cq:
	q3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(q3+t))) = c
	a7 = t + 32
	gR = 0
cr:
	gS = 0
	q4 = *(*int32)(unsafe.Add(a, _consts[3]))
	gT = q4 + a7
	*(*uint8)(unsafe.Add(a, uint32(gT+-16))) = uint8(gS)
	jr = 0
	*(*int64)(unsafe.Add(a, uint32(gT+-24))) = jr
	q5 = *(*int32)(unsafe.Add(a, _consts[3]))
	gU = q5 + a7
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(gS)
	*(*int64)(unsafe.Add(a, uint32(gU+-8))) = jr
	gV = gR + 2
	if 2 != gV {
		a7 = a7 + 32
		gR = gV
		goto cr
	}
	q6 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(q6+t)+4)) = 2
	a8 = e + t
	*(*uint8)(unsafe.Add(a, uint32(a8)+32)) = uint8(jq)
	*(*float64)(unsafe.Add(a, uint32(a8)+24)) = kz
	if uint32(base.I32_wrap_i64(jq)) < 3 {
		goto l
	}
	q7 = 0
	gW = *(*int32)(unsafe.Add(a, _consts[30]))
	if gW == q7 {
		goto l
	}
	if uint32(t) < uint32(gW) {
		goto cs
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[32]))
	gX = int32(uint32(t) >> 5)
	gY = q8 + gX&134217472 + gX&224
	u8 = *(*int64)(unsafe.Add(a, uint32(gY)))
	u9 = *(*int64)(unsafe.Add(a, uint32(gY)+16))
	if u8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(t)>>4)))%64))&(u9^-1) == 0 {
		goto l
	}
cs:
	q9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ra = 1
	*(*uint8)(unsafe.Add(a, uint32(q9+int32(uint32(t)>>9)))) = uint8(ra)
l:
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(a8)+16)) = uint8(gZ)
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 0
	g0 = Fn2518(m, gZ, 6)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, _consts[3]))
	g1 = g0 + rb
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g1))) = k
	rc = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(rc)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(g0)
	rd = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if g2 == rd {
		goto Q
	}
	if uint32(c) < uint32(g2) {
		goto ct
	}
	re = *(*int32)(unsafe.Add(a, _consts[32]))
	g3 = int32(uint32(c) >> 5)
	g4 = re + g3&134217472 + g3&224
	va = *(*int64)(unsafe.Add(a, uint32(g4)))
	vb = *(*int64)(unsafe.Add(a, uint32(g4)+16))
	if va&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vb^-1) == 0 {
		goto Q
	}
ct:
	rf = *(*int32)(unsafe.Add(a, _consts[31]))
	rg = 1
	*(*uint8)(unsafe.Add(a, uint32(rf+int32(uint32(c)>>9)))) = uint8(rg)
Q:
	rh = 0
	g5 = Fn2518(m, rh, 6)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, _consts[3]))
	g6 = g5 + ri
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g6))) = f + 883
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	kA = base.F64_convert_i32_u(g5)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = kA
	rj = 2
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(g7<<1)+uint32(_consts[9]))))
	cs = g7 * 12
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[10])))
	rk = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[11])))
	if uint32(rk) <= uint32(a9) {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[10]))) = a9 + g8
	rl = *(*int32)(unsafe.Add(a, _consts[12]))
	rm = 7
	*(*uint8)(unsafe.Add(a, uint32(rl+int32(uint32(a9)>>4)))) = uint8(rm)
	ba = a9
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(ba)
	ro = 0
	rp = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = rp + ba
	*(*uint16)(unsafe.Add(a, uint32(bb)+2)) = uint16(rj)
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(ro)
	*(*int64)(unsafe.Add(a, uint32(bb)+4)) = 65536
	g9 = ba + 16
	ha = 2147483647
	if uint32(g9) < uint32(ha) {
		goto cw
	}
	hb = ha
cx:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = hb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = vd
	kB = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bc = e + base.I32_trunc_sat_f64_u(kB)
	rq = 6
	*(*uint8)(unsafe.Add(a, uint32(bc)+16)) = uint8(rq)
	*(*float64)(unsafe.Add(a, uint32(bc)+24)) = kA
	rr = 1
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(rr)
	hc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if hc != 0 {
		goto cy
	}
	rs = 0
	rt = m.G0
	E = rt - 32
	m.G0 = E
	ru = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[55])))
	ct = Fn2609(m, U, U)
	a = m.M
	hd = U << 3
	if hd == rs {
		goto cz
	}
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	rv = *(*int32)(unsafe.Add(a, uint32(cu+ct)+4))
	base.MemoryCopy(m, cu+rv, cu+106408, hd)
cz:
	if U < 1 {
		goto cA
	}
	rw = 0
	rx = *(*int32)(unsafe.Add(a, _consts[3]))
	cv = 106408
	cw = rw
	cx = rx
cB:
	js = *(*int64)(unsafe.Add(a, uint32(cx+cv)))
	if js&-8796093022208 != -1618481116086272 {
		he = cx
		goto cC
	}
	ry = Fn2618(m, base.I32_wrap_i64(js))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = base.F64_convert_i32_u(ry)
	jt = 72
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = jt
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = jt
	ve = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = ve
	Fn2615(m, ct, cw, E)
	a = m.M
	rz = *(*int32)(unsafe.Add(a, _consts[3]))
	he = rz
cC:
	hf = cw + 1
	if U != hf {
		cv = cv + 8
		cw = hf
		cx = he
		goto cB
	}
cA:
	m.G0 = E + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ct)
	ju = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ju
	vf = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = vh
	Fn1490(m, b+4352, b+1136, 1069136, b+1120)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
cD:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 33030144 <= uint32(b+4352) {
		goto R
	}
	rB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(rB-(b+4352)) < 131073 {
		goto R
	}
	Fn937(m, b+4352)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
R:
	hg = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(hg<<1)+uint32(_consts[9]))))
	cy = hg * 12
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[10])))
	rD = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[11])))
	if uint32(rD) <= uint32(bd) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[10]))) = bd + hh
	rE = *(*int32)(unsafe.Add(a, _consts[12]))
	rF = 37
	*(*uint8)(unsafe.Add(a, uint32(rE+int32(uint32(bd)>>4)))) = uint8(rF)
	u = bd
cF:
	rH = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(rH+u))) = c
	be = u + 32
	hi = 0
cG:
	hj = 0
	rI = *(*int32)(unsafe.Add(a, _consts[3]))
	hk = rI + be
	*(*uint8)(unsafe.Add(a, uint32(hk+-16))) = uint8(hj)
	jw = 0
	*(*int64)(unsafe.Add(a, uint32(hk+-24))) = jw
	rJ = *(*int32)(unsafe.Add(a, _consts[3]))
	hl = rJ + be
	*(*uint8)(unsafe.Add(a, uint32(hl))) = uint8(hj)
	*(*int64)(unsafe.Add(a, uint32(hl+-8))) = jw
	hm = hi + 2
	if 2 != hm {
		be = be + 32
		hi = hm
		goto cG
	}
	rK = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(rK+u)+4)) = 2
	bf = e + u
	*(*uint8)(unsafe.Add(a, uint32(bf)+32)) = uint8(jv)
	*(*float64)(unsafe.Add(a, uint32(bf)+24)) = kB
	if uint32(base.I32_wrap_i64(jv)) < 3 {
		goto m
	}
	rL = 0
	hn = *(*int32)(unsafe.Add(a, _consts[30]))
	if hn == rL {
		goto m
	}
	if uint32(u) < uint32(hn) {
		goto cH
	}
	rM = *(*int32)(unsafe.Add(a, _consts[32]))
	ho = int32(uint32(u) >> 5)
	hp = rM + ho&134217472 + ho&224
	vi = *(*int64)(unsafe.Add(a, uint32(hp)))
	vj = *(*int64)(unsafe.Add(a, uint32(hp)+16))
	if vi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(vj^-1) == 0 {
		goto m
	}
cH:
	rN = *(*int32)(unsafe.Add(a, _consts[31]))
	rO = 1
	*(*uint8)(unsafe.Add(a, uint32(rN+int32(uint32(u)>>9)))) = uint8(rO)
m:
	hq = 0
	*(*uint8)(unsafe.Add(a, uint32(bf)+16)) = uint8(hq)
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 0
	hr = Fn2518(m, hq, 6)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, _consts[3]))
	hs = hr + rP
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(hs))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 6
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(hr)
	vk = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = vl
	Fn1727(m, b+2288, b+1104, b+1088)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = F
	vm = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = vn
	Fn592(m, b+4352, c, b+1072, b+1056, b+1040)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	w7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(jx)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = w7
	if uint32(base.I32_wrap_i64(jx)) < 3 {
		goto n
	}
	rS = 0
	ht = *(*int32)(unsafe.Add(a, _consts[30]))
	if ht == rS {
		goto n
	}
	if uint32(c) < uint32(ht) {
		goto cI
	}
	rT = *(*int32)(unsafe.Add(a, _consts[32]))
	hu = int32(uint32(c) >> 5)
	hv = rT + hu&134217472 + hu&224
	vo = *(*int64)(unsafe.Add(a, uint32(hv)))
	vp = *(*int64)(unsafe.Add(a, uint32(hv)+16))
	if vo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vp^-1) == 0 {
		goto n
	}
cI:
	rU = *(*int32)(unsafe.Add(a, _consts[31]))
	rV = 1
	*(*uint8)(unsafe.Add(a, uint32(rU+int32(uint32(c)>>9)))) = uint8(rV)
n:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bm
	vq = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = vr
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bm
	Fn1727(m, b+4352, b+1024, b+1008)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jz
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jy
	Fn592(m, b+2208, c, b+992, b+976, b+960)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	w8 = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = w8
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(jA)
	if uint32(base.I32_wrap_i64(jA)) < 3 {
		goto o
	}
	rY = 0
	hw = *(*int32)(unsafe.Add(a, _consts[30]))
	if hw == rY {
		goto o
	}
	if uint32(c) < uint32(hw) {
		goto cJ
	}
	rZ = *(*int32)(unsafe.Add(a, _consts[32]))
	hx = int32(uint32(c) >> 5)
	hy = rZ + hx&134217472 + hx&224
	vs = *(*int64)(unsafe.Add(a, uint32(hy)))
	vt = *(*int64)(unsafe.Add(a, uint32(hy)+16))
	if vs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vt^-1) == 0 {
		goto o
	}
cJ:
	r0 = *(*int32)(unsafe.Add(a, _consts[31]))
	r1 = 1
	*(*uint8)(unsafe.Add(a, uint32(r0+int32(uint32(c)>>9)))) = uint8(r1)
o:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bn
	vu = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = vv
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bn
	Fn1727(m, b+4352, b+944, b+928)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jC
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jB
	Fn592(m, b+4352, c, b+912, b+896, b+880)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	w9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(jD)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = w9
	if uint32(base.I32_wrap_i64(jD)) < 3 {
		goto p
	}
	r4 = 0
	hz = *(*int32)(unsafe.Add(a, _consts[30]))
	if hz == r4 {
		goto p
	}
	if uint32(c) < uint32(hz) {
		goto cK
	}
	r5 = *(*int32)(unsafe.Add(a, _consts[32]))
	hA = int32(uint32(c) >> 5)
	hB = r5 + hA&134217472 + hA&224
	vw = *(*int64)(unsafe.Add(a, uint32(hB)))
	vx = *(*int64)(unsafe.Add(a, uint32(hB)+16))
	if vw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vx^-1) == 0 {
		goto p
	}
cK:
	r6 = *(*int32)(unsafe.Add(a, _consts[31]))
	r7 = 1
	*(*uint8)(unsafe.Add(a, uint32(r6+int32(uint32(c)>>9)))) = uint8(r7)
p:
	hC = 0
	hD = Fn2518(m, hC, 6)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, _consts[3]))
	hE = hD + r8
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = hC
	*(*int32)(unsafe.Add(a, uint32(hE))) = f + 904
	kC = base.F64_convert_i32_u(hD)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = kC
	jE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jE
	vy = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = vy
	Fn2649(m, b+4352, b+864, 328, 1317248)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = vC
	Fn2649(m, b+4352, b+848, 70160, 1317320)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jF
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = vD
	if base.I32_wrap_i64(jF) != 7 {
		goto S
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(jG+-1) {
		goto cL
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	kE = float64(0)
	if base.F64_gt(kD, kE)|base.F64_lt(kD, kE) != 1 {
		goto q
	}
S:
	vI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = vJ
	V = b + 1776
	cz = b + 816
	sd = m.G0
	i = sd - 48
	m.G0 = i
	hF = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if hF == 6 {
		goto cM
	}
	if hF != 33 {
		goto cN
	}
	se = 0
	hG = *(*int32)(unsafe.Add(a, _consts[3]))
	xa = *(*float64)(unsafe.Add(a, uint32(cz)))
	cA = hG + base.I32_trunc_sat_f64_u(xa)
	sf = *(*int32)(unsafe.Add(a, uint32(cA)))
	if sf == se {
		goto cO
	}
	sg = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if sg != 0 {
		goto cP
	}
cO:
	jJ = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = jJ
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = jJ
b:
	jL = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = jM
	*(*int64)(unsafe.Add(a, uint32(i))) = jM
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = jL
	Fn1255(m, V, i)
	a = m.M
T:
	m.G0 = i + 48
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(jN+-1) {
		goto cQ
	}
	kF = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	kG = float64(0)
	if base.F64_gt(kF, kG)|base.F64_lt(kF, kG) == 1 {
		goto U
	}
V:
	Fn2538(m, 42, 106512)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
aa:
	kQ = Fn2540(m, cF, 37)
	a = m.M
	c = kQ
	goto ab
ak:
	lF = Fn2540(m, dd, 7)
	a = m.M
	Z = lF
	goto al
am:
	dg = de
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(dh)
	goto at
au:
	lY = Fn2540(m, dm, 37)
	a = m.M
	j = lY
	goto av
az:
	mk = Fn2540(m, dE, 7)
	a = m.M
	ag = mk
	goto aA
aB:
	dH = dF
	goto aC
aD:
	*(*uint16)(unsafe.Add(a, uint32(ai)+6)) = uint16(dI)
	goto aI
aJ:
	mD = Fn2540(m, dN, 37)
	a = m.M
	l = mD
	goto aK
aO:
	mX = Fn2540(m, d6, 7)
	a = m.M
	an = mX
	goto aP
aQ:
	d9 = d7
	goto aR
aS:
	*(*uint16)(unsafe.Add(a, uint32(ap)+6)) = uint16(ea)
	goto aX
aY:
	ng = Fn2540(m, ef, 37)
	a = m.M
	n = ng
	goto aZ
a3:
	nB = Fn2540(m, ex, 7)
	a = m.M
	au = nB
	goto a4
a5:
	eA = ey
	goto a6
a7:
	*(*uint16)(unsafe.Add(a, uint32(aw)+6)) = uint16(eB)
	goto bc
bd:
	nU = Fn2540(m, eG, 37)
	a = m.M
	o = nU
	goto be
bi:
	of = Fn2540(m, eY, 7)
	a = m.M
	aB = of
	goto bj
bk:
	e1 = eZ
	goto bl
bm:
	*(*uint16)(unsafe.Add(a, uint32(aD)+6)) = uint16(e2)
	goto br
bs:
	oy = Fn2540(m, e7, 37)
	a = m.M
	p = oy
	goto bt
bx:
	oT = Fn2540(m, fp, 7)
	a = m.M
	aI = oT
	goto by
bz:
	fs = fq
	goto bA
bB:
	*(*uint16)(unsafe.Add(a, uint32(aK)+6)) = uint16(ft)
	goto bG
bH:
	pc = Fn2540(m, fy, 37)
	a = m.M
	q = pc
	goto bI
bM:
	px = Fn2540(m, fQ, 7)
	a = m.M
	aP = px
	goto bN
bO:
	fT = fR
	goto bP
bQ:
	*(*uint16)(unsafe.Add(a, uint32(aR)+6)) = uint16(fU)
	goto bV
bW:
	pQ = Fn2540(m, fZ, 37)
	a = m.M
	r = pQ
	goto bX
b1:
	qb = Fn2540(m, gh, 7)
	a = m.M
	aW = qb
	goto b2
b3:
	gk = gi
	goto b4
b5:
	*(*uint16)(unsafe.Add(a, uint32(aY)+6)) = uint16(gl)
	goto ca
cb:
	qu = Fn2540(m, gr, 37)
	a = m.M
	s = qu
	goto cc
cf:
	qJ = Fn2540(m, gH, 7)
	a = m.M
	a3 = qJ
	goto cg
ch:
	gK = gI
	goto ci
cj:
	*(*uint16)(unsafe.Add(a, uint32(a5)+6)) = uint16(gL)
	goto co
cp:
	q2 = Fn2540(m, gQ, 37)
	a = m.M
	t = q2
	goto cq
cu:
	rn = Fn2540(m, g8, 7)
	a = m.M
	ba = rn
	goto cv
cw:
	hb = g9
	goto cx
cy:
	*(*uint16)(unsafe.Add(a, uint32(bc)+6)) = uint16(hc)
	goto cD
cE:
	rG = Fn2540(m, hh, 37)
	a = m.M
	u = rG
	goto cF
r:
	Fn2538(m, 42, 106568)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	jP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jP
	jQ = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jQ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jP
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v3
	Fn1550(m, b+4352, b+640, b+624, b+608, 0)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	hJ = 0
	hK = Fn2518(m, hJ, 6)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, _consts[3]))
	hL = hK + sr
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = hJ
	*(*int32)(unsafe.Add(a, uint32(hL))) = f + 884
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(hK)
	jR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jR
	jS = 4681016823628431360
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jS
	jT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jT
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v6
	Fn1298(m, b+4352, b+592, b+576, b+560)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	hM = 0
	hN = Fn2518(m, hM, 6)
	a = m.M
	st = *(*int32)(unsafe.Add(a, _consts[3]))
	hO = hN + st
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(hO))) = f + 885
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(hN)
	jU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jU
	jV = 4679612747279761408
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jV
	jW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jW
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v9
	Fn1298(m, b+4352, b+544, b+528, b+512)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(sv)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = kC
	sw = 0
	hP = *(*int32)(unsafe.Add(a, _consts[30]))
	if hP == sw {
		goto X
	}
	if uint32(c) < uint32(hP) {
		goto cR
	}
	sx = *(*int32)(unsafe.Add(a, _consts[32]))
	hQ = int32(uint32(c) >> 5)
	hR = sx + hQ&134217472 + hQ&224
	wa = *(*int64)(unsafe.Add(a, uint32(hR)))
	wb = *(*int64)(unsafe.Add(a, uint32(hR)+16))
	if wa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(wb^-1) == 0 {
		goto X
	}
cR:
	sy = *(*int32)(unsafe.Add(a, _consts[31]))
	sz = 1
	*(*uint8)(unsafe.Add(a, uint32(sy+int32(uint32(c)>>9)))) = uint8(sz)
X:
	sA = 0
	hS = Fn2518(m, sA, 6)
	a = m.M
	sB = *(*int32)(unsafe.Add(a, _consts[3]))
	hT = hS + sB
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hT))) = f + 886
	sC = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(sC)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = base.F64_convert_i32_u(hS)
	sD = 0
	hU = *(*int32)(unsafe.Add(a, _consts[30]))
	if hU == sD {
		goto Y
	}
	if uint32(c) < uint32(hU) {
		goto cS
	}
	sE = *(*int32)(unsafe.Add(a, _consts[32]))
	hV = int32(uint32(c) >> 5)
	hW = sE + hV&134217472 + hV&224
	wc = *(*int64)(unsafe.Add(a, uint32(hW)))
	wd = *(*int64)(unsafe.Add(a, uint32(hW)+16))
	if wc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(wd^-1) == 0 {
		goto Y
	}
cS:
	sF = *(*int32)(unsafe.Add(a, _consts[31]))
	sG = 1
	*(*uint8)(unsafe.Add(a, uint32(sF+int32(uint32(c)>>9)))) = uint8(sG)
Y:
	we = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = we
	sH = 0
	wf = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = wf
	hX = Fn2518(m, sH, 6)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, _consts[3]))
	hY = hX + sI
	*(*int32)(unsafe.Add(a, uint32(hY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hY))) = f + 887
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(hX)
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if sJ == 0 {
		goto cT
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = wj
	Fn1565(m, b+4352, b+496, 106832, b+480, 1318328, 1)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = wl
	sL = 20
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ<<1)+uint32(_consts[9]))))
	cB = hZ * 12
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[10])))
	sM = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[11])))
	if uint32(sM) <= uint32(bg) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[10]))) = bg + h0
	sN = *(*int32)(unsafe.Add(a, _consts[12]))
	sO = 72
	*(*uint8)(unsafe.Add(a, uint32(sN+int32(uint32(bg)>>4)))) = uint8(sO)
	g = bg
cV:
	h1 = 0
	sQ = *(*int32)(unsafe.Add(a, _consts[3]))
	bh = sQ + g
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = h1
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = sL
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(bh))) = h1
	h2 = 0
	h3 = Fn2518(m, h2, 6)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, _consts[3]))
	h4 = h3 + sR
	*(*int32)(unsafe.Add(a, uint32(h4)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(h4))) = f + 888
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(h3)
	jX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jX
	wm = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = wm
	h5 = 0
	Fn2615(m, g, h5, b+464)
	a = m.M
	h6 = Fn2518(m, h5, 6)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, _consts[3]))
	h7 = h6 + sS
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h7))) = f + 889
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(h6)
	jY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jY
	wn = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = wn
	Fn2615(m, g, 1, b+448)
	a = m.M
	sT = 0
	h8 = Fn2518(m, sT, 6)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, _consts[3]))
	h9 = h8 + sU
	*(*int32)(unsafe.Add(a, uint32(h9)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h9))) = f + 891
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(h8)
	jZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jZ
	wo = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = wo
	Fn2615(m, g, 2, b+432)
	a = m.M
	sV = 0
	ia = Fn2518(m, sV, 6)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, _consts[3]))
	ib = ia + sW
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ib))) = f + 892
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(ia)
	j0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j0
	wp = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = wp
	Fn2615(m, g, 3, b+416)
	a = m.M
	wq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = wr
	Fn2649(m, b+4352, b+400, 71528, 1318832)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j1
	Fn2615(m, g, 4, b+384)
	a = m.M
	ws = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = wt
	Fn2649(m, b+4352, b+368, 71400, 1318904)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j3
	Fn2615(m, g, 5, b+352)
	a = m.M
	wu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wv
	Fn2649(m, b+4352, b+336, 71504, 1318976)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j5
	Fn2615(m, g, 6, b+320)
	a = m.M
	ww = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = wx
	Fn2649(m, b+2144, b+304, 71336, 1319048)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	wy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = wz
	Fn2615(m, g, 7, b+288)
	a = m.M
	wA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = wB
	Fn2649(m, b+2128, b+272, 70616, 1319120)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = wD
	Fn2615(m, g, 8, b+256)
	a = m.M
	wE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wF
	Fn2649(m, b+2112, b+240, 71440, 1319192)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	wG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wH
	Fn2615(m, g, 9, b+224)
	a = m.M
	s3 = 0
	ic = Fn2518(m, s3, 6)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, _consts[3]))
	id = ic + s4
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(id))) = f + 893
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(ic)
	j7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j7
	wI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = wI
	Fn2615(m, g, 10, b+208)
	a = m.M
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	Fn2615(m, g, 11, b+192)
	a = m.M
	ie = 0
	ig = Fn2518(m, ie, 6)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, _consts[3]))
	ih = ig + s5
	*(*int32)(unsafe.Add(a, uint32(ih)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(ih))) = f + 894
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(ig)
	j8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j8
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = wJ
	Fn2615(m, g, 12, b+176)
	a = m.M
	ii = 0
	ij = Fn2518(m, ii, 6)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, _consts[3]))
	ik = ij + s6
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = ii
	*(*int32)(unsafe.Add(a, uint32(ik))) = f + 896
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(ij)
	j9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j9
	wK = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = wK
	Fn2615(m, g, 13, b+160)
	a = m.M
	il = 0
	im = Fn2518(m, il, 6)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, _consts[3]))
	in = im + s7
	*(*int32)(unsafe.Add(a, uint32(in)+4)) = il
	*(*int32)(unsafe.Add(a, uint32(in))) = f + 897
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(im)
	ka = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ka
	wL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wL
	Fn2615(m, g, 14, b+144)
	a = m.M
	s8 = 0
	io = Fn2518(m, s8, 6)
	a = m.M
	s9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ip = io + s9
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ip))) = f + 898
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(io)
	kb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kb
	wM = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wM
	Fn2615(m, g, 15, b+128)
	a = m.M
	ta = 0
	iq = Fn2518(m, ta, 6)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, _consts[3]))
	ir = iq + tb
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ir))) = f + 899
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(iq)
	kc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kc
	wN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = wN
	Fn2615(m, g, 16, b+112)
	a = m.M
	tc = 0
	is = Fn2518(m, tc, 6)
	a = m.M
	td = *(*int32)(unsafe.Add(a, _consts[3]))
	it = is + td
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(it))) = f + 900
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(is)
	kd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kd
	wO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = wO
	Fn2615(m, g, 17, b+96)
	a = m.M
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn2615(m, g, 18, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn2615(m, g, 19, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(g)
	te = *(*int32)(unsafe.Add(a, _consts[56]))
	if te == 0 {
		goto cW
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = wQ
	wR = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wR
	wS = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wS
	Fn1565(m, b+4352, b+48, 106872, b+32, 1319624, 1)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = wU
	tg = 2
	iu = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(iu<<1)+uint32(_consts[9]))))
	cC = iu * 12
	bi = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[10])))
	th = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[11])))
	if uint32(th) <= uint32(bi) {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[10]))) = bi + iv
	ti = *(*int32)(unsafe.Add(a, _consts[12]))
	tj = 7
	*(*uint8)(unsafe.Add(a, uint32(ti+int32(uint32(bi)>>4)))) = uint8(tj)
	bj = bi
cY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(bj)
	tl = 0
	tm = *(*int32)(unsafe.Add(a, _consts[3]))
	bk = tm + bj
	*(*uint16)(unsafe.Add(a, uint32(bk)+2)) = uint16(tg)
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(tl)
	*(*int64)(unsafe.Add(a, uint32(bk)+4)) = 65536
	iw = bj + 16
	ix = 2147483647
	if uint32(iw) < uint32(ix) {
		goto cZ
	}
	iy = ix
c0:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = iy
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cD
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = wV
	xc = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(cD)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = xc
	if uint32(base.I32_wrap_i64(cD)) < 3 {
		goto s
	}
	tn = 0
	iz = *(*int32)(unsafe.Add(a, _consts[30]))
	if iz == tn {
		goto s
	}
	if uint32(c) < uint32(iz) {
		goto c1
	}
	to = *(*int32)(unsafe.Add(a, _consts[32]))
	iA = int32(uint32(c) >> 5)
	iB = to + iA&134217472 + iA&224
	wW = *(*int64)(unsafe.Add(a, uint32(iB)))
	wX = *(*int64)(unsafe.Add(a, uint32(iB)+16))
	if wW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(wX^-1) == 0 {
		goto s
	}
c1:
	tp = *(*int32)(unsafe.Add(a, _consts[31]))
	tq = 1
	*(*uint8)(unsafe.Add(a, uint32(tp+int32(uint32(c)>>9)))) = uint8(tq)
s:
	wY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = wZ
	tr = 0
	iC = Fn2518(m, tr, 6)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, _consts[3]))
	iD = iC + ts
	*(*int32)(unsafe.Add(a, uint32(iD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(iD))) = f + 901
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(iC)
	ke = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ke
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w0
	xd = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	Fn2615(m, base.I32_trunc_sat_f64_u(xd), 11, b+16)
	a = m.M
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = w4
	tt = 0
	iE = Fn2518(m, tt, 6)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, _consts[3]))
	iF = iE + tu
	*(*int32)(unsafe.Add(a, uint32(iF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(iF))) = f + 902
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(iE)
	kf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kf
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b))) = w5
	xe = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	Fn2615(m, base.I32_trunc_sat_f64_u(xe), 18, b)
	a = m.M
	kg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kg
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	m.G0 = b + 6400
	return
q:
	jH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jH
	jI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jI
	vG = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = vH
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jH
	Fn1182(m, b+4352, b+672, b+656)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	goto W
cL:
	if jG == 0 {
		goto q
	}
	vE = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vF
	sb = Fn2524(m, b+832)
	a = m.M
	if sb != 0 {
		goto S
	}
	goto q
cM:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	si = *(*int32)(unsafe.Add(a, _consts[3]))
	xb = *(*float64)(unsafe.Add(a, uint32(cz)))
	sj = *(*int32)(unsafe.Add(a, uint32(si+base.I32_trunc_sat_f64_u(xb))))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj)+uint32(_consts[59]))))
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(int32(uint32(sk)>>4) & 1)
	goto T
cN:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	goto T
cP:
	sh = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	J = *(*int64)(unsafe.Add(a, uint32(hG+sh)))
	if J == 0 {
		jK = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = jK
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = jK
		goto b
	}
	if !(18444492273895866367 < uint64(J)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = J
		goto b
	}
	if J&4398046511104 != 0 {
		Fn2519(m, i+32, J)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto b
U:
	vM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = vN
	Fn2649(m, b+2176, b+784, 328, 1317392)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	vO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = vP
	hH = b + 1760
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = 2
	hI = *(*int32)(unsafe.Add(a, uint32(b+768)+8))
	*(*float64)(unsafe.Add(a, uint32(hH))) = base.F64_convert_i32_u(base.B2i32(5 < hI) & base.B2i32(hI&-129 != 67))
	jO = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(jO+-1) {
		goto c2
	}
	kH = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	kI = float64(0)
	if base.F64_gt(kH, kI)|base.F64_lt(kH, kI) == 1 {
		goto Z
	}
	goto r
cQ:
	if jN == 0 {
		goto V
	}
	vK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = vL
	sl = Fn2524(m, b+800)
	a = m.M
	if sl == 0 {
		goto V
	}
	goto U
Z:
	vS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = vV
	Fn1182(m, b+4352, b+736, b+720)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	vW = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = vZ
	Fn1182(m, b+4352, b+704, b+688)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	goto W
c2:
	if jO == 0 {
		goto r
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = vR
	sn = Fn2524(m, b+752)
	a = m.M
	if sn == 0 {
		goto r
	}
	goto Z
cW:
	Fn2538(m, 42, 67144)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	Fn2538(m, 42, 67144)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	sP = Fn2540(m, h0, 72)
	a = m.M
	g = sP
	goto cV
cX:
	tk = Fn2540(m, iv, 7)
	a = m.M
	bj = tk
	goto cY
cZ:
	iy = iw
	goto c0
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var gh, b, gi, gj, z, c, O, gk, J, gl, gm, gn, bo, bp, bq, av int32
	var P, gp, gq, gr, K, Q, br, gs, bs, gt, aw, bt, bu, gu, gv, bv int32
	var gw, gx, gy, gz, ax, gA, gB, gC, bw, bx, gD, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, by, bz, bA, ay, R, gN, gO, gP, E, S, bB, gQ int32
	var bC, gR, az, bD, bE, gS, gT, bF, bG, gU, bH, gV, aA, bI, bJ, gW int32
	var bK, bL, gX, bM, gY, aB, bN, bO, gZ, bP, g0, bQ, bR, aC, T, g1 int32
	var g2, g3, g4, G, g5, bS, U, bT, bU, g6, bV, g7, aD, bW, bX, g8 int32
	var g9, bY, ha, hb, bZ, b0, hc, V, hd, b1, he, hf, hg, b2, b3, b4 int32
	var hh, b5, hi, b6, b7, aE, W, hj, hk, hl, hm, X, hn, ho, Y, b8 int32
	var b9, ca, Z, hp, hq, cb, hr, hs, A, ht, L, aF, cc, aG, hu, hv int32
	var hw, aH, aI, aJ, hx, hy, cd, ce, hz, hA, hB, hC, cf, hD, aK, cg int32
	var ch, hE, ci, hF, aL, cj, ck, hG, cl, hH, aM, cm, cn, hI, co, hJ int32
	var aN, cp, cq, hK, hL, hM, cr, hN, aO, cs, ct, hO, cu, hP, aP, cv int32
	var cw, hQ, cx, hR, aQ, cy, cz, hS, cA, hT, aR, cB, cC, hU, cD, cE int32
	var cF, aS, aa, hV, hW, hX, B, ab, cG, hY, cH, hZ, aT, cI, cJ, h0 int32
	var h1, cK, cL, h2, cM, h3, aU, cN, cO, h4, cP, cQ, h5, cR, h6, aV int32
	var cS, cT, h7, cU, cV, h8, cW, h9, aW, cX, cY, ia, cZ, ib, ic, id int32
	var ie, ig, c0, c1, c2, ih, ii, ij, ik, c3, c4, il, im, in, aX, aY int32
	var aZ, io, c5, c6, c7, a0, ac, ip, iq, ir, N, ad, c8, is, c9, it int32
	var a1, da, db, iu, iv, dc, iw, ix, iy int32
	var d, a2, dd, iz, iA, ae, iB, iC, iD, iE, de, df, dg, dh, di, dj int64
	var dk, af, dl, C, dm, dn, do, iF, f, iG, iH, iI, iJ, ag, iK, iL int64
	var dp, iM, iN, iO, iP, iQ, iR, iS, ah, iT, iU, iV, iW, iX, iY, dq int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, dr, i8, i9, ds, ja, jb, dt int64
	var jc, jd, du, dv, dw, dx, dy, dz, je, jf, jg, jh, ji, jj, jk, jl int64
	var dA, dB, dC, dD, dE, dF, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int64
	var dG, jw, jx, dH, dI, dJ, dK, dL, ai, dM, jy, jz, dN, dO, dP, dQ int64
	var dR, aj, dS, jA, jB, dT, dU, dV, dW, dX, ak, dY, dZ, d0, d1, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, d2, d3, d4, d5, d6, al int64
	var d7, am, d8, jN, jO, jP, jQ, jR, jS, jT, a3, jU, d9, jV, jW, jX int64
	var jY, a4, jZ, j0, j1, a5, j2, ea, eb, j3, j4, j5, j6, j7, a6, j8 int64
	var j9, ka, ec, kb, ed, ee, kc, ef, kd, ke, kf, kg, kh, eg, ki, kj int64
	var eh, kk, kl, ei, ej, ek, el, em, en, eo, ep, a7, eq, er, es, et int64
	var eu, a8, ev, ew, ex, ey, ez, a9, eA, eB, eC, eD, eE, ba, km, kn int64
	var ko, kp, kq, kr, ks, kt, eF, eG, eH, eI, eJ, eK, bb, eL, eM, eN int64
	var eO, eP, bc, eQ, eR, eS, eT, eU, bd, eV, eW, eX, eY, eZ, be, ku int64
	var kv, kw, kx, ky, kz, kA, kB, e0, e1, e2, e3, e4, an, e5, kC, kD int64
	var e6, e7, e8, e9, fa, ao, fb, kE, kF, fc, fd, fe, ff, fg, ap, fh int64
	var kG, kH, fi, fj, fk, fl, fm, aq, fn, fo, fp, fq, kI, kJ, kK, kL int64
	var kM, kN, kO, fr, fs, kP, kQ, kR, kS, kT, kU, ft, kV, kW, fu, kX int64
	var kY, fv, kZ, k0, k1, fw, k2, k3, k4, k5, k6, fx, k7, k8, bf, k9 int64
	var la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int64
	var fy, fz, fA, fB, fC, fD, fE, ar, fF, D, fG, fH, fI, lq, fJ, fK int64
	var g, lr, ls int64
	var h, e, as, fL, lt, i, lu, lv, fM, fN, bg, fO, at, au, bh, bi float64
	var lw, lx, fP, fQ, j, k, l, n, fR, fS, bj, fT, fU, fV, ly, fW float64
	var fX, fY, H, fZ, bk, f0, f1, f2, bl, lz, lA, f3, f4, o, p, q float64
	var r, s, t, u, v, w, x, f5, f6, I, f7, bm, f8, lB, f9, ga float64
	var gb, lC, F, gc, bn, gd, ge, gf, gg, lD, y float64
	gh = m.G0
	b = gh - 4688
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gi-(b+2624)) < 131073 {
		goto z
	}
	Fn937(m, b+2624)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
z:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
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
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	c = z + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = e
	a2 = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a2
	Fn325(m, b+2576, l1)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	as = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = as
	dd = base.I64_extend_i32_u(J) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = dd
	if 1 < uint32((J+-1)&255) {
		goto ax
	}
	fL = float64(0)
	if base.F64_gt(as, fL)|base.F64_lt(as, fL) == 1 {
		goto A
	}
B:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ag
	iK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ag
	Fn1727(m, l6, b+1488, b+1472)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
ay:
	dp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	lu = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = lu
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iM
	lv = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = lv
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = base.I64_extend_i32_u(ax) & 255
	if 1 < uint32((ax+-1)&255) {
		goto az
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	fN = float64(0)
	if base.F64_gt(fM, fN)|base.F64_lt(fM, fN) != 1 {
		goto c
	}
C:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iS
	Fn2649(m, b+2512, b+1440, 87736, 1277144)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ah
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iY
	Fn1723(m, b+2208, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(dq+-1) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	bg = float64(0)
	fO = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	bw = base.F64_gt(fO, bg) | base.F64_lt(fO, bg)
	if bw != 0 {
		goto aB
	}
	at = float64(1)
aC:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = at
	if bw == 0 {
		bh = at
		goto d
	}
	bi = at
D:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i6
	Fn2649(m, b+2592, b+1312, 88616, 1277288)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	dr = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i8
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	i9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = i9
	lw = *(*float64)(unsafe.Add(a, uint32(c)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = lw
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = h
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ds
	lx = *(*float64)(unsafe.Add(a, uint32(c)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = lx
	if ds != 6 {
		goto aD
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jb
	Fn1541(m, b+2176, b+1184)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(dt+-1) {
		goto aE
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto E
	}
F:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bz = 72
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[9]))))
	ay = by * 12
	R = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[10])))
	gN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[11])))
	if uint32(gN) <= uint32(R) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[10]))) = R + bA
	gO = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(gO+int32(uint32(R)>>4)))) = uint8(bz)
	E = R
aG:
	S = z + E
	dG = 3
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jx
	bB = b + 1040
	j = *(*float64)(unsafe.Add(a, uint32(bB)))
	dH = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	dI = dH + -1
	if uint64(dG) < uint64(dI) {
		goto e
	}
	switch base.I32_wrap_i64(dI) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aH
	}
	dJ = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dJ) {
		goto aI
	}
	dK = dJ
aJ:
	ai = dK
G:
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[3]))
	bF = gT + E
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	if ai == 0 {
		goto aK
	}
	dM = ai
aL:
	*(*int64)(unsafe.Add(a, uint32(bF+gS)+16)) = dM
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jz
	bG = b + 1024
	k = *(*float64)(unsafe.Add(a, uint32(bG)))
	dN = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	dO = dN + -1
	if 3 < uint64(dO) {
		goto f
	}
	switch base.I32_wrap_i64(dO) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aM
	}
	dP = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dP) {
		goto aN
	}
	dQ = dP
aO:
	aj = dQ
H:
	gW = *(*int32)(unsafe.Add(a, _consts[3]))
	bK = gW + E
	*(*int32)(unsafe.Add(a, uint32(bK))) = 2
	if aj == 0 {
		goto aP
	}
	dS = aj
aQ:
	*(*int64)(unsafe.Add(a, uint32(bK+8)+16)) = dS
	jA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jB
	bL = b + 1008
	l = *(*float64)(unsafe.Add(a, uint32(bL)))
	dT = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	dU = dT + -1
	if 3 < uint64(dU) {
		goto g
	}
	switch base.I32_wrap_i64(dU) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aR
	}
	dV = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dV) {
		goto aS
	}
	dW = dV
aT:
	ak = dW
I:
	gZ = *(*int32)(unsafe.Add(a, _consts[3]))
	bP = gZ + E
	*(*int32)(unsafe.Add(a, uint32(bP))) = 3
	if ak == 0 {
		goto aU
	}
	dY = ak
aV:
	*(*int64)(unsafe.Add(a, uint32(bP+16)+16)) = dY
	*(*int32)(unsafe.Add(a, uint32(S))) = 3
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dZ
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(E)
	d0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d0
	d1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d1
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dZ
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jE
	Fn1172(m, b+4672, b+992, b+976, b+960)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jG
aW:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jI
aX:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jK
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<1)+uint32(_consts[9]))))
	aC = bQ * 12
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[11])))
	if uint32(g1) <= uint32(T) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10]))) = T + bR
	g2 = *(*int32)(unsafe.Add(a, _consts[12]))
	g3 = 72
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(T)>>4)))) = uint8(g3)
	G = T
aZ:
	g5 = 0
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	U = bS + G
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 4
	bT = G + 16
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	base.MemoryFill(m, bS+bT, int32(0), int32(32))
	jL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jM
	bU = b + 944
	n = *(*float64)(unsafe.Add(a, uint32(bU)))
	d2 = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	d3 = d2 + -1
	if 3 < uint64(d3) {
		goto h
	}
	switch base.I32_wrap_i64(d3) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto a0
	}
	d4 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(d4) {
		goto a1
	}
	d5 = d4
a2:
	al = d5
J:
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[3]))
	bY = g9 + G
	*(*int32)(unsafe.Add(a, uint32(bY))) = 1
	if al == 0 {
		goto a3
	}
	d7 = al
a4:
	*(*int64)(unsafe.Add(a, uint32(bY+g8)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(z+G))) = 1
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(G)
	d8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d8
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d8
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jR
	Fn1723(m, b+4672, b+928, b+912, b+896, b+880)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jT
	Fn2649(m, b+4672, b+864, 99840, 1277432)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a3
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jU
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fR = *(*float64)(unsafe.Add(a, uint32(l5)))
	fS = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if a3 != 1 {
		goto a5
	}
	V = base.B2i32(d9 != 1) | base.F64_ne(fS, fR)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	bj = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bj
	fT = float64(0)
	if base.F64_gt(bj, fT)|base.F64_lt(bj, fT) != 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bi
a6:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a4
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jZ
	if 1 < uint64(a4+-1) {
		goto a7
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	fV = float64(0)
	if base.F64_gt(fU, fV)|base.F64_lt(fU, fV) != 1 {
		goto j
	}
K:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a6
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l4))) = j8
	if 1 < uint64(a6+-1) {
		goto a8
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	f2 = float64(0)
	if base.F64_gt(f1, f2)|base.F64_lt(f1, f2) != 1 {
		goto k
	}
	bl = float64(9)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = bl
	ec = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ec
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kb
	b5 = b + 2544
	hi = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[9]))))
	aE = b6 * 12
	W = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10])))
	hj = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[11])))
	if uint32(hj) <= uint32(W) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10]))) = W + b7
	hk = *(*int32)(unsafe.Add(a, _consts[12]))
	hl = 7
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(W)>>4)))) = uint8(hl)
	X = W
ba:
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b5))) = base.F64_convert_i32_u(X)
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = ho + X
	*(*uint16)(unsafe.Add(a, uint32(Y)+2)) = uint16(hi)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(hn)
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = 65536
	b8 = X + 16
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto bb
	}
	ca = b9
bc:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ca
	lz = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	Z = z + base.I32_trunc_sat_f64_u(lz)
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(hp)
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = 0
	hq = 1
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(hq)
	cb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	if cb != 0 {
		goto bd
	}
	hr = 0
	hs = m.G0
	A = hs - 32
	m.G0 = A
	ht = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[64])))
	aF = Fn2609(m, L, L)
	a = m.M
	cc = L << 3
	if cc == hr {
		goto be
	}
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	hu = *(*int32)(unsafe.Add(a, uint32(aG+aF)+4))
	base.MemoryCopy(m, aG+hu, aG+100976, cc)
be:
	if L < 1 {
		goto bf
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = 100976
	aI = hv
	aJ = hw
bg:
	ed = *(*int64)(unsafe.Add(a, uint32(aJ+aH)))
	if ed&-8796093022208 != -1618481116086272 {
		cd = aJ
		goto bh
	}
	hx = Fn2618(m, base.I32_wrap_i64(ed))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(hx)
	ee = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = ee
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ee
	kc = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = kc
	Fn2615(m, aF, aI, A)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, _consts[3]))
	cd = hy
bh:
	ce = aI + 1
	if L != ce {
		aH = aH + 8
		aI = ce
		aJ = cd
		goto bg
	}
bf:
	m.G0 = A + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aF)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ef
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kf
	Fn1490(m, b+4672, b+736, 1065752, b+720)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = h
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kh
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3056)))
	lA = *(*float64)(unsafe.Add(a, uint32(c)+3048))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eg
	if eg != 6 {
		goto bj
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kj
	Fn1541(m, b+2064, b+640)
	a = m.M
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(eh+-1) {
		goto bk
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	f4 = float64(0)
	if base.F64_gt(f3, f4)|base.F64_lt(f3, f4) == 1 {
		goto M
	}
N:
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	cE = 72
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[9]))))
	aS = cD * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10])))
	hV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[11])))
	if uint32(hV) <= uint32(aa) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10]))) = aa + cF
	hW = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(hW+int32(uint32(aa)>>4)))) = uint8(cE)
	B = aa
bm:
	ab = z + B
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kB
	cG = b + 544
	u = *(*float64)(unsafe.Add(a, uint32(cG)))
	e0 = *(*int64)(unsafe.Add(a, uint32(cG)+8))
	e1 = e0 + -1
	if 3 < uint64(e1) {
		goto l
	}
	switch base.I32_wrap_i64(e1) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bn
	}
	e2 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(e2) {
		goto bo
	}
	e3 = e2
bp:
	an = e3
O:
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[3]))
	cK = h1 + B
	*(*int32)(unsafe.Add(a, uint32(cK))) = 1
	if an == 0 {
		goto bq
	}
	e5 = an
br:
	*(*int64)(unsafe.Add(a, uint32(cK+h0)+16)) = e5
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kD
	cL = b + 528
	v = *(*float64)(unsafe.Add(a, uint32(cL)))
	e6 = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	e7 = e6 + -1
	if 3 < uint64(e7) {
		goto m
	}
	switch base.I32_wrap_i64(e7) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bs
	}
	e8 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(e8) {
		goto bt
	}
	e9 = e8
bu:
	ao = e9
P:
	h4 = *(*int32)(unsafe.Add(a, _consts[3]))
	cP = h4 + B
	*(*int32)(unsafe.Add(a, uint32(cP))) = 2
	if ao == 0 {
		goto bv
	}
	fb = ao
bw:
	*(*int64)(unsafe.Add(a, uint32(cP+8)+16)) = fb
	kE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kF
	cQ = b + 512
	w = *(*float64)(unsafe.Add(a, uint32(cQ)))
	fc = *(*int64)(unsafe.Add(a, uint32(cQ)+8))
	fd = fc + -1
	if 3 < uint64(fd) {
		goto n
	}
	switch base.I32_wrap_i64(fd) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bx
	}
	fe = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(fe) {
		goto by
	}
	ff = fe
bz:
	ap = ff
Q:
	h7 = *(*int32)(unsafe.Add(a, _consts[3]))
	cU = h7 + B
	*(*int32)(unsafe.Add(a, uint32(cU))) = 3
	if ap == 0 {
		goto bA
	}
	fh = ap
bB:
	*(*int64)(unsafe.Add(a, uint32(cU+16)+16)) = fh
	kG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kH
	cV = b + 496
	x = *(*float64)(unsafe.Add(a, uint32(cV)))
	fi = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	fj = fi + -1
	if 3 < uint64(fj) {
		goto o
	}
	switch base.I32_wrap_i64(fj) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bC
	}
	fk = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(fk) {
		goto bD
	}
	fl = fk
bE:
	aq = fl
R:
	ia = *(*int32)(unsafe.Add(a, _consts[3]))
	cZ = ia + B
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 4
	if aq == 0 {
		goto bF
	}
	fn = aq
bG:
	*(*int64)(unsafe.Add(a, uint32(cZ+24)+16)) = fn
	*(*int32)(unsafe.Add(a, uint32(ab))) = 4
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fo
	*(*float64)(unsafe.Add(a, uint32(b)+1976)) = base.F64_convert_i32_u(B)
	fp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fp
	fq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fq
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fo
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kK
	Fn1172(m, b+4672, b+480, b+464, b+448)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kM
bH:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kO
bI:
	fr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fr
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fs
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fr
	Fn687(m, b+4672, l1, b+432, b+416, b+400, b+384)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ft+-1) {
		goto bJ
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	f6 = float64(0)
	if base.F64_gt(f5, f6)|base.F64_lt(f5, f6) == 1 {
		goto S
	}
b:
	in = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if in == 0 {
		goto bK
	}
	li = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ll
	aX = b + 16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if aY < 6 {
		goto T
	}
	if aY&2147483519 == 67 {
		goto T
	}
	lD = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(aY != 7)|base.B2i32(base.I32_trunc_sat_f64_u(lD) != 0) != 0 {
		aZ = aX
		goto bL
	}
T:
	aZ = b
bL:
	lm = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ln
bM:
	m.G0 = b + 4688
	return
a:
	return
A:
	gm = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if gm != 0 {
		goto bN
	}
	lt = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(lt) == 0 {
		goto bO
	}
bN:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ae
	iB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ae
	Fn1727(m, b+4672, b+1680, b+1664)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = iE
	goto ay
ax:
	if J&255 == 0 {
		goto B
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iA
	gl = Fn2524(m, b+1696)
	a = m.M
	if gl == 0 {
		goto B
	}
	goto A
bO:
	bo = 72
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[9]))))
	av = bp * 12
	P = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[10])))
	gp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[11])))
	if uint32(gp) <= uint32(P) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[10]))) = P + bq
	gq = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(P)>>4)))) = uint8(bo)
	K = P
bQ:
	Q = z + K
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	de = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = de
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = de
	br = b + 1648
	i = *(*float64)(unsafe.Add(a, uint32(br)))
	dg = *(*int64)(unsafe.Add(a, uint32(br)+8))
	dh = dg + -1
	if 3 < uint64(dh) {
		goto p
	}
	switch base.I32_wrap_i64(dh) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bR
	}
	di = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(di) {
		goto bS
	}
	dj = di
bT:
	af = dj
U:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[3]))
	bv = gv + K
	*(*int32)(unsafe.Add(a, uint32(bv))) = 1
	if af == 0 {
		goto bU
	}
	dl = af
bV:
	*(*int64)(unsafe.Add(a, uint32(bv+gu)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = C
	dm = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = C
	dn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dn
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(K)
	do = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = do
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iF
	Fn831(m, b+2592, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iH
	Fn1018(m, b+2304, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iJ
	Fn2536(m, b+1504)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	gr = Fn2540(m, bq, bo)
	a = m.M
	K = gr
	goto bQ
p:
	af = dg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto U
bR:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto p
	}
bW:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	bu = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bX:
	af = base.I64_extend_i32_u(bu) | -2212217395085312
	goto U
bS:
	dj = 9221120237041090560
	goto bT
V:
	gs = 0
	bs = Fn2518(m, gs, 4)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = bs + gt
	dk = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(i, float64(0))
	if uint64(dk) < 4294967296 {
		goto bY
	}
	bt = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bt
	bu = bs
	goto bX
bY:
	bt = 1
	goto bZ
bU:
	dl = -2243003720663040
	goto bV
c:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iQ
	goto C
az:
	if ax&255 == 0 {
		goto c
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iO
	gA = Fn2524(m, b+1456)
	a = m.M
	if gA != 0 {
		goto C
	}
	goto c
b0:
	Fn2538(m, 42, 67144)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if gD == 0 {
		goto b0
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i4
	Fn1565(m, b+2560, b+1344, 87736, b+1328, 1277216, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = h
	gF = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2928)) = uint8(gF)
	*(*int64)(unsafe.Add(a, uint32(c)+2920)) = 4607182418800017408
	bi = bh
	goto D
aA:
	if dq != 0 {
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4607182418800017408
	bh = float64(1)
	goto d
aB:
	at = bg
	goto aC
b1:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i0
	bx = Fn2524(m, b+1360)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	if bx != 0 {
		goto b2
	}
	au = float64(1)
b3:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = au
	if bx != 0 {
		bi = au
		goto D
	}
	bh = au
	goto d
b2:
	au = float64(0)
	goto b3
aD:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dA
	Fn2649(m, b+2432, b+1296, 70448, 1477232)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dD
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dE
	dF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dC
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jt
	Fn2477(m, b+4672, b+1280, b+1264, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jv
	goto aX
E:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = du
	Fn2649(m, b+2464, b+1152, 70448, 1277360)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dw
	dx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dy
	je = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jl
	Fn2477(m, b+2496, b+1136, b+1120, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto aW
aE:
	if dt == 0 {
		goto F
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jd
	gH = Fn2524(m, b+1168)
	a = m.M
	if gH == 0 {
		goto F
	}
	goto E
aF:
	gP = Fn2540(m, bA, bz)
	a = m.M
	E = gP
	goto aG
e:
	ai = dH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto G
aH:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
b4:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b5:
	ai = base.I64_extend_i32_u(bE) | -2212217395085312
	goto G
aI:
	dK = 9221120237041090560
	goto aJ
W:
	gQ = 0
	bC = Fn2518(m, gQ, 4)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, _consts[3]))
	az = bC + gR
	dL = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(j, float64(0))
	if uint64(dL) < 4294967296 {
		goto b6
	}
	bD = 2
b7:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bD
	bE = bC
	goto b5
b6:
	bD = 1
	goto b7
aK:
	dM = -2243003720663040
	goto aL
f:
	aj = dN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto H
aM:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
b8:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
b9:
	aj = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto H
aN:
	dQ = 9221120237041090560
	goto aO
X:
	gU = 0
	bH = Fn2518(m, gU, 4)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = bH + gV
	dR = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(k, float64(0))
	if uint64(dR) < 4294967296 {
		goto ca
	}
	bI = 2
cb:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bI
	bJ = bH
	goto b9
ca:
	bI = 1
	goto cb
aP:
	dS = -2243003720663040
	goto aQ
g:
	ak = dT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto I
aR:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
cc:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	bO = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cd:
	ak = base.I64_extend_i32_u(bO) | -2212217395085312
	goto I
aS:
	dW = 9221120237041090560
	goto aT
Y:
	gX = 0
	bM = Fn2518(m, gX, 4)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = bM + gY
	dX = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(l, float64(0))
	if uint64(dX) < 4294967296 {
		goto ce
	}
	bN = 2
cf:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bN
	bO = bM
	goto cd
ce:
	bN = 1
	goto cf
aU:
	dY = -2243003720663040
	goto aV
aY:
	g4 = Fn2540(m, bR, 72)
	a = m.M
	G = g4
	goto aZ
h:
	al = d2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto J
a0:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cg
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
cg:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	bX = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ch:
	al = base.I64_extend_i32_u(bX) | -2212217395085312
	goto J
a1:
	d5 = 9221120237041090560
	goto a2
Z:
	g6 = 0
	bV = Fn2518(m, g6, 4)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = bV + g7
	d6 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(n, float64(0))
	if uint64(d6) < 4294967296 {
		goto ci
	}
	bW = 2
cj:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bW
	bX = bV
	goto ch
ci:
	bW = 1
	goto cj
a3:
	d7 = -2243003720663040
	goto a4
a5:
	bZ = base.I32_wrap_i64(d9)
	b0 = base.I32_wrap_i64(a3)
	if b0&-129 != 67 {
		goto ck
	}
	if bZ&-129 == 67 {
		jV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = jV
		jW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = jW
		jX = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = jX
		jY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = jY
		hc = Fn2631(m, b+848, b+832)
		a = m.M
		V = base.B2i32(hc == 0)
		goto i
	}
ck:
	if b0 != bZ {
		V = 1
		goto i
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(fS) != base.I32_trunc_sat_f64_u(fR))
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = h
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	if a5 == 7 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	ly = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	fY = ly
cm:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a5
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j2
	Fn2649(m, b+4672, b+800, 87736, 1277504)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ea
	Fn2649(m, b+2448, b+784, 87584, 1277576)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if j3 == 1 {
		b2 = b + 2448
		goto cn
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j5
	Fn1035(m, b+4672, b+768)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	b2 = b + 4672
cn:
	H = *(*float64)(unsafe.Add(a, uint32(b2)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto co
	}
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(b4 & 1)
cq:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = j7
	goto K
a7:
	if a4 == 0 {
		goto j
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j1
	hd = Fn2524(m, b+816)
	a = m.M
	if hd != 0 {
		goto K
	}
	goto j
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	fW = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	b1 = base.I32_trunc_sat_f64_u(fW)
	if b1 != 0 {
		goto cr
	}
	fX = float64(0)
cs:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = fX
	if b1 == 0 {
		goto cq
	}
	fY = fW
	goto cm
cr:
	fX = float64(1)
	goto cs
co:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		b3 = 0
		goto ct
	}
	fZ = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), fZ)), H)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto cu
	}
	f0 = bk
cv:
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f0))
ct:
	b4 = b3
	goto cp
cu:
	f0 = base.F64_add(bk, fZ)
	goto cv
k:
	bl = float64(8)
	goto L
a8:
	if a6 == 0 {
		goto k
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ka
	hh = Fn2524(m, b+752)
	a = m.M
	if hh == 0 {
		goto k
	}
	bl = float64(9)
	goto L
a9:
	hm = Fn2540(m, b7, 7)
	a = m.M
	X = hm
	goto ba
bb:
	ca = b8
	goto bc
bd:
	*(*uint16)(unsafe.Add(a, uint32(Z)+6)) = uint16(cb)
	goto bi
bj:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eF
	Fn2649(m, b+2400, b+704, 70448, 1477304)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	eH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = -2190227162529792
	switch O + -1 {
	case 0:
		goto cw
	default:
	case 3:
		goto cx
	}
cy:
	bb = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bb
	r = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	eM = eL + -1
	if 3 < uint64(eM) {
		goto q
	}
	switch base.I32_wrap_i64(eM) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto cz
	}
	eN = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(eN) {
		goto cA
	}
	eO = eN
cB:
	bc = eO
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bc
	s = *(*float64)(unsafe.Add(a, uint32(l6)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eR = eQ + -1
	if 3 < uint64(eR) {
		goto r
	}
	switch base.I32_wrap_i64(eR) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cC
	}
	eS = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(eS) {
		goto cD
	}
	eT = eS
cE:
	bd = eT
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bd
	t = *(*float64)(unsafe.Add(a, uint32(l5)))
	eV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eW = eV + -1
	if 3 < uint64(eW) {
		goto s
	}
	switch base.I32_wrap_i64(eW) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cF
	}
	eX = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(eX) {
		goto cG
	}
	eY = eX
cH:
	be = eY
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = be
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kz
	Fn1752(m, b+2480, b+688, b+672, b+656, 5, b+1920)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto bI
M:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	Fn2649(m, b+4672, b+608, 70448, 1277648)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ek
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = -2190227162529792
	switch O + -1 {
	case 0:
		goto cI
	default:
	case 3:
		goto cJ
	}
cK:
	a7 = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a7
	o = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	er = eq + -1
	if 3 < uint64(er) {
		goto t
	}
	switch base.I32_wrap_i64(er) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto cL
	}
	es = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(es) {
		goto cM
	}
	et = es
cN:
	a8 = et
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a8
	p = *(*float64)(unsafe.Add(a, uint32(l6)))
	ev = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ew = ev + -1
	if 3 < uint64(ew) {
		goto u
	}
	switch base.I32_wrap_i64(ew) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto cO
	}
	ex = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ex) {
		goto cP
	}
	ey = ex
cQ:
	a9 = ey
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a9
	q = *(*float64)(unsafe.Add(a, uint32(l5)))
	eA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eB = eA + -1
	if 3 < uint64(eB) {
		goto v
	}
	switch base.I32_wrap_i64(eB) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto cR
	}
	eC = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(eC) {
		goto cS
	}
	eD = eC
cT:
	ba = eD
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ba
	km = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kr
	Fn1752(m, b+4672, b+592, b+576, b+560, 5, b+2008)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kt
	goto bH
bk:
	if eh == 0 {
		goto N
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kl
	hA = Fn2524(m, b+624)
	a = m.M
	if hA == 0 {
		goto N
	}
	goto M
cJ:
	if base.F64_ge(e, float64(0)) == 0 {
		goto cU
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto cK
	}
cU:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	ch = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
cV:
	a7 = base.I64_extend_i32_u(ch) | -2212217395085312
	goto ae
cI:
	en = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(en) {
		goto cW
	}
	eo = en
cX:
	a7 = eo
	goto ae
cW:
	eo = 9221120237041090560
	goto cX
ai:
	hC = 0
	cf = Fn2518(m, hC, 4)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = cf + hD
	ep = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(e, float64(0))
	if uint64(ep) < 4294967296 {
		goto cY
	}
	cg = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cg
	ch = cf
	goto cV
cY:
	cg = 1
	goto cZ
t:
	a8 = eq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto af
cL:
	if base.F64_ge(o, float64(0)) == 0 {
		goto c0
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto t
	}
c0:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	ck = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
c1:
	a8 = base.I64_extend_i32_u(ck) | -2212217395085312
	goto af
cM:
	et = 9221120237041090560
	goto cN
aj:
	hE = 0
	ci = Fn2518(m, hE, 4)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = ci + hF
	eu = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(o, float64(0))
	if uint64(eu) < 4294967296 {
		goto c2
	}
	cj = 2
c3:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cj
	ck = ci
	goto c1
c2:
	cj = 1
	goto c3
u:
	a9 = ev<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto ag
cO:
	if base.F64_ge(p, float64(0)) == 0 {
		goto c4
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto u
	}
c4:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	cn = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
c5:
	a9 = base.I64_extend_i32_u(cn) | -2212217395085312
	goto ag
cP:
	ey = 9221120237041090560
	goto cQ
ak:
	hG = 0
	cl = Fn2518(m, hG, 4)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = cl + hH
	ez = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(p, float64(0))
	if uint64(ez) < 4294967296 {
		goto c6
	}
	cm = 2
c7:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = cm
	cn = cl
	goto c5
c6:
	cm = 1
	goto c7
v:
	ba = eA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto ah
cR:
	if base.F64_ge(q, float64(0)) == 0 {
		goto c8
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto v
	}
c8:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	cq = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
c9:
	ba = base.I64_extend_i32_u(cq) | -2212217395085312
	goto ah
cS:
	eD = 9221120237041090560
	goto cT
al:
	hI = 0
	co = Fn2518(m, hI, 4)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = co + hJ
	eE = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(q, float64(0))
	if uint64(eE) < 4294967296 {
		goto da
	}
	cp = 2
db:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cp
	cq = co
	goto c9
da:
	cp = 1
	goto db
cx:
	if base.F64_ge(e, float64(0)) == 0 {
		goto dc
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto cy
	}
dc:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto am
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto am
	}
	ct = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
dd:
	bb = base.I64_extend_i32_u(ct) | -2212217395085312
	goto aa
cw:
	eI = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(eI) {
		goto de
	}
	eJ = eI
df:
	bb = eJ
	goto aa
de:
	eJ = 9221120237041090560
	goto df
am:
	hM = 0
	cr = Fn2518(m, hM, 4)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = cr + hN
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.F64_lt(e, float64(0))
	if uint64(eK) < 4294967296 {
		goto dg
	}
	cs = 2
dh:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cs
	ct = cr
	goto dd
dg:
	cs = 1
	goto dh
q:
	bc = eL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto ab
cz:
	if base.F64_ge(r, float64(0)) == 0 {
		goto di
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto q
	}
di:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	cw = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
dj:
	bc = base.I64_extend_i32_u(cw) | -2212217395085312
	goto ab
cA:
	eO = 9221120237041090560
	goto cB
an:
	hO = 0
	cu = Fn2518(m, hO, 4)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = cu + hP
	eP = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(r, float64(0))
	if uint64(eP) < 4294967296 {
		goto dk
	}
	cv = 2
dl:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cv
	cw = cu
	goto dj
dk:
	cv = 1
	goto dl
r:
	bd = eQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto ac
cC:
	if base.F64_ge(s, float64(0)) == 0 {
		goto dm
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto r
	}
dm:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ao
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ao
	}
	cz = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
dn:
	bd = base.I64_extend_i32_u(cz) | -2212217395085312
	goto ac
cD:
	eT = 9221120237041090560
	goto cE
ao:
	hQ = 0
	cx = Fn2518(m, hQ, 4)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = cx + hR
	eU = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(s, float64(0))
	if uint64(eU) < 4294967296 {
		goto do
	}
	cy = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cy
	cz = cx
	goto dn
do:
	cy = 1
	goto dp
s:
	be = eV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto ad
cF:
	if base.F64_ge(t, float64(0)) == 0 {
		goto dq
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto s
	}
dq:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	cC = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
dr:
	be = base.I64_extend_i32_u(cC) | -2212217395085312
	goto ad
cG:
	eY = 9221120237041090560
	goto cH
ap:
	hS = 0
	cA = Fn2518(m, hS, 4)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = cA + hT
	eZ = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(t, float64(0))
	if uint64(eZ) < 4294967296 {
		goto ds
	}
	cB = 2
dt:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cB
	cC = cA
	goto dr
ds:
	cB = 1
	goto dt
bl:
	hX = Fn2540(m, cF, cE)
	a = m.M
	B = hX
	goto bm
l:
	an = e0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto O
bn:
	if base.F64_ge(u, float64(0)) == 0 {
		goto du
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto l
	}
du:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto aq
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto aq
	}
	cJ = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
dv:
	an = base.I64_extend_i32_u(cJ) | -2212217395085312
	goto O
bo:
	e3 = 9221120237041090560
	goto bp
aq:
	hY = 0
	cH = Fn2518(m, hY, 4)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = cH + hZ
	e4 = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(u, float64(0))
	if uint64(e4) < 4294967296 {
		goto dw
	}
	cI = 2
dx:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cI
	cJ = cH
	goto dv
dw:
	cI = 1
	goto dx
bq:
	e5 = -2243003720663040
	goto br
m:
	ao = e6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto P
bs:
	if base.F64_ge(v, float64(0)) == 0 {
		goto dy
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto m
	}
dy:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto ar
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto ar
	}
	cO = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
dz:
	ao = base.I64_extend_i32_u(cO) | -2212217395085312
	goto P
bt:
	e9 = 9221120237041090560
	goto bu
ar:
	h2 = 0
	cM = Fn2518(m, h2, 4)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, _consts[3]))
	aU = cM + h3
	fa = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(v, float64(0))
	if uint64(fa) < 4294967296 {
		goto dA
	}
	cN = 2
dB:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cN
	cO = cM
	goto dz
dA:
	cN = 1
	goto dB
bv:
	fb = -2243003720663040
	goto bw
n:
	ap = fc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto Q
bx:
	if base.F64_ge(w, float64(0)) == 0 {
		goto dC
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto n
	}
dC:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto as
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto as
	}
	cT = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
dD:
	ap = base.I64_extend_i32_u(cT) | -2212217395085312
	goto Q
by:
	ff = 9221120237041090560
	goto bz
as:
	h5 = 0
	cR = Fn2518(m, h5, 4)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = cR + h6
	fg = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(w, float64(0))
	if uint64(fg) < 4294967296 {
		goto dE
	}
	cS = 2
dF:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cS
	cT = cR
	goto dD
dE:
	cS = 1
	goto dF
bA:
	fh = -2243003720663040
	goto bB
o:
	aq = fi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto R
bC:
	if base.F64_ge(x, float64(0)) == 0 {
		goto dG
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto o
	}
dG:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto at
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto at
	}
	cY = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
dH:
	aq = base.I64_extend_i32_u(cY) | -2212217395085312
	goto R
bD:
	fl = 9221120237041090560
	goto bE
at:
	h8 = 0
	cW = Fn2518(m, h8, 4)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = cW + h9
	fm = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(x, float64(0))
	if uint64(fm) < 4294967296 {
		goto dI
	}
	cX = 2
dJ:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cX
	cY = cW
	goto dH
dI:
	cX = 1
	goto dJ
bF:
	fn = -2243003720663040
	goto bG
dK:
	c5 = 72
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[9]))))
	a0 = c6 * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	ip = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[11])))
	if uint32(ip) <= uint32(ac) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10]))) = ac + c7
	iq = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(iq+int32(uint32(ac)>>4)))) = uint8(c5)
	N = ac
dM:
	ad = z + N
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	fy = 4644847289121112064
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fy
	fz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fy
	c8 = b + 176
	y = *(*float64)(unsafe.Add(a, uint32(c8)))
	fA = *(*int64)(unsafe.Add(a, uint32(c8)+8))
	fB = fA + -1
	if 3 < uint64(fB) {
		goto w
	}
	switch base.I32_wrap_i64(fB) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto dN
	}
	fC = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(fC) {
		goto dO
	}
	fD = fC
dP:
	ar = fD
au:
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[3]))
	dc = iv + N
	*(*int32)(unsafe.Add(a, uint32(dc))) = 1
	if ar == 0 {
		goto dQ
	}
	fF = ar
dR:
	*(*int64)(unsafe.Add(a, uint32(dc+iu)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = D
	fG = 4644847289121112064
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fG
	fH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fH
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(N)
	fI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fI
	lq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lq
	Fn831(m, b+4672, b+160, b+144, b+128, b+112)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fK
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	Fn1018(m, b+1760, b+96, b+80, b+64, b+48)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ls
	Fn2536(m, b+32)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Fn2538(m, 42, 67144)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if O == 0 {
		goto dS
	}
	fu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fu
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kY
	fv = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fu
	Fn1173(m, b+2416, b+352, b+336, -1554927784)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if kZ == 1 {
		c0 = b + 2416
		goto dT
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k1
	Fn1035(m, b+1856, b+320)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	c0 = b + 1856
dT:
	I = *(*float64)(unsafe.Add(a, uint32(c0)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto dU
	}
	c2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
dV:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_s(c2 | 2048)
	fw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fw
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fw
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k4
	Fn1565(m, b+4672, b+304, 32952, b+288, 1277720, 1)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = h
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	if ii != 7 {
		goto dW
	}
	lB = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	if base.I32_trunc_sat_f64_u(lB) == 0 {
		goto dK
	}
dW:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = as
	if 1 < uint32((J+-1)&255) {
		goto dX
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ga = float64(0)
	if base.F64_gt(f9, ga)|base.F64_lt(f9, ga) != 1 {
		goto x
	}
av:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bf
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = k9
	if 1 < uint64(bf+-1) {
		goto dY
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	gg = float64(0)
	if base.F64_gt(gf, gg)|base.F64_lt(gf, gg) != 1 {
		goto y
	}
	goto b
bJ:
	if ft == 0 {
		goto b
	}
	kV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kW
	id = Fn2524(m, b+368)
	a = m.M
	if id == 0 {
		goto b
	}
	goto S
dU:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		c1 = 0
		goto dZ
	}
	f7 = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), f7)), I)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto d0
	}
	f8 = bm
d1:
	c1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f8))
dZ:
	c2 = c1
	goto dV
d0:
	f8 = base.F64_add(bm, f7)
	goto d1
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = h
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fx
	gb = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = gb
	if fx == 1 {
		F = gb
		goto d2
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k8
	Fn1035(m, b+4672, b+256)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	lC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	F = lC
d2:
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto d3
	}
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
d4:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	if c4&127 != 0 {
		goto d5
	}
	ge = float64(0)
d6:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ge
	goto av
dX:
	if J&255 == 0 {
		goto x
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k6
	ij = Fn2524(m, b+272)
	a = m.M
	if ij != 0 {
		goto av
	}
	goto x
d3:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		c3 = 0
		goto d7
	}
	gc = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), gc)), F)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto d8
	}
	gd = bn
d9:
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gd))
d7:
	c4 = c3
	goto d4
d8:
	gd = base.F64_add(bn, gc)
	goto d9
d5:
	ge = float64(1)
	goto d6
y:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lh
	Fn688(m, b+4672, l1, b+224, b+208, b+192)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto b
dY:
	if bf == 0 {
		goto y
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lb
	il = Fn2524(m, b+240)
	a = m.M
	if il != 0 {
		goto b
	}
	goto y
bK:
	lo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lp
	goto bM
dL:
	ir = Fn2540(m, c7, c5)
	a = m.M
	N = ir
	goto dM
w:
	ar = fA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto au
dN:
	if base.F64_ge(y, float64(0)) == 0 {
		goto ea
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto w
	}
ea:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto aw
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto aw
	}
	db = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
eb:
	ar = base.I64_extend_i32_u(db) | -2212217395085312
	goto au
dO:
	fD = 9221120237041090560
	goto dP
aw:
	is = 0
	c9 = Fn2518(m, is, 4)
	a = m.M
	it = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = c9 + it
	fE = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(y, float64(0))
	if uint64(fE) < 4294967296 {
		goto ec
	}
	da = 2
ed:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = da
	db = c9
	goto eb
ec:
	da = 1
	goto ed
dQ:
	fF = -2243003720663040
	goto dR
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var H, cz, b, a8, P, Q, ah, ai, aj, ak, al, ad, am, aI, cA, a9 int32
	var cB, cC, cD, q, I, ba, x, X, t, r, s, u, cE, bb, cF, cG int32
	var cH, cI, J, K, cJ, bc, cK, bd, be, aJ, an, cL, cM, cN, cO, ao int32
	var cP, cQ, ap, bf, bg, bh, T, cR, cS, cT, cU, cV, cW, bi, bj, cX int32
	var cY, bk, aK, aL, ae, bl, cZ, c0, bm, c1, bn, c2, bo, bp, aq, ar int32
	var as, at, au, av, aw, ax, aM, c3, aN, aO, c4, bq, c5, c6, c7, br int32
	var aP, aQ, af, bs, c8, c9, bt, da, bu, db, bv, bw, f, g, d, k int32
	var l, e, c, ay, az, bx, by, v, w, dc, dd, bz, de, aR, Y, df int32
	var dg, h, bA, aS, dh, di, dj, bB, dk, dl, bC, Z, dm, dn, i, bD int32
	var aT, do, dp, dq, bE, dr, ds, dt, du, dv, dw, dx, bF, dy, bG, aa int32
	var ab, dz, bH, dA, bI, bJ, dB, bK, bL, aU, aA, dC, dD, dE, dF, aB int32
	var dG, dH, aC, bM, bN, bO, U, dI, dJ, bP, dK, dL, R, dM, ag, aV int32
	var bQ, aW, dN, dO, dP, aX, aY, aZ, dQ, dR, bR, bS, dS, dT, dU, dV int32
	var bT, dW, y, z, A, B, C, G, D, a0, a1, bU, dX, dY, dZ, a2 int32
	var L, N, d0, bV, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, bW, bX int32
	var a3, bY, bZ, eb, a4, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var b0, O, aD, p, en, eo, ep, eq, er, S, es, et, aE, aF, n, j float64
	var eu, b1, b2, ev, ew, ex, a5, ey, ez, b3, b4, b5, eA, eB, E, F float64
	var eC, b6, eD, b7, b8, eE, eF, eG float64
	var o, b9, eH, eI, ca, cb, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, cc int64
	var eS, cd, ce, eT, eU, cf, cg, eV, eW, ch, ci, eX, eY, eZ, e0, cj int64
	var e1, e2, e3, e4, e5, e6, ac, ck, cl, e7, e8, e9, fa, fb, fc, fd int64
	var aG, fe, ff, fg, fh, fi, a6, fj, aH, fk, fl, fm, fn, fo, fp, cm int64
	var fq, fr, cn, V, co, cp, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, cq, W, cr, cs, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, ct, cu, gl, cv, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, cw, gA, gB, gC, gD, gE, gF, gG, gH, a7, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, cx, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, cy int64
	_, _, _, _, _, _, _ = cW, cY, cZ, c4, c7, c8, dW
	H = 0
	b0 = float64(0)
	cz = m.G0
	b = cz - 3600
	m.G0 = b
	a8 = -1
	O = b0
	P = H
	Q = H
	ah = H
	ai = H
	aj = H
	ak = H
	al = H
	aD = b0
	ad = H
	am = H
	aI = H
s:
	switch a8 + -1 {
	case 0:
		aE = O
		aq = P
		ar = Q
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		aF = aD
		ax = ad
		aM = aI
		goto h
	case 1:
		n = O
		f = P
		g = Q
		d = ah
		k = ai
		l = aj
		e = ak
		c = al
		j = aD
		ay = ad
		az = am
		bx = aI
		goto i
	default:
	}
	if 33030144 <= uint32(b+1472) {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cA-(b+1472)) < 131073 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = aD
	a9 = 1
	cB = ad & a9
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(cB)
	cC = am & a9
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(cC)
	Fn937(m, b+1472)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = o
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	I = q + l1
	en = *(*float64)(unsafe.Add(a, uint32(I)+664))
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(I)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = en
	ba = 1
	x = am & ba
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	X = ad & ba
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = Q
	t = b + 1432
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	r = I + 672
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	s = I + 664
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	u = b + 1448
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b9
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eH
	Fn2649(m, b+1408, b+872, 72216, 1176344)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = p
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eI
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ca
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	eo = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = base.I64_extend_i32_u(bb) & 255
	if ca != 1 {
		goto t
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_eq(ep, float64(0)) != 0 {
		goto e
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 4620693217682128896
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cb
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if eJ != cb {
		goto u
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_lt(eq, float64(8)) == 0 {
		goto e
	}
k:
	if bb&255 != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	Fn2538(m, 42, 67144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	em = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if em == 0 {
		goto x
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g4
y:
	m.G0 = b + 3600
	return
a:
	ea = int32(m.ExcTag)
	g2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ea == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(D))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = F
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int64)(unsafe.Add(a, uint32(A))) = cw
	eC = *(*float64)(unsafe.Add(a, uint32(C)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eC
	if cw != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	bU = 1
	dX = a0 & bU
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(dX)
	dY = a1 & bU
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(dY)
	Fn2538(m, 42, 67144)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
C:
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = aN + -1
	gy = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gy
	gz = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gz
	E = aE
	y = aq
	z = ar
	A = as
	B = at
	C = au
	G = av
	D = aw
	F = aF
	a0 = ax
	a1 = aO
	goto l
i:
	if bx != 0 {
		goto D
	}
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	by = 1
	v = az & by
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	w = ay & by
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	fe = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	Fn1727(m, b+1328, b+504, b+488)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = j
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(d))) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	eu = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eu
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fi
	Fn2649(m, b+1104, b+472, 69040, 1176704)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a6
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fj
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.I32_wrap_i64(a6) == 7 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 4607182418800017408
F:
	*(*int64)(unsafe.Add(a, uint32(d))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = b1
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fp
	Fn1723(m, b+1072, b+456, b+440, b+424, b+408)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
G:
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	if cm != 7 {
		goto H
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(ev) == 0 {
		goto f
	}
H:
	aR = base.I32_wrap_i64(cm)
	if aR != 33 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fr
	Y = b + 1056
	df = 0
	dg = m.G0
	h = dg - 48
	m.G0 = h
	bA = *(*int32)(unsafe.Add(a, _consts[3]))
	ew = *(*float64)(unsafe.Add(a, uint32(b+392)))
	aS = bA + base.I32_trunc_sat_f64_u(ew)
	dh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dh == df {
		goto J
	}
	di = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if di != 0 {
		goto K
	}
J:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cn
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cn
c:
	cp = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cp
	fs = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fs
	bB = base.I32_wrap_i64(cp)
	if bB == 33 {
		goto L
	}
	if bB != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665131079630323712
m:
	m.G0 = h + 48
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fw
	dk = Fn2630(m, b+376, 7664, 6)
	a = m.M
	a5 = base.F64_convert_i32_s(dk)
N:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = a5
	if base.F64_eq(a5, float64(0)) != 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fy
	Fn2649(m, b+1040, b+360, 31320, 1176776)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fA
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC != 33 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fC
	Z = b + 1024
	dm = 0
	dn = m.G0
	i = dn - 48
	m.G0 = i
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	ey = *(*float64)(unsafe.Add(a, uint32(b+344)))
	aT = bD + base.I32_trunc_sat_f64_u(ey)
	do = *(*int32)(unsafe.Add(a, uint32(aT)))
	if do == dm {
		goto P
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if dp != 0 {
		goto Q
	}
P:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cq
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cq
d:
	cs = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cs
	fD = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fD
	bE = base.I32_wrap_i64(cs)
	if bE == 33 {
		goto R
	}
	if bE != 6 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4665131079630323712
n:
	m.G0 = i + 48
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fH
	dr = Fn2630(m, b+328, 7648, 8)
	a = m.M
	b4 = base.F64_convert_i32_s(dr)
T:
	if base.F64_eq(b4, float64(0)) != 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fL
	Fn454(m, b+1312, b+312, b+296)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	fM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fP
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	Fn747(m, b+1408, l1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fS
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fX
	Fn748(m, b+1008, l1, b+280, b+264, b+248, b+232)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
U:
	dx = *(*int32)(unsafe.Add(a, _consts[17]))
	bT = dx + -1
V:
	*(*int32)(unsafe.Add(a, _consts[17])) = bT + -1
	E = n
	y = f
	z = g
	A = d
	B = k
	C = l
	G = e
	D = c
	F = j
	a0 = ay
	a1 = az
	goto l
h:
	c3 = 0
	aN = *(*int32)(unsafe.Add(a, _consts[17]))
	aO = base.B2i32(aM == c3)
	if aM != 0 {
		goto C
	}
	c4 = 0
	bq = aN + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = bq
	c5 = *(*int32)(unsafe.Add(a, _consts[27]))
	if aN < c5 {
		bu = bq
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = aF
	c6 = ax & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(c6)
	c7 = 0
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	aP = *(*int32)(unsafe.Add(a, _consts[27]))
	if br <= aP {
		bs = aP
		goto W
	}
	aQ = aP
X:
	if aQ != 0 {
		goto Y
	}
	af = 8
Z:
	if af < br {
		aQ = af
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = af
	bs = af
W:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[28]))
	bt = Fn933(m, c9, bs*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = bt
	if bt != 0 {
		goto aa
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 4620693217682128896
	goto k
u:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eN
	cF = Fn2643(m, b+856, b+840)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 1 {
		goto k
	}
	goto e
v:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eR
	Fn1565(m, b+1392, b+824, 72216, b+808, 1176416, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = p
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(I)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cc
	er = *(*float64)(unsafe.Add(a, uint32(I)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = er
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(X)
	J = I + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = J
	K = I + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cc
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eS
	Fn2649(m, b+1232, b+792, 69032, 1176488)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	bc = b + 1440
	cK = 2
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[9]))))
	aJ = bd * 12
	an = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10])))
	cL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[11])))
	if uint32(cL) <= uint32(an) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10]))) = an + be
	cM = *(*int32)(unsafe.Add(a, _consts[12]))
	cN = 7
	*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(an)>>4)))) = uint8(cN)
	ao = an
ac:
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_convert_i32_u(ao)
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = cQ + ao
	*(*uint16)(unsafe.Add(a, uint32(ap)+2)) = uint16(cK)
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(cP)
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = 65536
	bf = ao + 16
	bg = 2147483647
	if uint32(bf) < uint32(bg) {
		goto ad
	}
	bh = bg
ae:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bh
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eU
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1384)))
	cg = 7
	T = base.B2i32(cf == cg)
	S = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if cf != cg {
		goto af
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto ag
	}
af:
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eW
	Fn2649(m, b+1216, b+776, 70432, 1176560)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ch
ah:
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e0
	Fn1565(m, b+1200, b+760, 70432, b+744, 1061864, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = p
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cj
	es = *(*float64)(unsafe.Add(a, uint32(K)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = es
	if cj != 0 {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	Fn2538(m, 42, 67144)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
ab:
	cO = Fn2540(m, be, 7)
	a = m.M
	ao = cO
	goto ac
ad:
	bh = bf
	goto ae
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 0
	goto ah
ai:
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e4
	Fn1565(m, b+1184, b+728, 69032, b+712, 1176632, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = p
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ac
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(I)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cl
	et = *(*float64)(unsafe.Add(a, uint32(I)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = et
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cl
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e8
	fa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fd
	Fn2477(m, b+1136, b+696, b+680, b+664, b+648, b+632, b+616)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = 0
	bi = *(*int32)(unsafe.Add(a, _consts[17]))
	bj = bi + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = bj
	cX = *(*int32)(unsafe.Add(a, _consts[27]))
	if bi < cX {
		bn = bj
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(x)
	cY = 0
	bk = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = *(*int32)(unsafe.Add(a, _consts[27]))
	if bk <= aK {
		bl = aK
		goto aj
	}
	aL = aK
ak:
	if aL != 0 {
		goto al
	}
	ae = 8
am:
	if ae < bk {
		aL = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ae
	bl = ae
aj:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[28]))
	bm = Fn933(m, c0, bl*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = bm
	if bm != 0 {
		goto an
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c2 = *(*int32)(unsafe.Add(a, _consts[28]))
	bo = c2 + bn*164 + -164
	bp = b + 892
	if bp == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	aE = S
	aq = J
	ar = K
	as = t
	at = r
	au = s
	av = q
	aw = u
	aF = p
	ax = T
	aM = 0
	goto h
an:
	c1 = *(*int32)(unsafe.Add(a, _consts[17]))
	bn = c1
	goto p
al:
	ae = aL << 1
	goto am
ao:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	db = *(*int32)(unsafe.Add(a, _consts[28]))
	bv = db + bu*164 + -164
	bw = b + 892
	if bw == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	n = aE
	f = aq
	g = ar
	d = as
	k = at
	l = au
	e = av
	c = aw
	j = aF
	ay = ax
	az = aO
	bx = 0
	goto i
aa:
	da = *(*int32)(unsafe.Add(a, _consts[17]))
	bu = da
	goto o
Y:
	af = aQ << 1
	goto Z
ap:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bF = 0
	dy = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = dy + -1
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	gc = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gc
	gd = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gh
	bG = 1
	aa = az & bG
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(aa)
	ab = ay & bG
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	dz = *(*int32)(unsafe.Add(a, _consts[18]))
	bH = Fn2518(m, bF, 6)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[3]))
	bI = bH + dA
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bI))) = dz + 451
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gj
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	b5 = base.F64_convert_i32_u(bH)
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(ab)
	bJ = b + 1280
	dB = 3
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[9]))))
	aU = bK * 12
	aA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[10])))
	dC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[11])))
	if uint32(dC) <= uint32(aA) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[10]))) = aA + bL
	dD = *(*int32)(unsafe.Add(a, _consts[12]))
	dE = 7
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(aA)>>4)))) = uint8(dE)
	aB = aA
ar:
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bJ))) = base.F64_convert_i32_u(aB)
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = dH + aB
	*(*uint16)(unsafe.Add(a, uint32(aC)+2)) = uint16(dB)
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(dG)
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = 65536
	bM = aB + 16
	bN = 2147483647
	if uint32(bM) < uint32(bN) {
		goto as
	}
	bO = bN
at:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bO
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	U = e + base.I32_trunc_sat_f64_u(eA)
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = 4679524786349539328
	*(*float64)(unsafe.Add(a, uint32(U)+24)) = b5
	dI = 49926
	*(*uint16)(unsafe.Add(a, uint32(U)+16)) = uint16(dI)
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(U)+40)) = eB
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(U)+18)) = uint8(gk)
	dJ = 3
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(dJ)
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	if bP != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(aa)
	dK = 0
	dL = m.G0
	R = dL - 32
	m.G0 = R
	dM = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[68])))
	aV = Fn2609(m, ag, ag)
	a = m.M
	bQ = ag << 3
	if bQ == dK {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	dN = *(*int32)(unsafe.Add(a, uint32(aW+aV)+4))
	base.MemoryCopy(m, aW+dN, aW+96000, bQ)
av:
	if ag < 1 {
		goto aw
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = 96000
	aY = dO
	aZ = dP
ax:
	ct = *(*int64)(unsafe.Add(a, uint32(aZ+aX)))
	if ct&-8796093022208 != -1618481116086272 {
		bR = aZ
		goto ay
	}
	dQ = Fn2618(m, base.I32_wrap_i64(ct))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(R)+16)) = base.F64_convert_i32_u(dQ)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cu
	gl = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(R))) = gl
	Fn2615(m, aV, aY, R)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, _consts[3]))
	bR = dR
ay:
	bS = aY + 1
	if ag != bS {
		aX = aX + 8
		aY = bS
		aZ = bR
		goto ax
	}
aw:
	m.G0 = R + 32
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(ab)
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	Fn1490(m, b+960, b+600, 1061936, b+584)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
az:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(aa)
	Fn747(m, b+1264, l1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(ab)
	gq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gt = *(*int64)(unsafe.Add(a, uint32(l5)))
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gs
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gx
	Fn748(m, b+944, l1, b+568, b+552, b+536, b+520)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, _consts[17]))
	bT = dV
	goto V
E:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	bz = base.I32_trunc_sat_f64_u(b1)
	if bz != 0 {
		goto aA
	}
	b2 = float64(0)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = b2
	if bz == 0 {
		goto G
	}
	goto F
aA:
	b2 = float64(1)
	goto aB
f:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f3
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	Fn747(m, b+1392, l1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(w)
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f9
	Fn748(m, b+992, l1, b+216, b+200, b+184, b+168)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto U
I:
	a5 = base.F64_convert_i32_u(base.B2i32(2 < uint32(aR&-5)) & base.B2i32(aR&-129 != 67))
	goto N
K:
	dj = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	V = *(*int64)(unsafe.Add(a, uint32(bA+dj)))
	if V == 0 {
		co = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = co
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = co
		goto c
	}
	if !(18444492273895866367 < uint64(V)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = V
		goto c
	}
	if V&4398046511104 != 0 {
		Fn2519(m, h+32, V)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665148671816368128
	goto m
L:
	ft = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fu
	Fn1317(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	ex = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ex))
	goto m
O:
	if bC == 6 {
		goto aC
	}
	b3 = float64(0)
aD:
	b4 = b3
	goto T
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	W = *(*int64)(unsafe.Add(a, uint32(bD+dq)))
	if W == 0 {
		cr = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = cr
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = cr
		goto d
	}
	if !(18444492273895866367 < uint64(W)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = W
		goto d
	}
	if W&4398046511104 != 0 {
		Fn2519(m, i+32, W)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto d
S:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4665148671816368128
	goto n
R:
	fE = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fF
	Fn1317(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 195
	ez = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ez))
	goto n
aC:
	b3 = float64(1)
	goto aD
aq:
	dF = Fn2540(m, bL, 7)
	a = m.M
	aB = dF
	goto ar
as:
	bO = bM
	goto at
au:
	*(*uint16)(unsafe.Add(a, uint32(U)+6)) = uint16(bP)
	goto az
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	a2 = 1
	L = a1 & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	N = a0 & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gD
	Fn1565(m, b+928, b+152, 72216, b+136, 1176848, a2)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gF
	if N != 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 4607182418800017408
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gH
	Fn2649(m, b+912, b+120, 70432, 1062008)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	eD = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.B2i32(d2 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eD) != 0))
aG:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a7
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gI
	if 1 < uint64(a7+-1) {
		goto aH
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto q
	}
g:
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cx
	eE = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = eE
	if cx != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	Fn2538(m, 42, 67144)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto b
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	bV = base.I32_trunc_sat_f64_u(E)
	if bV != 0 {
		goto aJ
	}
	b6 = float64(0)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = b6
	if bV == 0 {
		goto aG
	}
	goto aF
aJ:
	b6 = float64(1)
	goto aK
q:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1384)))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gN
	Fn2649(m, b+1264, b+88, 70432, 1062080)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if gL != 0 {
		goto aL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	Fn2538(m, 42, 67144)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
aH:
	if a7 == 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gK
	d3 = Fn2524(m, b+104)
	a = m.M
	if d3 == 0 {
		goto g
	}
	goto q
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gR
	Fn1565(m, b+1248, b+72, 70432, b+56, 1176920, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gT
	goto g
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gX
	Fn1565(m, b+896, b+40, 69032, b+24, 1176992, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gZ
	if L != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3568)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3572)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3576)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3580)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3588)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3592)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+3551)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+3550)) = uint8(L)
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g1
	Fn2536(m, b+8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
z:
	bW = int32(g2)
	m.G0 = b
	bX = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = b + 892
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bZ == 0 {
		goto r
	}
	if bY == 0 {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eb == bY {
		goto aM
	}
	a4 = 0
aN:
	if a4 != 0 {
		eF = *(*float64)(unsafe.Add(a, uint32(b)+3592))
		ec = *(*int32)(unsafe.Add(a, uint32(b)+3588))
		ed = *(*int32)(unsafe.Add(a, uint32(b)+3584))
		ee = *(*int32)(unsafe.Add(a, uint32(b)+3580))
		ef = *(*int32)(unsafe.Add(a, uint32(b)+3576))
		eg = *(*int32)(unsafe.Add(a, uint32(b)+3572))
		eh = *(*int32)(unsafe.Add(a, uint32(b)+3568))
		ei = *(*int32)(unsafe.Add(a, uint32(b)+3564))
		eG = *(*float64)(unsafe.Add(a, uint32(b)+3552))
		ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3551)))
		ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3550)))
		a8 = a4
		O = eG
		P = ei
		Q = eh
		ah = eg
		ai = ef
		aj = ee
		ak = ed
		al = ec
		aD = eF
		ad = ej
		am = ek
		aI = bX
		goto s
	}
	Fn21(m, a3, bX)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	a4 = bZ
	goto aN
x:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto y
}
func Fn1068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ad, aS, ec, ed, ee, ef, eg, eh, bC, aT, ei, ej, ek, el, em int64
	var en, eo, ep, eq, bD, er, es, bE, et, eu, bF, bG, ev, ew, bH, ex int64
	var ey, ez, eA, eB, eC, bI, bJ, eD, eE, bK, eF, eG, eH, eI, bL, bM int64
	var eJ, eK, L, eL, eM, eN, eO, eP, N, bN, bO, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, ae, bP, e6, o, bQ int64
	var e7, e8, bR, O, aU, p, bS, e9, fa, fb, fc, q, fd, r, bT, fe int64
	var ff, bU, bV, bW, bX, bY, fg, fh, fi, fj, fk, fl, bZ, b0, fm, fn int64
	var b1, fo, fp, fq, fr, af, fs, ft, fu, fv, fw, aV, fx, b2, fy, fz int64
	var b3, fA, fB, s, b4, fC, fD, fE, b5, fF, fG, fH, fI, b6, fJ, fK int64
	var fL, fM, fN, k, fO, fP, fQ, fR, b7, fS, fT, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, aW, b8, ag, f8, f9, ga, b9 int64
	var ah, gb, gc, gd, ca, cb, cc, aX, aY, ge, cd, ai, P, gf, gg, ce int64
	var aj, gh, gi, gj, cf, ak, gk, gl, gm, cg, ch, gn, gp, aZ, ci, cj int64
	var ck, cl, gq, gr, gs, gt, gu, gv, gw, cm, cn, gx, gy, gz, co, gA int64
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, cp, cq, cr, gL, gM, gN int64
	var gO int64
	var gP, b, a0, a1, gQ, t, d, al, cs, gR, am, an, ct, cu, Q, a2 int32
	var cv, cw, a3, cx, cy, cz, R, gS, ao, cA, gT, gU, gV, cB, ap, gW int32
	var cC, cD, gX, cE, gY, l, gZ, g0, g1, g2, g3, g4, g5, cF, cG, S int32
	var cH, g6, cI, g7, g8, cJ, cK, a4, aq, g9, ha, hb, hc, u, hd, cL int32
	var ar, cM, a5, a6, cN, he, hf, cO, cP, cQ, cR, hg, hh, cS, a7, hi int32
	var hj, hk, cT, hl, as, a8, cU, v, a9, cV, w, hm, hn, ho, cW, hp int32
	var hq, hr, ba, hs, ht, hu, cX, hv, hw, hx, hy, cY, cZ, bb, at, hz int32
	var hA, hB, hC, x, hD, c0, au, c1, av, hE, hF, c2, bc, hG, c3, c4 int32
	var bd, be, aw, c5, ax, ay, c6, hH, c7, c8, bf, az, hI, hJ, hK, hL int32
	var g, c9, da, aA, db, bg, T, dc, y, hM, hN, hO, dd, hP, de, bh int32
	var df, hQ, hR, hS, hT, dg, dh, di, hU, dj, dk, dl, hV, hW, dm, aB int32
	var dn, hX, aC, aD, U, do, dp, V, bi, dq, dr, bj, ds, dt, du, bk int32
	var dv, dw, aE, dx, bl, bm, hY, hZ, n, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, aF, dy, ij, aG, aH int32
	var W, dz, dA, X, bn, dB, dC, bo, dD, dE, dF, bp, ik, dG, il, im int32
	var in, io, dH, aI, ip, Y, dI, dJ, dK, iq, dL, ir, is, dM, dN, it int32
	var iu, iv, dO, dP, iw int32
	var bq, ix, aJ, z, h, iy, iz, iA, iB, dQ, Z, aa, dR, iC, dS, ab float64
	var A, iD, iE, br, dT, bs, bt, bu, iF, B, iG, iH, dU, iI, dV, iJ float64
	var C, D, bv, dW, dX, ac, dY, bw, bx, iK, dZ, e, E, aK, d0, iL float64
	var iM, iN, iO, iP, d1, by, iQ, d2, d3, iR, aL, F, i, G, aM, bz float64
	var iS, d4, d5, iT, iU, bA, iV, iW, aN, H, j, iX, iY, iZ, I, bB float64
	var d6, d7, aO, d8, d9, J, aP, K, i0, i1, aQ, ea, eb, aR, f float64
	c = 0
	gP = m.G0
	b = gP - 1792
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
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
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = base.I32_wrap_i64(ad)
	if a0&-129 == 67 {
		goto k
	}
	if a0 < 6 {
		goto k
	}
	aS = ad & 4294967295
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = base.I32_trunc_sat_f64_u(bq)
	if base.B2i32(aS == 7)&base.B2i32(a1 == 0) != 0 {
		goto k
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ec&4294967167 != 67 {
		goto ad
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ee
ae:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eh
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bC
	t = base.I32_wrap_i64(bC)
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	al = d + base.I32_trunc_sat_f64_u(ix)
	cs = *(*int32)(unsafe.Add(a, uint32(al)))
	if cs != -1 {
		R = cs
		goto v
	}
	aJ = float64(0)
	gR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d+(gR-am)+-4)))
	if an < 0 {
		h = aJ
		goto f
	}
	if 83 <= t {
		goto af
	}
	Q = 1
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if -1 < a2 {
		goto ag
	}
	if an < am {
		h = aJ
		goto f
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(an-am), base.F64_convert_i32_u(Q)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto w
	}
	a3 = base.I32_trunc_sat_f64_s(z)
ah:
	if a3 < 0 {
		h = aJ
		goto f
	}
	cx = a3
ai:
	h = base.F64_convert_i32_u(cx)
f:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto x
	}
	R = base.I32_trunc_sat_f64_s(h)
v:
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aT == 6 {
		goto aj
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ei&4294967167 != 67 {
		goto ak
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ek
al:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eo
aj:
	ao = 0
	if a0 != 9 {
		l = ao
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bq
	if aS != 9 {
		l = ao
		goto c
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eq
	Fn1541(m, b+1776, b+1376)
	a = m.M
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cA = base.I32_trunc_sat_f64_u(iy)
	if cA == 0 {
		goto am
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(d+cA))))
	if gT != 0 {
		l = ao
		goto c
	}
am:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bD
	er = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = es
	bE = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bD
	Fn1198(m, b+1760, b+1360, b+1344)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cB = base.I32_trunc_sat_f64_u(iz)
	ap = base.B2i32(gV == 6) & base.B2i32(cB == 62872)
	if aT == 6 {
		goto m
	}
	if ap == 0 {
		goto m
	}
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eu
	Fn1127(m, b+1536, b+1328, 36)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bG
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bF
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1544)))
	cC = Fn2644(m, b+1312, b+1296)
	a = m.M
	if cC != 2 {
		cE = cC
		goto an
	}
	if bH == 2 {
		goto y
	}
	if bH&4294967167 != 67 {
		goto y
	}
	cD = base.I32_trunc_sat_f64_u(iA)
	if cD == 0 {
		goto ao
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d+cD)))
	cE = base.B2i32(gX == 0)
an:
	if cE == 0 {
		goto m
	}
ao:
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ex
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eC
	Fn1055(m, l0, b+32, b+16, b)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
z:
	m.G0 = b + 1792
	return
d:
	cH = base.F64_eq(ab, float64(0))
	if cH != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g6 != 9 {
		goto B
	}
	iD = *(*float64)(unsafe.Add(a, uint32(l1)))
	cI = d + base.I32_trunc_sat_f64_u(iD)
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+20)))
	if g7 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = 0
A:
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[9]))))
	a4 = cJ * 12
	aq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[10])))
	g9 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[11])))
	if uint32(g9) <= uint32(aq) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[10]))) = aq + cK
	ha = *(*int32)(unsafe.Add(a, _consts[12]))
	hb = 72
	*(*uint8)(unsafe.Add(a, uint32(ha+int32(uint32(aq)>>4)))) = uint8(hb)
	u = aq
aq:
	hd = 0
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = cL + u
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 4
	cM = u + 16
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	base.MemoryFill(m, cL+cM, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(u)
	a5 = d + a1
g:
	if S == 0 {
		goto ar
	}
	iE = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = d + base.I32_trunc_sat_f64_u(iE)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+20)))
	if he == 0 {
		goto as
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eX
	Fn1227(m, b+1776, b+1088, b+1072, 0, cN)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
C:
	br = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cS = base.I32_trunc_sat_f64_u(br)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	bP = ae & 4294967295
	if bP != 7 {
		goto at
	}
	if cS == 0 {
		goto D
	}
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ae
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e6
	Fn2623(m, b+1776, u, b+1024)
	a = m.M
	if cH != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = br
	if bP != 72 {
		goto E
	}
	a7 = d + cS
	hi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if hi == 0 {
		goto E
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if hj == 0 {
		goto F
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+hk)))
	if o == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(o) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o
n:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cj
av:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iV
	if cl&4294967167 != 67 {
		goto aw
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gr
ax:
	iW = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aF = d + base.I32_trunc_sat_f64_u(iW)
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dy != -1 {
		bp = dy
		goto G
	}
	aN = float64(0)
	ij = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d+(ij-aG)+-4)))
	if aH < 0 {
		j = aN
		goto h
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	W = base.I32_wrap_i64(gu)
	if 83 <= W {
		goto ay
	}
	X = 1
o:
	bn = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if -1 < bn {
		goto az
	}
	if aH < aG {
		j = aN
		goto h
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aH-aG), base.F64_convert_i32_u(X)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bo = base.I32_trunc_sat_f64_s(H)
aA:
	if bo < 0 {
		j = aN
		goto h
	}
	dD = bo
aB:
	j = base.F64_convert_i32_u(dD)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto I
	}
	bp = base.I32_trunc_sat_f64_s(j)
G:
	if bp != 0 {
		goto g
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gw
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ik != 9 {
		goto J
	}
	iX = *(*float64)(unsafe.Add(a, uint32(l1)))
	dG = d + base.I32_trunc_sat_f64_u(iX)
	il = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+20)))
	if il != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	im = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(im)
aC:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gz
	co = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = co
	if base.I32_wrap_i64(co) != 1 {
		goto aD
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	I = iY
aE:
	bB = float64(0)
	if base.F64_gt(I, bB)|base.F64_lt(I, bB) != 1 {
		J = bB
		goto i
	}
	if base.F64_eq(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aO = I
		goto aF
	}
	d6 = float64(0)
	d7 = base.F64_trunc(I)
	if base.F64_eq(d7, d6) != 0 {
		J = d6
		goto i
	}
	aO = d7
aF:
	d8 = float64(0)
	if base.F64_le(aO, d8) != 0 {
		J = d8
		goto i
	}
	d9 = float64(9.007199254740991e+15)
	if base.F64_gt(aO, d9) != 0 {
		J = d9
		goto i
	}
	J = aO
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = A
	if base.F64_ne(A, float64(0)) != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_add(J, float64(1))
aH:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gK
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bq
	if aS != 9 {
		goto b
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+20)))
	if iv != 0 {
		goto b
	}
	if cp&4294967295 != 1 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_ne(f, base.F64_trunc(f)) != 0 {
		goto b
	}
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto aI
	}
	if base.F64_lt(base.F64_div(float64(1), f), float64(0)) != 0 {
		goto b
	}
aI:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = base.I32_trunc_sat_f64_s(f)
	goto g
L:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d+a1)+4)))
	if cG&144 != 0 {
		goto aJ
	}
	dS = float64(0)
aK:
	ab = base.F64_convert_i32_u(cG & 1)
	S = cF
	A = dS
	N = 2
	goto d
k:
	Fn2538(m, 42, 37440)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eg
	Fn1016(m, b+1776, b+1408)
	a = m.M
	gQ = m.ExcPending
	if gQ == 0 {
		goto ae
	}
a:
	return
af:
	if !(85 <= uint32(t)) {
		Q = 2
		goto l
	}
	if !(87 <= uint32(t)) {
		Q = 4
		goto l
	}
	if t == 90 {
		goto aL
	}
	ct = 8
aM:
	if t == 89 {
		goto aN
	}
	cu = ct
aO:
	Q = cu
	goto l
aL:
	ct = 4
	goto aM
aN:
	cu = 2
	goto aO
w:
	if base.F64_lt(z, float64(0)) != 0 {
		goto aP
	}
	cv = 2147483647
aQ:
	if base.F64_ne(z, z) != 0 {
		goto aR
	}
	cw = cv
aS:
	a3 = cw
	goto ah
ag:
	if a2*Q+am <= an {
		cx = a2
		goto ai
	}
	h = aJ
	goto f
aP:
	cv = -2147483648
	goto aQ
aR:
	cw = 0
	goto aS
x:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aT
	}
	cy = 2147483647
aU:
	if base.F64_ne(h, h) != 0 {
		goto aV
	}
	cz = cy
aW:
	R = cz
	goto v
aT:
	cy = -2147483648
	goto aU
aV:
	cz = 0
	goto aW
ak:
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = em
	Fn1016(m, b+1776, b+1392)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto al
c:
	bI = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bJ
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bJ
	Fn1198(m, b+1776, b+1280, b+1264)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iB
	if bK&4294967167 != 67 {
		goto aX
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eG
aY:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bM
	Fn1127(m, b+1776, b+1232, 103)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dQ = float64(0)
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_ne(Z, dQ) != 0 {
		goto aZ
	}
	ab = Z
	S = l
	A = dQ
	N = 2
	goto d
y:
	if cB == 62872 {
		cF = ap
		goto L
	}
	l = ap
	goto c
m:
	if ap == 0 {
		l = ao
		goto c
	}
	cF = 1
	goto L
aX:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eI
	Fn1016(m, b+1760, b+1248)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto aY
aZ:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eK
	Fn1127(m, b+1776, b+1216, 117)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = aa
	if 1 < uint64(L+-1) {
		goto a0
	}
	dR = float64(0)
	if base.F64_gt(aa, dR)|base.F64_lt(aa, dR) == 1 {
		ab = Z
		S = l
		A = aa
		N = L
		goto d
	}
M:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eO
	Fn1127(m, b+1776, b+1184, 118)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iC = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ab = Z
	S = l
	A = iC
	N = eP
	goto d
a0:
	if L == 0 {
		goto M
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eM
	g3 = Fn2524(m, b+1200)
	a = m.M
	if g3 != 0 {
		ab = Z
		S = l
		A = aa
		N = L
		goto d
	}
	goto M
aJ:
	dS = float64(1)
	goto aK
B:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bN
	bO = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bO
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bN
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eT
	Fn1160(m, b+1760, b+1168, b+1152, b+1136)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto A
ap:
	hc = Fn2540(m, cK, 72)
	a = m.M
	u = hc
	goto aq
ar:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e5
	Fn1570(m, b+1776, b+1120, b+1104)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto C
as:
	if cN&33 != 0 {
		goto a1
	}
	cR = 0
a2:
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e1
	Fn1048(m, b+1776, b+1056, b+1040, 0, cR)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto C
a1:
	cO = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	cP = 0
	if cP < cO {
		goto a3
	}
	cQ = cP
a4:
	cR = cQ
	goto a2
a3:
	cQ = cO
	goto a4
F:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ci
	goto n
D:
	as = d + u
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1 <= a8 {
		goto a5
	}
	bm = 0
	P = 195
	bz = float64(0)
a6:
	if a8 != 0 {
		goto a7
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gg
	goto z
E:
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bQ
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e8
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bQ
	Fn1155(m, b+1728, b+1008, b+992)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto av
au:
	if o&4398046511104 != 0 {
		cT = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
a8:
	Fn2538(m, 42, 56648)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dT = base.F64_convert_i32_s(R)
	cU = 0
	v = cU
	a9 = cU
	O = 195
	bs = float64(0)
a9:
	bt = base.F64_convert_i32_s(v)
	if -1 < v {
		w = v
		goto ba
	}
	if base.F64_gt(bt, float64(0)) != 0 {
		goto bb
	}
	cV = 0
bc:
	w = cV
ba:
	if 2147483646 < uint32(w) {
		goto N
	}
	if base.F64_ne(bt, base.F64_convert_i32_u(w)) != 0 {
		goto N
	}
	bu = float64(0)
	aU = 0
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(hm) <= uint32(w) {
		q = aU
		B = bu
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(hn) <= uint32(w) {
		q = aU
		B = bu
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(as)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ho+w<<3)))
	if p == 0 {
		q = aU
		B = bu
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto bd
	}
	q = 1
	B = base.F64_reinterpret_i64(p)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fd
	Fn1156(m, b+1776, b+784)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if hr != 72 {
		goto O
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ba = d + base.I32_trunc_sat_f64_u(iH)
	hs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if hs == 0 {
		goto O
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if ht == 0 {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+hu)))
	if r == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(r) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = r
p:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bW
bf:
	dU = base.F64_add(iG, float64(-1))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iI
	if bY&4294967167 != 67 {
		goto bg
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fh
bh:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fl
	bZ = 4674235035908308992
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b0
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b0
	Fn1155(m, b+1776, b+720, b+704)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dV
	if base.I32_wrap_i64(b1) == 1 {
		C = dV
		goto bi
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fp
	Fn1023(m, b+1776, b+688)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	C = iJ
bi:
	if base.F64_lt(dU, float64(0)) != 0 {
		goto bj
	}
	D = dU
bk:
	bv = float64(0)
	if base.F64_gt(C, bv)|base.F64_lt(C, bv) != 1 {
		ac = bv
		goto q
	}
	if base.F64_ne(base.F64_abs(C), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bl
	}
	ac = C
q:
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[9]))))
	bb = cY * 12
	at = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	hz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[11])))
	if uint32(hz) <= uint32(at) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10]))) = at + cZ
	hA = *(*int32)(unsafe.Add(a, _consts[12]))
	hB = 72
	*(*uint8)(unsafe.Add(a, uint32(hA+int32(uint32(at)>>4)))) = uint8(hB)
	x = at
bn:
	hD = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	au = c0 + x
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 4
	c1 = x + 16
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	base.MemoryFill(m, c0+c1, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(x)
	dY = float64(0)
	if base.F64_lt(ac, dY) != 0 {
		goto bo
	}
	bw = ac
bp:
	if base.F64_ge(D, float64(1)) == 0 {
		goto bq
	}
	av = 1
br:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fr
	Fn1626(m, b+1776, b+672, av)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if base.I32_wrap_i64(af) != 0 {
		goto bs
	}
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		aV = af
		dZ = bx
		goto bt
	}
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = af
	if af&4294967167 != 67 {
		goto bu
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ft
bv:
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aV = fw
	dZ = iK
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fx
	Fn2623(m, b+1776, x, b+640)
	a = m.M
	c2 = av + 1
	if c2 < av {
		goto bw
	}
	bc = c2
bx:
	if base.F64_ge(D, base.F64_convert_i32_s(bc)) != 0 {
		av = bc
		goto br
	}
bq:
	if base.F64_gt(bw, dT) != 0 {
		goto by
	}
	e = bw
bz:
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b2
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fz
	b3 = 4674243832001331200
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	Fn1155(m, b+1568, b+624, b+608)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if aT != 6 {
		goto bA
	}
	E = base.F64_add(D, float64(4))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	bd = base.I32_trunc_sat_f64_s(E)
bB:
	be = 0
	if be < bd {
		goto bC
	}
	aw = be
bD:
	c5 = 4
	if c5 < aw {
		goto bE
	}
	ax = c5
bF:
	if 16777217 <= aw {
		goto bG
	}
	ay = ax << 3
	c6 = ay + 16
	if uint32(c6) < 8193 {
		goto bH
	}
	hH = Fn2540(m, c6, 72)
	a = m.M
	g = hH
R:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = da + g
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	db = g + 16
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aA))) = be
	if ay == c9 {
		goto bI
	}
	base.MemoryFill(m, da+db, int32(0), ay)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(g)
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fB
	Fn2623(m, b+1776, g, b+592)
	a = m.M
	if base.F64_gt(D, float64(0)) == 0 {
		goto bJ
	}
	bg = d + x
	T = 0
	aK = float64(0)
bK:
	if -1 < T {
		y = T
		goto bL
	}
	if base.F64_gt(aK, float64(0)) != 0 {
		goto bM
	}
	dc = 0
bN:
	y = dc
bL:
	if 2147483646 < uint32(y) {
		goto S
	}
	if base.F64_ne(aK, base.F64_convert_i32_u(y)) != 0 {
		goto S
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(hM) <= uint32(y) {
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if uint32(hN) <= uint32(y) {
		goto r
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+hO+y<<3)))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = s
s:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fG
bP:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fI
	Fn2623(m, b+1776, g, b+544)
	a = m.M
	de = T + 1
	if de < T {
		goto bQ
	}
	bh = de
bR:
	d0 = base.F64_convert_i32_s(bh)
	if base.F64_gt(D, d0) != 0 {
		T = bh
		aK = d0
		goto bK
	}
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = e
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fJ
	df = b + 1776
	Fn2623(m, df, g, b+528)
	a = m.M
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fL
	Fn2623(m, df, g, b+512)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hQ != 0 {
		goto bS
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		goto bT
	}
bS:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fN
	Fn2623(m, b+1776, g, b+496)
	a = m.M
bT:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fR
	Fn2483(m, b+1776, b+480, b+464, b+448, b+432)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iM
	if b7&4294967167 != 67 {
		goto bU
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fT
bV:
	iN = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aW = fW
	d1 = iN
bW:
	by = base.F64_convert_i32_s(a9)
	if base.F64_ge(e, by) == 0 {
		aE = a9
		ai = O
		aM = bs
		goto T
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto U
	}
	dl = base.I32_trunc_sat_f64_s(e)
bX:
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iQ))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	d2 = base.F64_convert_i32_s(dl)
	if t != 195 {
		goto bY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d2
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b8
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ag
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ga
	Fn1596(m, b+1728, b+272, b+256, b+240)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
bZ:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = O
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	dm = b + 1760
	Fn2624(m, dm, b+224, b+208)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aW
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ge
	Fn2624(m, dm, b+192, b+176)
	a = m.M
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aB = d + base.I32_trunc_sat_f64_u(iR)
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dn != -1 {
		bk = dn
		goto V
	}
	aL = float64(0)
	hX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d+(hX-aC)+-4)))
	if aD < 0 {
		i = aL
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if 83 <= U {
		goto b0
	}
	V = 1
t:
	bi = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if -1 < bi {
		goto b1
	}
	if aD < aC {
		i = aL
		goto j
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aD-aC), base.F64_convert_i32_u(V)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto W
	}
	bj = base.I32_trunc_sat_f64_s(F)
b2:
	if bj < 0 {
		i = aL
		goto j
	}
	ds = bj
b3:
	i = base.F64_convert_i32_u(ds)
j:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto X
	}
	bk = base.I32_trunc_sat_f64_s(i)
V:
	G = base.F64_add(e, base.F64_convert_i32_s(bk))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	aE = base.I32_trunc_sat_f64_s(G)
	ai = cd
	aM = d3
T:
	dx = v + 1
	if dx < v {
		goto b4
	}
	bl = dx
b5:
	if bl < a8 {
		v = bl
		a9 = aE
		O = ai
		bs = aM
		goto a9
	}
	bm = aE
	P = ai
	bz = aM
	goto a6
bb:
	cV = -1
	goto bc
Z:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	q = fc
	B = iF
	goto e
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bt
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bS
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bS
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fb
	Fn1155(m, b+1776, b+816, b+800)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto Z
bd:
	if p&4398046511104 != 0 {
		cW = b + 1776
		*(*int64)(unsafe.Add(a, uint32(cW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto Z
	}
	q = int64(uint64(p)>>43) & 255
	B = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
P:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bV
	goto p
O:
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bT
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ff
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	Fn1155(m, b+1744, b+768, b+752)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bf
be:
	if r&4398046511104 != 0 {
		cX = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
bg:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fj
	Fn1016(m, b+1760, b+736)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto bh
bj:
	D = float64(0)
	goto bk
bl:
	dW = float64(0)
	dX = base.F64_trunc(C)
	if base.F64_eq(dX, dW) != 0 {
		ac = dW
		goto q
	}
	ac = dX
	goto q
bm:
	hC = Fn2540(m, cZ, 72)
	a = m.M
	x = hC
	goto bn
bo:
	bw = dY
	goto bp
bu:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fv
	Fn1016(m, b+1760, b+656)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto bv
bw:
	bc = 2147483647
	goto bx
by:
	e = dT
	goto bz
bA:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hT != 7 {
		goto b6
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iO) == 0 {
		goto a8
	}
b6:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	di = base.I32_trunc_sat_f64_s(e)
b7:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f6
	Fn1226(m, b+1776, b+400, b+384, di, b+368, b+352, b+336)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aW = f7
	d1 = iP
	goto bW
Q:
	if base.F64_lt(E, float64(0)) != 0 {
		goto b8
	}
	c3 = 2147483647
b9:
	if base.F64_ne(E, E) != 0 {
		goto ca
	}
	c4 = c3
cb:
	bd = c4
	goto bB
b8:
	c3 = -2147483648
	goto b9
ca:
	c4 = 0
	goto cb
bC:
	aw = bd
	goto bD
bE:
	ax = aw
	goto bF
bG:
	Fn2608(m, base.I64_extend_i32_u(ax))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+23)>>3))+uint32(_consts[69]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[9]))))
	bf = c7 * 12
	az = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	hI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	if !(uint32(hI) <= uint32(az)) {
		*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10]))) = az + c8
		hJ = *(*int32)(unsafe.Add(a, _consts[12]))
		hK = 72
		*(*uint8)(unsafe.Add(a, uint32(hJ+int32(uint32(az)>>4)))) = uint8(hK)
		g = az
		goto R
	}
	hL = Fn2540(m, c8, 72)
	a = m.M
	g = hL
	goto R
bM:
	dc = -1
	goto bN
r:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b5
	goto s
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aK
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b4
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fE
	Fn1155(m, b+1664, b+576, b+560)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto bP
bO:
	if s&4398046511104 != 0 {
		dd = b + 1776
		*(*int64)(unsafe.Add(a, uint32(dd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
bQ:
	bh = 2147483647
	goto bR
bU:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fV
	Fn1016(m, b+1760, b+416)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto bV
aa:
	if base.F64_lt(e, float64(0)) != 0 {
		goto cc
	}
	dg = 2147483647
cd:
	if base.F64_ne(e, e) != 0 {
		goto ce
	}
	dh = dg
cf:
	di = dh
	goto b7
cc:
	dg = -2147483648
	goto cd
ce:
	dh = 0
	goto cf
U:
	if base.F64_lt(e, float64(0)) != 0 {
		goto cg
	}
	dj = 2147483647
ch:
	if base.F64_ne(e, e) != 0 {
		goto ci
	}
	dk = dj
cj:
	dl = dk
	goto bX
cg:
	dj = -2147483648
	goto ch
ci:
	dk = 0
	goto cj
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d2
	b9 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b9
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ah
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gd
	Fn1145(m, b+1728, b+320, b+304, b+288)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto bZ
b0:
	if !(85 <= uint32(U)) {
		V = 2
		goto t
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto t
	}
	if U == 90 {
		goto ck
	}
	do = 8
cl:
	if U == 89 {
		goto cm
	}
	dp = do
cn:
	V = dp
	goto t
ck:
	do = 4
	goto cl
cm:
	dp = 2
	goto cn
W:
	if base.F64_lt(F, float64(0)) != 0 {
		goto co
	}
	dq = 2147483647
cp:
	if base.F64_ne(F, F) != 0 {
		goto cq
	}
	dr = dq
cr:
	bj = dr
	goto b2
b1:
	if bi*V+aC <= aD {
		ds = bi
		goto b3
	}
	i = aL
	goto j
co:
	dq = -2147483648
	goto cp
cq:
	dr = 0
	goto cr
X:
	if base.F64_lt(i, float64(0)) != 0 {
		goto cs
	}
	dt = 2147483647
ct:
	if base.F64_ne(i, i) != 0 {
		goto cu
	}
	du = dt
cv:
	bk = du
	goto V
cs:
	dt = -2147483648
	goto ct
cu:
	du = 0
	goto cv
Y:
	if base.F64_lt(G, float64(0)) != 0 {
		goto cw
	}
	dv = 2147483647
cx:
	if base.F64_ne(G, G) != 0 {
		goto cy
	}
	dw = dv
cz:
	aE = dw
	ai = cd
	aM = d3
	goto T
cw:
	dv = -2147483648
	goto cx
cy:
	dw = 0
	goto cz
b4:
	bl = 2147483647
	goto b5
a7:
	if R <= bm {
		aZ = P
		bA = bz
		goto cA
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iS))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	d4 = base.F64_convert_i32_s(R)
	d5 = base.F64_convert_i32_s(bm)
	if t != 195 {
		goto cB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d4
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ce
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aj
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gj
	Fn1596(m, b+1728, b+112, b+96, b+80)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
cC:
	iT = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iT
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gn
	Fn2624(m, b+1744, b+64, b+48)
	a = m.M
	iU = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	aZ = gp
	bA = iU
cA:
	if aZ&-129 != 67 {
		goto ab
	}
	n = base.I32_trunc_sat_f64_u(bA)
	h0 = *(*int32)(unsafe.Add(a, _consts[70]))
	if h0 != n {
		goto cD
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = h1
cD:
	h2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if h2 != n {
		goto cE
	}
	h3 = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = h3
cE:
	h4 = *(*int32)(unsafe.Add(a, _consts[74]))
	if h4 != n {
		goto cF
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = h5
cF:
	h6 = *(*int32)(unsafe.Add(a, _consts[76]))
	if h6 != n {
		goto cG
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = h7
cG:
	h8 = *(*int32)(unsafe.Add(a, _consts[78]))
	if h8 != n {
		goto cH
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = h9
cH:
	ia = *(*int32)(unsafe.Add(a, _consts[80]))
	if ia != n {
		goto cI
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = ib
cI:
	ic = *(*int32)(unsafe.Add(a, _consts[82]))
	if ic != n {
		goto cJ
	}
	id = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = id
cJ:
	ie = *(*int32)(unsafe.Add(a, _consts[84]))
	if ie != n {
		goto ab
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = ig
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*float64)(unsafe.Add(a, uint32(l0))) = bA
	goto z
cB:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d4
	cf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cf
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ak
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gm
	Fn1145(m, b+1728, b+160, b+144, b+128)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto cC
aw:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gt
	Fn1016(m, b+1760, b+976)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto ax
ay:
	if !(85 <= uint32(W)) {
		X = 2
		goto o
	}
	if !(87 <= uint32(W)) {
		X = 4
		goto o
	}
	if W == 90 {
		goto cK
	}
	dz = 8
cL:
	if W == 89 {
		goto cM
	}
	dA = dz
cN:
	X = dA
	goto o
cK:
	dz = 4
	goto cL
cM:
	dA = 2
	goto cN
H:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cO
	}
	dB = 2147483647
cP:
	if base.F64_ne(H, H) != 0 {
		goto cQ
	}
	dC = dB
cR:
	bo = dC
	goto aA
az:
	if bn*X+aG <= aH {
		dD = bn
		goto aB
	}
	j = aN
	goto h
cO:
	dB = -2147483648
	goto cP
cQ:
	dC = 0
	goto cR
I:
	if base.F64_lt(j, float64(0)) != 0 {
		goto cS
	}
	dE = 2147483647
cT:
	if base.F64_ne(j, j) != 0 {
		goto cU
	}
	dF = dE
cV:
	bp = dF
	goto G
cS:
	dE = -2147483648
	goto cT
cU:
	dF = 0
	goto cV
J:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cm
	cn = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cn
	gx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cm
	Fn1155(m, b+1760, b+960, b+944)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto aC
aD:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gB
	Fn1023(m, b+1776, b+928)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	I = iZ
	goto aE
aG:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gH
	dH = b + 1744
	aI = b + 912
	ip = m.G0
	Y = ip - 16
	m.G0 = Y
	aP = *(*float64)(unsafe.Add(a, uint32(b+896)))
	K = base.F64_add(aP, float64(1))
	i0 = *(*float64)(unsafe.Add(a, uint32(b+880)))
	if base.F64_eq(i0, float64(0)) != 0 {
		aR = K
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, _consts[3]))
	i1 = *(*float64)(unsafe.Add(a, uint32(aI)))
	dJ = base.I32_trunc_sat_f64_u(i1)
	dK = *(*int32)(unsafe.Add(a, uint32(dI+dJ)))
	if dK != -1 {
		dL = dK
		goto cW
	}
	gI = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = gJ
	iq = Fn1101(m, Y)
	a = m.M
	dL = iq
cW:
	if base.F64_ge(K, base.F64_convert_i32_s(dL)) != 0 {
		aR = K
		goto u
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if ir != 67 {
		aR = K
		goto u
	}
	aQ = base.F64_add(base.F64_add(aP, aP), base.F64_convert_i32_u(dJ))
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	dM = base.I32_trunc_sat_f64_s(aQ)
cX:
	dN = dI + dM
	it = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+6)))
	if uint32((it+8192)&65535) < 64512 {
		goto cY
	}
	ea = base.F64_add(aP, float64(2))
cZ:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+4)))
	if iu&64512 != 55296 {
		goto c0
	}
	eb = ea
c1:
	aR = eb
u:
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(dH))) = aR
	m.G0 = Y + 16
	goto aH
ac:
	is = Fn2527(m, aQ)
	a = m.M
	dM = is
	goto cX
cY:
	ea = K
	goto cZ
c0:
	eb = K
	goto c1
b:
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cq
	cr = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cr
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cq
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gO
	Fn1160(m, b+1760, b+864, b+848, b+832)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto g
K:
	if base.F64_lt(f, float64(0)) != 0 {
		goto c2
	}
	dO = 2147483647
c3:
	if base.F64_ne(f, f) != 0 {
		goto c4
	}
	dP = dO
c5:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dP
	goto g
c2:
	dO = -2147483648
	goto c3
c4:
	dP = 0
	goto c5
}
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, ay, E, bi, bj, eK, eL, F, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, bk, eX, eY, S, eZ, e0, e1, bl, bm, p, bn, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, bo, bp, fe, ff, bq, fg int64
	var fh, az, fi, br, bs, bt, fj, fk, bu, bv, fl, fm, bw, fn, fo, bx int64
	var by, bz, fp, fq, fr, fs, ft, fu, fv, fw, bA, bB, bC, fx, fy, fz int64
	var bD, bE, bF, bG, fA, fB, bH, bI, bJ, fC, fD, fE, bK, bL, bM, bN int64
	var fF, fG, fH, fI, n, fJ, bO, fK, fL, fM, fN, bP, bQ, fO, fP, bR int64
	var fQ, fR, fS, bS, bT, q, bU, fT, fU, bV, fV, fW, fX, bW, bX, fY int64
	var fZ, f0, f1, bY, bZ, b0, b1, f2, f3, b2, b3, b4, b5, f4, f5, b6 int64
	var b7, b8, b9, f6, f7, f8, f9, ca, ga, gb, aA, gc, gd, ge, gf, gg int64
	var aB, gh, gi, gj, G, cb, gk, gl, T, cc, cd, gm, gn, gp, ce, cf int64
	var cg, gq, gr, gs, ch, ci, cj, gt, gu, gv, ck, cl, cm, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, cn, co, gF, gG, gH, gI, cp, cq, cr, cs int64
	var gJ, gK, ct, cu, cv, cw, gL, gM, cx, cy, cz, cA, gN, gO, gP, gQ int64
	var gR, b, r, gS, cB, gT, e, gU, gV, gW, gX, aC, U, gY, V, W int32
	var cC, cD, cE, H, aD, cF, cG, aE, aF, cH, cI, cJ, cK, cL, cM, aG int32
	var X, gZ, g0, g1, Y, aH, cN, cO, cP, cQ, cR, v, k, cS, aI, g2 int32
	var g3, g4, g5, g6, Z, g7, g8, g9, ha, hb, hc, aJ, cT, aK, hd, he int32
	var hf, hg, hh, f, hi, hj, cU, cV, aL, cW, w, aa, aM, cX, cY, cZ int32
	var c0, aN, c1, I, aO, c2, c3, c4, c5, ab, aP, J, c6, c7, c8, aQ int32
	var aR, c9, da, db, dc, dd, de, df, dg, aS, ac, hk, hl, hm, ad, aT int32
	var dh, di, dj, hn, ho, hp, hq, hr, aU, ae, dk, dl, hs, dm, af, aV int32
	var ht, dn, aW, do, dp, K, dq, dr, s, ds, g, x, ag, hu, aX, L int32
	var dt, du, dv, dw, ah, dx, hv, hw, dy, dz, N, aY, hx, dA, hy, dB int32
	var dC, hz, dD, ai, hA, aZ, a0, aj, dE, dF, hB, ak, a1, al, hC, dG int32
	var O, dH, dI, hD, dJ, dK, hE, dL, a2, hF, hG, dM, a3, dN, dO, P int32
	var dP, hH, hI, a4, a5, a6, hJ, dQ, hK, y, hL, dR, dS, dT, hM, hN int32
	var hO, am, a7, hP, hQ, dU, dV, dW, dX, dY, dZ, an, hR, a8, a9, hS int32
	var d0, d1, hT, ao, d2, hU, d3, d4, hV, d5, d, d6, d7, ba, ap, z int32
	var hW, hX, hY, d8, d9, ea, bb, aq, hZ, h0, h1, ar, bc, eb, ec, ed int32
	var ee, A, h2, h3, h4, ef, h5, h6, h7, h8, h9, ia, h, ib, eg, bd int32
	var eh, ic, ei, i, as, ej, ek, el, be, at, id, ie, ig, au, bf, em int32
	var en, eo, ep, ih, ii, eq, er, ij, es, ik, il, et, eu, im, ev, ew int32
	var in, ex, ey, ez, io, ip, iq, eA, ir, is, it, iu, iv, iw int32
	var ix, av, iy, aw, l, iz, t, ax, B, j, C, eB, eC, eD, eE, eF float64
	var iA, Q, iB, eG, eH, o, iC, R, D, u, bg, iD, eI, iE, eJ, iF float64
	var iG, bh float64
	_, _ = hb, ia
	c = 0
	gR = m.G0
	b = gR - 2032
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
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == c {
		goto p
	}
	ix = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(ix)
	if ay != 7 {
		goto M
	}
	if r == 0 {
		goto p
	}
M:
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(E) != 7 {
		aw = av
		F = E
		goto q
	}
	if base.I32_trunc_sat_f64_u(av) == 0 {
		aw = av
		F = E
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = E
	bi = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bj
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eK
	Fn1161(m, b+1984, b+1408, b+1392)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	aw = iy
	F = eL
q:
	cB = base.I32_wrap_i64(F)
	if cB != 5 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aw
r:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eR
	e = base.I32_wrap_i64(ay)
	if e != 33 {
		goto O
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	Fn1315(m, l0, b+16, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
c:
	m.G0 = b + 2032
	return
l:
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cn
	co = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = co
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gI
	Fn1176(m, b+2016, b+208, b+192, b+176, 344506837)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	cp = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cq
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cr
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gK
	Fn1176(m, b+2016, b+160, b+144, b+128, 1217607948)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	ct = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cu
	cv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cv
	cw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gM
	Fn1176(m, b+2016, b+112, b+96, b+80, -2091850227)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	cx = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cx
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cy
	cz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cz
	cA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	Fn1176(m, b+2016, b+64, b+48, b+32, 378559351)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gQ
	goto c
s:
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gE
	Fn1120(m, b+1904, b+304, b+288)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto l
t:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ba = base.I32_trunc_sat_f64_s(u)
P:
	if ba != 0 {
		goto Q
	}
	if f == -1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	z = ap + base.I32_trunc_sat_f64_u(Q)
	hW = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(hW) <= uint32(f) {
		goto v
	}
	hX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(hX) <= uint32(f) {
		goto v
	}
	hY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fS = *(*int64)(unsafe.Add(a, uint32(ap+hY+f<<3)))
	if fS != 0 {
		goto S
	}
v:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto c
m:
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	ds = base.I32_trunc_sat_f64_u(eH)
	if ds == 0 {
		d = cU
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	x = g + ds
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if ag != 0 {
		goto T
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fJ
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = eH
	hu = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = hu * 20
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = aX + L
	if base.I32_wrap_i64(n) != 5 {
		goto U
	}
	if aX < 1 {
		goto g
	}
	du = base.I32_trunc_sat_f64_u(o)
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto V
	}
	dw = dv
W:
	ah = L
X:
	dx = g + ah
	hv = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	if hv != dw {
		goto Y
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dx+18))))
	if hw&255 == 5 {
		y = ah
		goto d
	}
Y:
	dy = ah + 20
	if dy < dt {
		ah = dy
		goto X
	}
g:
	d = 0
b:
	u = base.F64_convert_i32_s(d)
	goto t
h:
	dq = (int32(uint32(K)>>15) ^ K) * -2048144777
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477379
	s = int32(uint32(dr)>>16) ^ dr
	goto m
Z:
	aU = w + aM
	if aM < 4 {
		af = w
		aV = 374761393
		goto aa
	}
	ae = w
	dk = 374761393
ab:
	dl = ae + 4
	hs = *(*int32)(unsafe.Add(a, uint32(aa+4+ae)))
	dm = base.I32_rotl(hs*-1028477379+dk, int32(17)) * 668265263
	if ae+8 <= aU {
		ae = dl
		dk = dm
		goto ab
	}
	af = dl
	aV = dm
aa:
	if aU == af {
		aW = aV
		goto ac
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aa+af)+4))
	dn = -1
	aW = base.I32_rotl(ht&int32(int64(dn<<(uint((aU-af)<<3)%32))^int64(dn))*-1028477379+aV, int32(17)) * 668265263
ac:
	do = (int32(uint32(aW)>>15) ^ aW) * -2048144777
	dp = (int32(uint32(do)>>13) ^ do) * -1028477379
	s = int32(uint32(dp)>>16) ^ dp
	goto m
p:
	Fn2538(m, 42, 6192)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = aw
	if cB&-129 == 67 {
		eM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
		*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(b)+2016))
		*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eN
		goto r
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eP
	Fn1016(m, b+2000, b+1376)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto r
O:
	if 11 < uint32(e+-80) {
		goto ad
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if eW&4294967167 == 67 {
		goto ae
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bk
af:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = S
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eZ
	if base.I32_wrap_i64(S) != 1 {
		goto ag
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = S
	if S == 1 {
		t = l
		goto ah
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e1
	Fn1035(m, b+2016, b+320)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	t = iz
ah:
	if base.F64_gt(t, float64(0)) == 0 {
		goto w
	}
	if base.F64_le(t, float64(2.147483647e+09)) == 0 {
		goto w
	}
	if base.F64_eq(t, base.F64_trunc(t)) != 0 {
		goto ai
	}
w:
	if base.F64_ne(base.F64_sub(t, base.F64_trunc(t)), float64(0)) != 0 {
		goto x
	}
ai:
	ax = float64(0)
	gX = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	U = aC + r
	gY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aC+(gY-V)+-4)))
	if W < gX {
		j = ax
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if -1 < cC {
		aF = cC
		goto y
	}
	if 83 <= uint32(e) {
		goto aj
	}
	H = 1
n:
	aD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if -1 < aD {
		goto ak
	}
	if W < V {
		j = ax
		goto i
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(W-V), base.F64_convert_i32_u(H)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aE = base.I32_trunc_sat_f64_s(B)
al:
	if aE < 0 {
		j = ax
		goto i
	}
	aF = aE
y:
	j = base.F64_convert_i32_u(aF)
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cJ = base.I32_trunc_sat_f64_s(j)
am:
	if base.F64_ge(l, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(l, base.F64_convert_i32_s(cJ)) != 0 {
		goto an
	}
x:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto c
B:
	de = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	df = 7
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[9]))))
	aS = de * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10])))
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[11])))
	if uint32(hk) <= uint32(ac) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10]))) = ac + dg
	hl = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(hl+int32(uint32(ac)>>4)))) = uint8(df)
	ad = ac
ap:
	aT = aJ + ad
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = 281474976841728
	dh = ad + 16
	di = 2147483647
	if uint32(dh) < uint32(di) {
		goto aq
	}
	dj = di
ar:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(ad)
	bA = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bA
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bC
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bA
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fz
	Fn1176(m, b+2016, b+1168, b+1152, b+1136, 344506837)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	bD = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bG
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fB
	Fn1176(m, b+2016, b+1120, b+1104, b+1088, 1217607948)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if bz != 1 {
		goto as
	}
	eG = float64(0)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eG
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bH
	bI = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bH
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fE
	Fn1176(m, b+2016, b+1072, b+1056, b+1040, -2091850227)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	bK = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bM
	bN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bN
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fG
	Fn1176(m, b+2016, b+1024, b+1008, b+992, 378559351)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	goto c
e:
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fq
	Fn1163(m, b+2016, b+976)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l1))) = fs
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hj != 7 {
		u = float64(0)
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fw
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cV == 5 {
		s = cU
		goto m
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aL = base.I32_trunc_sat_f64_u(iB)
	cW = 2147483647
	if uint32(aL) < uint32(cW) {
		goto au
	}
	w = cW
av:
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = *(*int32)(unsafe.Add(a, uint32(aa+aL)))
	if cV != 67 {
		goto Z
	}
	cX = 1
	cY = aM << (uint(cX) % 32)
	if cX <= cY {
		goto aw
	}
	K = 374761393
	goto h
C:
	if e == 36 {
		goto D
	}
	if e == 195 {
		goto D
	}
	if e != 67 {
		goto ax
	}
D:
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	cT = *(*int32)(unsafe.Add(a, uint32(aJ+r)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	aK = Fn1117(m, b+1280)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if aK == -1 {
		goto ay
	}
	if aK < cT {
		goto az
	}
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = br
j:
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1864)))
	if bz != 0 {
		goto B
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.I32_trunc_sat_f64_u(iA) != 0 {
		goto B
	}
ax:
	Q = eD
	f = -1
	goto e
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	eC = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eC
	eD = eC
	goto C
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	C = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = C
	if e != 72 {
		eD = C
		goto C
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fd
	Z = Fn1117(m, b+1360)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if base.I32_wrap_i64(bo) != 195 {
		Q = C
		f = Z
		goto e
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eB
	g8 = *(*int32)(unsafe.Add(a, _consts[3]))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+base.I32_trunc_sat_f64_u(eB))))
	if g9 != 6 {
		Q = C
		f = Z
		goto e
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bp
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ff
	bq = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bp
	ha = Fn2631(m, b+1344, b+1328)
	a = m.M
	if ha == 0 {
		Q = C
		f = Z
		goto e
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fh
	hb = Fn1537(m, b+1312)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Q = C
	f = Z
	goto e
ae:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eY
	Fn1639(m, b+2016, b+1296)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto af
an:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	cL = 7
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[9]))))
	aG = cK * 12
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[11])))
	if uint32(gZ) <= uint32(X) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10]))) = X + cM
	g0 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(g0+int32(uint32(X)>>4)))) = uint8(cL)
	Y = X
aB:
	aH = aC + Y
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = 281474976841728
	cN = Y + 16
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto aC
	}
	cP = cO
aD:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(Y)
	cQ = e & 255
	switch cQ + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	if cQ == 195 {
		goto s
	}
aE:
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fb
	Fn1155(m, b+1904, b+240, b+224)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto l
aj:
	if !(85 <= uint32(e)) {
		H = 2
		goto n
	}
	if !(87 <= uint32(e)) {
		H = 4
		goto n
	}
	if e == 90 {
		goto aG
	}
	cD = 8
aH:
	if e == 89 {
		goto aI
	}
	cE = cD
aJ:
	H = cE
	goto n
aG:
	cD = 4
	goto aH
aI:
	cE = 2
	goto aJ
z:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aK
	}
	cF = 2147483647
aL:
	if base.F64_ne(B, B) != 0 {
		goto aM
	}
	cG = cF
aN:
	aE = cG
	goto al
ak:
	if aD*H+V <= W {
		aF = aD
		goto y
	}
	j = ax
	goto i
aK:
	cF = -2147483648
	goto aL
aM:
	cG = 0
	goto aN
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aO
	}
	cH = 2147483647
aP:
	if base.F64_ne(j, j) != 0 {
		goto aQ
	}
	cI = cH
aR:
	cJ = cI
	goto am
aO:
	cH = -2147483648
	goto aP
aQ:
	cI = 0
	goto aR
aA:
	g1 = Fn2540(m, cM, cL)
	a = m.M
	Y = g1
	goto aB
aC:
	cP = cN
	goto aD
aF:
	if base.F64_gt(l, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto E
	}
	v = base.I32_trunc_sat_f64_u(l)
aS:
	if 2147483646 < uint32(v) {
		goto F
	}
	if base.F64_ne(l, base.F64_convert_i32_u(v)) != 0 {
		goto F
	}
	k = b + 1888
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = cS + r
	g2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(g2) <= uint32(v) {
		goto aT
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(v) < uint32(g3) {
		goto aU
	}
aT:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(k))) = bm
f:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	goto l
E:
	if base.F64_gt(l, float64(0)) != 0 {
		goto aV
	}
	cR = 0
aW:
	v = cR
	goto aS
aV:
	cR = -1
	goto aW
F:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn1155(m, b+1888, b+272, b+256)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto f
aU:
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	p = *(*int64)(unsafe.Add(a, uint32(cS+g4+v<<3)))
	if p == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = bn
		*(*int64)(unsafe.Add(a, uint32(k))) = bn
		goto f
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = p
		goto f
	}
	if p&4398046511104 != 0 {
		Fn2519(m, k, p)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
ay:
	if base.I32_wrap_i64(az) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eE
	hg = *(*int32)(unsafe.Add(a, uint32(aJ+base.I32_trunc_sat_f64_u(eE))))
	if hg != 6 {
		goto o
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bw
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fo
	bx = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bw
	hh = Fn2631(m, b+1200, b+1184)
	a = m.M
	if hh == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_s(cT)
	goto j
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(r)
	eF = base.F64_convert_i32_s(aK)
	if e != 195 {
		goto aX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = eF
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bt
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bt
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fk
	Fn1120(m, b+1856, b+1232, b+1216)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto j
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = eF
	bu = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bv
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bv
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fm
	Fn1120(m, b+1856, b+1264, b+1248)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto j
o:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = by
	goto j
au:
	w = aL
	goto av
aw:
	cZ = cY + w
	c0 = 0
	aN = c0
	c1 = c0
	I = w + 2
	aO = 374761393
aY:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(aa+I+2))))
	c3 = int32(int64(c2&255<<(uint(aN)%32)) | int64(c1))
	c4 = aN + 8
	if c4 != 32 {
		ab = c4
		aP = c3
		J = aO
		goto aZ
	}
	c5 = 0
	ab = c5
	aP = c5
	J = base.I32_rotl(c3*-1028477379+aO, int32(17)) * 668265263
aZ:
	c6 = int32(uint32(c2) >> 8)
	if c6 == 0 {
		aQ = ab
		aR = aP
		goto a0
	}
	c7 = int32(int64(c6<<(uint(ab)%32)) | int64(aP))
	c8 = ab + 8
	if c8 == 32 {
		goto a1
	}
	aQ = c8
	aR = c7
a0:
	if cZ <= I {
		goto a2
	}
	db = aQ
	dc = aR
	dd = J
a3:
	aN = db
	c1 = dc
	I = I + 2
	aO = dd
	goto aY
a2:
	if aQ == 0 {
		K = J
		goto h
	}
	K = base.I32_rotl(aR*-1028477379+J, int32(17)) * 668265263
	goto h
a1:
	c9 = base.I32_rotl(c7*-1028477379+J, int32(17)) * 668265263
	da = 0
	if I < cZ {
		db = da
		dc = da
		dd = c9
		goto a3
	}
	K = c9
	goto h
ao:
	hm = Fn2540(m, dg, df)
	a = m.M
	ad = hm
	goto ap
aq:
	dj = dh
	goto ar
as:
	eG = float64(1)
	goto at
T:
	if base.I32_wrap_i64(n) != 5 {
		goto a4
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if dT != 0 {
		goto a5
	}
	d = 0
	goto b
d:
	if y != 0 {
		goto a6
	}
	d = 0
	goto b
U:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if dz&8 != 0 {
		goto a7
	}
	if aX < 1 {
		goto g
	}
	N = L
a8:
	aY = g + N
	hx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if hx != s {
		goto a9
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if dA == base.I32_trunc_sat_f64_u(o) {
		y = N
		goto d
	}
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dA)
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fL
	hy = Fn2631(m, b+880, b+864)
	a = m.M
	if hy != 0 {
		y = N
		goto d
	}
a9:
	dB = N + 20
	if dB < dt {
		N = dB
		goto a8
	}
	goto g
V:
	dw = du
	goto W
a7:
	if dz&32 == 0 {
		goto ba
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fN
	dC = b + 2016
	hz = 0
	dD = *(*int32)(unsafe.Add(a, _consts[3]))
	iC = *(*float64)(unsafe.Add(a, uint32(b+928)))
	ai = dD + base.I32_trunc_sat_f64_u(iC)
	hA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aZ = dD + hA
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+19)))
	aj = a0 & 31
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dF = int32(1) << (uint(a0) % 32)
	if dF < 16 {
		ak = hz
		goto G
	}
	if 15 < uint32(aj) {
		goto bb
	}
	R = base.F64_convert_i32_u(int32(5) << (uint(aj) % 32))
bc:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto H
	}
	ak = base.I32_trunc_sat_f64_s(R)
G:
	a1 = int32(int64(aZ) + int64(int32(20)<<(uint(a0)%32)))
	if ak == 0 {
		goto bd
	}
	base.MemoryFill(m, a1, int32(0), ak)
bd:
	if dE < 1 {
		goto be
	}
	al = 0
bf:
	hC = *(*int32)(unsafe.Add(a, uint32(aZ+al*20)))
	dG = hC
bg:
	O = dG & int32(int64(int32(2)<<(uint(aj)%32))+int64(int32(-1)))
	if dF < 32769 {
		goto bh
	}
	dH = 2
	dI = a1 + int32(uint32(O)>>(uint(dH)%32))*20 + O<<(uint(dH)%32)&12
	hD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hD != 0 {
		goto I
	}
	dJ = al + 1
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	a2 = dJ
bi:
	if a2 != dE {
		al = a2
		goto bf
	}
be:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(dC))) = bP
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = bP
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	hG = hF & 223
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(hG)
ba:
	dM = g + L
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+19)))
	dN = int32(int64(dM) + int64(int32(20)<<(uint(a3)%32)))
	dO = s
bj:
	P = dO & int32(int64(int32(2)<<(uint(a3)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a3)%32) < 32769 {
		goto bk
	}
	dP = 2
	hH = *(*int32)(unsafe.Add(a, uint32(dN+int32(uint32(P)>>(uint(dP)%32))*20+P<<(uint(dP)%32)&12)))
	a4 = hH
bl:
	if a4 == 0 {
		goto g
	}
	a5 = L + -20 + a4*20
	a6 = g + a5
	hJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if hJ != s {
		goto bm
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if dQ == base.I32_trunc_sat_f64_u(o) {
		y = a5
		goto d
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dQ)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bQ
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	hK = Fn2631(m, b+912, b+896)
	a = m.M
	if hK != 0 {
		y = a5
		goto d
	}
bm:
	dO = P + 1
	goto bj
H:
	hB = Fn2527(m, R)
	a = m.M
	ak = hB
	goto G
bb:
	R = base.F64_convert_i32_s(int32(10) << (uint(aj) % 32))
	goto bc
bn:
	dL = al + 1
	*(*uint16)(unsafe.Add(a, uint32(dK))) = uint16(dL)
	a2 = dL
	goto bi
I:
	dG = O + 1
	goto bg
bh:
	dK = a1 + O>>3*20 + O<<1&14
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if hE == 0 {
		goto bn
	}
	goto I
bk:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(dN+P>>3*20+P<<1&14))))
	a4 = hI
	goto bl
a6:
	hL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-hL), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto bo
	}
	if base.F64_lt(D, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(D)
		goto b
	}
bo:
	if base.F64_lt(D, float64(0)) != 0 {
		goto bp
	}
	dR = 2147483647
bq:
	if base.F64_ne(D, D) != 0 {
		goto br
	}
	dS = dR
bs:
	d = dS
	goto b
bp:
	dR = -2147483648
	goto bq
br:
	dS = 0
	goto bs
bt:
	d = a7 + 1
	goto b
a4:
	if ag != 1 {
		goto bu
	}
	d = 0
	goto b
a5:
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[86]))
	hO = *(*int32)(unsafe.Add(a, uint32(g+hN+ag*24)+8))
	am = hO + g + 17
	a7 = hM
bv:
	hP = *(*int32)(unsafe.Add(a, uint32(am+-5)))
	if hP != base.I32_trunc_sat_f64_u(o) {
		goto bw
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if hQ&255 == 5 {
		goto bt
	}
bw:
	dU = a7 + 1
	if dT != dU {
		am = am + 12
		a7 = dU
		goto bv
	}
	d = 0
	goto b
bu:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[86]))
	dX = ag * 24
	dY = dW + dX
	dZ = g + dY
	an = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if 11 < uint32(an) {
		goto bx
	}
	if an == 0 {
		d = dV
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	a8 = g + hR + 8
	a9 = 0
by:
	hS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hS == s {
		goto bz
	}
	d0 = a9 + 1
	if an != d0 {
		a8 = a8 + 12
		a9 = d0
		goto by
	}
	d = 0
	goto b
J:
	hU = *(*int32)(unsafe.Add(a, uint32(g+d2+dX)+8))
	d3 = g + hU + ao*12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 != base.I32_trunc_sat_f64_u(o) {
		goto bA
	}
	d = ao
	goto b
bz:
	ao = a9 + 1
	d2 = dW
	goto J
bx:
	d1 = Fn1619(m, dY, an, s)
	a = m.M
	if d1 == 0 {
		d = dV
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, _consts[86]))
	ao = d1
	d2 = hT
	goto J
bA:
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(d3+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(d4)
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bR
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fR
	hV = Fn2631(m, b+960, b+944)
	a = m.M
	if hV != 0 {
		goto bB
	}
	d5 = 0
bC:
	d = d5
	goto b
bB:
	d5 = ao
	goto bC
u:
	if base.F64_lt(u, float64(0)) != 0 {
		goto bD
	}
	d6 = 2147483647
bE:
	if base.F64_ne(u, u) != 0 {
		goto bF
	}
	d7 = d6
bG:
	ba = d7
	goto P
bD:
	d6 = -2147483648
	goto bE
bF:
	d7 = 0
	goto bG
Q:
	ia = 0
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	ib = *(*int32)(unsafe.Add(a, _consts[86]))
	iD = *(*float64)(unsafe.Add(a, uint32(l1)))
	eg = h + base.I32_trunc_sat_f64_u(iD)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(eg)+6)))
	if bd != 0 {
		goto bH
	}
	eh = eg + 12
bI:
	ic = *(*int32)(unsafe.Add(a, uint32(eh)))
	if bd != 0 {
		goto bJ
	}
	ei = 20
bK:
	i = ba + -1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+ic+ei*i+16))))
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	ek = 7
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ej<<1)+uint32(_consts[9]))))
	be = ej * 12
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	id = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11])))
	if uint32(id) <= uint32(at) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10]))) = at + el
	ie = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ie+int32(uint32(at)>>4)))) = uint8(ek)
	au = at
bM:
	bf = h + au
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = 281474976841728
	em = au + 16
	en = 2147483647
	if uint32(em) < uint32(en) {
		goto bN
	}
	eo = en
bO:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eo
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(au)
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gb
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if as&1 == 0 {
		goto bP
	}
	ep = h + base.I32_trunc_sat_f64_u(eI)
	ih = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(ep)+6)))
	if ii != 0 {
		goto bQ
	}
	eq = i*20 + 8
bR:
	er = *(*int32)(unsafe.Add(a, uint32(h+eq+ih)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(er)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 195
	if er != 0 {
		goto bS
	}
	aA = 0
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aA
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ge
	Fn1176(m, b+2016, b+848, b+832, b+816, -1892672149)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gg
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	es = h + base.I32_trunc_sat_f64_u(iE)
	ik = *(*int32)(unsafe.Add(a, uint32(es)+12))
	il = int32(*(*uint16)(unsafe.Add(a, uint32(es)+6)))
	if il != 0 {
		goto bU
	}
	et = i*20 + 8
bV:
	eu = *(*int32)(unsafe.Add(a, uint32(h+et+ik)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(eu)
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	if eu != 0 {
		goto bW
	}
	aB = 0
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aB
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gj
	Fn1176(m, b+2016, b+800, b+784, b+768, 1512546099)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>2) & 1)
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ch
	ci = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cj
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ch
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gv
	Fn1176(m, b+2016, b+640, b+624, b+608, -2091850227)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	eA = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>(uint(eA)%32)) & eA)
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ck
	cl = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gy
	Fn1176(m, b+2016, b+592, b+576, b+560, 378559351)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	goto c
R:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	goto c
S:
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	d9 = 7
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d8<<1)+uint32(_consts[9]))))
	bb = d8 * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[11])))
	if uint32(hZ) <= uint32(aq) {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10]))) = aq + ea
	h0 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(aq)>>4)))) = uint8(d9)
	ar = aq
b0:
	bc = ap + ar
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bc))) = 281474976841728
	eb = ar + 16
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto b1
	}
	ed = ec
b2:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(ar)
	bg = base.F64_convert_i32_s(f)
	if -1 < f {
		A = f
		goto b3
	}
	if base.F64_gt(bg, float64(0)) != 0 {
		goto b4
	}
	ee = 0
b5:
	A = ee
b3:
	if 2147483646 < uint32(A) {
		goto K
	}
	if base.F64_ne(bg, base.F64_convert_i32_u(A)) != 0 {
		goto K
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(h2) <= uint32(A) {
		goto b6
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(A) < uint32(h3) {
		goto b7
	}
b6:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bT
k:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fU
b8:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bW
	bX = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f1
	Fn1176(m, b+2016, b+512, b+496, b+480, 344506837)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	bY = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bZ
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b0
	b1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f3
	Fn1176(m, b+2016, b+464, b+448, b+432, 1217607948)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	b2 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b3
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b4
	b5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f5
	Fn1176(m, b+2016, b+416, b+400, b+384, -2091850227)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	b6 = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b7
	b8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b8
	b9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f7
	Fn1176(m, b+2016, b+368, b+352, b+336, 378559351)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	goto c
bZ:
	h1 = Fn2540(m, ea, d9)
	a = m.M
	ar = h1
	goto b0
b1:
	ed = eb
	goto b2
b4:
	ee = -1
	goto b5
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bg
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bV
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fX
	Fn1155(m, b+1920, b+544, b+528)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto b8
b7:
	h4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(ap+h4+A<<3)))
	if q == 0 {
		bU = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bU
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bU
		goto k
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = q
		goto k
	}
	if q&4398046511104 != 0 {
		ef = b + 2016
		*(*int64)(unsafe.Add(a, uint32(ef)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ef))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
bH:
	eh = h + ib + bd*24 + 8
	goto bI
bJ:
	ei = 12
	goto bK
bL:
	ig = Fn2540(m, el, ek)
	a = m.M
	au = ig
	goto bM
bN:
	eo = em
	goto bO
bP:
	ev = h + base.I32_trunc_sat_f64_u(eI)
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	in = int32(*(*uint16)(unsafe.Add(a, uint32(ev)+6)))
	if in != 0 {
		goto b9
	}
	ex = h + ew + i*20
	eJ = *(*float64)(unsafe.Add(a, uint32(ex)+8))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(ex)+17)))
	if G != 58 {
		bh = eJ
		T = G
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = G
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cb
	Fn2628(m, b+2016, b+752)
	a = m.M
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bh = iF
	T = gk
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = T
	cc = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cd
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gp
	Fn1176(m, b+2016, b+736, b+720, b+704, 344506837)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>3) & 1)
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ce
	cf = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gs
	Fn1176(m, b+2016, b+688, b+672, b+656, 1217607948)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto bY
bQ:
	eq = i<<3 + i&-8 + 8
	goto bR
bS:
	aA = 6
	goto bT
bU:
	et = i<<3 + i&-8 + 8
	goto bV
bW:
	aB = 6
	goto bX
b9:
	ey = h + ew
	ez = i << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(ey+i+ez&-64))))
	iG = *(*float64)(unsafe.Add(a, uint32(ey+ez+i&-8+8)))
	bh = iG
	T = gl
	goto L
}
