package p21

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p20"
	"unsafe"
)

func Fn175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cD, b, cE, cF, X, Y, B, s, cG, cH, cI, cJ, f, cK, Z, cL int32
	var aa, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, ab, ac, ad int32
	var cY, cZ, j, g, c0, c1, c2, c3, c4, c5, c6, ae, C, k, c7, c8 int32
	var d, af, D, c9, da, db, ag, dc, dd, de, ah, l, df, dg, e, ai int32
	var E, dh, di, dj, aj, dk, dl, dm, dn, do, dp, dq, ak, dr, ds, dt int32
	var du, dv, dw, al, am, an, F, t, dx, dy, dz, u, G, dA, dB, dC int32
	var dD, dE, dF, dG, ao, ap, aq, dH, dI, dJ, dK, ar, dL, dM, dN, dO int32
	var dP, dQ, dR, as, at, dS, dT, dU, dV, dW, dX, au, dY, av, dZ, aw int32
	var d0, ax, ay, d1, d2, d3, d4, az, d5, aA, d6, d7, d8, d9, ea, eb int32
	var ec, aB, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, aC, aD, aE int32
	var eo, ep, eq, er, es, H, et, aF, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, aG, aH, aI, I, v, eD, eE, eF, w, J, eG, eH, eI, eJ, eK int32
	var c, eL, eM, eN, eO, eP, eQ, eR, aJ, aK, eS, eT, x, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, aL, aM, aN, e2, e3, e4, e5, e6, aO, e7, e8 int64
	var e9, aP, aQ, fa, fb, fc, fd, aR, aS, fe, ff, aT, aU, fg, fh, fi int64
	var fj, aV, fk, fl, fm, fn, K, aW, L, fo, fp, aX, h, aY, aZ, fq int64
	var fr, fs, ft, fu, a0, fv, N, fw, fx, fy, fz, fA, a1, fB, fC, fD int64
	var a2, i, a3, a4, fE, fF, fG, fH, fI, a5, fJ, O, fK, fL, fM, fN int64
	var fO, a6, fP, fQ, fR, fS, fT, fU, fV, fW, fX, a7, fY, fZ, a8, f0 int64
	var f1, f2, f3, a9, ba, f4, f5, f6, f7, bb, bc, f8, f9, ga, gb, gc int64
	var gd, ge, gf, bd, gg, gh, gi, gj, gk, gl, gm, gn, gp, be, bf, gq int64
	var gr, gs, gt, gu, gv, bg, bh, gw, gx, bi, bj, gy, gz, gA, gB, bk int64
	var gC, bl, gD, gE, bm, gF, gG, gH, bn, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, bo, bp, bq, gT, gU, gV, gW, gX, y, br, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, bs, g8, g9, ha, z, bt, hb, hc int64
	var hd, he, hf, hg, bu, bv, P, Q, bw, bx, hh, hi, by, bz, bA, bB int64
	var bC, hj, R, hk, hl, A, bD, bE, bF, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, bG, bH, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var bI, hH, hI, hJ, bJ, bK, n, bL, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var hS, hT, bM, bN, hU, hV, hW, hX, hY, hZ, bO, bP, r, S, h0, h1 int64
	var h2, h3, bQ, bR, bS, h4, h5, h6, T, h7, h8, h9, ia, ib, bT, ic int64
	var id, ie, ig, ih, ii, ij, ik, il, bU, im, in, bV, io, ip, bW, bX int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var bY, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, bZ, b0, b1, b2 int64
	var iR, iS, iT, iU, iV, iW, b3, b4, b5, b6, iX, iY, iZ, i0, b7 int64
	var i1, o, b8, U, b9, i2, ca, cb, i3, cc, i4, i5, cd, ce, cf, i6 float64
	var i7, cg, ch, ci, cj, i8, i9, ck, cl, p, cm, V, cn, ja, co, cp float64
	var jb, cq, cr, jc, cs, jd, ct, cu, cv, q, cw, W, cx, cy, cz, cA float64
	var je, jf, cB, cC float64
	cD = m.G0
	b = cD - 4784
	m.G0 = b
	if 33030144 <= uint32(b+2688) {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(cE-(b+2688)) < 131073 {
		goto l
	}
	Fn936(m, b+2688)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
l:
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
	X = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[1]))))
	B = X * 12
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if uint32(cG) <= uint32(s) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))) = s + Y
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	cI = 37
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(s)>>4)))) = uint8(cI)
	f = s
F:
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cK+f))) = l1
	Z = 0
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = cL + f + Z
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(Z)
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cM+f)+4)) = 1
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eM
	Fn2647(m, b+2672, b+2128, 68472, 1320488)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eO
	cO = Fn2628(m, b+2112, 88224, 10)
	a = m.M
	if cO == 0 {
		goto b
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eQ
	Fn2647(m, b+2656, b+2096, 73272, 1320560)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if eR&4294967167 != 67 {
		goto m
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aJ
	aK = 4682098743070162944
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aJ
	Fn1543(m, b+2640, b+2080, -2085094342)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eT
	Fn2647(m, b+2624, b+2064, 73272, 1320632)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = x
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eX
	Fn1715(m, b+2608, b+2048, b+2032, b+2016)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eZ
	Fn2647(m, b+2592, b+2000, 107152, 1320704)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if cU != 2 {
		goto m
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.I32_trunc_sat_f64_u(i1) == 0 {
		goto b
	}
m:
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e1
	Fn2647(m, b+4768, b+1984, 97280, 1320776)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aL
	Fn2647(m, b+4768, b+1968, 98288, 1320848)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aN
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = e2
	if aN == 1 {
		ab = b + 2640
		goto G
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e4
	Fn1034(m, b+4768, b+1952)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ab = b + 4768
G:
	o = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
I:
	if ad&4 != 0 {
		goto b
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e6
	Fn2647(m, b+4768, b+1936, 92024, 1320920)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aO
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = e7
	if base.I32_wrap_i64(aO) != 7 {
		goto n
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.I32_trunc_sat_f64_u(i2) != 0 {
		goto n
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e9
	Fn2647(m, b+4768, b+1920, 88176, 1320992)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aQ
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	g = j + f
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aQ
	Fn178(m, b+2576, c0, b+1904)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fd
	Fn2647(m, b+4768, b+1888, 97912, 1321064)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aR
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ff
	Fn179(m, b+4768, b+1872)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aU
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fi
	Fn1715(m, b+2560, b+1856, b+1840, b+1824)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(aV+-1) {
		goto J
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto o
	}
p:
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gX
	Fn2647(m, b+4768, b+1088, 94840, 1324448)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = y
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = y
	if 1 < uint64(y+-1) {
		goto K
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) != 1 {
		goto f
	}
q:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g3
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g5
	Fn180(m, b+4768, dQ, b+1056)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(as)
	at = j + as
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[9]))))
	jb = *(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bs
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ha
	Fn1713(m, b+4768, b+1040, b+1024)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = z
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = z
	if 1 < uint64(z+-1) {
		goto L
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto r
	}
g:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bu
	Fn2647(m, b+4768, b+960, 69760, 1324520)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = P
	bw = 4680794172523806720
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hi
	Fn1715(m, b+4768, b+944, b+928, b+912)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bz
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	au = j + dX
	jc = *(*float64)(unsafe.Add(a, uint32(au)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jc
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bA
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bB
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(au)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bB
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hj
	Fn1718(m, b+4736, b+896, b+880, b+864)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = cs
	av = base.I32_wrap_i64(R)
	if uint32(av) < 3 {
		goto h
	}
	dZ = 0
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	if aw == dZ {
		goto h
	}
	if uint32(f) < uint32(aw) {
		goto M
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[14]))
	ax = int32(uint32(f) >> 5)
	ay = d0 + ax&134217472 + ax&224
	hk = *(*int64)(unsafe.Add(a, uint32(ay)))
	hl = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if hk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(hl^-1) == 0 {
		goto h
	}
M:
	d1 = *(*int32)(unsafe.Add(a, _consts[15]))
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(f)>>9)))) = uint8(d2)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cs
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[16]))
	az = Fn2516(m, d3, 6)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = az + d5
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4 + 828
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(az)
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = A
	bD = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = A
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bE
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hm
	Fn1399(m, b+4768, b+848, b+832, b+816)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ho
	if av == 0 {
		goto N
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hs
	Fn1564(m, b+4768, b+800, 98336, b+784, 1324736, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hu
	bG = 4680794172523806720
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bH
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	hx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hy
	Fn300(m, b+4768, d8, b+768, b+752, b+736)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ea == 0 {
		goto O
	}
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hC
	Fn1564(m, b+4768, b+720, 92024, b+704, 1324808, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hE
n:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hG
	Fn2647(m, b+4768, b+688, 106912, 1324880)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bI
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hH
	if base.I32_wrap_i64(bI) == 7 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
s:
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hT
	Fn2647(m, b+4768, b+592, 106912, 1325024)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bM
	hU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hX
	Fn1720(m, b+4768, b+576, b+560, b+544)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hZ
	Fn2647(m, b+4768, b+528, 97280, 1325096)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	Fn2647(m, b+4768, b+512, 73200, 1325168)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = r
	if 1 < uint64(r+-1) {
		goto Q
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto t
	}
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = T
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = h7
	if 1 < uint64(T+-1) {
		goto R
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto u
	}
b:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	m.G0 = b + 4784
	return
a:
	return
E:
	cJ = Fn2538(m, Y, 37)
	a = m.M
	f = cJ
	goto F
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ac = 0
		goto S
	}
	b8 = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), b8)), o)
	if base.F64_lt(U, float64(0)) != 0 {
		goto T
	}
	b9 = U
U:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
S:
	ad = ac
	goto I
T:
	b9 = base.F64_add(U, b8)
	goto U
v:
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iQ
	Fn2647(m, b+2496, b+144, 82136, 1325600)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bZ = 4681448931698147328
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iR
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iU
	Fn1722(m, b+4768, b+128, b+112, b+96, b+80)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iW
	Fn2647(m, b+4768, b+64, 82136, 1325672)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = b4
	b5 = 4679411536651878400
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iX
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b))) = i0
	Fn1722(m, b+4768, b+48, b+32, b+16, b)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto b
w:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iM
	goto v
j:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aH = 72
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[1]))))
	I = aG * 12
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	eD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	if uint32(eD) <= uint32(v) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))) = v + aI
	eE = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(eE+int32(uint32(v)>>4)))) = uint8(aH)
	w = v
W:
	J = H + w
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(w)
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iI
	Fn1171(m, b+2512, b+192, b+176, b+160)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto w
X:
	Fn2536(m, 42, 67584)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2536(m, 42, 67584)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2536(m, 42, 67584)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2536(m, 42, 67584)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fn
	Fn2647(m, b+4768, b+1792, 98336, 1321136)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = K
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aW
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l3))) = aW
	L = K & 4294967295
	if L == 7 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4607182418800017408
aa:
	C = base.I32_wrap_i64(L)
	if C != 33 {
		goto ab
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fp
	k = b + 2400
	c7 = 0
	c8 = m.G0
	d = c8 - 48
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	i4 = *(*float64)(unsafe.Add(a, uint32(b+1776)))
	D = af + base.I32_trunc_sat_f64_u(i4)
	c9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if c9 == c7 {
		goto ac
	}
	da = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if da != 0 {
		goto ad
	}
ac:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aX
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aZ
	fq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fq
	ag = base.I32_wrap_i64(aZ)
	if ag == 33 {
		goto ae
	}
	if ag != 6 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
x:
	m.G0 = d + 48
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fu
	dc = Fn2628(m, b+1760, 7664, 6)
	a = m.M
	cd = base.F64_convert_i32_s(dc)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = cd
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a0
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fv
ah:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = N
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fw
	if 1 < uint64(N+-1) {
		goto ai
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto y
	}
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = O
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fK
	if 1 < uint64(O+-1) {
		goto aj
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto z
	}
d:
	gA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gB
	Fn2647(m, b+4768, b+1264, 97280, 1324232)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bk
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gC
	if base.I32_wrap_i64(bk) == 0 {
		goto ak
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bl
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gE
	bm = 4681490713140002816
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bl
	Fn1172(m, b+2464, b+1248, b+1232, 775144822)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if gF == 1 {
		ao = b + 2464
		goto al
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gH
	Fn1034(m, b+4752, b+1216)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ao = b + 4752
al:
	p = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
an:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_s(aq | 4)
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bn
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bn
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gK
	Fn1564(m, b+4768, b+1200, 98288, b+1184, 1324304, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gM
	dI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dI == 0 {
		goto ao
	}
	gN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gQ
	Fn1564(m, b+4768, b+1168, 92024, b+1152, 1324376, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gS
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = j + dK
	ja = *(*float64)(unsafe.Add(a, uint32(ar)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ja
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bo
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bp
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bq
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bp
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gV
	Fn1718(m, b+4736, b+1136, b+1120, b+1104)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
J:
	if aV == 0 {
		goto p
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fl
	c5 = Fn2522(m, b+1808)
	a = m.M
	if c5 == 0 {
		goto p
	}
	goto o
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	i3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ae = base.I32_trunc_sat_f64_u(i3)
	if ae != 0 {
		goto ap
	}
	cc = float64(0)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cc
	if ae == 0 {
		goto ah
	}
	goto aa
ap:
	cc = float64(1)
	goto aq
ab:
	cd = base.F64_convert_i32_u(base.B2i32(2 < uint32(C&-5)) & base.B2i32(C&-129 != 67))
	goto ag
ad:
	db = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = *(*int64)(unsafe.Add(a, uint32(af+db)))
	if h == 0 {
		aY = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aY
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aY
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		Fn2517(m, d+32, h)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
af:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto x
ae:
	fr = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fs
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	i5 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(i5))
	goto x
y:
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fA
	Fn2647(m, b+4768, b+1728, 31320, 1321208)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a1
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fB
	ah = base.I32_wrap_i64(a1)
	if ah != 33 {
		goto ar
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fD
	l = b + 2384
	df = 0
	dg = m.G0
	e = dg - 48
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	i6 = *(*float64)(unsafe.Add(a, uint32(b+1712)))
	E = ai + base.I32_trunc_sat_f64_u(i6)
	dh = *(*int32)(unsafe.Add(a, uint32(E)))
	if dh == df {
		goto as
	}
	di = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if di != 0 {
		goto at
	}
as:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a2
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a4
	fE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fE
	aj = base.I32_wrap_i64(a4)
	if aj == 33 {
		goto au
	}
	if aj != 6 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
A:
	m.G0 = e + 48
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fI
	dk = Fn2628(m, b+1696, 7648, 8)
	a = m.M
	ch = base.F64_convert_i32_s(dk)
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ch
	a5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a5
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fJ
	goto k
ai:
	if N == 0 {
		goto k
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fy
	dd = Fn2522(m, b+1744)
	a = m.M
	if dd == 0 {
		goto k
	}
	goto y
ar:
	if ah == 6 {
		goto ax
	}
	cg = float64(0)
ay:
	ch = cg
	goto aw
at:
	dj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ai+dj)))
	if i == 0 {
		a3 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = a3
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = a3
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn2517(m, e+32, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
av:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto A
au:
	fF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fG
	Fn1316(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	i7 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(i7))
	goto A
ax:
	cg = float64(1)
	goto ay
z:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fO
	Fn2647(m, b+4768, b+1664, 68944, 1321280)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a6
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fP
	if base.I32_wrap_i64(a6) != 1 {
		goto az
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fR
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_add(i8, float64(1))
	do = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if do == 0 {
		goto aB
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fX
	Fn1564(m, b+2528, b+1632, 68944, b+1616, 1321352, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = j + dq
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a7
	i9 = *(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = i9
	if a7 != 6 {
		goto aC
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fZ
	Fn1540(m, b+2368, b+1536)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(a8+-1) {
		goto aD
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto B
	}
C:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	am = 72
	an = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[1]))))
	F = al * 12
	t = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	if uint32(dx) <= uint32(t) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))) = t + an
	dy = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(t)>>4)))) = uint8(am)
	u = t
aF:
	G = j + u
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(u)
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gi
	Fn1171(m, b+2512, b+1440, b+1424, b+1408)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
aG:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gm
aH:
	if L != 32 {
		goto aI
	}
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gp
	be = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bf
	Fn1454(m, b+4768, b+1312, b+1296, b+1280)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gr
	goto d
aj:
	if O == 0 {
		goto d
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fM
	dl = Fn2522(m, b+1680)
	a = m.M
	if dl == 0 {
		goto d
	}
	goto z
az:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fT
	Fn1022(m, b+4768, b+1648)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aA
aB:
	Fn2536(m, 42, 67584)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bb
	Fn2647(m, b+2448, b+1600, 69360, 1478384)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gd
	Fn1715(m, b+4768, b+1584, b+1568, b+1552)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gf
	goto aH
B:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f3
	Fn2647(m, b+2480, b+1504, 69360, 1324160)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ba
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f7
	Fn1715(m, b+2512, b+1488, b+1472, b+1456)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto aG
aD:
	if a8 == 0 {
		goto C
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f1
	dr = Fn2522(m, b+1520)
	a = m.M
	if dr == 0 {
		goto C
	}
	goto B
aE:
	dz = Fn2538(m, an, am)
	a = m.M
	u = dz
	goto aF
aI:
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gv
	Fn2647(m, b+4768, b+1392, 31320, 1478456)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bg
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bj
	Fn1722(m, b+4768, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gz
	goto d
ao:
	Fn2536(m, 42, 67584)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2536(m, 42, 67584)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ap = 0
		goto aJ
	}
	cm = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cm)), p)
	if base.F64_lt(V, float64(0)) != 0 {
		goto aK
	}
	cn = V
aL:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
aJ:
	aq = ap
	goto an
aK:
	cn = base.F64_add(V, cm)
	goto aL
f:
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = g1
	goto q
K:
	if y == 0 {
		goto f
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gZ
	dP = Fn2522(m, b+1072)
	a = m.M
	if dP != 0 {
		goto q
	}
	goto f
r:
	hd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hg
	Fn181(m, b+4768, b+992, b+976)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto g
L:
	if z == 0 {
		goto g
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hc
	dT = Fn2522(m, b+1008)
	a = m.M
	if dT == 0 {
		goto g
	}
	goto r
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	jd = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aB = base.I32_trunc_sat_f64_u(jd)
	if aB != 0 {
		goto aM
	}
	ct = float64(1)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ct
	if aB != 0 {
		goto s
	}
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hJ
	bJ = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bJ
	bK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bK
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = n
	bL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	Fn1019(m, b+4768, b+672, b+656, b+640)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hL
	ee = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if ee == 0 {
		goto Y
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hP
	Fn1564(m, b+4768, b+624, 106912, b+608, 1324952, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hR
	goto s
aM:
	ct = float64(0)
	goto aN
t:
	h2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h3
	Fn2647(m, b+4768, b+480, 97280, 1325240)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	Fn2647(m, b+4768, b+464, 98288, 1325312)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bS
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = h4
	if bS == 1 {
		aC = b + 2592
		goto aO
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h6
	Fn1034(m, b+4768, b+448)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aC = b + 4768
aO:
	q = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	if aE&3 != 0 {
		goto aR
	}
	cy = float64(1)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = cy
	goto i
Q:
	if r == 0 {
		goto i
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h1
	ek = Fn2522(m, b+496)
	a = m.M
	if ek == 0 {
		goto i
	}
	goto t
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aD = 0
		goto aT
	}
	cw = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cw)), q)
	if base.F64_lt(W, float64(0)) != 0 {
		goto aU
	}
	cx = W
aV:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
aT:
	aE = aD
	goto aQ
aU:
	cx = base.F64_add(W, cw)
	goto aV
aR:
	cy = float64(0)
	goto aS
u:
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ib
	Fn2647(m, b+4768, b+416, 68944, 1325384)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bT
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ic
	if base.I32_wrap_i64(bT) != 1 {
		goto aW
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ie
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_add(je, float64(1))
	er = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if er == 0 {
		goto X
	}
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = il
	Fn1564(m, b+2528, b+384, 68944, b+368, 1325456, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	et = *(*int32)(unsafe.Add(a, uint32(H+f)))
	aF = H + et
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bU
	jf = *(*float64)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = jf
	if bU != 6 {
		goto aY
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = in
	Fn1540(m, b+2192, b+288)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(bV+-1) {
		goto aZ
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) == 1 {
		goto D
	}
	goto j
R:
	if T == 0 {
		goto b
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h9
	eo = Fn2522(m, b+432)
	a = m.M
	if eo == 0 {
		goto b
	}
	goto u
aW:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ih
	Fn1022(m, b+4768, b+400)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto aX
aY:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ix
	Fn2647(m, b+2448, b+352, 69360, 1478528)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iD
	Fn1715(m, b+4768, b+336, b+320, b+304)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iF
	goto v
D:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	Fn2647(m, b+2480, b+256, 69360, 1325528)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iv
	Fn1715(m, b+2512, b+240, b+224, b+208)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto w
aZ:
	if bV == 0 {
		goto j
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ip
	eu = Fn2522(m, b+272)
	a = m.M
	if eu == 0 {
		goto j
	}
	goto D
V:
	eF = Fn2538(m, aI, aH)
	a = m.M
	w = eF
	goto W
}
func Fn297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cL, b, cM, cN, d, E, c, cO, cP, cQ, F, cR, cS, cT, cU, cV int32
	var D, cW, cX, cY, G, cZ, c0, c1, c2, c3, c4, c5, H, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, I, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, J, dp, dq, dr, ds, dt, du, dv, K, dw, dx, dy, L, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, N, dK, dL, dM, dN, dO, dP int32
	var e, dQ, r, k, dR, f, O, P, dS, w, s, l, dT, g, Q, R int32
	var dU, x, t, n, dV, h, S, T, dW, y, u, o, dX, i, U, V int32
	var dY, z, v, p, dZ, j, W, X, d0, A, d1, d2, Y, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, Z, ef, eg, eh, q, ei, ej int32
	var ek, el, em, en, eo, ep, eq, aa, er, es, et, eu, ab, ev, ew, ex int32
	var ey, ac, ez, eA, eB, ad, eC, eD, eE int32
	var B, ae, af, eF, eG, ag, ah, eH, eI, ai, aj, eJ, eK, ak, al, eL int64
	var eM, am, an, eN, eO, ao, ap, eP, eQ, aq, ar, eR, eS, as, at, eT int64
	var eU, au, av, eV, eW, aw, ax, eX, eY, ay, az, eZ, e0, aA, aB, e1 int64
	var e2, aC, aD, e3, e4, aE, aF, e5, e6, aG, aH, e7, e8, aI, aJ, e9 int64
	var fa, aK, aL, fb, fc, aM, aN, fd, fe, aO, aP, ff, fg, aQ, aR, fh int64
	var fi, aS, aT, fj, fk, aU, aV, fl, fm, aW, aX, fn, fo, aY, aZ, fp int64
	var fq, a0, a1, fr, fs, a2, a3, ft, fu, a4, a5, fv, fw, a6, a7, fx int64
	var fy, a8, a9, fz, fA, ba, bb, fB, fC, bc, bd, fD, fE, be, bf, fF int64
	var fG, bg, bh, fH, fI, bi, bj, fJ, fK, bk, bl, fL, fM, bm, bn, fN int64
	var fO, bo, bp, fP, fQ, bq, br, fR, fS, bs, bt, fT, fU, bu, bv, fV int64
	var fW, bw, bx, fX, fY, by, bz, fZ, f0, bA, bB, f1, f2, bC, bD, f3 int64
	var f4, bE, bF, f5, f6, bG, bH, f7, f8, bI, bJ, f9, ga, C, bK, gb int64
	var bL, gc, gd, ge, bM, gf, gg, gh, gi, gj, bN, gk, gl, gm, bO, gn int64
	var gp, gq, gr, gs, bP, gt, gu, gv, bQ, gw, gx, gy, gz, gA, bR, gB int64
	var gC, gD, bS, gE, gF, gG, gH, gI, bT, gJ, gK, gL, bU, gM, gN, gO int64
	var gP, gQ, bV, bW, gR, gS, bX, bY, gT, gU, bZ, b0, gV, gW, b1, b2 int64
	var gX, gY, b3, b4, gZ, g0, b5, b6, g1, g2, b7, b8, g3, g4, b9, ca int64
	var g5, g6, cb, cc, g7, g8, cd, ce, g9, ha, cf, cg, hb, hc, ch, ci int64
	var hd, he, cj, ck, hf, hg, cl, cm, hh, hi, cn, co, hj, hk, cp, cq int64
	var hl, hm, cr, cs, hn, ho, ct, cu, hp, hq, cv, cw, hr, hs, cx, cy int64
	var ht, hu, cz, cA, hv, hw, cB, cC, hx, hy, cD, cE, hz, hA, cF, cG int64
	var hB, hC, cH, cI, hD, hE, cJ, cK, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW float64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 float64
	cL = m.G0
	b = cL - 5872
	m.G0 = b
	if 33030144 <= uint32(b+3824) {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(cM-(b+3824)) < 131073 {
		goto m
	}
	Fn936(m, b+3824)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto n
	}
m:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d|128 != 195 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	hH = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = E + base.I32_trunc_sat_f64_u(hH)
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cO + -3 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	default:
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4629700416936869888
d:
	m.G0 = b + 5872
	return
n:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto d
G:
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cJ
	cK = 4680873887116820480
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cK
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hG
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	eE = Fn2629(m, b+16, b)
	a = m.M
	if eE != 0 {
		goto b
	}
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4629700416936869888
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4629700416936869888
	goto d
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
	goto d
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
	goto d
K:
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cH
	cI = 4680893678326120448
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cI
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cH
	eD = Fn2629(m, b+656, b+640)
	a = m.M
	if eD == 0 {
		goto a
	}
	goto c
F:
	if d != 195 {
		goto L
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ad = eA
M:
	if ad != 99 {
		goto a
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cF
	cG = 4680946454884253696
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cG
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cF
	eC = Fn2629(m, b+2512, b+2496)
	a = m.M
	if eC == 0 {
		goto a
	}
	goto b
C:
	if d != 195 {
		goto N
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ac = ex
O:
	if ac != 99 {
		goto a
	}
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cD
	cE = 4680944805616812032
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cE
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cD
	ez = Fn2629(m, b+2480, b+2464)
	a = m.M
	if ez != 0 {
		goto b
	}
	goto a
E:
	if d != 195 {
		goto P
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ab = et
Q:
	switch ab&65535 + -99 {
	case 0:
		goto R
	default:
		goto a
	case 3:
		goto S
	}
D:
	if d != 195 {
		goto T
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aa = ep
U:
	switch aa&65535 + -102 {
	case 0:
		goto V
	default:
		goto a
	case 13:
		goto W
	}
y:
	if d != 195 {
		goto X
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = eg
Y:
	switch base.I32_rotl(q+-98, int32(31)) {
	case 0:
		goto p
	default:
	case 3:
		goto f
	case 7:
		goto e
	case 8:
		goto Z
	case 9:
		goto aa
	}
q:
	if q != 109 {
		goto a
	}
g:
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cr
	cs = 4680936009523789824
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cs
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cr
	en = Fn2629(m, b+2160, b+2144)
	a = m.M
	if en != 0 {
		goto c
	}
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ct
	cu = 4680937109035417600
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cu
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ct
	eo = Fn2629(m, b+2128, b+2112)
	a = m.M
	if eo != 0 {
		goto c
	}
	goto a
B:
	if d != 195 {
		goto ab
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Z = ed
ac:
	if Z != 112 {
		goto a
	}
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cf
	cg = 4680928862698209280
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cg
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cf
	ef = Fn2629(m, b+2096, b+2080)
	a = m.M
	if ef != 0 {
		goto b
	}
	goto a
x:
	if d != 195 {
		goto ad
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Y = d1
ae:
	switch Y&65535 + -97 {
	case 0:
		goto af
	default:
		goto a
	case 3:
		goto ag
	case 12:
		goto ah
	case 15:
		goto ai
	case 19:
		goto aj
	}
v:
	if d != 195 {
		goto ak
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	N = dI
al:
	switch N&65535 + -100 {
	case 0:
		goto am
	default:
		goto a
	case 2:
		goto an
	case 5:
		goto ao
	case 7:
		goto ap
	case 9:
		goto aq
	}
w:
	if d != 195 {
		goto ar
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	L = dx
as:
	switch L&65535 + -97 {
	case 0:
		goto at
	default:
		goto a
	case 3:
		goto au
	case 5:
		goto av
	case 10:
		goto aw
	case 12:
		goto ax
	case 15:
		goto ay
	case 19:
		goto az
	}
r:
	if d != 195 {
		goto aA
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	K = du
aB:
	if K != 99 {
		goto a
	}
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = be
	bf = 4680905223198212096
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bf
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = be
	dw = Fn2629(m, b+1072, b+1056)
	a = m.M
	if dw != 0 {
		goto b
	}
	goto a
s:
	if d != 195 {
		goto aC
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	J = dn
aD:
	switch J&65535 + -98 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
		goto a
	case 14:
		goto aH
	}
z:
	if d != 195 {
		goto aI
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	I = de
aJ:
	switch I&65535 + -98 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
		goto a
	case 14:
		goto aM
	case 17:
		goto aN
	case 18:
		goto aO
	}
t:
	if d != 195 {
		goto aP
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	H = c4
aQ:
	switch H&65535 + -99 {
	case 0:
		goto aR
	default:
		goto a
	case 3:
		goto aS
	case 6:
		goto aT
	case 8:
		goto aU
	case 13:
		goto aV
	case 15:
		goto aW
	case 20:
		goto K
	}
u:
	if d != 195 {
		goto aX
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = cU
aY:
	switch D + -99 {
	case 0:
		goto aZ
	default:
		G = 0
	case 16:
		goto a0
	case 17:
		goto a1
	}
a2:
	if D != 114 {
		goto a3
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aq
	ar = 4680884882233098240
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ar
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	cZ = Fn2629(m, b+176, b+160)
	a = m.M
	if cZ != 0 {
		goto c
	}
a3:
	if G == 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = as
	at = 4680885981744726016
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = at
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	c0 = Fn2629(m, b+144, b+128)
	a = m.M
	if c0 != 0 {
		goto c
	}
	goto a
A:
	if d != 195 {
		goto a4
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = cP
a5:
	switch F&65535 + -98 {
	case 0:
		goto G
	default:
		goto a
	case 14:
		goto a6
	case 20:
		goto a7
	}
a4:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	F = cQ
	goto a5
a6:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ag
	ah = 4680876086140076032
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ah
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	cS = Fn2629(m, b+112, b+96)
	a = m.M
	if cS != 0 {
		goto c
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ai
	aj = 4680877185651703808
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aj
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	cT = Fn2629(m, b+80, b+64)
	a = m.M
	if cT != 0 {
		goto c
	}
	goto a
a7:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ae
	af = 4680874986628448256
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = af
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	cR = Fn2629(m, b+48, b+32)
	a = m.M
	if cR != 0 {
		goto b
	}
	goto a
aX:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = cV
	goto aY
aZ:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aw
	ax = 4680878285163331584
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ax
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	c2 = Fn2629(m, b+240, b+224)
	a = m.M
	if c2 != 0 {
		goto b
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ay
	az = 4680882683209842688
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = az
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	c3 = Fn2629(m, b+208, b+192)
	a = m.M
	if c3 != 0 {
		goto b
	}
	goto a
a1:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = au
	av = 4680881583698214912
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = av
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	c1 = Fn2629(m, b+368, b+352)
	a = m.M
	if c1 != 0 {
		goto b
	}
	goto a
a0:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ak
	al = 4680879384674959360
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = al
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	cW = Fn2629(m, b+336, b+320)
	a = m.M
	if cW != 0 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = am
	an = 4680880484186587136
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = an
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	cX = Fn2629(m, b+304, b+288)
	a = m.M
	if cX != 0 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ao
	ap = 4680883782721470464
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ap
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	cY = Fn2629(m, b+272, b+256)
	a = m.M
	if cY != 0 {
		goto b
	}
	G = 1
	goto a2
aP:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	H = c5
	goto aQ
aS:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aO
	aP = 4680892578814492672
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aP
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aO
	dd = Fn2629(m, b+624, b+608)
	a = m.M
	if dd != 0 {
		goto b
	}
	goto a
aW:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aM
	aN = 4680891479302864896
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aN
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	dc = Fn2629(m, b+592, b+576)
	a = m.M
	if dc != 0 {
		goto b
	}
	goto a
aV:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aI
	aJ = 4680889280279609344
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aJ
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	da = Fn2629(m, b+560, b+544)
	a = m.M
	if da != 0 {
		goto b
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aK
	aL = 4680890379791237120
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aL
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	db = Fn2629(m, b+528, b+512)
	a = m.M
	if db != 0 {
		goto b
	}
	goto a
aU:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = 4680566023861043200
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	c9 = Fn2629(m, b+496, b+480)
	a = m.M
	if c9 != 0 {
		goto b
	}
	goto a
aT:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aE
	aF = 4674239433954820096
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aF
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	c8 = Fn2629(m, b+464, b+448)
	a = m.M
	if c8 != 0 {
		goto b
	}
	goto a
aR:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aA
	aB = 4680887081256353792
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = aB
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	c6 = Fn2629(m, b+432, b+416)
	a = m.M
	if c6 != 0 {
		goto b
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aC
	aD = 4680888180767981568
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aD
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	c7 = Fn2629(m, b+400, b+384)
	a = m.M
	if c7 != 0 {
		goto b
	}
	goto a
aI:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	I = df
	goto aJ
aM:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aY
	aZ = 4680895877349376000
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aZ
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aY
	dk = Fn2629(m, b+784, b+768)
	a = m.M
	if dk != 0 {
		goto b
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = a0
	a1 = 4680900275395887104
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = a1
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	dl = Fn2629(m, b+752, b+736)
	a = m.M
	if dl != 0 {
		goto c
	}
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = a2
	a3 = 4680901374907514880
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = a3
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a2
	dm = Fn2629(m, b+720, b+704)
	a = m.M
	if dm != 0 {
		goto c
	}
	goto a
aN:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aW
	aX = 4680899175884259328
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aX
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aW
	dj = Fn2629(m, b+880, b+864)
	a = m.M
	if dj != 0 {
		goto b
	}
	goto a
aK:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aU
	aV = 4680898076372631552
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aV
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aU
	di = Fn2629(m, b+848, b+832)
	a = m.M
	if di != 0 {
		goto b
	}
	goto a
aO:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aS
	aT = 4680896976861003776
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aT
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aS
	dh = Fn2629(m, b+816, b+800)
	a = m.M
	if dh != 0 {
		goto b
	}
	goto a
aL:
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aQ
	aR = 4680894777837748224
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aR
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aQ
	dg = Fn2629(m, b+688, b+672)
	a = m.M
	if dg != 0 {
		goto b
	}
	goto a
aC:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	J = do
	goto aD
aG:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ba
	bb = 4680903024174956544
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bb
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ba
	ds = Fn2629(m, b+976, b+960)
	a = m.M
	if ds != 0 {
		goto b
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bc
	bd = 4680904673442398208
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bd
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bc
	dt = Fn2629(m, b+944, b+928)
	a = m.M
	if dt != 0 {
		goto c
	}
	goto a
aE:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = a8
	a9 = 4680904123686584320
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = a9
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a8
	dr = Fn2629(m, b+1040, b+1024)
	a = m.M
	if dr != 0 {
		goto b
	}
	goto a
aH:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = a6
	a7 = 4680903573930770432
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = a7
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a6
	dq = Fn2629(m, b+1008, b+992)
	a = m.M
	if dq != 0 {
		goto b
	}
	goto a
aF:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a4
	a5 = 4680902474419142656
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a5
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a4
	dp = Fn2629(m, b+912, b+896)
	a = m.M
	if dp != 0 {
		goto b
	}
	goto a
aA:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	K = dv
	goto aB
ar:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	L = dy
	goto as
ax:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bw
	bx = 4680913469535420416
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bx
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bw
	dH = Fn2629(m, b+1360, b+1344)
	a = m.M
	if dH != 0 {
		goto c
	}
	goto a
au:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bq
	br = 4680906872465653760
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = br
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bq
	dE = Fn2629(m, b+1200, b+1184)
	a = m.M
	if dE != 0 {
		goto b
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bs
	bt = 4680911270512164864
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bt
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bs
	dF = Fn2629(m, b+1168, b+1152)
	a = m.M
	if dF != 0 {
		goto c
	}
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bu
	bv = 4680912370023792640
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bv
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bu
	dG = Fn2629(m, b+1136, b+1120)
	a = m.M
	if dG != 0 {
		goto c
	}
	goto a
ay:
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bo
	bp = 4680910171000537088
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bp
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bo
	dD = Fn2629(m, b+1328, b+1312)
	a = m.M
	if dD != 0 {
		goto b
	}
	goto a
az:
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bm
	bn = 4680909071488909312
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bn
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bm
	dC = Fn2629(m, b+1296, b+1280)
	a = m.M
	if dC != 0 {
		goto b
	}
	goto a
aw:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bk
	bl = 4680561625814532096
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bl
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bk
	dB = Fn2629(m, b+1264, b+1248)
	a = m.M
	if dB != 0 {
		goto b
	}
	goto a
av:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bi
	bj = 4680907971977281536
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bj
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bi
	dA = Fn2629(m, b+1232, b+1216)
	a = m.M
	if dA != 0 {
		goto b
	}
	goto a
at:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bg
	bh = 4680905772954025984
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bh
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bg
	dz = Fn2629(m, b+1104, b+1088)
	a = m.M
	if dz != 0 {
		goto b
	}
	goto a
ak:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	N = dJ
	goto al
aq:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bG
	bH = 4680917867581931520
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bH
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bG
	dO = Fn2629(m, b+1744, b+1728)
	a = m.M
	if dO != 0 {
		goto b
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bI
	bJ = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bJ
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bI
	dP = Fn2629(m, b+1712, b+1696)
	a = m.M
	if dP == 0 {
		goto a
	}
	e = E + l1
	hI = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = hI
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = C
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = C
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gb
	Fn1726(m, b+3808, b+1680, b+1664)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto n
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = hJ
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bL
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bL
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ge
	r = b + 1648
	k = b + 1632
	dR = m.G0
	f = dR - 32
	m.G0 = f
	bM = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if bM != 1 {
		goto a8
	}
	gf = *(*int64)(unsafe.Add(a, uint32(k)+8))
	hK = *(*float64)(unsafe.Add(a, uint32(r)))
	hL = *(*float64)(unsafe.Add(a, uint32(k)))
	w = base.B2i32(gf == 1) & base.F64_eq(hK, hL)
h:
	m.G0 = f + 32
	if w != 0 {
		goto J
	}
	hO = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = hO
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bN
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bN
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gm
	s = b + 1616
	l = b + 1600
	dT = m.G0
	g = dT - 32
	m.G0 = g
	bO = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if bO != 1 {
		goto a9
	}
	gn = *(*int64)(unsafe.Add(a, uint32(l)+8))
	hP = *(*float64)(unsafe.Add(a, uint32(s)))
	hQ = *(*float64)(unsafe.Add(a, uint32(l)))
	x = base.B2i32(gn == 1) & base.F64_eq(hP, hQ)
i:
	m.G0 = g + 32
	if x != 0 {
		goto I
	}
	hT = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = hT
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bP
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bP
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gv
	t = b + 1584
	n = b + 1568
	dV = m.G0
	h = dV - 32
	m.G0 = h
	bQ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if bQ != 1 {
		goto ba
	}
	gw = *(*int64)(unsafe.Add(a, uint32(n)+8))
	hU = *(*float64)(unsafe.Add(a, uint32(t)))
	hV = *(*float64)(unsafe.Add(a, uint32(n)))
	y = base.B2i32(gw == 1) & base.F64_eq(hU, hV)
j:
	m.G0 = h + 32
	if y != 0 {
		goto o
	}
	hY = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = hY
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bR
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bR
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gD
	u = b + 1552
	o = b + 1536
	dX = m.G0
	i = dX - 32
	m.G0 = i
	bS = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if bS != 1 {
		goto bb
	}
	gE = *(*int64)(unsafe.Add(a, uint32(o)+8))
	hZ = *(*float64)(unsafe.Add(a, uint32(u)))
	h0 = *(*float64)(unsafe.Add(a, uint32(o)))
	z = base.B2i32(gE == 1) & base.F64_eq(hZ, h0)
k:
	m.G0 = i + 32
	if z != 0 {
		goto o
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = h3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bT
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bT
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gL
	v = b + 1520
	p = b + 1504
	dZ = m.G0
	j = dZ - 32
	m.G0 = j
	bU = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if bU != 1 {
		goto bc
	}
	gM = *(*int64)(unsafe.Add(a, uint32(p)+8))
	h4 = *(*float64)(unsafe.Add(a, uint32(v)))
	h5 = *(*float64)(unsafe.Add(a, uint32(p)))
	A = base.B2i32(gM == 1) & base.F64_eq(h4, h5)
l:
	m.G0 = j + 32
	if A == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4733283208366391296
	goto d
ap:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bE
	bF = 4680564924349415424
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bF
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bE
	dN = Fn2629(m, b+1488, b+1472)
	a = m.M
	if dN != 0 {
		goto b
	}
	goto a
ao:
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bC
	bD = 4680916768070303744
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bD
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bC
	dM = Fn2629(m, b+1456, b+1440)
	a = m.M
	if dM != 0 {
		goto b
	}
	goto a
an:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bA
	bB = 4680915668558675968
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bB
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bA
	dL = Fn2629(m, b+1424, b+1408)
	a = m.M
	if dL != 0 {
		goto b
	}
	goto a
am:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = by
	bz = 4680914569047048192
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bz
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = by
	dK = Fn2629(m, b+1392, b+1376)
	a = m.M
	if dK != 0 {
		goto b
	}
	goto a
a8:
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = base.I32_wrap_i64(bM)
	if P&-129 != 67 {
		goto bd
	}
	if O&-129 == 67 {
		gg = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = gh
		gi = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(f))) = gi
		gj = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = gj
		dS = Fn2629(m, f+16, f)
		a = m.M
		w = dS
		goto h
	}
bd:
	if P != O {
		w = 0
		goto h
	}
	hM = *(*float64)(unsafe.Add(a, uint32(r)))
	hN = *(*float64)(unsafe.Add(a, uint32(k)))
	w = base.B2i32(base.I32_trunc_sat_f64_u(hM) == base.I32_trunc_sat_f64_u(hN))
	goto h
a9:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = base.I32_wrap_i64(bO)
	if R&-129 != 67 {
		goto be
	}
	if Q&-129 == 67 {
		gp = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = gp
		gq = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = gq
		gr = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(g))) = gr
		gs = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = gs
		dU = Fn2629(m, g+16, g)
		a = m.M
		x = dU
		goto i
	}
be:
	if R != Q {
		x = 0
		goto i
	}
	hR = *(*float64)(unsafe.Add(a, uint32(s)))
	hS = *(*float64)(unsafe.Add(a, uint32(l)))
	x = base.B2i32(base.I32_trunc_sat_f64_u(hR) == base.I32_trunc_sat_f64_u(hS))
	goto i
ba:
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	T = base.I32_wrap_i64(bQ)
	if T&-129 != 67 {
		goto bf
	}
	if S&-129 == 67 {
		gx = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = gx
		gy = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = gy
		gz = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(h))) = gz
		gA = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = gA
		dW = Fn2629(m, h+16, h)
		a = m.M
		y = dW
		goto j
	}
bf:
	if T != S {
		y = 0
		goto j
	}
	hW = *(*float64)(unsafe.Add(a, uint32(t)))
	hX = *(*float64)(unsafe.Add(a, uint32(n)))
	y = base.B2i32(base.I32_trunc_sat_f64_u(hW) == base.I32_trunc_sat_f64_u(hX))
	goto j
bb:
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	V = base.I32_wrap_i64(bS)
	if V&-129 != 67 {
		goto bg
	}
	if U&-129 == 67 {
		gF = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = gF
		gG = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = gG
		gH = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(i))) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = gI
		dY = Fn2629(m, i+16, i)
		a = m.M
		z = dY
		goto k
	}
bg:
	if V != U {
		z = 0
		goto k
	}
	h1 = *(*float64)(unsafe.Add(a, uint32(u)))
	h2 = *(*float64)(unsafe.Add(a, uint32(o)))
	z = base.B2i32(base.I32_trunc_sat_f64_u(h1) == base.I32_trunc_sat_f64_u(h2))
	goto k
bc:
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = base.I32_wrap_i64(bU)
	if X&-129 != 67 {
		goto bh
	}
	if W&-129 == 67 {
		gN = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = gN
		gO = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = gO
		gP = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(j))) = gP
		gQ = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = gQ
		d0 = Fn2629(m, j+16, j)
		a = m.M
		A = d0
		goto l
	}
bh:
	if X != W {
		A = 0
		goto l
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(v)))
	h7 = *(*float64)(unsafe.Add(a, uint32(p)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(h6) == base.I32_trunc_sat_f64_u(h7))
	goto l
ad:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = d2
	goto ae
aj:
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cb
	cc = 4680922265628442624
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cc
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cb
	eb = Fn2629(m, b+2032, b+2016)
	a = m.M
	if eb != 0 {
		goto b
	}
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cd
	ce = 4680927763186581504
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ce
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cd
	ec = Fn2629(m, b+2000, b+1984)
	a = m.M
	if ec != 0 {
		goto c
	}
	goto a
ah:
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b5
	b6 = 4680920066605187072
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b6
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b5
	d8 = Fn2629(m, b+1936, b+1920)
	a = m.M
	if d8 != 0 {
		goto b
	}
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b7
	b8 = 4680426935640129536
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = b8
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b7
	d9 = Fn2629(m, b+1904, b+1888)
	a = m.M
	if d9 != 0 {
		goto c
	}
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b9
	ca = 4680926663674953728
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ca
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b9
	ea = Fn2629(m, b+1872, b+1856)
	a = m.M
	if ea != 0 {
		goto c
	}
	goto a
ag:
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bZ
	b0 = 4680918967093559296
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = b0
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bZ
	d5 = Fn2629(m, b+1840, b+1824)
	a = m.M
	if d5 != 0 {
		goto b
	}
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = b1
	b2 = 4680924464651698176
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = b2
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b1
	d6 = Fn2629(m, b+1808, b+1792)
	a = m.M
	if d6 != 0 {
		goto c
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b3
	b4 = 4680925564163325952
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = b4
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b3
	d7 = Fn2629(m, b+1776, b+1760)
	a = m.M
	if d7 != 0 {
		goto c
	}
	goto a
af:
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bX
	bY = 4680923365140070400
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bY
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bX
	d4 = Fn2629(m, b+2064, b+2048)
	a = m.M
	if d4 != 0 {
		goto b
	}
	goto a
ai:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bV
	bW = 4680921166116814848
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bW
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bV
	d3 = Fn2629(m, b+1968, b+1952)
	a = m.M
	if d3 != 0 {
		goto b
	}
	goto a
ab:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Z = ee
	goto ac
X:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = eh
	goto Y
e:
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cp
	cq = 4680934910012162048
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cq
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cp
	em = Fn2629(m, b+2224, b+2208)
	a = m.M
	if em != 0 {
		goto c
	}
	goto q
f:
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cn
	co = 4680933810500534272
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = co
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cn
	el = Fn2629(m, b+2256, b+2240)
	a = m.M
	if el != 0 {
		goto b
	}
	switch q + -109 {
	case 0:
		goto g
	default:
		goto a
	case 3:
		goto e
	}
p:
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cl
	cm = 4680932710988906496
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cm
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cl
	ek = Fn2629(m, b+2288, b+2272)
	a = m.M
	if ek != 0 {
		goto b
	}
	switch q + -104 {
	case 0:
		goto f
	default:
		goto a
	case 5:
		goto g
	case 8:
		goto e
	}
aa:
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cj
	ck = 4680931611477278720
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ck
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cj
	ej = Fn2629(m, b+2320, b+2304)
	a = m.M
	if ej != 0 {
		goto b
	}
	switch q + -98 {
	case 0:
		goto p
	default:
		goto a
	case 6:
		goto f
	case 11:
		goto g
	case 14:
		goto e
	}
Z:
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ch
	ci = 4680930511965650944
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ci
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ch
	ei = Fn2629(m, b+2192, b+2176)
	a = m.M
	if ei == 0 {
		goto q
	}
	goto b
T:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aa = eq
	goto U
V:
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cx
	cy = 4680939857814487040
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cy
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cx
	es = Fn2629(m, b+2384, b+2368)
	a = m.M
	if es != 0 {
		goto b
	}
	goto a
W:
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cv
	cw = 4680938208547045376
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cw
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cv
	er = Fn2629(m, b+2352, b+2336)
	a = m.M
	if er != 0 {
		goto b
	}
	goto a
P:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ab = eu
	goto Q
S:
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cB
	cC = 4680943156349370368
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cC
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cB
	ew = Fn2629(m, b+2448, b+2432)
	a = m.M
	if ew != 0 {
		goto b
	}
	goto a
R:
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cz
	cA = 4680941507081928704
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cA
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cz
	ev = Fn2629(m, b+2416, b+2400)
	a = m.M
	if ev != 0 {
		goto b
	}
	goto a
N:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ac = ey
	goto O
L:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ad = eB
	goto M
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cG, b, cH, cI, aO, cJ, aP, aQ, ad, G, cK, cL, cM, cN, H, cO int32
	var cP, I, aR, aS, aT, ae, aU, cQ, aV, cR, af, cS, cT, aW, e, v int32
	var aX, J, cU, cV, cW, cX, cY, cZ, K, c0, c1, c2, c3, c4, c5, c6 int32
	var ag, aY, ah, ai, c7, aj, aZ, a0, ak, L, al, am, c8, c9, da, an int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, a1, i, du, dv, dw, dx, dy, dz, dA, a2, dB, a3, N int32
	var dC, dD, dE, a4, a5, O, d, a6, P, dF, dG, a7, a8, a9, ao, Q int32
	var dH, dI, dJ, w, R, ba, dK, bb, dL, ap, bc, bd, dM, dN, be, dO int32
	var bf, j, dP, dQ, dR, dS, dT, bg, dU, bh, S, dV, dW, dX, dY, dZ int32
	var d0, d1, x, bi, T, d2, d3, d4, d5, d6, d7, U, d8, d9, ea, eb int32
	var ec, ed, ee, aq, bj, bk, ar, ef, as, V, y, at, eg, eh, ei, bl int32
	var ej, ek, el, em, en, eo, bm, bn, k, bo, au, ep, eq, er, es, et int32
	var eu, ev, z, ew, bp, bq, l, br, av, ex, ey, ez, eA, eB, eC, eD int32
	var eE, bs, eF, bt, W, eG, eH, eI, bu, eJ, eK, aw, ax, ay, eL, eM int32
	var c, bv, eN, eO, az, eP, eQ, bw, eR, eS, eT, bx, eU, eV, by, eW int64
	var eX, bz, bA, eY, eZ, e0, e1, bB, e2, bC, e3, e4, e5, e6, e7, e8 int64
	var n, bD, bE, e9, fa, fb, fc, fd, fe, bF, ff, fg, fh, fi, bG, fj int64
	var fk, bH, fl, fm, bI, bJ, fn, fo, bK, fp, fq, fr, fs, ft, bL, bM int64
	var fu, fv, fw, fx, fy, fz, fA, fB, bN, bO, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, aA, fK, fL, fM, fN, fO, aB, fP, fQ, fR, A, fS, fT, fU int64
	var fV, bP, bQ, fW, fX, t, fY, fZ, f0, f1, aC, o, f2, aD, bR, f3 int64
	var f4, aE, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, bS, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, bT, bU, bV int64
	var bW, bX, X, bY, h, bZ, gM, gN, gO, b0, p, gP, gQ, gR, gS, gT int64
	var gU, b1, b2, gV, b3, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, b4, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, b5 int64
	var hl, hm, hn, ho, aF, hp, hq, hr, hs, ht, Y, aG, b6, hu, hv, hw int64
	var hx, hy, hz, q, b7, b8, hA, hB, hC, hD, hE, hF, b9, hG, hH, hI int64
	var hJ, ca, r, hK, aH, cb, hL, hM, aI, hN, hO, hP, hQ, hR, hS, aJ int64
	var hT, hU, hV, hW, hX, hY, aK, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int64
	var h8, s, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir, cc, cd, is, ce, it, iu, iv, cf, iw, ix, iy, iz int64
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, cg, iO int64
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8 int64
	var i9, ja, ch, jb, jc, jd, je, ci, cj, jf, ck, cl, jg, cm, cn, co float64
	var cp, cq, Z, aL, aa, cr, cs, ab, ct, cu, B, C, jh, cv, ji, aM float64
	var jj, jk, ac, f, g, u, jl, jm, jn, cw, cx, cy, cz, cA, cB, jo float64
	var jp, jq, cC, cD, D, jr, js, cE, jt, aN, ju, E, jv, jw, F, jx float64
	var jy, cF, jz, jA float64
	_, _, _, _ = cW, c3, d4, eb
	cG = m.G0
	b = cG - 4224
	m.G0 = b
	if 33030144 <= uint32(b+2160) {
		goto D
	}
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(cH-(b+2160)) < 131073 {
		goto D
	}
	Fn936(m, b+2160)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
D:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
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
	aO = b + 2112
	cJ = 2
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[1]))))
	ad = aP * 12
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	cK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	if uint32(cK) <= uint32(G) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2]))) = G + aQ
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	cM = 7
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(G)>>4)))) = uint8(cM)
	H = G
ai:
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_convert_i32_u(H)
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	I = cP + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(cJ)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(cO)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	aR = H + 16
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto aj
	}
	aT = aS
ak:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 7
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bv
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eO
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if az == bv {
		O = 0
		goto i
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	ae = base.I32_trunc_sat_f64_u(i9)
	if az != 7 {
		goto al
	}
	aU = 0
	if ae == aU {
		O = aU
		goto i
	}
al:
	eP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eQ
	Fn2647(m, b+4208, b+1680, 68320, 1082456)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bw
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eR
	if base.I32_wrap_i64(bw) == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4607182418800017408
an:
	eS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eT
	Fn2647(m, b+2064, b+1664, 68320, 1082528)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if af < 6 {
		goto j
	}
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.B2i32(af == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jb) == 0) != 0 {
		goto j
	}
	if af|128 == 195 {
		goto j
	}
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bx
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eV
	by = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bx
	Fn1160(m, b+2048, b+1648, b+1632)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
ao:
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bz
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bz
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eZ
	Fn1201(m, b+2096, b+1616, b+1600)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e1
ap:
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bB
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e2
	aW = 0
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = bB & 4294967295
	if bC != 7 {
		K = aW
		goto k
	}
	jc = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	v = base.I32_trunc_sat_f64_u(jc)
	aX = e + v
	J = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+6)))
	if J == 0 {
		K = v
		goto k
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e4
	cU = Fn1191(m, b+1584)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		K = v
		goto k
	}
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	cY = *(*int32)(unsafe.Add(a, _consts[34]))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cX+cY+J*24)+22)))
	if cZ == 0 {
		goto aq
	}
	K = v
k:
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e6
	Fn1038(m, b+4208, b+1568)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e8
	jd = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	c1 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jd))))
	ag = aW
	aY = K
	ah = c1
	ai = 65536
ar:
	c7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if ah == 0 {
		O = ag
		goto i
	}
	aj = e + ae
	aZ = e + l1
	a0 = base.I32_wrap_i64(az)
	ak = ag
	L = 0
	al = e
as:
	if ai != 65536 {
		goto at
	}
	je = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	am = e + base.I32_trunc_sat_f64_u(je)
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(c8) <= uint32(L) {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(c9) <= uint32(L) {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)+4))
	n = *(*int64)(unsafe.Add(a, uint32(al+da)))
	if n == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(n) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = n
m:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fa
av:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(e+aY)+6)))
	if ai == dd {
		goto e
	}
	if bC != 7 {
		goto aw
	}
	de = *(*int32)(unsafe.Add(a, _consts[35]))
	if de == c7 {
		goto e
	}
aw:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fe
	Fn1556(m, b+1840, b+1552, b+1536)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(bF+-1) {
		goto ax
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto e
	}
b:
	a4 = ak + 12
	a5 = L + 1
	if ah != a5 {
		ak = a4
		L = a5
		al = al + 8
		goto as
	}
	O = a4
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	jk = *(*float64)(unsafe.Add(a, uint32(l7)))
	a6 = base.I32_trunc_sat_f64_u(jk)
	P = d + a6
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	ac = base.F64_add(base.F64_convert_i32_u(dF), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = ac
	if base.F64_ne(ac, float64(1)) != 0 {
		goto ay
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gJ
	Fn1564(m, b+4208, b+624, 69512, b+608, 1053584, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
E:
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(b5+-1) {
		goto az
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l4)))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto F
	}
d:
	iV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i0
	Fn357(m, b+2112, l1, b+64, b+48, b+32)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eK == 0 {
		goto aA
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i4
	aw = b + 16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax < 6 {
		goto G
	}
	if ax&2147483519 == 67 {
		goto G
	}
	jA = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(ax != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jA) != 0) != 0 {
		ay = aw
		goto aB
	}
G:
	ay = b
aB:
	i5 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i6
aC:
	m.G0 = b + 4224
	return
a:
	return
ah:
	cN = Fn2538(m, aQ, 7)
	a = m.M
	H = cN
	goto ai
aj:
	aT = aR
	goto ak
aD:
	Fn2536(m, 42, 67584)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	aV = base.I32_trunc_sat_f64_u(ja)
	if aV != 0 {
		goto aE
	}
	ch = float64(0)
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = ch
	if aV == 0 {
		goto ap
	}
	goto an
aE:
	ch = float64(1)
	goto aF
j:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eX
	goto ao
aq:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[5]))
	c5 = *(*int32)(unsafe.Add(a, _consts[34]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c4+c5+J*24)+8))
	ag = c6 + 8
	aY = v
	ah = c2
	ai = J
	goto ar
l:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bE
	goto m
at:
	an = e + ak
	db = int32(*(*uint8)(unsafe.Add(a, uint32(an+8))))
	if db&4 == 0 {
		goto b
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(an+9))))
	if bD == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bD
	dc = *(*int32)(unsafe.Add(a, uint32(an+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(dc)
	goto av
au:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
e:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fi
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bG
	jf = *(*float64)(unsafe.Add(a, uint32(aZ)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = jf
	if bG != 6 {
		goto aG
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fk
	Fn1540(m, b+1824, b+1424)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bH+-1) {
		goto aH
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto H
	}
I:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bN
	fC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fD = *(*int64)(unsafe.Add(a, uint32(l5)))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fC
	Fn1715(m, b+4208, b+1312, b+1296, b+1280)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fH
aI:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fJ
aJ:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aA
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fK
	if 1 < uint64(aA+-1) {
		goto aK
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto J
	}
n:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aB
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fP
	if 1 < uint64(aB+-1) {
		goto aL
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto o
	}
aM:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fV
	bP = 2
	dr = Fn2628(m, b+1216, 69480, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bP
	if dr != 0 {
		goto aN
	}
	aL = float64(1)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = aL
	bQ = bP
	aa = aL
aP:
	cr = float64(0)
	if base.F64_gt(aa, cr)|base.F64_lt(aa, cr) != 1 {
		t = bQ
		ab = aa
		goto p
	}
aQ:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fX
	ds = Fn2628(m, b+1184, 69496, 8)
	a = m.M
	if ds != 0 {
		goto aR
	}
	cs = float64(1)
aS:
	t = 2
	ab = cs
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = t
	if 1 < uint64(t+-1) {
		goto aT
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto K
	}
	goto b
ax:
	if bF == 0 {
		goto b
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fg
	dg = Fn2522(m, b+1520)
	a = m.M
	if dg == 0 {
		goto b
	}
	goto e
aG:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bL
	Fn2647(m, b+1936, b+1504, 67064, 1467512)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fz = *(*int64)(unsafe.Add(a, uint32(l5)))
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fy
	Fn1722(m, b+2000, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto aJ
H:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bI
	Fn2647(m, b+4208, b+1392, 67064, 1082600)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	jg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = jg
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fo
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bK
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ft
	Fn1722(m, b+1984, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aI
aH:
	if bH == 0 {
		goto I
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fm
	dh = Fn2522(m, b+1408)
	a = m.M
	if dh == 0 {
		goto I
	}
	goto H
J:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fO
	do = Fn2628(m, b+1248, 68320, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	if do != 0 {
		goto aU
	}
	co = float64(1)
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = co
	goto n
aK:
	if aA == 0 {
		goto n
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fM
	dn = Fn2522(m, b+1264)
	a = m.M
	if dn == 0 {
		goto n
	}
	goto J
aU:
	co = float64(0)
	goto aV
o:
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Z
	if uint64(A+-1) < 2 {
		bQ = A
		aa = Z
		goto aP
	}
	if A != 0 {
		goto aW
	}
	t = 0
	ab = Z
	goto p
aL:
	if aB == 0 {
		goto o
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fR
	dp = Fn2522(m, b+1232)
	a = m.M
	if dp != 0 {
		goto aM
	}
	goto o
aW:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fT
	dq = Fn2522(m, b+1200)
	a = m.M
	if dq == 0 {
		t = A
		ab = Z
		goto p
	}
	goto aQ
aN:
	aL = float64(0)
	goto aO
aR:
	cs = float64(0)
	goto aS
K:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f1
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	B = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if a0 != 72 {
		goto aX
	}
	if aC != 1 {
		goto q
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto L
	}
	i = base.I32_trunc_sat_f64_u(C)
aY:
	if 2147483646 < uint32(i) {
		goto M
	}
	if base.F64_ne(C, base.F64_convert_i32_u(i)) != 0 {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(du) <= uint32(i) {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(dv) <= uint32(i) {
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dw+i<<3)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto aZ
	}
	aE = 1
	aM = base.F64_reinterpret_i64(o)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = aM
r:
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1944)))
	if base.I32_wrap_i64(aC) != 1 {
		goto a0
	}
	a2 = base.I32_wrap_i64(bS)
	if a2 == 72 {
		goto a1
	}
	if a2 != 0 {
		goto a2
	}
	Fn2536(m, 42, 67584)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if t == 0 {
		goto b
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fZ
	dt = Fn2522(m, b+1168)
	a = m.M
	if dt == 0 {
		goto b
	}
	goto K
q:
	gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gi
	Fn1716(m, b+4208, b+1120, b+1104)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gk
	goto r
aX:
	if a0&-129 != 67 {
		goto q
	}
	if aC != 1 {
		goto q
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gc
	Fn1119(m, b+4208, b+1152, b+1136)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ge
	goto r
L:
	if base.F64_gt(C, float64(0)) != 0 {
		goto a3
	}
	a1 = 0
a4:
	i = a1
	goto aY
a3:
	a1 = -1
	goto a4
M:
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f8
	Fn1716(m, b+1920, b+1088, b+1072)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto r
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ae)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bR
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f3
	Fn1616(m, b+4208, b+1056, i)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	ji = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	aE = f4
	aM = ji
	goto N
aZ:
	if o&4398046511104 == 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	aD = f2
	cv = jh
a6:
	if base.I32_wrap_i64(aD) != 0 {
		aE = aD
		aM = cv
		goto N
	}
	goto f
a5:
	aD = int64(uint64(o)>>43) & 255
	cv = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto a6
a0:
	if bS == 0 {
		goto aD
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gF
	Fn1159(m, b+4208, b+1040, b+1024, b+1008)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto b
a2:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gz
	Fn1159(m, b+4208, b+928, b+912, b+896)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
a1:
	jj = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto O
	}
	N = base.I32_trunc_sat_f64_u(B)
a7:
	if 2147483646 < uint32(N) {
		goto P
	}
	if base.F64_ne(B, base.F64_convert_i32_u(N)) != 0 {
		goto P
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gm
	Fn2613(m, base.I32_trunc_sat_f64_u(jj), N, b+944)
	a = m.M
	goto b
O:
	if base.F64_gt(B, float64(0)) != 0 {
		goto a8
	}
	a3 = 0
a9:
	N = a3
	goto a7
a8:
	a3 = -1
	goto a9
P:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gt
	Fn1159(m, b+4208, b+992, b+976, b+960)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
ay:
	if base.F64_gt(ac, float64(1)) == 0 {
		goto E
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[1]))))
	ao = a7 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	dH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	if uint32(dH) <= uint32(Q) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2]))) = Q + a9
	dI = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(Q)>>4)))) = uint8(a8)
	w = Q
bb:
	R = d + w
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gL
	ba = b + 880
	f = *(*float64)(unsafe.Add(a, uint32(ba)))
	bT = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	bU = bT + -1
	if 3 < uint64(bU) {
		goto s
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bc
	}
	bV = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bV) {
		goto bd
	}
	bW = bV
be:
	X = bW
Q:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[5]))
	be = dN + w
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	if X == 0 {
		goto bf
	}
	bY = X
bg:
	*(*int64)(unsafe.Add(a, uint32(be+dM)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gM
	Fn1394(m, b+1888, b+864, b+848, b+832)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	g = float64(0)
bh:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gO
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	u = base.F64_add(g, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = u
	if base.F64_gt(u, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto R
	}
	j = base.I32_trunc_sat_f64_u(u)
bi:
	if 2147483646 < uint32(j) {
		goto S
	}
	if base.F64_ne(u, base.F64_convert_i32_u(j)) != 0 {
		goto S
	}
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(dP) <= uint32(j) {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(dQ) <= uint32(j) {
		goto t
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dR+j<<3)))
	if p == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(p) {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = p
u:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b2
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gV
	if base.I32_wrap_i64(b2) != 0 {
		goto bk
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(a6)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b3
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gW
	Fn1616(m, b+2032, b+784, j)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
bk:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gY
bl:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if bg == 72 {
		goto bm
	}
	if bg != 0 {
		goto bn
	}
	Fn2536(m, 42, 67584)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dJ = Fn2538(m, a9, a8)
	a = m.M
	w = dJ
	goto bb
s:
	X = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto Q
bc:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto s
	}
bo:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bp:
	X = base.I64_extend_i32_u(bd) | -2212217395085312
	goto Q
bd:
	bW = 9221120237041090560
	goto be
T:
	dK = 0
	bb = Fn2516(m, dK, 4)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = bb + dL
	bX = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(f, float64(0))
	if uint64(bX) < 4294967296 {
		goto bq
	}
	bc = 2
br:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bc
	bd = bb
	goto bp
bq:
	bc = 1
	goto br
bf:
	bY = -2243003720663040
	goto bg
bs:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hk
	Fn1564(m, b+4208, b+656, 69512, b+640, 1053656, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto E
R:
	if base.F64_gt(u, float64(0)) != 0 {
		goto bt
	}
	bf = 0
bu:
	j = bf
	goto bi
bt:
	bf = -1
	goto bu
t:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b1
	goto u
S:
	gP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gS
	Fn1154(m, b+4208, b+816, b+800)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gU
	goto bl
bj:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto u
U:
	cx = base.F64_add(g, float64(1))
	if base.F64_lt(cx, ac) != 0 {
		g = cx
		goto bh
	}
	goto bs
bn:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = he
	Fn1159(m, b+4208, b+704, b+688, b+672)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hg
	goto U
bm:
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto V
	}
	S = base.I32_trunc_sat_f64_u(g)
bv:
	if 2147483646 < uint32(S) {
		goto W
	}
	if base.F64_ne(g, base.F64_convert_i32_u(S)) != 0 {
		goto W
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g0
	Fn2613(m, base.I32_trunc_sat_f64_u(jl), S, b+720)
	a = m.M
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	b4 = g1
	cw = jm
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = cw
	goto U
V:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bx
	}
	bh = 0
by:
	S = bh
	goto bv
bx:
	bh = -1
	goto by
W:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g7
	Fn1159(m, b+4208, b+768, b+752, b+736)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	jn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	b4 = g8
	cw = jn
	goto bw
bz:
	Fn2536(m, 42, 67584)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	hn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ho
	Fn2647(m, b+4208, b+576, 69784, 1082672)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aF
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hp
	if 1 < uint64(aF+-1) {
		goto bA
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto X
	}
	goto d
az:
	if b5 == 0 {
		goto d
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hm
	dY = Fn2522(m, b+592)
	a = m.M
	if dY == 0 {
		goto d
	}
	goto F
X:
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ht
	Fn2647(m, b+4208, b+544, 69784, 1082744)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = Y
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aG
	b6 = Y & 4294967295
	if b6 != 7 {
		U = 0
		goto v
	}
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	x = base.I32_trunc_sat_f64_u(jo)
	bi = d + x
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+6)))
	if T == 0 {
		U = x
		goto v
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hv
	d2 = Fn1191(m, b+528)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		U = x
		goto v
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	d6 = *(*int32)(unsafe.Add(a, _consts[34]))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+d6+T*24)+22)))
	if d7 == 0 {
		goto bB
	}
	U = x
v:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hx
	Fn1038(m, b+4208, b+512)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hz
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	d9 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jp))))
	aq = d9
	bj = O
	bk = U
	ar = 65536
bC:
	ef = *(*int32)(unsafe.Add(a, _consts[35]))
	if aq == 0 {
		goto d
	}
	as = d
	V = 0
	y = bj + d + 4
bD:
	if ar != 65536 {
		goto bE
	}
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	at = d + base.I32_trunc_sat_f64_u(jq)
	eg = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(eg) <= uint32(V) {
		goto w
	}
	eh = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(eh) <= uint32(V) {
		goto w
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)+4))
	q = *(*int64)(unsafe.Add(a, uint32(as+ei)))
	if q == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(q) {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q
x:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hB
bG:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(d+bk)+6)))
	if ar == el {
		goto g
	}
	if b6 != 7 {
		goto bH
	}
	em = *(*int32)(unsafe.Add(a, _consts[35]))
	if em == ef {
		goto g
	}
bH:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hF
	Fn1556(m, b+1728, b+496, b+480)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(b9+-1) {
		goto bI
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto g
	}
c:
	bu = V + 1
	if aq != bu {
		as = as + 8
		V = bu
		y = y + 12
		goto bD
	}
	goto d
bA:
	if aF == 0 {
		goto d
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hr
	d0 = Fn2522(m, b+560)
	a = m.M
	if d0 == 0 {
		goto d
	}
	goto X
bB:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[5]))
	ed = *(*int32)(unsafe.Add(a, _consts[34]))
	ee = *(*int32)(unsafe.Add(a, uint32(ec+ed+T*24)+8))
	aq = ea
	bj = ee + 8
	bk = x
	ar = T
	goto bC
w:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b8
	goto x
bE:
	bl = 4
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(y+bl))))
	if ej&bl == 0 {
		goto c
	}
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	if b7 == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b7
	ek = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(ek)
	goto bG
bF:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto x
g:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hJ
	bm = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if bm != 72 {
		goto bJ
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if ca != 1 {
		aK = ca
		goto y
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(D, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	k = base.I32_trunc_sat_f64_u(D)
bK:
	if 2147483646 < uint32(k) {
		goto Z
	}
	if base.F64_ne(D, base.F64_convert_i32_u(k)) != 0 {
		goto Z
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bo = base.I32_trunc_sat_f64_u(jr)
	au = d + bo
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(ep) <= uint32(k) {
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(eq) <= uint32(k) {
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+er+k<<3)))
	if r == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(r) {
		goto bL
	}
	aI = 1
	aN = base.F64_reinterpret_i64(r)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = aN
	z = 1
z:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if ew != 0 {
		goto c
	}
	ju = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(ju) != 0 {
		goto c
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h8
	bp = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if bp != 72 {
		goto bM
	}
	if z == 0 {
		goto ab
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	l = base.I32_trunc_sat_f64_u(E)
bN:
	if 2147483646 < uint32(l) {
		goto ad
	}
	if base.F64_ne(E, base.F64_convert_i32_u(l)) != 0 {
		goto ad
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	br = base.I32_trunc_sat_f64_u(jv)
	av = d + br
	ex = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(ex) <= uint32(l) {
		goto A
	}
	ey = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(ey) <= uint32(l) {
		goto A
	}
	ez = *(*int32)(unsafe.Add(a, uint32(av)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+ez+l<<3)))
	if s == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(s) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = s
B:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cd
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = is
	if base.I32_wrap_i64(cd) != 0 {
		goto bP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(br)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	it = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = it
	Fn1616(m, b+1968, b+240, l)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
bP:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iv
C:
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if eE != 1 {
		goto bQ
	}
	bs = base.I32_wrap_i64(cf)
	if bs == 72 {
		goto bR
	}
	if bs != 0 {
		goto bS
	}
	Fn2536(m, 42, 67584)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	if b9 == 0 {
		goto c
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hH
	eo = Fn2522(m, b+464)
	a = m.M
	if eo == 0 {
		goto c
	}
	goto g
y:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h2
	Fn1716(m, b+4208, b+416, b+400)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h4
	z = base.B2i32(aK == 1)
	goto z
bJ:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if bm&-129 != 67 {
		aK = aJ
		goto y
	}
	if aJ != 1 {
		aK = aJ
		goto y
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hW
	Fn1119(m, b+4208, b+448, b+432)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hY
	z = 1
	goto z
Y:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bT
	}
	bn = 0
bU:
	k = bn
	goto bK
bT:
	bn = -1
	goto bU
Z:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hQ
	Fn1716(m, b+4208, b+384, b+368)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hS
	z = 1
	goto z
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bo)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cb
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hL
	Fn1616(m, b+4208, b+352, k)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	jt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	aI = hM
	aN = jt
	goto aa
bL:
	if r&4398046511104 == 0 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	js = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	aH = hK
	cE = js
bW:
	if base.I32_wrap_i64(aH) != 0 {
		aI = aH
		aN = cE
		goto aa
	}
	goto h
bV:
	aH = int64(uint64(r)>>43) & 255
	cE = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto bW
A:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cc
	goto B
ab:
	im = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ip
	Fn1716(m, b+4208, b+304, b+288)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ir
	goto C
bM:
	if base.B2i32(bp&-129 == 67)&z != 1 {
		goto ab
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ij
	Fn1119(m, b+4208, b+336, b+320)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = il
	goto C
ac:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bX
	}
	bq = 0
bY:
	l = bq
	goto bN
bX:
	bq = -1
	goto bY
ad:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ic
	Fn1716(m, b+4208, b+272, b+256)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ie
	goto C
bO:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto B
bQ:
	if cf == 0 {
		goto bz
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iT
	Fn1159(m, b+4208, b+224, b+208, b+192)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iU
	jz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = jz
	goto c
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = cF
	goto c
bS:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iM
	Fn1159(m, b+4208, b+112, b+96, b+80)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	jy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	cg = iN
	cF = jy
	goto ae
bR:
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	F = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto af
	}
	W = base.I32_trunc_sat_f64_u(F)
bZ:
	if 2147483646 < uint32(W) {
		goto ag
	}
	if base.F64_ne(F, base.F64_convert_i32_u(W)) != 0 {
		goto ag
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ix
	Fn2613(m, base.I32_trunc_sat_f64_u(jw), W, b+128)
	a = m.M
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iz
b0:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	jx = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	cg = iG
	cF = jx
	goto ae
af:
	if base.F64_gt(F, float64(0)) != 0 {
		goto b1
	}
	bt = 0
b2:
	W = bt
	goto bZ
b1:
	bt = -1
	goto b2
ag:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iF
	Fn1159(m, b+1952, b+176, b+160, b+144)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto b0
aA:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i8
	goto aC
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var cu, a, cv, cw, d, r, cx, cy, aj, cz, ak, al, J, w, cA, cB int32
	var cC, cD, x, cE, cF, y, am, an, ao, z, cG, cH, ap, cI, cJ, i int32
	var cK, u, K, aq, L, cL, cM, cN, N, O, P, cO, cP, ar, as, cQ int32
	var cR, at, A, cS, cT, cU, cV, cW, au, j, av, Q, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, aw, ax, R, B, db, dc int32
	var dd, v, C, ay, de, az, df, S, aA, aB, dg, dh, aC, di, dj, dk int32
	var dl, dm, f, dn, do, dp, dq, dr, ds, aD, k, aE, T, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, aF, aG, dC, dD, dE, aH, aI, dF, dG, dH int32
	var dI, aJ, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aK int32
	var aL, dW, dX, aM, aN, dY, D, dZ, aO, U, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, aP, ea, eb, aQ, l, aR, V, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep int32
	var c, aS, eq, aT, aU, er, es, aV, aW, et, aX, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, aY, eF, eG, eH, eI, eJ, n, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, aZ, a0, e0 int64
	var a1, e1, e2, e3, e4, e5, a2, a3, W, X, E, a4, a5, e6, e7, a6 int64
	var a7, e8, e9, a8, a9, ba, bb, bc, fa, fb, fc, fd, fe, ff, bd, be int64
	var bf, bg, bh, F, bi, bj, fg, fh, fi, fj, fk, fl, fm, bk, bl, bm int64
	var bn, fn, fo, fp, fq, fr, fs, ft, fu, bo, bp, fv, fw, G, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, o, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bq, br, fZ, bs, f0 int64
	var f1, f2, f3, f4, bt, bu, f5, f6, f7, f8, bv, bw, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, bx, by, gj, gk, gl, gm, bz, bA, gn, gp int64
	var bB, bC, gq, gr, gs, gt, bD, bE, bF, bG, gu, gv, Y, gw, gx, gy int64
	var Z, gz, gA, gB, aa, gC, gD, gE, bH, bI, ab, ac, gF, gG, gH, gI int64
	var bJ, bK, gJ, gK, bL, bM, gL, gM, H, gN, gO, gP, gQ, gR, gS, gT int64
	var gU, ad, bN, gV, gW, gX, gY, gZ, g0, bO, bP, g1, g2, g3, g4, ae int64
	var g5, g6, g7, p, bQ, bR, g8, g9, ha, hb, bS, bT, hc, hd, he, hf int64
	var bU, bV, hg, bW, hh, hi, hj, hk, hl, bX, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, bY, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, bZ, q, hK, af, b0, hL, hM, ag, hN, hO, hP, hQ, hR int64
	var hS, hT, hU, hV, hW, hX, hY, b1, hZ, h0, h1, h2, h3, h4, h5, h6 int64
	var h7, b2, b3, h8, h9, ia, ib, ic, id, b4, I, ie, ig, ih, b5 int64
	var ii, ij, e, ik, il, im, in, b6, b7, b8, g, h, io, ip, iq, ir float64
	var is, b9, ca, it, cb, cc, cd, ce, iu, cf, cg, ch, iv, ci, cj, ck float64
	var ah, cl, cm, cn, co, s, cp, cq, iw, ix, iy, cr, cs, t, iz, iA float64
	var ct, iB, ai, iC float64
	_, _, _ = cS, dn, do
	cu = m.G0
	a = cu - 4384
	m.G0 = a
	if 33030144 <= uint32(a+2320) {
		goto v
	}
	cv = *(*int32)(unsafe.Add(b, _consts[6]))
	if uint32(cv-(a+2320)) < 131073 {
		goto v
	}
	Fn936(m, a+2320)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
v:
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
	d = *(*int32)(unsafe.Add(b, _consts[5]))
	r = d + l1
	aS = int64(*(*uint8)(unsafe.Add(b, uint32(r)+16)))
	ii = *(*float64)(unsafe.Add(b, uint32(r)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = ii
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aS
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eq
	Fn2647(m, a+2272, a+1728, 97192, 1347920)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aT
	Fn2647(m, a+2240, a+1712, 103112, 1347992)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = es
	aj = a + 2208
	cz = 2
	ak = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	al = int32(*(*uint16)(unsafe.Add(b, uint32(ak<<1)+uint32(_consts[1]))))
	J = ak * 12
	w = *(*int32)(unsafe.Add(b, uint32(J)+uint32(_consts[2])))
	cA = *(*int32)(unsafe.Add(b, uint32(J)+uint32(_consts[3])))
	if uint32(cA) <= uint32(w) {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(J)+uint32(_consts[2]))) = w + al
	cB = *(*int32)(unsafe.Add(b, _consts[4]))
	cC = 7
	*(*uint8)(unsafe.Add(b, uint32(cB+int32(uint32(w)>>4)))) = uint8(cC)
	x = w
T:
	*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 7
	*(*float64)(unsafe.Add(b, uint32(aj))) = base.F64_convert_i32_u(x)
	cE = 0
	cF = *(*int32)(unsafe.Add(b, _consts[5]))
	y = cF + x
	*(*uint16)(unsafe.Add(b, uint32(y)+2)) = uint16(cz)
	*(*uint16)(unsafe.Add(b, uint32(y))) = uint16(cE)
	*(*int64)(unsafe.Add(b, uint32(y)+4)) = 65536
	am = x + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto U
	}
	ao = an
V:
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = ao
	ij = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	z = d + base.I32_trunc_sat_f64_u(ij)
	cG = 2
	*(*uint8)(unsafe.Add(b, uint32(z)+16)) = uint8(cG)
	*(*int64)(unsafe.Add(b, uint32(z)+24)) = 4607182418800017408
	cH = 1
	*(*uint16)(unsafe.Add(b, uint32(z))) = uint16(cH)
	ap = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[36])))
	if ap != 0 {
		goto W
	}
	cI = 0
	cJ = m.G0
	i = cJ - 32
	m.G0 = i
	cK = *(*int32)(unsafe.Add(b, _consts[5]))
	u = *(*int32)(unsafe.Add(b, uint32(cK)+uint32(_consts[37])))
	K = Fn2607(m, u, u)
	b = m.M
	aq = u << 3
	if aq == cI {
		goto X
	}
	L = *(*int32)(unsafe.Add(b, _consts[5]))
	cL = *(*int32)(unsafe.Add(b, uint32(L+K)+4))
	base.MemoryCopy(m, L+cL, L+108176, aq)
X:
	if u < 1 {
		goto Y
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(b, _consts[5]))
	N = 108176
	O = cM
	P = cN
Z:
	aV = *(*int64)(unsafe.Add(b, uint32(P+N)))
	if aV&-8796093022208 != -1618481116086272 {
		ar = P
		goto aa
	}
	cO = Fn2616(m, base.I32_wrap_i64(aV))
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(i)+16)) = base.F64_convert_i32_u(cO)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = aW
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = aW
	et = *(*int64)(unsafe.Add(b, uint32(i)+16))
	*(*int64)(unsafe.Add(b, uint32(i))) = et
	Fn2613(m, K, O, i)
	b = m.M
	cP = *(*int32)(unsafe.Add(b, _consts[5]))
	ar = cP
aa:
	as = O + 1
	if u != as {
		N = N + 8
		O = as
		P = ar
		goto Z
	}
Y:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(K)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aX
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ew
	Fn1489(m, a+4368, a+1696, 1070360, a+1680)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
ab:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eC
	Fn1715(m, a+2304, a+1664, a+1648, a+1632)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	A = *(*int32)(unsafe.Add(b, uint32(a)+2312))
	cS = base.B2i32(A != 72)
	e = float64(0)
ac:
	if A != 72 {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 1
	ik = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	cT = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ik))))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(cT)
ae:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = e
	aY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = aY
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	if eF != aY {
		goto af
	}
	il = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	if base.F64_lt(e, il) != 0 {
		goto w
	}
ag:
	b4 = int64(*(*uint8)(unsafe.Add(b, uint32(r)+112)))
	iC = *(*float64)(unsafe.Add(b, uint32(r)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = iC
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = I
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ie
	Fn1726(m, a+4368, a+1568, a+1552)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ep == 0 {
		goto ah
	}
	ig = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ih
ai:
	m.G0 = a + 4384
	return
a:
	return
S:
	cD = Fn2538(m, al, 7)
	b = m.M
	x = cD
	goto T
U:
	ao = am
	goto V
W:
	*(*uint16)(unsafe.Add(b, uint32(z)+6)) = uint16(ap)
	goto ab
aj:
	Fn2536(m, 42, 67584)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2536(m, 42, 67584)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eE
	Fn1723(m, a+2288, a+1616)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ae
w:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = e
	if A != 72 {
		goto al
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto x
	}
	j = base.I32_trunc_sat_f64_u(e)
am:
	if 2147483646 < uint32(j) {
		goto y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto y
	}
	im = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	av = base.I32_trunc_sat_f64_u(im)
	Q = d + av
	cX = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(cX) <= uint32(j) {
		goto f
	}
	cY = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(cY) <= uint32(j) {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+cZ+j<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = n
g:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a0
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = e0
	if base.I32_wrap_i64(a0) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(av)
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = a1
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e1
	Fn1616(m, a+4368, a+1440, j)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = e3
ao:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = e5
h:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a2
	Fn2647(m, a+4368, a+1424, 103176, 1348064)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = W
	Fn2647(m, a+4368, a+1408, 83280, 1348136)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = E
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = a4
	if E == 0 {
		goto c
	}
	if E != 7 {
		goto ap
	}
	in = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(in) == 0 {
		goto c
	}
ap:
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e7
	a6 = 4682170761081782272
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a5
	Fn1717(m, a+1952, a+1392, a+1376)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if 1 < uint64(a7+-1) {
		goto aq
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto z
	}
c:
	e = base.F64_add(e, float64(1))
	goto ac
af:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eJ
	cV = Fn2641(m, a+1600, a+1584)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != -1 {
		goto ag
	}
	goto w
f:
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = aZ
	goto g
al:
	if A&-129 != 67 {
		goto ar
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eR
	Fn1119(m, a+4368, a+1504, a+1488)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eT
	goto h
x:
	if base.F64_gt(e, float64(0)) != 0 {
		goto as
	}
	au = 0
at:
	j = au
	goto am
as:
	au = -1
	goto at
y:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = eN
	Fn1716(m, a+2256, a+1472, a+1456)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto h
an:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
ar:
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = eX
	Fn1716(m, a+4368, a+1536, a+1520)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eZ
	goto h
z:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(l1)
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(r)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = a8
	b8 = *(*float64)(unsafe.Add(b, uint32(r)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = b8
	if a8 != 72 {
		goto au
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(b8))+12))
	if c8 == 0 {
		goto av
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = a9
	Fn2647(m, a+2144, a+1280, 68536, 1348208)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bb
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fd
	Fn1715(m, a+2224, a+1264, a+1248, a+1232)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
aw:
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fm
ax:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fu
	Fn2647(m, a+4368, a+1168, 108208, 1348280)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bo
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fw
	Fn1726(m, a+2192, a+1152, a+1136)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4607182418800017408
	f = *(*int32)(unsafe.Add(b, uint32(a)+2200))
	dn = base.B2i32(f&-129 != 67)
	h = float64(0)
ay:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = h
	do = base.B2i32(f != 72)
	if f != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 1
	io = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	dp = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(io))))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(dp)
aA:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if fB != 1 {
		goto A
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if fC != 1 {
		goto A
	}
	ip = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	iq = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	if base.F64_lt(ip, iq) != 0 {
		goto B
	}
C:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = Y
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = gw
	if 1 < uint64(Y+-1) {
		goto aB
	}
	cd = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto D
	}
i:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = Z
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gz
	if 1 < uint64(Z+-1) {
		goto aC
	}
	cg = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto E
	}
j:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aa
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gC
	if 1 < uint64(aa+-1) {
		goto aD
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto F
	}
k:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ae
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = g5
	if 1 < uint64(ae+-1) {
		goto aE
	}
	cp = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto G
	}
	goto c
aq:
	if a7 == 0 {
		goto c
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = e9
	c7 = Fn2522(m, a+1360)
	b = m.M
	if c7 == 0 {
		goto c
	}
	goto z
au:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bk
	Fn2647(m, a+2064, a+1344, 68536, 1479536)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fq
	Fn1715(m, a+4368, a+1328, a+1312, a+1296)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fs
	goto ax
av:
	aw = 72
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(at<<1)+uint32(_consts[1]))))
	R = at * 12
	B = *(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[2])))
	db = *(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[3])))
	if uint32(db) <= uint32(B) {
		goto aF
	}
	*(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[2]))) = B + ax
	dc = *(*int32)(unsafe.Add(b, _consts[4]))
	*(*uint8)(unsafe.Add(b, uint32(dc+int32(uint32(B)>>4)))) = uint8(aw)
	v = B
aG:
	C = d + v
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = v + 16
	*(*int32)(unsafe.Add(b, uint32(C))) = 0
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ff
	ay = a + 1216
	g = *(*float64)(unsafe.Add(b, uint32(ay)))
	bd = *(*int64)(unsafe.Add(b, uint32(ay)+8))
	be = bd + -1
	if 3 < uint64(be) {
		goto l
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aH
	}
	bf = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bf) {
		goto aI
	}
	bg = bf
aJ:
	F = bg
H:
	dg = 0
	dh = *(*int32)(unsafe.Add(b, _consts[5]))
	aC = dh + v
	*(*int32)(unsafe.Add(b, uint32(aC))) = 1
	if F == 0 {
		goto aK
	}
	bi = F
aL:
	*(*int64)(unsafe.Add(b, uint32(aC+dg)+16)) = bi
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(v)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bj
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fi
	Fn1169(m, a+4368, a+1200, a+1184)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fk
	goto aw
aF:
	dd = Fn2538(m, ax, aw)
	b = m.M
	v = dd
	goto aG
l:
	F = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto H
aH:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
aM:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aN:
	F = base.I64_extend_i32_u(aB) | -2212217395085312
	goto H
aI:
	bg = 9221120237041090560
	goto aJ
I:
	de = 0
	az = Fn2516(m, de, 4)
	b = m.M
	df = *(*int32)(unsafe.Add(b, _consts[5]))
	S = az + df
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(b, uint32(S)+8)) = bh
	*(*int32)(unsafe.Add(b, uint32(S))) = base.F64_lt(g, float64(0))
	if uint64(bh) < 4294967296 {
		goto aO
	}
	aA = 2
aP:
	*(*int32)(unsafe.Add(b, uint32(S)+4)) = aA
	aB = az
	goto aN
aO:
	aA = 1
	goto aP
aK:
	bi = -2243003720663040
	goto aL
aQ:
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 0
	goto C
az:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fy
	Fn1723(m, a+4368, a+1120)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fA
	goto aA
B:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = h
	if f != 72 {
		goto aR
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto J
	}
	k = base.I32_trunc_sat_f64_u(h)
aS:
	if 2147483646 < uint32(k) {
		goto K
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto K
	}
	ir = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	aE = base.I32_trunc_sat_f64_u(ir)
	T = d + aE
	dt = *(*int32)(unsafe.Add(b, uint32(T)))
	if uint32(dt) <= uint32(k) {
		goto m
	}
	du = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(du) <= uint32(k) {
		goto m
	}
	dv = *(*int32)(unsafe.Add(b, uint32(T)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+dv+k<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto aT
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = o
n:
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = br
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = fZ
	if base.I32_wrap_i64(br) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(aE)
	bs = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bs
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = f0
	Fn1616(m, a+4368, a+976, k)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = f2
aU:
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = f4
o:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bt
	Fn2647(m, a+4368, a+960, 85056, 1348352)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = f6
	dB = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	if dB != 0 {
		goto L
	}
	is = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if base.I32_trunc_sat_f64_u(is) != 0 {
		goto L
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = f8
p:
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ge
	Fn2647(m, a+4368, a+912, 85072, 1348424)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gg
	dE = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	if dE != 0 {
		goto M
	}
	it = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if base.I32_trunc_sat_f64_u(it) != 0 {
		goto M
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = gi
q:
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bz
	bA = 4680581417023832064
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bA
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gp
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bz
	Fn1262(m, a+4368, a+112, a+96)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bB = 4680582516535459840
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bB
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bC
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = gr
	Fn1262(m, a+4368, a+80, a+64)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gt
	Fn2647(m, a+4368, a+48, 108224, 1348496)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bD
	aJ = Fn2628(m, a+32, 98464, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_s(aJ)
	if aJ == 0 {
		goto aV
	}
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bF
	bG = 4682173509860851712
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bG
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gv
	*(*int64)(unsafe.Add(b, uint32(a))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bF
	Fn1262(m, a+4368, a+16, a)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
aV:
	h = base.F64_add(h, float64(1))
	goto ay
A:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fG
	dr = Fn2641(m, a+1104, a+1088)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != -1 {
		goto C
	}
	goto B
m:
	bq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = bq
	goto n
aR:
	if f&-129 != 67 {
		goto aW
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fQ
	Fn1119(m, a+4368, a+1040, a+1024)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fS
	goto o
J:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aX
	}
	aD = 0
aY:
	k = aD
	goto aS
aX:
	aD = -1
	goto aY
K:
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fK
	Fn1716(m, a+4368, a+1008, a+992)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fM
	goto o
aT:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
aW:
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = fW
	Fn1716(m, a+4368, a+1072, a+1056)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fY
	goto o
b:
	goto aQ
L:
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	ca = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if bw != 1 {
		goto aZ
	}
	if bv != 1 {
		goto b
	}
	if base.F64_ne(b9, ca) != 0 {
		goto b
	}
	goto p
aZ:
	aF = base.I32_wrap_i64(bv)
	aG = base.I32_wrap_i64(bw)
	if aG&-129 != 67 {
		goto a0
	}
	if aF&-129 == 67 {
		goto a1
	}
a0:
	if aG != aF {
		goto b
	}
	if base.I32_trunc_sat_f64_u(b9) == base.I32_trunc_sat_f64_u(ca) {
		goto p
	}
	goto b
a1:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = gc
	dC = Fn2629(m, a+944, a+928)
	b = m.M
	if dC == 0 {
		goto b
	}
	goto p
M:
	cb = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	cc = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	by = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if by != 1 {
		goto a2
	}
	if bx != 1 {
		goto b
	}
	if base.F64_ne(cb, cc) != 0 {
		goto b
	}
	goto q
a2:
	aH = base.I32_wrap_i64(bx)
	aI = base.I32_wrap_i64(by)
	if aI&-129 != 67 {
		goto a3
	}
	if aH&-129 == 67 {
		goto a4
	}
a3:
	if aI != aH {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cb) != base.I32_trunc_sat_f64_u(cc) {
		goto b
	}
	goto q
a4:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gm
	dF = Fn2629(m, a+896, a+880)
	b = m.M
	if dF == 0 {
		goto b
	}
	goto q
D:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 2
	dL = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	iu = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if dL|base.I32_trunc_sat_f64_u(iu) != 0 {
		goto a5
	}
	cf = float64(0)
a6:
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = cf
	goto i
aB:
	if Y == 0 {
		goto i
	}
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gy
	dK = Fn2522(m, a+864)
	b = m.M
	if dK == 0 {
		goto i
	}
	goto D
a5:
	cf = float64(1)
	goto a6
E:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 2
	dN = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	iv = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if dN|base.I32_trunc_sat_f64_u(iv) != 0 {
		goto a7
	}
	ci = float64(0)
a8:
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = ci
	goto j
aC:
	if Z == 0 {
		goto j
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gB
	dM = Fn2522(m, a+848)
	b = m.M
	if dM == 0 {
		goto j
	}
	goto E
a7:
	ci = float64(1)
	goto a8
F:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bH
	Fn2647(m, a+4368, a+816, 108240, 1348568)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ab
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gI
	Fn1715(m, a+4368, a+800, a+784, a+768)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bJ = 4681827713453916160
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bK
	Fn1543(m, a+2128, a+752, -1907177079)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gK
	Fn2647(m, a+4368, a+736, 82376, 1348640)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bL
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gM
	Fn2647(m, a+2032, a+720, 83280, 1348712)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = H
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gS
	Fn1722(m, a+2096, a+704, a+688, a+672, a+656)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gU
	Fn2647(m, a+4368, a+640, 85056, 1348784)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ad
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ah
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	cl = *(*float64)(unsafe.Add(b, uint32(a)+2160))
	if ad != 1 {
		goto a9
	}
	cm = float64(1)
	if bN != 1 {
		s = cm
		goto d
	}
	if base.F64_ne(ah, cl) != 0 {
		s = cm
		goto d
	}
N:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g0
	Fn2647(m, a+2016, a+592, 85072, 1348856)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cn = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	co = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if bP != 1 {
		goto ba
	}
	D = base.B2i32(bO != 1) | base.F64_ne(cn, co)
r:
	s = base.F64_convert_i32_u(D)
d:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = s
	goto k
aD:
	if aa == 0 {
		goto k
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = gE
	dO = Fn2522(m, a+832)
	b = m.M
	if dO == 0 {
		goto k
	}
	goto F
a9:
	aK = base.I32_wrap_i64(bN)
	aL = base.I32_wrap_i64(ad)
	if aL&-129 != 67 {
		goto bb
	}
	if aK&-129 == 67 {
		goto bc
	}
bb:
	if aL == aK {
		goto bd
	}
	s = float64(1)
	goto d
bc:
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gY
	dW = Fn2629(m, a+624, a+608)
	b = m.M
	if dW != 0 {
		goto N
	}
	s = float64(1)
	goto d
bd:
	if base.I32_trunc_sat_f64_u(ah) == base.I32_trunc_sat_f64_u(cl) {
		goto N
	}
	s = float64(1)
	goto d
ba:
	aM = base.I32_wrap_i64(bO)
	aN = base.I32_wrap_i64(bP)
	if aN&-129 != 67 {
		goto be
	}
	if aM&-129 == 67 {
		g1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
		*(*int64)(unsafe.Add(b, uint32(a)+584)) = g1
		g2 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
		*(*int64)(unsafe.Add(b, uint32(a)+576)) = g2
		g3 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
		*(*int64)(unsafe.Add(b, uint32(a)+560)) = g3
		g4 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
		*(*int64)(unsafe.Add(b, uint32(a)+568)) = g4
		dY = Fn2629(m, a+576, a+560)
		b = m.M
		D = base.B2i32(dY == 0)
		goto r
	}
be:
	if aN != aM {
		D = 1
		goto r
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(cn) != base.I32_trunc_sat_f64_u(co))
	goto r
G:
	if f != 72 {
		goto bf
	}
	iw = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	aO = base.I32_trunc_sat_f64_u(iw)
	U = d + aO
	d0 = *(*int32)(unsafe.Add(b, uint32(U)))
	if d0 == 0 {
		goto s
	}
	d1 = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if d1 == 0 {
		goto s
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(U)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+d2)))
	if p == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(p) {
		goto bg
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = p
t:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bV
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = hg
	if base.I32_wrap_i64(bV) != 0 {
		goto bh
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(aO)
	bW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bW
	hh = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = hh
	Fn1616(m, a+4368, a+464, 0)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = hj
bh:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = hl
O:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bX
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = hm
	if base.I32_wrap_i64(bX) == 0 {
		goto ak
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = hq
	Fn1564(m, a+4368, a+448, 85056, a+432, 1348928, 1)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hw
	Fn1564(m, a+4368, a+416, 85072, a+400, 1349000, 1)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = hy
	if f == 72 {
		goto bi
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = hA
	Fn1723(m, a+4368, a+384)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bY
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = hB
	if bY == 1 {
		aP = a + 2064
		goto bj
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = hD
	Fn1034(m, a+4368, a+368)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aP = a + 4368
bj:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 1
	ix = *(*float64)(unsafe.Add(b, uint32(aP)))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_add(ix, float64(-1))
	if f&-129 != 67 {
		goto bk
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = hH
	Fn1119(m, a+4368, a+320, a+304)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hJ
u:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = b1
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = hZ
	if base.I32_wrap_i64(b1) == 0 {
		goto aj
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h3
	Fn1564(m, a+4368, a+240, 85056, a+224, 1349072, 1)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h7
	Fn1564(m, a+4368, a+208, 85072, a+192, 1349144, 1)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b3
	Fn2647(m, a+2000, a+176, 108240, 1349216)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = id
	Fn1715(m, a+4368, a+160, a+144, a+128)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto c
aE:
	if ae == 0 {
		goto c
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = g7
	dZ = Fn2522(m, a+544)
	b = m.M
	if dZ == 0 {
		goto c
	}
	goto G
s:
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = bU
	goto t
bf:
	if f&-129 != 67 {
		goto bl
	}
	bQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bR
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bR
	Fn1119(m, a+4368, a+496, a+480)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = hb
	goto O
bg:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto t
bl:
	bS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bS
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bT
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bT
	Fn1716(m, a+4368, a+528, a+512)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = hf
	goto O
bk:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hW
	Fn1716(m, a+4368, a+352, a+336)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hY
	goto u
bi:
	bZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bZ
	iy = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	eb = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(iy))))
	cr = base.F64_convert_i32_u(eb)
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = cr
	cs = float64(-1)
	t = base.F64_add(cr, cs)
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = t
	if base.F64_gt(t, cs) == 0 {
		goto P
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto P
	}
	l = base.I32_trunc_sat_f64_u(t)
bm:
	if 2147483646 < uint32(l) {
		goto Q
	}
	if base.F64_ne(t, base.F64_convert_i32_u(l)) != 0 {
		goto Q
	}
	iz = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	aR = base.I32_trunc_sat_f64_u(iz)
	V = d + aR
	ec = *(*int32)(unsafe.Add(b, uint32(V)))
	if uint32(ec) <= uint32(l) {
		goto e
	}
	ed = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if uint32(ed) <= uint32(l) {
		goto e
	}
	ee = *(*int32)(unsafe.Add(b, uint32(V)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+ee+l<<3)))
	if q == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(q) {
		goto bn
	}
	ag = 1
	ai = base.F64_reinterpret_i64(q)
R:
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ag
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = ai
	goto u
P:
	if base.F64_gt(t, float64(0)) != 0 {
		goto bo
	}
	aQ = 0
bp:
	l = aQ
	goto bm
bo:
	aQ = -1
	goto bp
Q:
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = hQ
	Fn1716(m, a+4368, a+288, a+272)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hS
	goto u
e:
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_u(aR)
	b0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b0
	hL = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = hL
	Fn1616(m, a+4368, a+256, l)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	iB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	ag = hM
	ai = iB
	goto R
bn:
	if q&4398046511104 == 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	iA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	af = hK
	ct = iA
br:
	if base.I32_wrap_i64(af) != 0 {
		ag = af
		ai = ct
		goto R
	}
	goto e
bq:
	af = int64(uint64(q)>>43) & 255
	ct = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto br
ah:
	b5 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b5
	*(*int64)(unsafe.Add(b, uint32(l0))) = b5
	goto ai
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bH, b, bI, bJ, d, S, T, B, w, bK, bL, bM, bN, g, bO, U int32
	var bP, V, bQ, e, bR, W, bS, X, Y, bT, bU, bV, x, Z, y, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, aa, ab, o, ac, C, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, ad, cd, ae, ce, cf, cg, j, ch, af, ag, D int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, E, ct, ah, ai, cu int32
	var aj, ak, F, cv, cw, cx, cy, al, am, an, G, cz, cA, cB, cC, cD int32
	var ao, z, cE, ap, cF, cG, cH, cI, aq, p, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, ar, cR, as, cS, cT, cU, at, cV, cW, cX, cY, cZ, c0, c1 int32
	var au, c2, c3, c4, c5, av, q, aw, H, c6, c7, c8, c9, da, db, dc int32
	var dd, ax, de, ay, df, dg, dh, az, di, aA, I, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, aB, aC, J, du, dv, aD, dw, aE, dx, aF int32
	var aG, aH, K, dy, aI, dz, dA, dB, aJ, aK, aL, L, dC, aM, dD, dE int32
	var c, aN, dF, dG, N, A, dH, dI, aO, dJ, aP, u, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, aQ, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, r, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, aR, aS, ep, aT, eq, er, es, k, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, v, eF, eG, eH, eI int64
	var O, eJ, eK, eL, eM, eN, eO, aU, P, eP, eQ, eR, eS, eT, eU, eV int64
	var aV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, aW, aX, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, aY, aZ, fz, fA, a0, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, s, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, a1 int64
	var a2, f6, a3, f7, f8, f9, l, ga, gb, gc, gd, ge, gf, gg, gh, a4 int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, a5, a6, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, a7, gK, gL int64
	var t, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, a8, a9, g4, ba, g5, g6, g7, n, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, bb, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, bc, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, bd, be, hM, hN, bf, bg, hO, hP, hQ, bh, hR int64
	var hS, bi, hT, hU, hV, bj, hW, hX, bk, hY, hZ, h0 int64
	var h1, f, bl, h2, h3, h4, h5, h6, h7, h8, h9, bm, bn, bo, bp, ia float64
	var bq, br, ib, bs, bt, Q, bu, ic, bv, id, bw, bx, ie, ig, i, ih float64
	var ii, ij, by, ik, h, il, im, in, io, ip, bz, R, bA, iq, ir, is float64
	var it, bB, bC, iu, iv, bD, bE, iw, bF, bG float64
	_, _, _ = bW, cE, c1
	bH = m.G0
	b = bH - 4128
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bI-(b+2048)) < 131073 {
		goto w
	}
	Fn936(m, b+2048)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
w:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[1]))))
	B = S * 12
	w = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if uint32(bK) <= uint32(w) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))) = w + T
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	bM = 37
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(w)>>4)))) = uint8(bM)
	g = w
Y:
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bO+g))) = l1
	U = 0
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	V = bP + g + U
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(U)
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bQ+g)+4)) = 1
	e = d + g
	h1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = h1
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto g
	}
	bR = 0
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if W == bR {
		goto g
	}
	if uint32(g) < uint32(W) {
		goto Z
	}
	bS = *(*int32)(unsafe.Add(a, _consts[14]))
	X = int32(uint32(g) >> 5)
	Y = bS + X&134217472 + X&224
	dF = *(*int64)(unsafe.Add(a, uint32(Y)))
	dG = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if dF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(dG^-1) == 0 {
		goto g
	}
Z:
	bT = *(*int32)(unsafe.Add(a, _consts[15]))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(g)>>9)))) = uint8(bU)
g:
	N = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = A
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dI
	bV = 0
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = bV
	f = float64(0)
aa:
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	if aO == 7 {
		goto ab
	}
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	u = dJ
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	y = base.I32_wrap_i64(u)
	bW = base.B2i32(y != 72)
	if y != 72 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	h2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bX = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h2))))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(bX)
ae:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if dM != 1 {
		goto x
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if dN != 1 {
		goto x
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_lt(h3, h4) != 0 {
		goto y
	}
	v = u
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	j = base.I32_wrap_i64(v)
	if j != 72 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	h8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ch = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h8))))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(ch)
ag:
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if aX != 1 {
		goto ah
	}
	if aW != 1 {
		goto c
	}
	if base.F64_ne(bs, bt) != 0 {
		goto c
	}
z:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = fq
	ak = d + aj
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	Q = *(*float64)(unsafe.Add(a, uint32(ak)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.I64_extend_i32_u(F) & 255
	if 1 < uint32((F+-1)&255) {
		goto ai
	}
	bu = float64(0)
	if base.F64_gt(Q, bu)|base.F64_lt(Q, bu) == 1 {
		goto A
	}
e:
	aZ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aZ
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(al)
	am = *(*int32)(unsafe.Add(a, uint32(d+al)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(am)
	an = d + am
	G = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2048)))
	id = *(*float64)(unsafe.Add(a, uint32(an)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto aj
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto B
	}
b:
	m.G0 = b + 4128
	return
a:
	return
X:
	bN = Fn2538(m, T, 37)
	a = m.M
	g = bN
	goto Y
af:
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fi
	Fn1723(m, b+4112, b+1104)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fk
	goto ag
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(af)
	ag = d + af
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	h9 = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(D) & 255
	if 1 < uint32((D+-1)&255) {
		goto ak
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto D
	}
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = O
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eJ
	if 1 < uint64(O+-1) {
		goto al
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto E
	}
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = P
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eP
	if 1 < uint64(P+-1) {
		goto am
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto F
	}
j:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = f
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eY
	Fn536(m, b+4112, co, b+1184, b+1168, b+1152)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = e2
	cq = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	switch cq {
	case 0:
		goto an
	default:
	case 7:
		goto ao
	}
ap:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e8
	Fn1564(m, b+4112, b+1136, 87832, b+1120, 1130048, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fa
	E = b + 1968
aq:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fg
	Z = 1
	f = base.F64_add(f, float64(1))
	goto aa
ab:
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		v = aP
		goto d
	}
	u = aP
	goto ac
ad:
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dL
	Fn1723(m, b+1968, b+1616)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto ae
y:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dT
	Fn2647(m, b+1984, b+1568, 30944, 1124720)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = f
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aQ
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if dU != aQ {
		goto ar
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.F64_gt(h5, f) != 0 {
		goto G
	}
as:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d2
	Fn2647(m, b+1952, b+1520, 87832, 1124792)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d4
	aa = base.B2i32(aO != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = f
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d6
	if y != 72 {
		goto au
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto H
	}
	o = base.I32_trunc_sat_f64_u(f)
av:
	if 2147483646 < uint32(o) {
		goto I
	}
	if base.F64_ne(f, base.F64_convert_i32_u(o)) != 0 {
		goto I
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ac = base.I32_trunc_sat_f64_u(h6)
	C = d + ac
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(b5) <= uint32(o) {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(b6) <= uint32(o) {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+b7+o<<3)))
	if r == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(r) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r
l:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aS
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ep
	if base.I32_wrap_i64(aS) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(ac)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aT
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eq
	Fn1616(m, b+1920, b+1408, o)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ax:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = es
m:
	if Z&1 != 0 {
		goto ay
	}
	cc = 0
	ad = Fn2516(m, cc, 6)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = ad + cd
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ae))) = x + 360
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(ad)
ay:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	et = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = k
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eC
	Fn405(m, b+1936, b+1392, ce, b+1376, b+1360, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if cg != 7 {
		goto C
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(h7) != 0 {
		goto C
	}
	if aa != 0 {
		v = u
		goto d
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eE
	v = u
	goto d
x:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dR
	bZ = Fn2641(m, b+1600, b+1584)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != -1 {
		v = u
		goto d
	}
	goto y
G:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 0
	aa = 0
	goto at
ar:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dY
	b2 = Fn2641(m, b+1552, b+1536)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 1 {
		goto as
	}
	goto G
k:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aR
	goto l
au:
	if y&-129 != 67 {
		goto az
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eg
	Fn1119(m, b+4112, b+1472, b+1456)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ei
	goto m
H:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aA
	}
	ab = 0
aB:
	o = ab
	goto av
aA:
	ab = -1
	goto aB
I:
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ea
	Fn1716(m, b+4112, b+1440, b+1424)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ec
	goto m
aw:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto l
az:
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = em
	Fn1716(m, b+4112, b+1504, b+1488)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eo
	goto m
D:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eI
	goto h
ak:
	if D&255 == 0 {
		goto h
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eG
	ci = Fn2522(m, b+1280)
	a = m.M
	if ci == 0 {
		goto h
	}
	goto D
E:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eN
	Fn2647(m, b+4112, b+1248, 87848, 1129544)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eO
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	ia = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(aU) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ia) == 0))
	goto i
al:
	if O == 0 {
		goto i
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eL
	cj = Fn2522(m, b+1264)
	a = m.M
	if cj == 0 {
		goto i
	}
	goto E
F:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eV
	Fn534(m, b+4112, cm, b+1216, b+1200)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto j
am:
	if P == 0 {
		goto j
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eR
	cl = Fn2522(m, b+1232)
	a = m.M
	if cl == 0 {
		goto j
	}
	goto F
an:
	Fn2536(m, 42, 67584)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(ib) != 0 {
		goto ap
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e4
	E = b + 1936
	goto aq
c:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if cD != 7 {
		goto J
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(ie) != 0 {
		goto J
	}
	ig = *(*float64)(unsafe.Add(a, uint32(l4)))
	ao = base.I32_trunc_sat_f64_u(ig)
	z = d + ao
	cE = base.B2i32(j != 72)
	i = f
	ap = 0
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = i
	if j != 72 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(cF)
aE:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if fI != 1 {
		goto K
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if fJ != 1 {
		goto K
	}
	ih = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ii = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_lt(ih, ii) != 0 {
		goto L
	}
aF:
	bj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bj
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aK)
	aL = d + aK
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2048)))
	iw = *(*float64)(unsafe.Add(a, uint32(aL)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto aG
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto n
	}
	goto b
ah:
	ah = base.I32_wrap_i64(aW)
	ai = base.I32_wrap_i64(aX)
	if ai&-129 != 67 {
		goto aH
	}
	if ah&-129 == 67 {
		goto aI
	}
aH:
	if ai != ah {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bs) == base.I32_trunc_sat_f64_u(bt) {
		goto z
	}
	goto c
aI:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fo
	cu = Fn2629(m, b+1088, b+1072)
	a = m.M
	if cu == 0 {
		goto c
	}
	goto z
A:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if cw != 7 {
		goto o
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if base.I32_trunc_sat_f64_u(ic) == 0 {
		goto e
	}
o:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fw
	Fn534(m, b+4112, aj, b+1040, b+1024)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fy
	Fn2647(m, b+4112, b+1008, 87832, 1113056)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aY
	bv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bv
	if base.I32_wrap_i64(aY) != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto o
	}
	goto e
ai:
	if F&255 == 0 {
		goto e
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fs
	cv = Fn2522(m, b+1056)
	a = m.M
	if cv == 0 {
		goto e
	}
	goto A
B:
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = f
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = *(*int32)(unsafe.Add(a, uint32(d+cA)))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fB
	Fn530(m, b+1888, cB, b+976, b+960)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
aj:
	if G&255 == 0 {
		goto b
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fA
	cz = Fn2522(m, b+992)
	a = m.M
	if cz == 0 {
		goto b
	}
	goto B
J:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gx
	Fn535(m, b+4112, b+944)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gz
	c1 = base.B2i32(j != 72)
	au = 0
	h = f
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = h
	if j != 72 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	il = *(*float64)(unsafe.Add(a, uint32(l4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(il))))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(c2)
aL:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if gE != 1 {
		goto M
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if gF != 1 {
		goto M
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	in = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_lt(im, in) != 0 {
		goto N
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aB)
	aC = d + aB
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	it = *(*float64)(unsafe.Add(a, uint32(aC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto aN
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto O
	}
p:
	bh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bh
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d+aF)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aG)
	aH = d + aG
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2048)))
	iv = *(*float64)(unsafe.Add(a, uint32(aH)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto aO
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto P
	}
	goto b
aD:
	fE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fF
	Fn1723(m, b+4112, b+368)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fH
	goto aE
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = i
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fP
	if j != 72 {
		goto aP
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	p = base.I32_trunc_sat_f64_u(i)
aQ:
	if 2147483646 < uint32(p) {
		goto R
	}
	if base.F64_ne(i, base.F64_convert_i32_u(p)) != 0 {
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cJ) <= uint32(p) {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(cK) <= uint32(p) {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+cL+p<<3)))
	if s == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(s) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = s
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a2
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f6
	if base.I32_wrap_i64(a2) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(ao)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f7
	Fn1616(m, b+1872, b+176, p)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
aS:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f9
s:
	if ap&1 != 0 {
		goto aT
	}
	cQ = 0
	ar = Fn2516(m, cQ, 6)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	as = ar + cR
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(as))) = x + 359
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ar)
aT:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = l
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gh
	Fn404(m, b+2016, b+160, cS, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if cU == 7 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 4607182418800017408
aV:
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = i
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gk
	Fn536(m, b+4112, cV, b+64, b+48, b+32)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gp
	cX = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	switch cX {
	case 0:
		goto aW
	default:
	case 7:
		goto aX
	}
aY:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gv
	Fn1564(m, b+4112, b+16, 87832, b, 1131128, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
aZ:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a5
a0:
	i = base.F64_add(i, float64(1))
	ap = 1
	goto aC
K:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fN
	cH = Fn2641(m, b+352, b+336)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != -1 {
		goto aF
	}
	goto L
q:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = a1
	goto r
aP:
	if j&-129 != 67 {
		goto a1
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fX
	Fn1119(m, b+4112, b+240, b+224)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fZ
	goto s
Q:
	if base.F64_gt(i, float64(0)) != 0 {
		goto a2
	}
	aq = 0
a3:
	p = aq
	goto aQ
a2:
	aq = -1
	goto a3
R:
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fT
	Fn1716(m, b+1888, b+208, b+192)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto s
aR:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto r
a1:
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f3
	Fn1716(m, b+4112, b+272, b+256)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f5
	goto s
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 2
	ij = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	at = base.I32_trunc_sat_f64_u(ij)
	if at != 0 {
		goto a4
	}
	by = float64(0)
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = by
	if at == 0 {
		goto a0
	}
	goto aV
a4:
	by = float64(1)
	goto a5
aW:
	Fn2536(m, 42, 67584)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(ik) != 0 {
		goto aY
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gr
	goto aZ
aK:
	gA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gB
	Fn1723(m, b+4112, b+928)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gD
	goto aL
N:
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = h
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gL
	if j != 72 {
		goto a6
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto S
	}
	q = base.I32_trunc_sat_f64_u(h)
a7:
	if 2147483646 < uint32(q) {
		goto T
	}
	if base.F64_ne(h, base.F64_convert_i32_u(q)) != 0 {
		goto T
	}
	io = *(*float64)(unsafe.Add(a, uint32(l4)))
	aw = base.I32_trunc_sat_f64_u(io)
	H = d + aw
	c6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(c6) <= uint32(q) {
		goto t
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(c7) <= uint32(q) {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+c8+q<<3)))
	if t == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(t) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = t
u:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a9
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g4
	if base.I32_wrap_i64(a9) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(aw)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g5
	Fn1616(m, b+1856, b+688, q)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
a9:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g7
v:
	if au&1 != 0 {
		goto ba
	}
	dd = 0
	ax = Fn2516(m, dd, 6)
	a = m.M
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = ax + de
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ay))) = x + 361
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(ax)
ba:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = n
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hj
	Fn406(m, b+2000, b+672, df, b+656, b+640, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if dh == 7 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 4607182418800017408
bc:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = d + di
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	R = *(*float64)(unsafe.Add(a, uint32(aA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto bd
	}
	bA = float64(0)
	if base.F64_gt(R, bA)|base.F64_lt(R, bA) == 1 {
		goto U
	}
f:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = h
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hB
	Fn536(m, b+4112, dp, b+448, b+432, b+416)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = hF
	dr = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	switch dr {
	case 0:
		goto be
	default:
	case 7:
		goto bf
	}
bg:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hL
	Fn1564(m, b+4112, b+400, 87832, b+384, 1132208, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
bh:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bd
bi:
	au = 1
	h = base.F64_add(h, float64(1))
	goto aJ
M:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gJ
	c4 = Fn2641(m, b+912, b+896)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != -1 {
		goto aM
	}
	goto N
t:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = a8
	goto u
a6:
	if j&-129 != 67 {
		goto bj
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gV
	Fn1119(m, b+4112, b+752, b+736)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gX
	goto v
S:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bk
	}
	av = 0
bl:
	q = av
	goto a7
bk:
	av = -1
	goto bl
T:
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gP
	Fn1716(m, b+4112, b+720, b+704)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gR
	goto v
a8:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto u
bj:
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g1
	Fn1716(m, b+4112, b+784, b+768)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g3
	goto v
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	az = base.I32_trunc_sat_f64_u(ip)
	if az != 0 {
		goto bm
	}
	bz = float64(0)
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bz
	if az == 0 {
		goto bi
	}
	goto bc
bm:
	bz = float64(1)
	goto bn
U:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hn
	Fn2647(m, b+1808, b+528, 87848, 1131992)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bb
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ho
	if base.I32_wrap_i64(bb) != 7 {
		goto bo
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(iq) == 0 {
		goto f
	}
bo:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hq
	Fn2647(m, b+4112, b+512, 68320, 1132064)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if dm != 7 {
		goto V
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(ir) != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = h
bp:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hy
	Fn1734(m, b+4112, b+480, b+464)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto f
bd:
	if I&255 == 0 {
		goto f
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hl
	dj = Fn2522(m, b+544)
	a = m.M
	if dj == 0 {
		goto f
	}
	goto U
V:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hs
	Fn2647(m, b+1776, b+496, 68320, 1132136)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hu
	goto bp
be:
	Fn2536(m, 42, 67584)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	is = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(is) != 0 {
		goto bg
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hH
	goto bh
W:
	Fn2536(m, 42, 68400)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if bf == 0 {
		goto W
	}
	if bf != 7 {
		goto bq
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(iu) == 0 {
		goto W
	}
bq:
	dv = 0
	aD = Fn2516(m, dv, 6)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = aD + dw
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aE))) = x + 363
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(aD)
	bg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hQ
	Fn1733(m, b+4112, b+864, b+848)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto p
aN:
	if J&255 == 0 {
		goto p
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hN
	du = Fn2522(m, b+880)
	a = m.M
	if du == 0 {
		goto p
	}
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = h
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bi
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aI)
	dz = *(*int32)(unsafe.Add(a, uint32(d+aI)))
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bi
	Fn530(m, b+4112, dz, b+816, b+800)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto b
aO:
	if K&255 == 0 {
		goto b
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hS
	dy = Fn2522(m, b+832)
	a = m.M
	if dy == 0 {
		goto b
	}
	goto P
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = i
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bk
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aM)
	dD = *(*int32)(unsafe.Add(a, uint32(d+aM)))
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	Fn530(m, b+4112, dD, b+304, b+288)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto b
aG:
	if L&255 == 0 {
		goto b
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hX
	dC = Fn2522(m, b+320)
	a = m.M
	if dC == 0 {
		goto b
	}
	goto n
	goto n
}
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dm, b, dn, do, ae, B, dp, dq, d, aU, af, dr, ds, dt, aV, aW int32
	var aX, du, ag, aY, e, F, aZ, P, dv, dw, dx, dy, dz, dA, Q, dB int32
	var dC, dD, dE, dF, dG, dH, a0, ah, ai, aj, dI, a1, ak, a2, R, al int32
	var am, dJ, dK, dL, a3, an, dM, dN, dO, dP, dQ, dR, dS, dT, dU, ao int32
	var a4, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, a5, d5, a6, S, d6 int32
	var d7, d8, a7, d9, a8, a9, ba, G, bb, T, ea, eb, ec, ed, ee, ef int32
	var U, eg, eh, ei, ej, ek, el, em, bc, ap, V, aq, en, ar, bd, be int32
	var as, at, bf, bg, bh, j, k, au, eo, ep, eq, bi, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, C, eC, f, bj, bk, eD, av, eE, bl int32
	var bm, bn, q, bo, aw, eF, eG, eH, bp, eI, eJ, eK, eL, eM, eN, eO int32
	var bq, r, eP, eQ, eR, br, eS, eT, eU, eV, bs, bt, eW, W, eX, eY int32
	var eZ, bu, e0, e1, bv, l, H, bw, X, e2, e3, e4, e5, e6, e7, Y int32
	var e8, bx, e9, fa, fb, fc, fd, fe, by, bz, ax, ay, Z, ff, bA, az int32
	var aA, aB, aC, n, o, aD, fg, fh, fi, bB, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, D, fw, g, bC, bD, fx, aE, fy, bE int32
	var bF, bG, s, fz, fA, fB, bH, fC, fD, fE, fF, fG, bI, fH, bJ, bK int32
	var bL, aF, aa, fI, fJ, fK, I, ab, bM, fL, bN, fM, aG, bO, bP, fN int32
	var fO, bQ, fP, fQ, fR int32
	var c, t, fS, fT, bR, u, bS, bT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, aH, bU, f3, bV, f4, f5, f6, f7, v, bW, bX, f8, f9, ga, gb int64
	var gc, gd, bY, ge, gf, gg, gh, gi, gj, bZ, b0, gk, gl, gm, gn, b1 int64
	var gp, gq, gr, gs, gt, gu, b2, gv, gw, gx, gy, gz, gA, gB, gC, gD int64
	var aI, gE, gF, gG, b3, gH, gI, b4, gJ, gK, gL, b5, b6, b7, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, b8, b9, gV, gW, gX, ca, aJ, aK, cb int64
	var cc, gY, gZ, g0, g1, g2, g3, cd, ce, g4, g5, g6, g7, g8, cf, cg int64
	var g9, ha, hb, hc, ch, hd, ci, aL, he, cj, hf, ck, hg, hh, hi, hj int64
	var w, cl, cm, hk, hl, hm, hn, ho, hp, cn, hq, hr, hs, ht, hu, hv int64
	var J, co, hw, hx, hy, hz, hA, hB, x, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, cp, cq, hT, cr, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, ac, cs, id, ie, ct, y, ig, ih, ii, ij, ik, il, im, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, cu, cv, iy, cw, iz, iA, iB int64
	var cx, cy, iC, iD, iE, iF, aM, iG, iH, iI, iJ, iK, iL, iM, iN, iO int64
	var cz, cA, iP, cB, iQ, iR, iS, iT, z, cC, cD, iU, iV, iW, iX, iY int64
	var iZ, cE, i0, i1, aN, i2, i3, cF, cG, i4, i5, i6, i7, aO, i8, i9 int64
	var ja, jb, jc, K, cH, jd, je, jf, jg, jh, A, ji, aP, cI, jj, jk int64
	var aQ, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int64
	var jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, ad, cR, p, cS, cT, cU, jL, h, jM, jN, jO, jP int64
	var jQ, jR, jS, cV, jT, jU, cW, aR, cX, cY, cZ, c0, aS, c1, jV, jW float64
	var c2, c3, jX, jY, jZ, j0, L, j1, c4, j2, c5, c6, c7, c8, j3, j4 float64
	var j5, c9, j6, N, j7, da, db, O, dc, dd, de, df, j8, j9, ka, dg float64
	var dh, E, di, dj, kb, dk, kc, kd, dl, ke, aT, i float64
	_, _, _, _, _, _ = dx, dE, ec, ej, e4, fb
	dm = m.G0
	b = dm - 4240
	m.G0 = b
	if 33030144 <= uint32(b+2192) {
		goto I
	}
	dn = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(dn-(b+2192)) < 131073 {
		goto I
	}
	Fn936(m, b+2192)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
I:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t == c {
		goto g
	}
	if t != 7 {
		goto ag
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(jQ) == 0 {
		goto g
	}
ag:
	ae = base.I32_wrap_i64(t)
	if ae != 33 {
		goto ah
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fT
	B = b + 1984
	dp = 0
	dq = m.G0
	d = dq - 48
	m.G0 = d
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	jR = *(*float64)(unsafe.Add(a, uint32(b+1584)))
	af = aU + base.I32_trunc_sat_f64_u(jR)
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if dr == dp {
		goto ai
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ds != 0 {
		goto aj
	}
ai:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bR
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bR
h:
	bT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bT
	fU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fU
	aV = base.I32_wrap_i64(bT)
	if aV == 33 {
		goto ak
	}
	if aV != 6 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665131079630323712
J:
	m.G0 = d + 48
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fY
	aW = Fn2628(m, b+1568, 7664, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	if aW != 0 {
		goto am
	}
	cV = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cV
	if aW != 0 {
		goto g
	}
ao:
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
	bJ = 72
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[1]))))
	aF = bK * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	fI = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	if uint32(fI) <= uint32(aa) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2]))) = aa + bL
	fJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(fJ+int32(uint32(aa)>>4)))) = uint8(bJ)
	I = aa
aq:
	ab = fH + I
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	cK = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cK
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cK
	bM = b + 1552
	i = *(*float64)(unsafe.Add(a, uint32(bM)))
	cM = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	cN = cM + -1
	if 3 < uint64(cN) {
		goto p
	}
	switch base.I32_wrap_i64(cN) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto ar
	}
	cO = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cO) {
		goto as
	}
	cP = cO
at:
	ad = cP
K:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = fO + I
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	if ad == 0 {
		goto au
	}
	cR = ad
av:
	*(*int64)(unsafe.Add(a, uint32(bQ+fN)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = p
	cS = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = p
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(I)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cU
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jL
	Fn830(m, b+2176, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jN
	Fn1017(m, b+1888, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jP
	Fn2534(m, b+1408)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f0
	Fn2647(m, b+2176, b+1392, 72976, 1154816)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f2
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aH == 0 {
		goto L
	}
	jT = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = base.I32_trunc_sat_f64_u(jT)
	if aH != 7 {
		goto aw
	}
	if ag == 0 {
		goto L
	}
aw:
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bU
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f3
	aY = 0
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	bV = bU & 4294967295
	if bV != 7 {
		Q = aY
		goto q
	}
	jU = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	F = base.I32_trunc_sat_f64_u(jU)
	aZ = e + F
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+6)))
	if P == 0 {
		Q = F
		goto q
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f5
	dv = Fn1191(m, b+1376)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		Q = F
		goto q
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[5]))
	dz = *(*int32)(unsafe.Add(a, _consts[34]))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dy+dz+P*24)+22)))
	if dA == 0 {
		goto ax
	}
	Q = F
q:
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f7
	Fn1038(m, b+1824, b+1360)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	dC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cW))))
	a0 = Q
	ah = aY
	ai = 65536
	aR = cW
	aj = dC
ay:
	dI = *(*int32)(unsafe.Add(a, _consts[35]))
	if aj == 0 {
		ba = ah
		goto az
	}
	a1 = e + l1
	ak = e + base.I32_trunc_sat_f64_u(aR)
	a2 = 0
	R = a2
	al = ah
	am = a2
aA:
	if ai != 65536 {
		goto aB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(dJ) <= uint32(R) {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(dK) <= uint32(R) {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = *(*int64)(unsafe.Add(a, uint32(e+(am+dL))))
	if v == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(v) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = v
s:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f9
aD:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(e+a0)+6)))
	if ai == dO {
		goto i
	}
	if bV != 7 {
		goto aE
	}
	dP = *(*int32)(unsafe.Add(a, _consts[35]))
	if dP == dI {
		goto i
	}
aE:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gd
	Fn1556(m, b+1808, b+1344, b+1328)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bY+-1) {
		goto aF
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto i
	}
f:
	a8 = al + 12
	a9 = R + 1
	if aj != a9 {
		R = a9
		al = a8
		am = am + 8
		goto aA
	}
	ba = a8
az:
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cj
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hf
	ck = cj & 4294967295
	if ck != 7 {
		U = 0
		goto t
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	G = base.I32_trunc_sat_f64_u(j2)
	bb = e + G
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+6)))
	if T == 0 {
		U = G
		goto t
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hh
	ea = Fn1191(m, b+816)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		U = G
		goto t
	}
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[5]))
	ee = *(*int32)(unsafe.Add(a, _consts[34]))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ed+ee+T*24)+22)))
	if ef == 0 {
		goto aG
	}
	U = G
t:
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hj
	Fn1038(m, b+1824, b+800)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	eh = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(c5))))
	bc = ba
	c6 = c5
	ap = eh
	V = 65536
	aq = U
aH:
	en = *(*int32)(unsafe.Add(a, _consts[35]))
	if ap == 0 {
		goto u
	}
	ar = e + ag
	bd = e + l1
	be = e + aq
	as = e + base.I32_trunc_sat_f64_u(c6)
	at = base.I32_wrap_i64(t)
	bf = base.I32_wrap_i64(aH)
	bg = -129
	bh = 67
	j = bc + e + 9
	k = 0
	au = e
aI:
	if V != 65536 {
		goto aJ
	}
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(eo) <= uint32(k) {
		goto v
	}
	ep = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(ep) <= uint32(k) {
		goto v
	}
	eq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	w = *(*int64)(unsafe.Add(a, uint32(au+eq)))
	if w == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(w) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = w
w:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hl
aL:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(be)+6)))
	if V == et {
		goto j
	}
	if ck != 7 {
		goto aM
	}
	eu = *(*int32)(unsafe.Add(a, _consts[35]))
	if eu == en {
		goto j
	}
aM:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hp
	Fn1556(m, b+1664, b+784, b+768)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(cn+-1) {
		goto aN
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto j
	}
b:
	bu = k + 1
	if ap != bu {
		j = j + 12
		k = bu
		au = au + 8
		goto aI
	}
u:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	m.G0 = b + 4240
	return
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	aX = base.B2i32(uint32(ae&-5) < 3) | base.B2i32(ae&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(aX)
	if aX != 0 {
		goto ao
	}
	goto g
aj:
	dt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	u = *(*int64)(unsafe.Add(a, uint32(aU+dt)))
	if u == 0 {
		bS = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bS
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bS
		goto h
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
		goto h
	}
	if u&4398046511104 != 0 {
		Fn2517(m, d+32, u)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto h
al:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665148671816368128
	goto J
ak:
	fV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fW
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	jS = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jS))
	goto J
am:
	cV = float64(0)
	goto an
L:
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cA
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iP
	bv = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = cA & 4294967295
	if cB != 7 {
		Y = bv
		goto x
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	H = base.I32_trunc_sat_f64_u(j8)
	bw = l + H
	X = int32(*(*uint16)(unsafe.Add(a, uint32(bw)+6)))
	if X == 0 {
		Y = H
		goto x
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iR
	e2 = Fn1191(m, b+320)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		Y = H
		goto x
	}
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[5]))
	e6 = *(*int32)(unsafe.Add(a, _consts[34]))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e5+e6+X*24)+22)))
	if e7 == 0 {
		goto aO
	}
	Y = H
x:
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iT
	Fn1038(m, b+1824, b+304)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bx = base.I32_trunc_sat_f64_u(j9)
	e9 = *(*int32)(unsafe.Add(a, uint32(l+bx)))
	by = bv
	bz = bx
	ax = Y
	ay = e9
	Z = 65536
aP:
	ff = *(*int32)(unsafe.Add(a, _consts[35]))
	if ay == 0 {
		goto u
	}
	bA = l + ax
	az = l + bz
	ka = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = base.I32_trunc_sat_f64_u(ka)
	aB = l + aA
	aC = base.I32_wrap_i64(t)
	n = by + l + 9
	o = 0
	aD = l
aQ:
	if Z != 65536 {
		goto aR
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(fg) <= uint32(o) {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(fh) <= uint32(o) {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(az)+4))
	z = *(*int64)(unsafe.Add(a, uint32(aD+fi)))
	if z == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(z) {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = z
z:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iV
aT:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+6)))
	if Z == fl {
		goto k
	}
	if cB != 7 {
		goto aU
	}
	fm = *(*int32)(unsafe.Add(a, _consts[35]))
	if fm == ff {
		goto k
	}
aU:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iZ
	Fn1556(m, b+1616, b+288, b+272)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(cE+-1) {
		goto aV
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto k
	}
c:
	bI = o + 1
	if ay != bI {
		n = n + 12
		o = bI
		aD = aD + 8
		goto aQ
	}
	goto u
ax:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[5]))
	dG = *(*int32)(unsafe.Add(a, _consts[34]))
	dH = *(*int32)(unsafe.Add(a, uint32(dF+dG+P*24)+8))
	a0 = F
	ah = dH + 8
	ai = P
	aR = float64(0)
	aj = dD
	goto ay
aW:
	Fn2536(m, 42, 67584)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn2536(m, 42, 67584)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bX
	goto s
aB:
	an = e + al
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(an+8))))
	if dM&4 == 0 {
		goto f
	}
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(an+9))))
	if bW == 5 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bW
	dN = *(*int32)(unsafe.Add(a, uint32(an+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dN)
	goto aD
aC:
	if v&4398046511104 != 0 {
		a3 = b + 1824
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto s
i:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gj
	Fn2647(m, b+2096, b+1296, 67040, 1469240)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b0
	gk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gl = *(*int64)(unsafe.Add(a, uint32(l4)))
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gk
	Fn1715(m, b+2128, b+1280, b+1264, b+1248)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(b1+-1) {
		goto aY
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	c0 = float64(0)
	ao = base.F64_gt(cZ, c0) | base.F64_lt(cZ, c0) ^ 1
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	aS = base.F64_convert_i32_u(ao)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = aS
	c1 = float64(0)
	if base.F64_gt(aS, c1)|base.F64_lt(aS, c1) != 0 {
		goto aZ
	}
	if t != 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
N:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gD
aZ:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aI
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gE
	if 1 < uint64(aI+-1) {
		goto a1
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) != 1 {
		goto A
	}
	goto f
aF:
	if bY == 0 {
		goto f
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gf
	dR = Fn2522(m, b+1312)
	a = m.M
	if dR == 0 {
		goto f
	}
	goto i
aY:
	if base.B2i32(b1 == 0) != 0 {
		ao = 1
		goto M
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gq
	dU = Fn2522(m, b+1232)
	a = m.M
	ao = base.B2i32(dU == 0)
	goto M
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	jV = *(*float64)(unsafe.Add(a, uint32(l3)))
	a4 = base.B2i32(t != 7) | base.B2i32(base.I32_trunc_sat_f64_u(jV) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(a4)
	if a4 != 1 {
		goto N
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gu
	Fn2647(m, b+1824, b+1216, 67040, 1469312)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	jW = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = jW
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b2
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gw
	Fn1715(m, b+2080, b+1200, b+1184, b+1168)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gB
	goto N
A:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b3
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gI
	b4 = 4681157011360972800
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b3
	Fn1729(m, b+1792, b+1136, b+1120)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if gJ != 1 {
		goto O
	}
	jX = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_ne(jX, float64(0)) != 0 {
		goto O
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gL
	Fn2647(m, b+1824, b+1104, 93440, 1154888)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = jY
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b6
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b5
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gN
	Fn1722(m, b+1824, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gS
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(l1)
	d9 = 2
	*(*uint8)(unsafe.Add(a, uint32(a1)+912)) = uint8(d9)
	*(*int64)(unsafe.Add(a, uint32(a1)+904)) = 4607182418800017408
	goto f
a1:
	if aI == 0 {
		goto A
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gG
	dX = Fn2522(m, b+1152)
	a = m.M
	if dX != 0 {
		goto f
	}
	goto A
O:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gU
	d1 = Fn2628(m, b+1024, 93456, 5)
	a = m.M
	if d1 == 0 {
		goto a3
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 0 {
		goto aW
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b8
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b9
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gV
	Fn1564(m, b+1824, b+1008, 93472, b+992, 1154960, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aL = gX
	c4 = jZ
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aL
	he = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = he
	goto a2
a3:
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if d4 != 1 {
		goto a5
	}
	a5 = base.I32_wrap_i64(ca)
	if a5 == 72 {
		goto a6
	}
	if a5 != 0 {
		goto a7
	}
	Fn2536(m, 42, 67584)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	j1 = *(*float64)(unsafe.Add(a, uint32(a7)))
	aL = ci
	c4 = j1
	goto a4
a5:
	if ca == 0 {
		goto aX
	}
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cf
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cg
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g9
	Fn1159(m, b+1824, b+976, b+960, b+944)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ch
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hd
	ci = ch
	a7 = b + 2032
	goto P
Q:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	ci = g8
	a7 = b + 2048
	goto P
a7:
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cd
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ce
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	Fn1159(m, b+2048, b+864, b+848, b+832)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto Q
a6:
	j0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto R
	}
	S = base.I32_trunc_sat_f64_u(L)
a8:
	if 2147483646 < uint32(S) {
		goto S
	}
	if base.F64_ne(L, base.F64_convert_i32_u(S)) != 0 {
		goto S
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	Fn2613(m, base.I32_trunc_sat_f64_u(j0), S, b+880)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aK
a9:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g3
	goto Q
R:
	if base.F64_gt(L, float64(0)) != 0 {
		goto ba
	}
	a6 = 0
bb:
	S = a6
	goto a8
ba:
	a6 = -1
	goto bb
S:
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cc
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cb
	Fn1159(m, b+2032, b+928, b+912, b+896)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto a9
aG:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[5]))
	el = *(*int32)(unsafe.Add(a, _consts[34]))
	em = *(*int32)(unsafe.Add(a, uint32(ek+el+T*24)+8))
	bc = em + 8
	c6 = aR
	ap = ei
	V = T
	aq = G
	goto aH
v:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cm
	goto w
aJ:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if er&4 == 0 {
		goto b
	}
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cl == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cl
	es = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(es)
	goto aL
aK:
	if w&4398046511104 != 0 {
		bi = b + 1824
		*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto w
j:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ht
	if at == 72 {
		goto bc
	}
	if at != 7 {
		goto bd
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if aq != base.I32_trunc_sat_f64_u(j3) {
		goto d
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(be)+6)))
	if V != ex {
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if ey != base.I32_trunc_sat_f64_u(j4) {
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ez != eA {
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if eB&1 != 0 {
		goto d
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hv
	C = b + 1824
	eC = m.G0
	f = eC - 48
	m.G0 = f
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	j5 = *(*float64)(unsafe.Add(a, uint32(b+688)))
	bk = bj + base.I32_trunc_sat_f64_u(j5)
	eD = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	av = bj + eD
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+6)))
	if eE != 0 {
		goto be
	}
	bl = av + k*20
	c9 = *(*float64)(unsafe.Add(a, uint32(bl)+8))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+17)))
	if J != 58 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = c9
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = J
	co = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(f))) = co
	Fn2626(m, f+32, f)
	a = m.M
	hw = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(C))) = hx
T:
	m.G0 = f + 48
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hA
bg:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h6
	Fn2647(m, b+2000, b+608, 67040, 1469384)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h9
	Fn1715(m, b+1824, b+592, b+576, b+560)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ac
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ac
	if 1 < uint64(ac+-1) {
		goto bh
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto U
	}
B:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aM
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iG
	if 1 < uint64(aM+-1) {
		goto bi
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto V
	}
	goto b
aN:
	if cn == 0 {
		goto b
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hr
	ew = Fn2522(m, b+752)
	a = m.M
	if ew == 0 {
		goto b
	}
	goto j
l:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h0
	goto bg
m:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cq
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hT
	if base.I32_wrap_i64(cq) != 0 {
		goto bj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bo)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cr
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hU
	Fn1616(m, b+1824, b+704, q)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hW
bj:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hY
	goto l
C:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	goto m
d:
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hQ
	Fn1716(m, b+1824, b+672, b+656)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hS
	goto l
bd:
	if at&bg != bh {
		goto d
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if hG != 1 {
		goto d
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hK
	Fn1119(m, b+1824, b+640, b+624)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hM
	goto l
bc:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if hB != 1 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto W
	}
	q = base.I32_trunc_sat_f64_u(N)
bk:
	if 2147483646 < uint32(q) {
		goto X
	}
	if base.F64_ne(N, base.F64_convert_i32_u(q)) != 0 {
		goto X
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bo = base.I32_trunc_sat_f64_u(j7)
	aw = e + bo
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(eF) <= uint32(q) {
		goto C
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(eG) <= uint32(q) {
		goto C
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	x = *(*int64)(unsafe.Add(a, uint32(e+eH+q<<3)))
	if x == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(x) {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = x
	goto m
be:
	bm = k << 3
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(av+k+bm&-64))))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hy
	j6 = *(*float64)(unsafe.Add(a, uint32(av+bm+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(C))) = j6
	goto T
bf:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(C))) = c9
	goto T
W:
	if base.F64_gt(N, float64(0)) != 0 {
		goto bm
	}
	bn = 0
bn:
	q = bn
	goto bk
bm:
	bn = -1
	goto bn
X:
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hF
	Fn1716(m, b+2112, b+736, b+720)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto l
bl:
	if x&4398046511104 != 0 {
		bp = b + 1824
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto m
U:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if bf != 72 {
		goto bo
	}
	if ct != 1 {
		goto D
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	r = base.I32_trunc_sat_f64_u(O)
bp:
	if 2147483646 < uint32(r) {
		goto Z
	}
	if base.F64_ne(O, base.F64_convert_i32_u(r)) != 0 {
		goto Z
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(eP) <= uint32(r) {
		goto E
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(eQ) <= uint32(r) {
		goto E
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	y = *(*int64)(unsafe.Add(a, uint32(e+eR+r<<3)))
	if y == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(y) {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = y
F:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cv
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iy
	if base.I32_wrap_i64(cv) != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(ag)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iz
	Fn1616(m, b+2064, b+432, r)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
br:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iB
G:
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if cy != 1 {
		goto bs
	}
	W = base.B2i32(cx != 1) | base.F64_ne(dc, dd)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(W)
	goto B
bh:
	if ac == 0 {
		goto B
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ie
	eO = Fn2522(m, b+544)
	a = m.M
	if eO == 0 {
		goto B
	}
	goto U
E:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cu
	goto F
D:
	is = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iv
	Fn1716(m, b+1824, b+496, b+480)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ix
	goto G
bo:
	if bf&bg != bh {
		goto D
	}
	if ct != 1 {
		goto D
	}
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ip
	Fn1119(m, b+1824, b+528, b+512)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ir
	goto G
Y:
	if base.F64_gt(O, float64(0)) != 0 {
		goto bt
	}
	bq = 0
bu:
	r = bq
	goto bp
bt:
	bq = -1
	goto bu
Z:
	ig = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ij
	Fn1716(m, b+1824, b+464, b+448)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = il
	goto G
bq:
	if y&4398046511104 != 0 {
		br = b + 1824
		*(*int64)(unsafe.Add(a, uint32(br)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto F
bs:
	bs = base.I32_wrap_i64(cx)
	bt = base.I32_wrap_i64(cy)
	if bt&-129 != 67 {
		goto bv
	}
	if bs&-129 == 67 {
		iC = *(*int64)(unsafe.Add(a, uint32(b)+2088))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = iC
		iD = *(*int64)(unsafe.Add(a, uint32(b)+2080))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = iD
		iE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = iE
		iF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = iF
		eW = Fn2629(m, b+416, b+400)
		a = m.M
		W = base.B2i32(eW == 0)
		goto H
	}
bv:
	if bt != bs {
		W = 1
		goto H
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(dc) != base.I32_trunc_sat_f64_u(dd))
	goto H
V:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iO
	Fn642(m, b+1824, l1, b+368, b+352, b+336)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(l1)
	eZ = 2
	*(*uint8)(unsafe.Add(a, uint32(bd)+912)) = uint8(eZ)
	cz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(bd)+904)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cz
	goto b
bi:
	if aM == 0 {
		goto b
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iI
	eX = Fn2522(m, b+384)
	a = m.M
	if eX == 0 {
		goto b
	}
	goto V
aO:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[5]))
	fd = *(*int32)(unsafe.Add(a, _consts[34]))
	fe = *(*int32)(unsafe.Add(a, uint32(fc+fd+X*24)+8))
	by = fe + 8
	bz = 0
	ax = H
	ay = fa
	Z = X
	goto aP
y:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cD
	goto z
aR:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if fj&4 == 0 {
		goto c
	}
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cC == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cC
	fk = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(fk)
	goto aT
aS:
	if z&4398046511104 != 0 {
		bB = b + 1824
		*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto z
k:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	E = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i3
	Fn2647(m, b+1824, b+240, 67040, 1469456)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i4
	Fn1715(m, b+1824, b+224, b+208, b+192)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aO
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i8
	if 1 < uint64(aO+-1) {
		goto bw
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto aa
	}
	goto c
aV:
	if cE == 0 {
		goto c
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i1
	fo = Fn2522(m, b+256)
	a = m.M
	if fo == 0 {
		goto c
	}
	goto k
aa:
	if aC == 72 {
		goto bx
	}
	if aC != 7 {
		goto by
	}
	if ax != aA {
		goto e
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+6)))
	if Z != fs {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	if ft != base.I32_trunc_sat_f64_u(E) {
		goto e
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.I32_wrap_i64(aN) != fu {
		goto e
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if fv&1 != 0 {
		goto e
	}
	jb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jc
	D = b + 1824
	fw = m.G0
	g = fw - 48
	m.G0 = g
	bC = *(*int32)(unsafe.Add(a, _consts[5]))
	kb = *(*float64)(unsafe.Add(a, uint32(b+112)))
	bD = bC + base.I32_trunc_sat_f64_u(kb)
	fx = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aE = bC + fx
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+6)))
	if fy != 0 {
		goto bz
	}
	bE = aE + o*20
	dk = *(*float64)(unsafe.Add(a, uint32(bE)+8))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(bE)+17)))
	if K != 58 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = dk
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = K
	cH = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cH
	*(*int64)(unsafe.Add(a, uint32(g))) = cH
	Fn2626(m, g+32, g)
	a = m.M
	jd = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(D))) = je
ab:
	m.G0 = g + 48
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jh
bB:
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jK
	Fn642(m, b+1824, l1, b+32, b+16, b)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto c
bw:
	if aO == 0 {
		goto c
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ja
	fr = Fn2522(m, b+176)
	a = m.M
	if fr == 0 {
		goto c
	}
	goto aa
n:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jE
	goto bB
e:
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jA
	Fn1716(m, b+1824, b+96, b+80)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jC
	goto n
by:
	if aC&-129 != 67 {
		goto e
	}
	if aN != 1 {
		goto e
	}
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ju
	Fn1119(m, b+1824, b+64, b+48)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jw
	goto n
bx:
	if aN != 1 {
		goto e
	}
	if base.F64_gt(E, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	s = base.I32_trunc_sat_f64_u(E)
bC:
	if 2147483646 < uint32(s) {
		goto ad
	}
	if base.F64_ne(E, base.F64_convert_i32_u(s)) != 0 {
		goto ad
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(fz) <= uint32(s) {
		goto o
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(fA) <= uint32(s) {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	A = *(*int64)(unsafe.Add(a, uint32(l+fB+s<<3)))
	if A == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(A) {
		goto bD
	}
	aQ = 1
	aT = base.F64_reinterpret_i64(A)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = aT
	goto n
bz:
	bF = o << 3
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(aE+o+bF&-64))))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = jf
	kc = *(*float64)(unsafe.Add(a, uint32(aE+bF+o&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(D))) = kc
	goto ab
bA:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(D))) = dk
	goto ab
ac:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bE
	}
	bG = 0
bF:
	s = bG
	goto bC
bE:
	bG = -1
	goto bF
ad:
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jo
	Fn1716(m, b+1824, b+160, b+144)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jq
	goto n
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(aA)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jj
	Fn1616(m, b+1824, b+128, s)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	ke = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aQ = jk
	aT = ke
	goto ae
bD:
	if A&4398046511104 == 0 {
		goto bG
	}
	bH = b + 1824
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	kd = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aP = ji
	dl = kd
bH:
	if base.I32_wrap_i64(aP) != 0 {
		aQ = aP
		aT = dl
		goto ae
	}
	goto o
bG:
	aP = int64(uint64(A)>>43) & 255
	dl = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto bH
ap:
	fK = Fn2538(m, bL, bJ)
	a = m.M
	I = fK
	goto aq
p:
	ad = cM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto K
ar:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto p
	}
bI:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto af
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto af
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bJ:
	ad = base.I64_extend_i32_u(bP) | -2212217395085312
	goto K
as:
	cP = 9221120237041090560
	goto at
af:
	fL = 0
	bN = Fn2516(m, fL, 4)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = bN + fM
	cQ = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(i, float64(0))
	if uint64(cQ) < 4294967296 {
		goto bK
	}
	bO = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bO
	bP = bN
	goto bJ
bK:
	bO = 1
	goto bL
au:
	cR = -2243003720663040
	goto av
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var gm, b, gn, gp, g, c, ar, gq, gr, as, gs, at, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, bo, gG, bp, bq, gH, gI, gJ int32
	var gK, br, bs, bt, au, P, gL, gM, gN, K, Q, bu, gO, bv, gP, av int32
	var bw, bx, gQ, gR, by, gS, gT, gU, gV, gW, gX, gY, bz, gZ, bA, bB int32
	var aw, R, g0, g1, g2, g3, S, g4, g5, T, bC, bD, bE, f, g6, g7 int32
	var g8, bF, g9, ha, C, hb, L, ax, bG, ay, hc, hd, he, az, aA, aB int32
	var hf, hg, bH, bI, hh, hi, hj, hk, hl, hm, hn, ho, hp, bJ, bK, bL int32
	var aC, U, hq, hr, hs, H, V, bM, ht, bN, hu, aD, bO, bP, hv, hw int32
	var bQ, bR, hx, bS, hy, aE, bT, bU, hz, bV, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, bW, bX, bY, aF, W, hL, hM, hN, I, J, bZ int32
	var hO, b0, hP, aG, b1, b2, hQ, hR, b3, b4, hS, b5, hT, aH, b6, b7 int32
	var hU, b8, hV, hW, hX, b9, ca, aI, X, hY, hZ, h0, h1, Y, h2, h3 int32
	var Z, cb, cc, cd, h, ce, h4, cf, h5, h6, D, h7, N, aJ, cg, aK int32
	var h8, h9, ia, aL, aM, aN, ib, ic, ch, ci, id, ie, ig, ih, ii, cj int32
	var ij, ck, ik, aO, cl, cm, il, cn, im, aP, co, cp, in, cq, io, aQ int32
	var cr, cs, ip, ct, iq, aR, cu, cv, ir, is, cw, it, cx, iu, aS, cy int32
	var cz, iv, cA, iw, aT, cB, cC, ix, cD, iy, aU, cE, cF, iz, cG, iA int32
	var aV, cH, cI, iB, iC, cJ, cK, cL, aW, aa, iD, iE, iF, E, ab, cM int32
	var iG, cN, iH, aX, cO, cP, iI, iJ, cQ, cR, iK, cS, iL, aY, cT, cU int32
	var iM, cV, cW, iN, cX, iO, aZ, cY, cZ, iP, c0, c1, iQ, c2, iR, a0 int32
	var c3, c4, iS, c5, iT, iU, iV, iW, c6, c7, a1, ac, iX, iY, iZ, i0 int32
	var G, c8, i1, ad, c9, i2, da, i3, a2, db, dc, i4, i5, dd, de, i6 int32
	var df, i7, a3, dg, dh, i8, di, dj, i9, a4, a5, a6 int32
	var d, ja, jb, dk, jc, dl, jd, dm, je, jf, jg, jh, ji, dn, jj, a7 int64
	var jk, jl, do, jm, jn, jo, jp, jq, a8, a9, jr, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA, dp, jB, jC, jD, jE, dq, dr, ds, jF, jG, jH, jI int64
	var dt, du, jJ, jK, dv, dw, dx, dy, dz, ae, dA, F, dB, jL, jM, jN int64
	var dC, jO, dD, jP, jQ, dE, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int64
	var j1, j2, j3, j4, ba, j5, dF, dG, j6, dH, j7, j8, j9, dI, dJ, ka int64
	var kb, dK, kc, kd, dL, ke, kf, dM, dN, dO, dP, dQ, dR, dS, kg, kh int64
	var ki, kj, kk, kl, km, dT, dU, dV, dW, dX, dY, kn, ko, kp, kq, kr int64
	var ks, kt, ku, kv, kw, kx, dZ, d0, d1, d2, d3, af, d4, ky, kz, d5 int64
	var d6, d7, d8, d9, ag, ea, eb, ec, ed, kA, kB, kC, kD, kE, kF, kG int64
	var ee, ef, kH, kI, eg, eh, ei, kJ, kK, ej, kL, kM, ek, el, em, en int64
	var kN, kO, kP, ah, eo, ep, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ int64
	var eq, er, k0, k1, k2, ai, es, et, k3, k4, k5, k6, k7, k8, k9, la int64
	var lb, lc, ld, le, lf, eu, lg, lh, ev, ew, ex, ey, ez, aj, eA, li int64
	var lj, eB, eC, eD, eE, eF, ak, eG, eH, eI, eJ, lk, ll, lm, ln, lo int64
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, eK, lA, eL, eM, lB int64
	var eN, lC, lD, lE, lF, lG, lH, lI, lJ, lK, eO, lL, lM, eP, lN, lO int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, bb, eY, eZ, e0, e1, e2, bc, e3 int64
	var e4, e5, e6, e7, bd, e8, e9, fa, fb, fc, be, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ, l6, fd, fe, ff, fg, bf, fh, fi, fj, fk int64
	var fl, bg, fm, fn, fo, fp, fq, bh, fr, fs, ft, fu, fv, bi, l7, l8 int64
	var l9, ma, mb, mc, md, me, mf, mg, mh, fw, fx, fy, fz, fA, al, fB int64
	var mi, mj, fC, fD, fE, fF, fG, am, fH, mk, ml, fI, fJ, fK, fL, fM int64
	var an, fN, mm, mn, fO, fP, fQ, fR, fS, ao, fT, fU, fV, fW, mo, mp int64
	var mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF int64
	var mG, fX, fY, fZ, f0, f1, ap, f2, mH, mI, f3, f4, f5, f6, f7, aq int64
	var f8, mJ, mK, mL, mM, mN, mO, mP, mQ int64
	var e, bj, f9, mR, mS, mT, bk, bl, bm, ga, mU, bn, mV, gb, mW, gc float64
	var gd, mX, i, O, ge, gf, mY, mZ, m0, gg, gh, m1, m2, m3, m4, j float64
	var k, m5, gi, gj, m6, m7, m8, l, n, m9, na, nb, nc, gk, gl, o float64
	var p, q, r, s, t, u, v, nd, w, x, y, z, A, B, ne float64
	gm = m.G0
	b = gm - 4496
	m.G0 = b
	if 33030144 <= uint32(b+2432) {
		goto x
	}
	gn = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(gn-(b+2432)) < 131073 {
		goto x
	}
	Fn936(m, b+2432)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
x:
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
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	c = g + l1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	bj = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.I64_extend_i32_u(ar) & 255
	if 1 < uint32((ar+-1)&255) {
		goto ax
	}
	f9 = float64(0)
	if base.F64_gt(bj, f9)|base.F64_lt(bj, f9) == 1 {
		goto y
	}
b:
	Fn682(m, b+2400, l1)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jS
	gV = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if gV == 0 {
		goto ay
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jW
	Fn1564(m, b+2384, b+1312, 88808, b+1296, 1266272, 1)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if gX == 0 {
		goto az
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j0
	Fn1564(m, b+2368, b+1280, 87960, b+1264, 1266344, 1)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3088)))
	gf = *(*float64)(unsafe.Add(a, uint32(c)+3080))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = gf
	j1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(bz) & 255
	gZ = 5
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[1]))))
	aw = bA * 12
	R = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	if uint32(g0) <= uint32(R) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2]))) = R + bB
	g1 = *(*int32)(unsafe.Add(a, _consts[4]))
	g2 = 7
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(R)>>4)))) = uint8(g2)
	S = R
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(S)
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[5]))
	T = g5 + S
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(gZ)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(g4)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 65536
	bC = S + 16
	bD = 2147483647
	if uint32(bC) < uint32(bD) {
		goto aC
	}
	bE = bD
aD:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bE
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = j4
	mY = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	f = g + base.I32_trunc_sat_f64_u(mY)
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ba
	g6 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(g6)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ba
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = gf
	g7 = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(g7)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bz)
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = mZ
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(j5)
	g8 = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(g8)
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	if bF != 0 {
		goto aE
	}
	g9 = 0
	ha = m.G0
	C = ha - 32
	m.G0 = C
	hb = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[48])))
	ax = Fn2607(m, L, L)
	a = m.M
	bG = L << 3
	if bG == g9 {
		goto aF
	}
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	hc = *(*int32)(unsafe.Add(a, uint32(ay+ax)+4))
	base.MemoryCopy(m, ay+hc, ay+100232, bG)
aF:
	if L < 1 {
		goto aG
	}
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[5]))
	az = 100232
	aA = hd
	aB = he
aH:
	dF = *(*int64)(unsafe.Add(a, uint32(aB+az)))
	if dF&-8796093022208 != -1618481116086272 {
		bH = aB
		goto aI
	}
	hf = Fn2616(m, base.I32_wrap_i64(dF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = base.F64_convert_i32_u(hf)
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = dG
	j6 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = j6
	Fn2613(m, ax, aA, C)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = hg
aI:
	bI = aA + 1
	if L != bI {
		az = az + 8
		aA = bI
		aB = bH
		goto aH
	}
aG:
	m.G0 = C + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(ax)
	dH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dH
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j9
	Fn1489(m, b+4480, b+1248, 1064312, b+1232)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
aJ:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dJ
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dI
	Fn1564(m, b+2416, b+1216, 88840, b+1200, 1266416, 1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3104)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dK
	m0 = *(*float64)(unsafe.Add(a, uint32(c)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = m0
	if dK != 6 {
		goto aK
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kd
	Fn1540(m, b+2064, b+1088)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(dL+-1) {
		goto aL
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	gh = float64(0)
	if base.F64_gt(gg, gh)|base.F64_lt(gg, gh) == 1 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = e
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kv
	m4 = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = m4
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bK = 72
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[1]))))
	aC = bJ * 12
	U = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	hq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	if uint32(hq) <= uint32(U) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2]))) = U + bL
	hr = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(hr+int32(uint32(U)>>4)))) = uint8(bK)
	H = U
aN:
	V = g + H
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kx
	bM = b + 960
	j = *(*float64)(unsafe.Add(a, uint32(bM)))
	dZ = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	d0 = dZ + -1
	if 3 < uint64(d0) {
		goto d
	}
	switch base.I32_wrap_i64(d0) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aO
	}
	d1 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(d1) {
		goto aP
	}
	d2 = d1
aQ:
	af = d2
B:
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = hw + H
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	if af == 0 {
		goto aR
	}
	d4 = af
aS:
	*(*int64)(unsafe.Add(a, uint32(bQ+hv)+16)) = d4
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kz
	bR = b + 944
	k = *(*float64)(unsafe.Add(a, uint32(bR)))
	d5 = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	d6 = d5 + -1
	if 3 < uint64(d6) {
		goto e
	}
	switch base.I32_wrap_i64(d6) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aT
	}
	d7 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(d7) {
		goto aU
	}
	d8 = d7
aV:
	ag = d8
C:
	hz = *(*int32)(unsafe.Add(a, _consts[5]))
	bV = hz + H
	*(*int32)(unsafe.Add(a, uint32(bV))) = 2
	if ag == 0 {
		goto aW
	}
	ea = ag
aX:
	*(*int64)(unsafe.Add(a, uint32(bV+8)+16)) = ea
	*(*int32)(unsafe.Add(a, uint32(V))) = 2
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eb
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(H)
	ec = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ec
	ed = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ed
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eb
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kC
	Fn1171(m, b+4480, b+928, b+912, b+896)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kE
aY:
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kG
aZ:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ef
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ee
	Fn1564(m, b+4480, b+880, 89176, b+864, 1064384, 1)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eg
	eh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eh
	Fn688(m, b+2336, l1, b+848)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ei
	m5 = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = m5
	if ei != 6 {
		goto a0
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kK
	Fn1540(m, b+1968, b+704)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(ej+-1) {
		goto a1
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	gj = float64(0)
	if base.F64_gt(gi, gj)|base.F64_lt(gi, gj) == 1 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = e
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ld
	m8 = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = m8
	le = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lf
	Fn2647(m, b+2256, b+544, 88840, 1266704)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	bX = 72
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[1]))))
	aF = bW * 12
	W = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	hL = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	if uint32(hL) <= uint32(W) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2]))) = W + bY
	hM = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(W)>>4)))) = uint8(bX)
	I = W
a3:
	J = g + I
	eu = 3
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lh
	bZ = b + 528
	l = *(*float64)(unsafe.Add(a, uint32(bZ)))
	ev = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	ew = ev + -1
	if uint64(eu) < uint64(ew) {
		goto f
	}
	switch base.I32_wrap_i64(ew) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto a4
	}
	ex = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ex) {
		goto a5
	}
	ey = ex
a6:
	aj = ey
F:
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[5]))
	b3 = hR + I
	*(*int32)(unsafe.Add(a, uint32(b3))) = 1
	if aj == 0 {
		goto a7
	}
	eA = aj
a8:
	*(*int64)(unsafe.Add(a, uint32(b3+hQ)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = -2234207627640832
	li = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lj
	b4 = b + 512
	n = *(*float64)(unsafe.Add(a, uint32(b4)))
	eB = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	eC = eB + -1
	if 3 < uint64(eC) {
		goto g
	}
	switch base.I32_wrap_i64(eC) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto a9
	}
	eD = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(eD) {
		goto ba
	}
	eE = eD
bb:
	ak = eE
G:
	hU = *(*int32)(unsafe.Add(a, _consts[5]))
	b8 = hU + I
	*(*int32)(unsafe.Add(a, uint32(b8))) = 3
	if ak == 0 {
		goto bc
	}
	eG = ak
bd:
	*(*int64)(unsafe.Add(a, uint32(b8+16)+16)) = eG
	*(*int32)(unsafe.Add(a, uint32(J))) = 3
	eH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eH
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(I)
	eI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eI
	eJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eJ
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eH
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lm
	Fn1171(m, b+4480, b+496, b+480, b+464)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lo
be:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lq
bf:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ls
	Fn682(m, b+2336, l1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lw
	hX = 4
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[1]))))
	aI = b9 * 12
	X = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	hY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	if uint32(hY) <= uint32(X) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2]))) = X + ca
	hZ = *(*int32)(unsafe.Add(a, _consts[4]))
	h0 = 7
	*(*uint8)(unsafe.Add(a, uint32(hZ+int32(uint32(X)>>4)))) = uint8(h0)
	Y = X
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(Y)
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = h3 + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(hX)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(h2)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	cb = Y + 16
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto bi
	}
	cd = cc
bj:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cd
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ly
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = g + base.I32_trunc_sat_f64_u(m9)
	na = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = na
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = eK
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(lz)
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ce)
	nb = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = nb
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(lA)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = eK
	h4 = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(h4)
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	if cf != 0 {
		goto bk
	}
	h5 = 0
	h6 = m.G0
	D = h6 - 32
	m.G0 = D
	h7 = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[51])))
	aJ = Fn2607(m, N, N)
	a = m.M
	cg = N << 3
	if cg == h5 {
		goto bl
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	h8 = *(*int32)(unsafe.Add(a, uint32(aK+aJ)+4))
	base.MemoryCopy(m, aK+h8, aK+100360, cg)
bl:
	if N < 1 {
		goto bm
	}
	h9 = 0
	ia = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = 100360
	aM = h9
	aN = ia
bn:
	eL = *(*int64)(unsafe.Add(a, uint32(aN+aL)))
	if eL&-8796093022208 != -1618481116086272 {
		ch = aN
		goto bo
	}
	ib = Fn2616(m, base.I32_wrap_i64(eL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(D)+16)) = base.F64_convert_i32_u(ib)
	eM = 72
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = eM
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = eM
	lB = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = lB
	Fn2613(m, aJ, aM, D)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = ic
bo:
	ci = aM + 1
	if N != ci {
		aL = aL + 8
		aM = ci
		aN = ch
		goto bn
	}
bm:
	m.G0 = D + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(aJ)
	eN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eN
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lE
	Fn1489(m, b+4480, b+448, 1064528, b+432)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
bp:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lG
	ie = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if ie == 0 {
		goto bq
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lK
	Fn1564(m, b+4480, b+416, 88840, b+400, 1266776, 1)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eO
	nc = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = nc
	if eO != 6 {
		goto br
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lM
	Fn1540(m, b+1840, b+320)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(eP+-1) {
		goto bs
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	gl = float64(0)
	if base.F64_gt(gk, gl)|base.F64_lt(gk, gl) == 1 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = e
	mf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = mf
	nd = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = nd
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	cK = 72
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[1]))))
	aW = cJ * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	iD = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	if uint32(iD) <= uint32(aa) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2]))) = aa + cL
	iE = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(iE+int32(uint32(aa)>>4)))) = uint8(cK)
	E = aa
bu:
	ab = g + E
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mh
	cM = b + 224
	w = *(*float64)(unsafe.Add(a, uint32(cM)))
	fw = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	fx = fw + -1
	if 3 < uint64(fx) {
		goto h
	}
	switch base.I32_wrap_i64(fx) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bv
	}
	fy = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(fy) {
		goto bw
	}
	fz = fy
bx:
	al = fz
J:
	iI = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cQ = iJ + E
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 1
	if al == 0 {
		goto by
	}
	fB = al
bz:
	*(*int64)(unsafe.Add(a, uint32(cQ+iI)+16)) = fB
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mj
	cR = b + 208
	x = *(*float64)(unsafe.Add(a, uint32(cR)))
	fC = *(*int64)(unsafe.Add(a, uint32(cR)+8))
	fD = fC + -1
	if 3 < uint64(fD) {
		goto i
	}
	switch base.I32_wrap_i64(fD) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bA
	}
	fE = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(fE) {
		goto bB
	}
	fF = fE
bC:
	am = fF
K:
	iM = *(*int32)(unsafe.Add(a, _consts[5]))
	cV = iM + E
	*(*int32)(unsafe.Add(a, uint32(cV))) = 2
	if am == 0 {
		goto bD
	}
	fH = am
bE:
	*(*int64)(unsafe.Add(a, uint32(cV+8)+16)) = fH
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ml
	cW = b + 192
	y = *(*float64)(unsafe.Add(a, uint32(cW)))
	fI = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	fJ = fI + -1
	if 3 < uint64(fJ) {
		goto j
	}
	switch base.I32_wrap_i64(fJ) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bF
	}
	fK = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(fK) {
		goto bG
	}
	fL = fK
bH:
	an = fL
L:
	iP = *(*int32)(unsafe.Add(a, _consts[5]))
	c0 = iP + E
	*(*int32)(unsafe.Add(a, uint32(c0))) = 3
	if an == 0 {
		goto bI
	}
	fN = an
bJ:
	*(*int64)(unsafe.Add(a, uint32(c0+16)+16)) = fN
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mn
	c1 = b + 176
	z = *(*float64)(unsafe.Add(a, uint32(c1)))
	fO = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	fP = fO + -1
	if 3 < uint64(fP) {
		goto k
	}
	switch base.I32_wrap_i64(fP) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bK
	}
	fQ = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(fQ) {
		goto bL
	}
	fR = fQ
bM:
	ao = fR
M:
	iS = *(*int32)(unsafe.Add(a, _consts[5]))
	c5 = iS + E
	*(*int32)(unsafe.Add(a, uint32(c5))) = 4
	if ao == 0 {
		goto bN
	}
	fT = ao
bO:
	*(*int64)(unsafe.Add(a, uint32(c5+24)+16)) = fT
	*(*int32)(unsafe.Add(a, uint32(ab))) = 4
	fU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fU
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(E)
	fV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fV
	fW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fW
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fU
	mq = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mq
	Fn1171(m, b+4480, b+160, b+144, b+128)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ms
bP:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mu
bQ:
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = my
	Fn1564(m, b+4480, b+112, 89176, b+96, 1065032, 1)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mC
	Fn1564(m, b+4480, b+80, 87960, b+64, 1269584, 1)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = mE
	iW = 3
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[1]))))
	a1 = c6 * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2])))
	iX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3])))
	if uint32(iX) <= uint32(ac) {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2]))) = ac + c7
	iY = *(*int32)(unsafe.Add(a, _consts[4]))
	iZ = 72
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(ac)>>4)))) = uint8(iZ)
	G = ac
bS:
	c8 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = i1 + G
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	mF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mG
	c9 = b + 48
	A = *(*float64)(unsafe.Add(a, uint32(c9)))
	fX = *(*int64)(unsafe.Add(a, uint32(c9)+8))
	fY = fX + -1
	if 3 < uint64(fY) {
		goto l
	}
	switch base.I32_wrap_i64(fY) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bT
	}
	fZ = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(fZ) {
		goto bU
	}
	f0 = fZ
bV:
	ap = f0
N:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[5]))
	dd = i5 + G
	*(*int32)(unsafe.Add(a, uint32(dd))) = 1
	if ap == 0 {
		goto bW
	}
	f2 = ap
bX:
	*(*int64)(unsafe.Add(a, uint32(dd+i4)+16)) = f2
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mI
	de = b + 32
	B = *(*float64)(unsafe.Add(a, uint32(de)))
	f3 = *(*int64)(unsafe.Add(a, uint32(de)+8))
	f4 = f3 + -1
	if 3 < uint64(f4) {
		goto m
	}
	switch base.I32_wrap_i64(f4) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bY
	}
	f5 = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(f5) {
		goto bZ
	}
	f6 = f5
b0:
	aq = f6
O:
	i8 = *(*int32)(unsafe.Add(a, _consts[5]))
	di = i8 + G
	*(*int32)(unsafe.Add(a, uint32(di))) = 2
	if aq == 0 {
		goto b1
	}
	f8 = aq
b2:
	*(*int64)(unsafe.Add(a, uint32(di+8)+16)) = f8
	dj = g + G
	*(*int64)(unsafe.Add(a, uint32(dj)+32)) = -2234207627640832
	*(*int32)(unsafe.Add(a, uint32(dj))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(G)
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 72
	i9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i9 == 0 {
		goto b3
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mM
	a4 = b + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 < 6 {
		goto P
	}
	if a5&2147483519 == 67 {
		goto P
	}
	ne = *(*float64)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(a5 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ne) != 0) != 0 {
		a6 = a4
		goto b4
	}
P:
	a6 = b
b4:
	mN = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mO
b5:
	m.G0 = b + 4496
	return
a:
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	mR = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dk
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jc
	Fn2647(m, b+2352, b+1664, 100184, 1265552)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dl
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jd
	if base.I32_wrap_i64(dl) != 7 {
		goto b6
	}
	mS = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(mS) == 0 {
		goto b
	}
b6:
	dm = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dm
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	je = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dm
	mT = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = je
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = mT
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	bk = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.I64_extend_i32_u(as) & 255
	if 1 < uint32((as+-1)&255) {
		goto b7
	}
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto Q
	}
	O = bl
R:
	dC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = O
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jO
	ge = float64(0)
	if base.F64_gt(O, ge)|base.F64_lt(O, ge) != 1 {
		goto b
	}
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dD
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jQ
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dD
	Fn1716(m, l5, b+1344, b+1328)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto b
ax:
	if ar&255 == 0 {
		goto b
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jb
	gq = Fn2522(m, b+1680)
	a = m.M
	if gq == 0 {
		goto b
	}
	goto y
n:
	O = float64(0)
	goto R
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	bm = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.I64_extend_i32_u(at) & 255
	if 1 < uint32((at+-1)&255) {
		goto b8
	}
	ga = float64(0)
	if base.F64_gt(bm, ga)|base.F64_lt(bm, ga) == 1 {
		goto S
	}
c:
	br = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bs = 72
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[1]))))
	au = br * 12
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	gL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	if uint32(gL) <= uint32(P) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2]))) = P + bt
	gM = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(gM+int32(uint32(P)>>4)))) = uint8(bs)
	K = P
ca:
	Q = g + K
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jK
	bu = b + 1424
	i = *(*float64)(unsafe.Add(a, uint32(bu)))
	dv = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	dw = dv + -1
	if 3 < uint64(dw) {
		goto o
	}
	switch base.I32_wrap_i64(dw) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cb
	}
	dx = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(dx) {
		goto cc
	}
	dy = dx
cd:
	ae = dy
T:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[5]))
	by = gR + K
	*(*int32)(unsafe.Add(a, uint32(by))) = 1
	if ae == 0 {
		goto ce
	}
	dA = ae
cf:
	*(*int64)(unsafe.Add(a, uint32(by+gQ)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(K)
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = F
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dB
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jN
	Fn734(m, b+4480, l1, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto n
b7:
	if as&255 == 0 {
		goto n
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jg
	gs = Fn2522(m, b+1648)
	a = m.M
	if gs == 0 {
		goto n
	}
	goto Q
S:
	dn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dn
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	jj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dn
	mU = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jj
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = mU
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a7
	bn = *(*float64)(unsafe.Add(a, uint32(c)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = bn
U:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jl
	Fn2647(m, b+4480, b+1616, 72696, 1265624)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = do
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jm
	if do != 1 {
		goto cg
	}
	mV = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.F64_eq(mV, float64(8)) != 0 {
		goto ch
	}
cg:
	if 1 < uint64(a7+-1) {
		goto ci
	}
	gb = float64(0)
	if base.F64_gt(bn, gb)|base.F64_lt(bn, gb) != 1 {
		goto p
	}
cj:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jy
	Fn2647(m, b+2288, b+1536, 97032, 1265912)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jA
	Fn690(m, b+2320, b+1520)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if gB != 7 {
		goto U
	}
	mW = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(mW) != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
V:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(dp+-1) {
		goto ck
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	gd = float64(0)
	if base.F64_gt(gc, gd)|base.F64_lt(gc, gd) != 1 {
		goto c
	}
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jE
	Fn2647(m, b+4480, b+1488, 97032, 1266056)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dq
	Fn690(m, b+2272, b+1472)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	mX = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = mX
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(ds)
	if uint32(base.I32_wrap_i64(ds)) < 3 {
		goto q
	}
	gF = 0
	bo = *(*int32)(unsafe.Add(a, _consts[13]))
	if bo == gF {
		goto q
	}
	if uint32(l1) < uint32(bo) {
		goto cm
	}
	gG = *(*int32)(unsafe.Add(a, _consts[14]))
	bp = int32(uint32(l1) >> 5)
	bq = gG + bp&134217472 + bp&224
	jF = *(*int64)(unsafe.Add(a, uint32(bq)))
	jG = *(*int64)(unsafe.Add(a, uint32(bq)+16))
	if jF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(jG^-1) == 0 {
		goto q
	}
cm:
	gH = *(*int32)(unsafe.Add(a, _consts[15]))
	gI = 1
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(l1)>>9)))) = uint8(gI)
q:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jI
	Fn2647(m, b+4480, b+1456, 73920, 1266128)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dt
	gK = Fn2628(m, b+1440, 100200, 2)
	a = m.M
	O = base.F64_convert_i32_s(gK)
	goto R
b8:
	if at&255 == 0 {
		goto c
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ji
	gt = Fn2522(m, b+1632)
	a = m.M
	if gt == 0 {
		goto c
	}
	goto S
ch:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jq
	Fn2647(m, b+4480, b+1600, 73920, 1265984)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a8
	gx = Fn2628(m, b+1584, 100200, 2)
	a = m.M
	if gx != 0 {
		goto cn
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = js
	gy = Fn2628(m, b+1568, 100208, 1)
	a = m.M
	if gy == 0 {
		goto co
	}
cn:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ju
cp:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jw
	goto V
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	goto V
ci:
	if a7 == 0 {
		goto p
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jo
	gv = Fn2522(m, b+1552)
	a = m.M
	if gv != 0 {
		goto cj
	}
	goto p
co:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	goto cp
ck:
	if dp == 0 {
		goto c
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jC
	gC = Fn2522(m, b+1504)
	a = m.M
	if gC == 0 {
		goto c
	}
	goto cl
b9:
	gN = Fn2538(m, bt, bs)
	a = m.M
	K = gN
	goto ca
o:
	ae = dv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto T
cb:
	if base.F64_ge(i, float64(0)) == 0 {
		goto cq
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto o
	}
cq:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	bx = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
cr:
	ae = base.I64_extend_i32_u(bx) | -2212217395085312
	goto T
cc:
	dy = 9221120237041090560
	goto cd
W:
	gO = 0
	bv = Fn2516(m, gO, 4)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, _consts[5]))
	av = bv + gP
	dz = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(i, float64(0))
	if uint64(dz) < 4294967296 {
		goto cs
	}
	bw = 2
ct:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bw
	bx = bv
	goto cr
cs:
	bw = 1
	goto ct
ce:
	dA = -2243003720663040
	goto cf
az:
	Fn2536(m, 42, 67584)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn2536(m, 42, 67584)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	g3 = Fn2538(m, bB, 7)
	a = m.M
	S = g3
	goto aB
aC:
	bE = bC
	goto aD
aE:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bF)
	goto aJ
aK:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dT
	Fn2647(m, b+4480, b+1184, 69360, 1475936)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = m2
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	m3 = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dV
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dW
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dX
	dY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dY
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dY
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ks
	Fn2474(m, b+4480, b+1168, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ku
	goto aZ
z:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dM
	Fn2647(m, b+2272, b+1056, 69360, 1266488)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dP
	m1 = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = m1
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dQ
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dR
	dS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dO
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dS
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kk
	Fn2474(m, b+4480, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = km
	goto aY
aL:
	if dL == 0 {
		goto A
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kf
	hj = Fn2522(m, b+1072)
	a = m.M
	if hj == 0 {
		goto A
	}
	goto z
aM:
	hs = Fn2538(m, bL, bK)
	a = m.M
	H = hs
	goto aN
d:
	af = dZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto B
aO:
	if base.F64_ge(j, float64(0)) == 0 {
		goto cu
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
cu:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
cv:
	af = base.I64_extend_i32_u(bP) | -2212217395085312
	goto B
aP:
	d2 = 9221120237041090560
	goto aQ
X:
	ht = 0
	bN = Fn2516(m, ht, 4)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = bN + hu
	d3 = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(j, float64(0))
	if uint64(d3) < 4294967296 {
		goto cw
	}
	bO = 2
cx:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bO
	bP = bN
	goto cv
cw:
	bO = 1
	goto cx
aR:
	d4 = -2243003720663040
	goto aS
e:
	ag = d5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto C
aT:
	if base.F64_ge(k, float64(0)) == 0 {
		goto cy
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
cy:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	bU = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
cz:
	ag = base.I64_extend_i32_u(bU) | -2212217395085312
	goto C
aU:
	d8 = 9221120237041090560
	goto aV
Y:
	hx = 0
	bS = Fn2516(m, hx, 4)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = bS + hy
	d9 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(k, float64(0))
	if uint64(d9) < 4294967296 {
		goto cA
	}
	bT = 2
cB:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bT
	bU = bS
	goto cz
cA:
	bT = 1
	goto cB
aW:
	ea = -2243003720663040
	goto aX
a0:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eq
	Fn2647(m, b+2192, b+832, 69360, 1476008)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	k0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k0
	m7 = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = m7
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k2
	Fn2647(m, b+2160, b+816, 88840, 1476080)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ai
	es = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ai
	et = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = es
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ai
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = la
	Fn2475(m, b+4480, b+800, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lc
	goto bf
D:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ek
	Fn2647(m, b+4480, b+672, 69360, 1266560)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = em
	m6 = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	kN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kN
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = m6
	Fn2647(m, b+2224, b+656, 88840, 1266632)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ah
	eo = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ah
	ep = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eo
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ah
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kX
	Fn2475(m, b+4480, b+640, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kZ
	goto be
a1:
	if ej == 0 {
		goto E
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kM
	hD = Fn2522(m, b+688)
	a = m.M
	if hD == 0 {
		goto E
	}
	goto D
a2:
	hN = Fn2538(m, bY, bX)
	a = m.M
	I = hN
	goto a3
f:
	aj = ev<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto F
a4:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cC
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
cC:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	b2 = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cD:
	aj = base.I64_extend_i32_u(b2) | -2212217395085312
	goto F
a5:
	ey = 9221120237041090560
	goto a6
Z:
	hO = 0
	b0 = Fn2516(m, hO, 4)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = b0 + hP
	ez = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(l, float64(0))
	if uint64(ez) < 4294967296 {
		goto cE
	}
	b1 = 2
cF:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = b1
	b2 = b0
	goto cD
cE:
	b1 = 1
	goto cF
a7:
	eA = -2243003720663040
	goto a8
g:
	ak = eB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto G
a9:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cG
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
cG:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	b7 = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cH:
	ak = base.I64_extend_i32_u(b7) | -2212217395085312
	goto G
ba:
	eE = 9221120237041090560
	goto bb
aa:
	hS = 0
	b5 = Fn2516(m, hS, 4)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, _consts[5]))
	aH = b5 + hT
	eF = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(n, float64(0))
	if uint64(eF) < 4294967296 {
		goto cI
	}
	b6 = 2
cJ:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = b6
	b7 = b5
	goto cH
cI:
	b6 = 1
	goto cJ
bc:
	eG = -2243003720663040
	goto bd
bg:
	h1 = Fn2538(m, ca, 7)
	a = m.M
	Y = h1
	goto bh
bi:
	cd = cb
	goto bj
bk:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(cf)
	goto bp
bq:
	Fn2536(m, 42, 67584)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lY
	Fn2647(m, b+4480, b+384, 69360, 1476296)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = l6
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fd
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = -2190227162529792
	s = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	switch cw + -1 {
	case 0:
		goto cK
	default:
	case 3:
		goto cL
	}
cM:
	bf = base.I64_extend_i32_u(cw)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bf
	t = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	fi = fh + -1
	if 3 < uint64(fi) {
		goto r
	}
	switch base.I32_wrap_i64(fi) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cN
	}
	fj = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(fj) {
		goto cO
	}
	fk = fj
cP:
	bg = fk
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bg
	u = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	fn = fm + -1
	if 3 < uint64(fn) {
		goto s
	}
	switch base.I32_wrap_i64(fn) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cQ
	}
	fo = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(fo) {
		goto cR
	}
	fp = fo
cS:
	bh = fp
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bh
	v = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	fs = fr + -1
	if 3 < uint64(fs) {
		goto t
	}
	switch base.I32_wrap_i64(fs) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto cT
	}
	ft = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(ft) {
		goto cU
	}
	fu = ft
cV:
	bi = fu
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bi
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mc
	Fn1751(m, b+4480, b+368, b+352, b+336, 5, b+1696)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = me
	goto bQ
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eQ
	Fn2647(m, b+4480, b+288, 69360, 1269512)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eS
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eU
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = -2190227162529792
	o = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	switch cj + -1 {
	case 0:
		goto cW
	default:
	case 3:
		goto cX
	}
cY:
	bb = base.I64_extend_i32_u(cj)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bb
	p = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	eZ = eY + -1
	if 3 < uint64(eZ) {
		goto u
	}
	switch base.I32_wrap_i64(eZ) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto cZ
	}
	e0 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(e0) {
		goto c0
	}
	e1 = e0
c1:
	bc = e1
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bc
	q = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	e4 = e3 + -1
	if 3 < uint64(e4) {
		goto v
	}
	switch base.I32_wrap_i64(e4) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto c2
	}
	e5 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(e5) {
		goto c3
	}
	e6 = e5
c4:
	bd = e6
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bd
	r = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	e9 = e8 + -1
	if 3 < uint64(e9) {
		goto w
	}
	switch base.I32_wrap_i64(e9) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto c5
	}
	fa = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(fa) {
		goto c6
	}
	fb = fa
c7:
	be = fb
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = be
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lU
	Fn1751(m, b+4480, b+272, b+256, b+240, 5, b+1784)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lW
	goto bP
bs:
	if eP == 0 {
		goto I
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lO
	ih = Fn2522(m, b+304)
	a = m.M
	if ih == 0 {
		goto I
	}
	goto H
cX:
	if base.F64_ge(o, float64(0)) == 0 {
		goto c8
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto cY
	}
c8:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	cm = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
c9:
	bb = base.I64_extend_i32_u(cm) | -2212217395085312
	goto af
cW:
	eV = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(eV) {
		goto da
	}
	eW = eV
db:
	bb = eW
	goto af
da:
	eW = 9221120237041090560
	goto db
aj:
	ij = 0
	ck = Fn2516(m, ij, 4)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = ck + ik
	eX = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.F64_lt(o, float64(0))
	if uint64(eX) < 4294967296 {
		goto dc
	}
	cl = 2
dd:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cl
	cm = ck
	goto c9
dc:
	cl = 1
	goto dd
u:
	bc = eY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto ag
cZ:
	if base.F64_ge(p, float64(0)) == 0 {
		goto de
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto u
	}
de:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	cp = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
df:
	bc = base.I64_extend_i32_u(cp) | -2212217395085312
	goto ag
c0:
	e1 = 9221120237041090560
	goto c1
ak:
	il = 0
	cn = Fn2516(m, il, 4)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = cn + im
	e2 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(p, float64(0))
	if uint64(e2) < 4294967296 {
		goto dg
	}
	co = 2
dh:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = co
	cp = cn
	goto df
dg:
	co = 1
	goto dh
v:
	bd = e3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto ah
c2:
	if base.F64_ge(q, float64(0)) == 0 {
		goto di
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto v
	}
di:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	cs = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
dj:
	bd = base.I64_extend_i32_u(cs) | -2212217395085312
	goto ah
c3:
	e6 = 9221120237041090560
	goto c4
al:
	in = 0
	cq = Fn2516(m, in, 4)
	a = m.M
	io = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = cq + io
	e7 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(q, float64(0))
	if uint64(e7) < 4294967296 {
		goto dk
	}
	cr = 2
dl:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cr
	cs = cq
	goto dj
dk:
	cr = 1
	goto dl
w:
	be = e8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto ai
c5:
	if base.F64_ge(r, float64(0)) == 0 {
		goto dm
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto w
	}
dm:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto am
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto am
	}
	cv = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
dn:
	be = base.I64_extend_i32_u(cv) | -2212217395085312
	goto ai
c6:
	fb = 9221120237041090560
	goto c7
am:
	ip = 0
	ct = Fn2516(m, ip, 4)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = ct + iq
	fc = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(r, float64(0))
	if uint64(fc) < 4294967296 {
		goto do
	}
	cu = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cu
	cv = ct
	goto dn
do:
	cu = 1
	goto dp
cL:
	if base.F64_ge(s, float64(0)) == 0 {
		goto dq
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto cM
	}
dq:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	cz = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
dr:
	bf = base.I64_extend_i32_u(cz) | -2212217395085312
	goto ab
cK:
	fe = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(fe) {
		goto ds
	}
	ff = fe
dt:
	bf = ff
	goto ab
ds:
	ff = 9221120237041090560
	goto dt
an:
	it = 0
	cx = Fn2516(m, it, 4)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = cx + iu
	fg = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(s, float64(0))
	if uint64(fg) < 4294967296 {
		goto du
	}
	cy = 2
dv:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cy
	cz = cx
	goto dr
du:
	cy = 1
	goto dv
r:
	bg = fh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto ac
cN:
	if base.F64_ge(t, float64(0)) == 0 {
		goto dw
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto r
	}
dw:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto ao
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto ao
	}
	cC = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
dx:
	bg = base.I64_extend_i32_u(cC) | -2212217395085312
	goto ac
cO:
	fk = 9221120237041090560
	goto cP
ao:
	iv = 0
	cA = Fn2516(m, iv, 4)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = cA + iw
	fl = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(t, float64(0))
	if uint64(fl) < 4294967296 {
		goto dy
	}
	cB = 2
dz:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cB
	cC = cA
	goto dx
dy:
	cB = 1
	goto dz
s:
	bh = fm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto ad
cQ:
	if base.F64_ge(u, float64(0)) == 0 {
		goto dA
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto s
	}
dA:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	cF = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
dB:
	bh = base.I64_extend_i32_u(cF) | -2212217395085312
	goto ad
cR:
	fp = 9221120237041090560
	goto cS
ap:
	ix = 0
	cD = Fn2516(m, ix, 4)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = cD + iy
	fq = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(u, float64(0))
	if uint64(fq) < 4294967296 {
		goto dC
	}
	cE = 2
dD:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cE
	cF = cD
	goto dB
dC:
	cE = 1
	goto dD
t:
	bi = fr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto ae
cT:
	if base.F64_ge(v, float64(0)) == 0 {
		goto dE
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto t
	}
dE:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto aq
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto aq
	}
	cI = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
dF:
	bi = base.I64_extend_i32_u(cI) | -2212217395085312
	goto ae
cU:
	fu = 9221120237041090560
	goto cV
aq:
	iz = 0
	cG = Fn2516(m, iz, 4)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = cG + iA
	fv = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(v, float64(0))
	if uint64(fv) < 4294967296 {
		goto dG
	}
	cH = 2
dH:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cH
	cI = cG
	goto dF
dG:
	cH = 1
	goto dH
bt:
	iF = Fn2538(m, cL, cK)
	a = m.M
	E = iF
	goto bu
h:
	al = fw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto J
bv:
	if base.F64_ge(w, float64(0)) == 0 {
		goto dI
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto h
	}
dI:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto ar
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto ar
	}
	cP = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
dJ:
	al = base.I64_extend_i32_u(cP) | -2212217395085312
	goto J
bw:
	fz = 9221120237041090560
	goto bx
ar:
	iG = 0
	cN = Fn2516(m, iG, 4)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = cN + iH
	fA = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.F64_lt(w, float64(0))
	if uint64(fA) < 4294967296 {
		goto dK
	}
	cO = 2
dL:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cO
	cP = cN
	goto dJ
dK:
	cO = 1
	goto dL
by:
	fB = -2243003720663040
	goto bz
i:
	am = fC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto K
bA:
	if base.F64_ge(x, float64(0)) == 0 {
		goto dM
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto i
	}
dM:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto as
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto as
	}
	cU = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
dN:
	am = base.I64_extend_i32_u(cU) | -2212217395085312
	goto K
bB:
	fF = 9221120237041090560
	goto bC
as:
	iK = 0
	cS = Fn2516(m, iK, 4)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = cS + iL
	fG = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = fG
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.F64_lt(x, float64(0))
	if uint64(fG) < 4294967296 {
		goto dO
	}
	cT = 2
dP:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cT
	cU = cS
	goto dN
dO:
	cT = 1
	goto dP
bD:
	fH = -2243003720663040
	goto bE
j:
	an = fI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto L
bF:
	if base.F64_ge(y, float64(0)) == 0 {
		goto dQ
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto j
	}
dQ:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto at
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto at
	}
	cZ = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
dR:
	an = base.I64_extend_i32_u(cZ) | -2212217395085312
	goto L
bG:
	fL = 9221120237041090560
	goto bH
at:
	iN = 0
	cX = Fn2516(m, iN, 4)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = cX + iO
	fM = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.F64_lt(y, float64(0))
	if uint64(fM) < 4294967296 {
		goto dS
	}
	cY = 2
dT:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cY
	cZ = cX
	goto dR
dS:
	cY = 1
	goto dT
bI:
	fN = -2243003720663040
	goto bJ
k:
	ao = fO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto M
bK:
	if base.F64_ge(z, float64(0)) == 0 {
		goto dU
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto k
	}
dU:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto au
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto au
	}
	c4 = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
dV:
	ao = base.I64_extend_i32_u(c4) | -2212217395085312
	goto M
bL:
	fR = 9221120237041090560
	goto bM
au:
	iQ = 0
	c2 = Fn2516(m, iQ, 4)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = c2 + iR
	fS = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = fS
	*(*int32)(unsafe.Add(a, uint32(a0))) = base.F64_lt(z, float64(0))
	if uint64(fS) < 4294967296 {
		goto dW
	}
	c3 = 2
dX:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = c3
	c4 = c2
	goto dV
dW:
	c3 = 1
	goto dX
bN:
	fT = -2243003720663040
	goto bO
bR:
	i0 = Fn2538(m, c7, 72)
	a = m.M
	G = i0
	goto bS
l:
	ap = fX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto N
bT:
	if base.F64_ge(A, float64(0)) == 0 {
		goto dY
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto l
	}
dY:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto av
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto av
	}
	dc = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
dZ:
	ap = base.I64_extend_i32_u(dc) | -2212217395085312
	goto N
bU:
	f0 = 9221120237041090560
	goto bV
av:
	i2 = 0
	da = Fn2516(m, i2, 4)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = da + i3
	f1 = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(a2))) = base.F64_lt(A, float64(0))
	if uint64(f1) < 4294967296 {
		goto d0
	}
	db = 2
d1:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = db
	dc = da
	goto dZ
d0:
	db = 1
	goto d1
bW:
	f2 = -2243003720663040
	goto bX
m:
	aq = f3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto O
bY:
	if base.F64_ge(B, float64(0)) == 0 {
		goto d2
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto m
	}
d2:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto aw
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto aw
	}
	dh = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
d3:
	aq = base.I64_extend_i32_u(dh) | -2212217395085312
	goto O
bZ:
	f6 = 9221120237041090560
	goto b0
aw:
	i6 = 0
	df = Fn2516(m, i6, 4)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = df + i7
	f7 = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = f7
	*(*int32)(unsafe.Add(a, uint32(a3))) = base.F64_lt(B, float64(0))
	if uint64(f7) < 4294967296 {
		goto d4
	}
	dg = 2
d5:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = dg
	dh = df
	goto d3
d4:
	dg = 1
	goto d5
b1:
	f8 = -2243003720663040
	goto b2
b3:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mQ
	goto b5
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, l, n, R, S, o, p, q, j, g, T, U int32
	var V, f, h, r, W, s, X, k, t, u, Y, Z, v, aa, ab, ac int32
	var w, ad, ae, x, y, af, ag, ah, ai, z, A, B, C, D, E, F int64
	var i, G, e, H, I, J, aj, c, ak, al, am, an, K int64
	var L, ao, ap, d float64
	N = m.G0
	b = N - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(O-(b+368)) < 131073 {
		goto e
	}
	Fn936(m, b+368)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	Fn771(m, b+2416, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if y != 1 {
		goto h
	}
	if x != 1 {
		goto b
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.F64_eq(ao, L) != 0 {
		goto c
	}
b:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	o = 72
	p = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[1]))))
	j = p * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(T) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = g + q
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(g)>>4)))) = uint8(o)
	f = g
j:
	h = S + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	z = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	r = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(r)))
	B = *(*int64)(unsafe.Add(a, uint32(r)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto k
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto l
	}
	E = D
m:
	i = E
f:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	v = Z + f
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	if i == 0 {
		goto n
	}
	G = i
o:
	*(*int64)(unsafe.Add(a, uint32(v+Y)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	H = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(f)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn830(m, b+352, b+128, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn1017(m, b+256, b+64, b+48, b+32, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn2534(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2432
	return
h:
	l = base.I32_wrap_i64(x)
	n = base.I32_wrap_i64(y)
	if n&-129 != 67 {
		goto p
	}
	if l&-129 == 67 {
		goto q
	}
p:
	if n != l {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.I32_trunc_sat_f64_u(ap) != base.I32_trunc_sat_f64_u(L) {
		goto b
	}
	goto c
q:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	R = Fn2629(m, b+176, b+160)
	a = m.M
	if R != 0 {
		goto c
	}
	goto b
i:
	V = Fn2538(m, q, o)
	a = m.M
	f = V
	goto j
d:
	i = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
k:
	if base.F64_ge(d, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
r:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
s:
	i = base.I64_extend_i32_u(u) | -2212217395085312
	goto f
l:
	E = 9221120237041090560
	goto m
g:
	W = 0
	s = Fn2516(m, W, 4)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	k = s + X
	F = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(F) < 4294967296 {
		goto t
	}
	t = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	u = s
	goto s
t:
	t = 1
	goto u
n:
	G = -2243003720663040
	goto o
}
