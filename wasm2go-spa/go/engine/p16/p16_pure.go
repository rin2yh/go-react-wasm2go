package p16

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p15"
	"math"
	"unsafe"
)

func Fn141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) {
	a := m.M
	var c, fz, fA, bg, bh, fB, fC, fD, fE, fF, fG, g, fH, fI, bi, fJ int64
	var fK, fL, fM, r, bj, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, bk, f4, f5, f6, f7, bl, bm, af, bn, f8 int64
	var f9, ga, gb, gc, gd, bo, bp, bq, ge, br, bs, gf, gg, bt, gh, gi int64
	var bu, gj, gk, bv, bw, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, bx, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, by, gP, gQ, gR, bz, bA, gS, gT, bB, bC, gU, gV, bD int64
	var bE, gW, gX, gY, gZ, bF, bG, bH, ag, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, bI, bJ, bK, ah, ha, hb, hc, hd, he, hf, bL, hg, hh int64
	var hi, bM, hj, hk, hl, hm, hn, ho, hp, bN, hq, hr, bO, hs, ht, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, hu, ap, bY, bZ, b0, b1, hv, aq int64
	var b2, b3, b4, hw, ar, b5, b6, b7, b8, hx, as, b9, ca, cb, cc, hy int64
	var at, cd, ce, cf, cg, hz, au, ch, ci, cj, ck, hA, av, cl, cm, cn int64
	var co, hB, aw, cp, cq, cr, cs, hC, ax, ct, cu, cv, cw, hD, ay, cx int64
	var cy, cz, cA, hE, az, cB, cC, cD, cE, hF, aA, cF, cG, cH, cI, hG int64
	var aB, cJ, cK, cL, cM, hH, aC, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, cN, cO, cP, cQ, cR, hU, aD, cS, cT, cU, cV, hV, aE int64
	var cW, cX, cY, hW, aF, cZ, c0, c1, c2, hX, aG, c3, c4, c5, c6, hY int64
	var aH, c7, c8, c9, da, hZ, aI, db, dc, dd, de, h0, aJ, df, dg, dh int64
	var di, h1, aK, dj, dk, dl, dm, h2, aL, dn, do, dp, dq, h3, aM, dr int64
	var ds, dt, du, h4, aN, dv, dw, dx, dy, h5, aO, dz, dA, dB, dC, h6 int64
	var aP, dD, dE, dF, dG, h7, aQ, h8, h9, ia, ib, ic, id, ie, ig, ih int64
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, dH, dI, dJ, iJ, iK int64
	var iL, iM, iN, iO, iP, ai, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, dK, i4, i5, dL, i6, i7, i8, i9, ja, jb, jc, jd int64
	var je, dM, aj, jf, dN, dO, dP, dQ, jg, aR, dR, dS, dT, dU, jh, aS int64
	var dV, dW, dX, ji, aT, dY, dZ, d0, d1, jj, aU, d2, d3, d4, d5, jk int64
	var aV, d6, d7, d8, d9, jl, aW, ea, eb, ec, ed, jm, aX, ee, ef, eg int64
	var eh, jn, aY, ei, ej, ek, el, jo, aZ, em, en, eo, ep, jp, a0, eq int64
	var er, es, et, jq, a1, eu, ev, ew, ex, jr, a2, js, jt, ju, jv, jw int64
	var jx, jy, jz, ey int64
	var jA, b, jB, jC, jD, jE, ez, eA, eB, a3, jF, eC, eD, eE, jG, eF int32
	var eG, eH, eI, jH, jI, k, eJ, eK, a4, ak, jJ, jK, jL, jM, s, jN int32
	var eL, al, eM, e, jO, eN, jP, eO, eP, a5, am, jQ, jR, jS, jT, an int32
	var jU, jV, ao, eQ, eR, eS, h, jW, jX, jY, eT, jZ, j0, j1, j2, j3 int32
	var eU, j4, eV, eW, j5, j6, j7, j8, j9, ka, a6, kb, eX, kc, kd, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, a7, kp, a8, kq, kr, ks int32
	var kt, ku, eY, eZ, kv, kw, kx, e0, ky, e1, e2, kz, kA, kB, e3, kC int32
	var kD, e4, kE, e5, e6, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, k8, k9, la, lb, lc, ld, le, f, lf, n, e7, lg, lh, li int32
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, e8, ls, lt, lu, lv, lw, e9 int32
	var lx, ly, a9, lz, lA, lB, fa, fb, lC, lD, lE, lF, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, lP int32
	var o, fc, ba, fd, d, p, fe, bb, ff, q, fg, bc, fh, i, fi, lQ float64
	var lR, lS, lT, lU, lV, lW, fj, fk, lX, j, fl, bd, fm, fn, lY, lZ float64
	var fo, ma, mb, l, fp, be, fq, fr, mc, md, fs, me, ft, bf, mf, mg float64
	var fu, fv, t, u, v, w, x, y, z, A, B, C, D, E, F, G float64
	var H, I, J, K, L, N, O, P, Q, R, S, T, fw, fx, fy, mh float64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae float64
	c = 0
	jA = m.G0
	b = jA - 2416
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	fz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fA
	jB = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if jB == 0 {
		goto aT
	}
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bg
	bh = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bh
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bg
	Fn1531(m, b+2384, b+1504, 90544, b+1488, 1319840, 1)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fE
	Fn2612(m, b+2400, b+1472, 88008, 1319912)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fG
	g = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if g == 1 {
		ez = l9
		goto aU
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fI
	Fn1001(m, b+2112, b+1456)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	ez = b + 2112
aU:
	o = *(*float64)(unsafe.Add(a, uint32(ez)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aV
	}
	eB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 2
	d = *(*float64)(unsafe.Add(a, uint32(l9)))
	a3 = base.B2i32(g == 1) & base.F64_eq(d, base.F64_convert_i32_u(eB&335544064))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(a3)
	*(*int64)(unsafe.Add(a, uint32(l15)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l15))) = 0
	if a3 != 0 {
		goto c
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if bi == 1 {
		eC = b + 2368
		goto aX
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fK
	Fn1001(m, b+2112, b+1440)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	eC = b + 2112
aX:
	p = *(*float64)(unsafe.Add(a, uint32(eC)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	eE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aZ:
	if eE&8192 != 0 {
		goto c
	}
	if bi == 1 {
		eF = b + 2368
		goto a0
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fM
	Fn1001(m, b+2112, b+1424)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	eF = b + 2112
a0:
	q = *(*float64)(unsafe.Add(a, uint32(eF)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	eH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
a2:
	eI = 16785408
	if eH&eI == eI {
		goto c
	}
	jH = *(*int32)(unsafe.Add(a, _consts[0]))
	fy = base.F64_convert_i32_u(l1)
	fa = jH
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = fy
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aj
	fb = fa + l1
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[1]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jf
	mh = *(*float64)(unsafe.Add(a, uint32(fb)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = mh
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dO = dN + -1
	if 3 < uint64(dO) {
		goto d
	}
	switch base.I32_wrap_i64(dO) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto a4
	}
	dP = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(dP) {
		goto a5
	}
	dQ = dP
a6:
	aR = dQ
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aR
	V = *(*float64)(unsafe.Add(a, uint32(l5)))
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dS = dR + -1
	if 3 < uint64(dS) {
		goto e
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto a7
	}
	dT = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(dT) {
		goto a8
	}
	dU = dT
a9:
	aS = dU
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aS
	dV = g + -1
	if 3 < uint64(dV) {
		goto f
	}
	switch base.I32_wrap_i64(dV) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ba
	}
	dW = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(dW) {
		goto bb
	}
	dX = dW
bc:
	aT = dX
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aT
	W = *(*float64)(unsafe.Add(a, uint32(l6)))
	dY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dZ = dY + -1
	if 3 < uint64(dZ) {
		goto g
	}
	switch base.I32_wrap_i64(dZ) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto bd
	}
	d0 = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(d0) {
		goto be
	}
	d1 = d0
bf:
	aU = d1
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aU
	X = *(*float64)(unsafe.Add(a, uint32(l7)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	d3 = d2 + -1
	if 3 < uint64(d3) {
		goto h
	}
	switch base.I32_wrap_i64(d3) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bg
	}
	d4 = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(d4) {
		goto bh
	}
	d5 = d4
bi:
	aV = d5
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aV
	Y = *(*float64)(unsafe.Add(a, uint32(l8)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	d7 = d6 + -1
	if 3 < uint64(d7) {
		goto i
	}
	switch base.I32_wrap_i64(d7) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bj
	}
	d8 = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(d8) {
		goto bk
	}
	d9 = d8
bl:
	aW = d9
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aW
	Z = *(*float64)(unsafe.Add(a, uint32(l10)))
	ea = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	eb = ea + -1
	if 3 < uint64(eb) {
		goto j
	}
	switch base.I32_wrap_i64(eb) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bm
	}
	ec = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(ec) {
		goto bn
	}
	ed = ec
bo:
	aX = ed
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aX
	aa = *(*float64)(unsafe.Add(a, uint32(l11)))
	ee = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	ef = ee + -1
	if 3 < uint64(ef) {
		goto k
	}
	switch base.I32_wrap_i64(ef) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bp
	}
	eg = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(eg) {
		goto bq
	}
	eh = eg
br:
	aY = eh
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aY
	ab = *(*float64)(unsafe.Add(a, uint32(l12)))
	ei = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	ej = ei + -1
	if 3 < uint64(ej) {
		goto l
	}
	switch base.I32_wrap_i64(ej) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bs
	}
	ek = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(ek) {
		goto bt
	}
	el = ek
bu:
	aZ = el
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aZ
	ac = *(*float64)(unsafe.Add(a, uint32(l13)))
	em = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	en = em + -1
	if 3 < uint64(en) {
		goto m
	}
	switch base.I32_wrap_i64(en) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bv
	}
	eo = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(eo) {
		goto bw
	}
	ep = eo
bx:
	a0 = ep
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	ad = *(*float64)(unsafe.Add(a, uint32(l14)))
	eq = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	er = eq + -1
	if 3 < uint64(er) {
		goto n
	}
	switch base.I32_wrap_i64(er) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto by
	}
	es = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(es) {
		goto bz
	}
	et = es
bA:
	a1 = et
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a1
	ae = *(*float64)(unsafe.Add(a, uint32(l15)))
	eu = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	ev = eu + -1
	if 3 < uint64(ev) {
		goto o
	}
	switch base.I32_wrap_i64(ev) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bB
	}
	ew = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(ew) {
		goto bC
	}
	ex = ew
bD:
	a2 = ex
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a2
	js = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jx
	Fn1718(m, b+2112, b+32, b+16, b, 12, b+1520)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lP == 0 {
		goto bE
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jz
p:
	m.G0 = b + 2416
	return
b:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bF
	}
	eZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bG:
	if g != 1 {
		goto ag
	}
	if base.F64_ne(d, base.F64_convert_i32_u(eZ&62914560)) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = i
	bF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bF
	fn = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bF
	lY = *(*float64)(unsafe.Add(a, uint32(e)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = fn
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bH
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	Fn1693(m, b+2112, b+800, b+784)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g2
	if bG == 1 {
		fo = fn
		goto bH
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g4
	Fn1001(m, b+2112, b+768)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	fo = lZ
bH:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if g5 == 1 {
		e0 = b + 2256
		goto bI
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g7
	Fn1001(m, b+2016, b+752)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	e0 = b + 2016
bI:
	ma = *(*float64)(unsafe.Add(a, uint32(e0)))
	bf = base.F64_sub(fo, ma)
ah:
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = bf
	hg = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	Fn142(m, b+2112, l1, b+656, b+640)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bM
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hj
	if base.I32_wrap_i64(bM) != 7 {
		goto bJ
	}
	mf = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(mf) == 0 {
		fy = i
		fa = k
		goto a3
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = d
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto q
	}
	kD = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[7]))
	if e4 == kD {
		goto q
	}
	if uint32(l1) < uint32(e4) {
		goto bK
	}
	kE = *(*int32)(unsafe.Add(a, _consts[8]))
	e5 = int32(uint32(l1) >> 5)
	e6 = kE + e5&134217472 + e5&224
	hk = *(*int64)(unsafe.Add(a, uint32(e6)))
	hl = *(*int64)(unsafe.Add(a, uint32(e6)+16))
	if hk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(hl^-1) == 0 {
		goto q
	}
bK:
	kF = *(*int32)(unsafe.Add(a, _consts[9]))
	kG = 1
	*(*uint8)(unsafe.Add(a, uint32(kF+int32(uint32(l1)>>9)))) = uint8(kG)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	hm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hp
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bN
	mg = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = mg
	if bN != 6 {
		goto bL
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hr
	Fn1507(m, b+1984, b+560)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(bO+-1) {
		goto bM
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	fv = float64(0)
	if base.F64_gt(fu, fv)|base.F64_lt(fu, fv) == 1 {
		goto ai
	}
aj:
	le = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	f = Fn2481(m, le, 72)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	n = k + f
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 15
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f + 16
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = e7
	ih = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ii
	Fn2575(m, f, e7, b+464)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ik
	Fn2575(m, f, 1, b+448)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = im
	Fn2575(m, f, 2, b+432)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = io
	Fn2575(m, f, 3, b+416)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iq
	Fn2575(m, f, 4, b+400)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = is
	Fn2575(m, f, 5, b+384)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iu
	Fn2575(m, f, 6, b+368)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iw
	Fn2575(m, f, 7, b+352)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iy
	Fn2575(m, f, 8, b+336)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iA
	Fn2575(m, f, 9, b+320)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iC
	Fn2575(m, f, 10, b+304)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iE
	Fn2575(m, f, 11, b+288)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	e8 = 13
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	*(*int64)(unsafe.Add(a, uint32(n)+112)) = -2190227162529792
	iF = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l16)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iG
	Fn2575(m, f, e8, b+272)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l17)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iI
	Fn2575(m, f, 14, b+256)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 15
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dH
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(f)
	dI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dI
	dJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dH
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iL
	Fn1138(m, b+2112, b+240, b+224, b+208)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iN
bN:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iP
bO:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ai
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iT
	Fn1682(m, b+2112, b+192, b+176, b+160)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iV
	lw = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if lw == 0 {
		goto bP
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iZ
	e9 = 1
	Fn1531(m, b+2224, b+144, 90520, b+128, 1359224, e9)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = i3
	dK = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if 1 < uint64(dK+-1) {
		goto bQ
	}
	fw = *(*float64)(unsafe.Add(a, uint32(l13)))
	fx = float64(0)
	a9 = base.F64_gt(fw, fx) | base.F64_lt(fw, fx) ^ 1
ak:
	dL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dL
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(a9)
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	jb = *(*int64)(unsafe.Add(a, uint32(l10)))
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ja
	Fn143(m, b+2112, l1, b+96, b+80, b+64, b+48)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lA == 0 {
		goto bR
	}
	jd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = je
	goto p
al:
	j = d
	goto b
am:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gO
	Fn2612(m, b+2112, b+944, 99536, 1327976)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = by
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gP
	if base.I32_wrap_i64(by) != 32 {
		goto bS
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gR
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	Fn1421(m, b+2176, b+848, b+832, b+816)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
bT:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gZ
	goto al
an:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gK
	goto am
r:
	ko = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	a7 = Fn2481(m, ko, 72)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	a8 = k + a7
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a7 + 16
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(a7)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bx
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gG
	Fn1138(m, b+2112, b+992, b+976, b+960)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gI
	goto an
aT:
	Fn2501(m, 42, 67560)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
aV:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		eA = 0
		goto bU
	}
	fc = float64(4.294967296e+09)
	ba = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), fc)), o)
	if base.F64_lt(ba, float64(0)) != 0 {
		goto bV
	}
	fd = ba
bW:
	eA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fd))
bU:
	eB = eA
	goto aW
bV:
	fd = base.F64_add(ba, fc)
	goto bW
c:
	jI = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(eJ<<1)+uint32(_consts[13]))))
	a4 = eJ * 12
	ak = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[14])))
	jJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[15])))
	if uint32(jJ) <= uint32(ak) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[14]))) = ak + eK
	jK = *(*int32)(unsafe.Add(a, _consts[16]))
	jL = 72
	*(*uint8)(unsafe.Add(a, uint32(jK+int32(uint32(ak)>>4)))) = uint8(jL)
	s = ak
bY:
	jN = 0
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	al = eL + s
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = jN
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 4
	eM = s + 16
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(al))) = jI
	base.MemoryFill(m, eL+eM, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(k+s))) = 0
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = i
	fi = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 72
	e = k + l1
	lQ = *(*float64)(unsafe.Add(a, uint32(e)+1976))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1984)))
	eN = b + 2336
	jP = 8
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(eO<<1)+uint32(_consts[13]))))
	a5 = eO * 12
	am = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14])))
	jQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	if uint32(jQ) <= uint32(am) {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14]))) = am + eP
	jR = *(*int32)(unsafe.Add(a, _consts[16]))
	jS = 7
	*(*uint8)(unsafe.Add(a, uint32(jR+int32(uint32(am)>>4)))) = uint8(jS)
	an = am
b0:
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(eN))) = base.F64_convert_i32_u(an)
	jU = 0
	jV = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = jV + an
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(jP)
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(jU)
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = 65536
	eQ = an + 16
	eR = 2147483647
	if uint32(eQ) < uint32(eR) {
		goto b1
	}
	eS = eR
b2:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eS
	lR = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	h = k + base.I32_trunc_sat_f64_u(lR)
	jW = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(jW)
	jX = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(jX)
	*(*int32)(unsafe.Add(a, uint32(h)+19)) = 33703937
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(jO)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = r
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = r
	*(*float64)(unsafe.Add(a, uint32(h)+80)) = lQ
	jY = 8
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(jY)
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	if eT != 0 {
		goto b3
	}
	jZ = Fn2581(m, 107032)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(jZ)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bj
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fP
	Fn1456(m, b+2112, b+1408, 1069568, b+1392)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
b4:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(l15)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(l15))) = fR
	j2 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+3744)) = uint8(j2)
	*(*int64)(unsafe.Add(a, uint32(e)+3736)) = 0
	j3 = 0
	eU = *(*int32)(unsafe.Add(a, _consts[7]))
	if eU == j3 {
		goto ao
	}
	if uint32(l1) < uint32(eU) {
		goto b5
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[8]))
	eV = int32(uint32(l1) >> 5)
	eW = j4 + eV&134217472 + eV&224
	fS = *(*int64)(unsafe.Add(a, uint32(eW)))
	fT = *(*int64)(unsafe.Add(a, uint32(eW)+16))
	if fS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fT^-1) == 0 {
		goto ao
	}
b5:
	j5 = *(*int32)(unsafe.Add(a, _consts[9]))
	j6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j5+int32(uint32(l1)>>9)))) = uint8(j6)
ao:
	fU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fZ
	Fn163(m, b+2112, l1, b+1376, b+1360, b+1344)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if a3 == 0 {
		goto b6
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f3
	Fn2612(m, b+2112, b+1312, 72688, 1327616)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	lS = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = lS
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bk
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f4
	Fn2612(m, b+2320, b+1296, 72672, 1327688)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if f5 != 1 {
		goto b7
	}
	lT = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.F64_eq(lT, float64(9)) != 0 {
		a6 = b + 2352
		goto b8
	}
b7:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f7
	Fn2612(m, b+2288, b+1280, 94816, 1327760)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	a6 = b + 2288
b8:
	bl = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bl
	Fn2612(m, b+2112, b+1264, 107240, 1327832)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = af
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bn
	if af != 0 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	j = d
	goto b
aY:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		eD = 0
		goto ca
	}
	fe = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), fe)), p)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto cb
	}
	ff = bb
cc:
	eD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ff))
ca:
	eE = eD
	goto aZ
cb:
	ff = base.F64_add(bb, fe)
	goto cc
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		eG = 0
		goto cd
	}
	fg = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), fg)), q)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto ce
	}
	fh = bc
cf:
	eG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fh))
cd:
	eH = eG
	goto a2
ce:
	fh = base.F64_add(bc, fg)
	goto cf
bX:
	jM = Fn2503(m, eK, 72)
	a = m.M
	s = jM
	goto bY
bZ:
	jT = Fn2503(m, eP, 7)
	a = m.M
	an = jT
	goto b0
b1:
	eS = eQ
	goto b2
b3:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(eT)
	goto b4
b6:
	if g == 1 {
		j = d
		goto b
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gB
	Fn1001(m, b+2112, b+1328)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	lX = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	j = lX
	goto b
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	lU = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	eX = base.B2i32(af != 7) | base.B2i32(base.I32_trunc_sat_f64_u(lU) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(eX)
	if eX != 1 {
		goto al
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f9
	Fn2612(m, b+2256, b+1248, 68920, 1069640)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if kd != 1 {
		goto cg
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gb
ch:
	lV = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_add(lV, float64(1))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bq
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ge
	Fn1531(m, b+2112, b+1216, 68920, b+1200, 1069712, 1)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	br = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = br
	bs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bs
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gg
	Fn1531(m, b+2112, b+1184, 106984, b+1168, 1069784, 1)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = i
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bt
	lW = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lW
	if bt != 6 {
		goto ci
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gi
	Fn1507(m, b+2064, b+1088)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(bu+-1) {
		goto cj
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fk = float64(0)
	if base.F64_gt(fj, fk)|base.F64_lt(fj, fk) == 1 {
		goto ap
	}
	goto r
cg:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gd
	Fn989(m, b+2112, b+1232)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	goto ch
ci:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gt
	Fn2612(m, b+2144, b+1152, 69336, 1478744)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gz
	Fn1682(m, b+2208, b+1136, b+1120, b+1104)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto am
ap:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	Fn2612(m, b+2160, b+1056, 69336, 1327904)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gr
	Fn1682(m, b+2192, b+1040, b+1024, b+1008)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto an
cj:
	if bu == 0 {
		goto r
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gk
	kh = Fn2487(m, b+1072)
	a = m.M
	if kh == 0 {
		goto r
	}
	goto ap
bS:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gT
	Fn2612(m, b+2112, b+928, 31232, 1478816)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bB
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gV
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bE
	Fn1689(m, b+2112, b+912, b+896, b+880, b+864)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gX
	goto bT
bF:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		eY = 0
		goto ck
	}
	fl = float64(4.294967296e+09)
	bd = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), fl)), j)
	if base.F64_lt(bd, float64(0)) != 0 {
		goto cl
	}
	fm = bd
cm:
	eY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fm))
ck:
	eZ = eY
	goto bG
cl:
	fm = base.F64_add(bd, fl)
	goto cm
ag:
	if g == 1 {
		l = d
		goto cn
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g9
	Fn1001(m, b+2112, b+736)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	mb = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	l = mb
cn:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto co
	}
	e2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
cp:
	if g != 1 {
		goto aq
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e2&4194048)) != 0 {
		goto aq
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2320)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bI
	fr = *(*float64)(unsafe.Add(a, uint32(e)+2312))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = fr
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2336)))
	mc = *(*float64)(unsafe.Add(a, uint32(e)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = mc
	bK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bJ
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	Fn1693(m, b+2240, b+720, b+704)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if bI == 1 {
		fs = fr
		goto cq
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hc
	Fn1001(m, b+2112, b+688)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	md = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	fs = md
cq:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if hd == 1 {
		e3 = b + 2240
		goto cr
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hf
	Fn1001(m, b+2016, b+672)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	e3 = b + 2016
cr:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	me = *(*float64)(unsafe.Add(a, uint32(e3)))
	ft = base.F64_sub(fs, me)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ft
	bf = ft
	goto ah
co:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		e1 = 0
		goto cs
	}
	fp = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), fp)), l)
	if base.F64_lt(be, float64(0)) != 0 {
		goto ct
	}
	fq = be
cu:
	e1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fq))
cs:
	e2 = e1
	goto cp
ct:
	fq = base.F64_add(be, fp)
	goto cu
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	bf = float64(0)
	goto ah
bL:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hR
	Fn2612(m, b+2112, b+624, 69336, 1480040)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hT
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = -2190227162529792
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cP = cO + -1
	if 3 < uint64(cP) {
		goto s
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cv
	}
	cQ = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(cQ) {
		goto cw
	}
	cR = cQ
cx:
	aD = cR
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aD
	H = *(*float64)(unsafe.Add(a, uint32(l5)))
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cT = cS + -1
	if 3 < uint64(cT) {
		goto t
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto cy
	}
	cU = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(cU) {
		goto cz
	}
	cV = cU
cA:
	aE = cV
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aE
	cW = g + -1
	if 3 < uint64(cW) {
		goto u
	}
	switch base.I32_wrap_i64(cW) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto cB
	}
	cX = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(cX) {
		goto cC
	}
	cY = cX
cD:
	aF = cY
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aF
	I = *(*float64)(unsafe.Add(a, uint32(l6)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	c0 = cZ + -1
	if 3 < uint64(c0) {
		goto v
	}
	switch base.I32_wrap_i64(c0) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto cE
	}
	c1 = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(c1) {
		goto cF
	}
	c2 = c1
cG:
	aG = c2
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aG
	J = *(*float64)(unsafe.Add(a, uint32(l7)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	c4 = c3 + -1
	if 3 < uint64(c4) {
		goto w
	}
	switch base.I32_wrap_i64(c4) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto cH
	}
	c5 = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(c5) {
		goto cI
	}
	c6 = c5
cJ:
	aH = c6
av:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aH
	K = *(*float64)(unsafe.Add(a, uint32(l8)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	c8 = c7 + -1
	if 3 < uint64(c8) {
		goto x
	}
	switch base.I32_wrap_i64(c8) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto cK
	}
	c9 = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(c9) {
		goto cL
	}
	da = c9
cM:
	aI = da
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aI
	L = *(*float64)(unsafe.Add(a, uint32(l10)))
	db = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	dc = db + -1
	if 3 < uint64(dc) {
		goto y
	}
	switch base.I32_wrap_i64(dc) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto cN
	}
	dd = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(dd) {
		goto cO
	}
	de = dd
cP:
	aJ = de
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aJ
	N = *(*float64)(unsafe.Add(a, uint32(l11)))
	df = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	dg = df + -1
	if 3 < uint64(dg) {
		goto z
	}
	switch base.I32_wrap_i64(dg) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto cQ
	}
	dh = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(dh) {
		goto cR
	}
	di = dh
cS:
	aK = di
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aK
	O = *(*float64)(unsafe.Add(a, uint32(l12)))
	dj = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	dk = dj + -1
	if 3 < uint64(dk) {
		goto A
	}
	switch base.I32_wrap_i64(dk) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto cT
	}
	dl = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(dl) {
		goto cU
	}
	dm = dl
cV:
	aL = dm
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aL
	P = *(*float64)(unsafe.Add(a, uint32(l13)))
	dn = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	do = dn + -1
	if 3 < uint64(do) {
		goto B
	}
	switch base.I32_wrap_i64(do) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto cW
	}
	dp = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(dp) {
		goto cX
	}
	dq = dp
cY:
	aM = dq
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aM
	Q = *(*float64)(unsafe.Add(a, uint32(l14)))
	dr = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	ds = dr + -1
	if 3 < uint64(ds) {
		goto C
	}
	switch base.I32_wrap_i64(ds) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto cZ
	}
	dt = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(dt) {
		goto c0
	}
	du = dt
c1:
	aN = du
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aN
	R = *(*float64)(unsafe.Add(a, uint32(l15)))
	dv = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	dw = dv + -1
	if 3 < uint64(dw) {
		goto D
	}
	switch base.I32_wrap_i64(dw) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto c2
	}
	dx = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(dx) {
		goto c3
	}
	dy = dx
c4:
	aO = dy
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aO
	S = *(*float64)(unsafe.Add(a, uint32(l16)))
	dz = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	dA = dz + -1
	if 3 < uint64(dA) {
		goto E
	}
	switch base.I32_wrap_i64(dA) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto c5
	}
	dB = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(dB) {
		goto c6
	}
	dC = dB
c7:
	aP = dC
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aP
	T = *(*float64)(unsafe.Add(a, uint32(l17)))
	dD = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	dE = dD + -1
	if 3 < uint64(dE) {
		goto F
	}
	switch base.I32_wrap_i64(dE) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto c8
	}
	dF = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(dF) {
		goto c9
	}
	dG = dF
da:
	aQ = dG
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aQ
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = id
	Fn1718(m, b+2112, b+608, b+592, b+576, 16, b+1664)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ig
	goto bO
ai:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	Fn2612(m, b+2112, b+528, 69336, 1359152)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bR
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = -2190227162529792
	t = *(*float64)(unsafe.Add(a, uint32(l4)))
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bV = bU + -1
	if 3 < uint64(bV) {
		goto G
	}
	switch base.I32_wrap_i64(bV) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto db
	}
	bW = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(bW) {
		goto dc
	}
	bX = bW
dd:
	ap = bX
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	u = *(*float64)(unsafe.Add(a, uint32(l5)))
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bZ = bY + -1
	if 3 < uint64(bZ) {
		goto H
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto de
	}
	b0 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(b0) {
		goto df
	}
	b1 = b0
dg:
	aq = b1
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aq
	b2 = g + -1
	if 3 < uint64(b2) {
		goto I
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto dh
	}
	b3 = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(b3) {
		goto di
	}
	b4 = b3
dj:
	ar = b4
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ar
	v = *(*float64)(unsafe.Add(a, uint32(l6)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto J
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto dk
	}
	b7 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(b7) {
		goto dl
	}
	b8 = b7
dm:
	as = b8
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = as
	w = *(*float64)(unsafe.Add(a, uint32(l7)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ca = b9 + -1
	if 3 < uint64(ca) {
		goto K
	}
	switch base.I32_wrap_i64(ca) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto dn
	}
	cb = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(cb) {
		goto do
	}
	cc = cb
dp:
	at = cc
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = at
	x = *(*float64)(unsafe.Add(a, uint32(l8)))
	cd = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	ce = cd + -1
	if 3 < uint64(ce) {
		goto L
	}
	switch base.I32_wrap_i64(ce) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto dq
	}
	cf = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(cf) {
		goto dr
	}
	cg = cf
ds:
	au = cg
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = au
	y = *(*float64)(unsafe.Add(a, uint32(l10)))
	ch = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	ci = ch + -1
	if 3 < uint64(ci) {
		goto M
	}
	switch base.I32_wrap_i64(ci) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto dt
	}
	cj = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(cj) {
		goto du
	}
	ck = cj
dv:
	av = ck
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = av
	z = *(*float64)(unsafe.Add(a, uint32(l11)))
	cl = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	cm = cl + -1
	if 3 < uint64(cm) {
		goto N
	}
	switch base.I32_wrap_i64(cm) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto dw
	}
	cn = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(cn) {
		goto dx
	}
	co = cn
dy:
	aw = co
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aw
	A = *(*float64)(unsafe.Add(a, uint32(l12)))
	cp = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	cq = cp + -1
	if 3 < uint64(cq) {
		goto O
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto dz
	}
	cr = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(cr) {
		goto dA
	}
	cs = cr
dB:
	ax = cs
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ax
	B = *(*float64)(unsafe.Add(a, uint32(l13)))
	ct = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	cu = ct + -1
	if 3 < uint64(cu) {
		goto P
	}
	switch base.I32_wrap_i64(cu) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto dC
	}
	cv = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(cv) {
		goto dD
	}
	cw = cv
dE:
	ay = cw
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ay
	C = *(*float64)(unsafe.Add(a, uint32(l14)))
	cx = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto Q
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto dF
	}
	cz = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(cz) {
		goto dG
	}
	cA = cz
dH:
	az = cA
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = az
	D = *(*float64)(unsafe.Add(a, uint32(l15)))
	cB = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	cC = cB + -1
	if 3 < uint64(cC) {
		goto R
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto dI
	}
	cD = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(cD) {
		goto dJ
	}
	cE = cD
dK:
	aA = cE
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aA
	E = *(*float64)(unsafe.Add(a, uint32(l16)))
	cF = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	cG = cF + -1
	if 3 < uint64(cG) {
		goto S
	}
	switch base.I32_wrap_i64(cG) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto dL
	}
	cH = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(cH) {
		goto dM
	}
	cI = cH
dN:
	aB = cI
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aB
	F = *(*float64)(unsafe.Add(a, uint32(l17)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	cK = cJ + -1
	if 3 < uint64(cK) {
		goto T
	}
	switch base.I32_wrap_i64(cK) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto dO
	}
	cL = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(cL) {
		goto dP
	}
	cM = cL
dQ:
	aC = cM
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aC
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hN
	Fn1718(m, b+2112, b+512, b+496, b+480, 16, b+1840)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hP
	goto bN
bM:
	if bO == 0 {
		goto aj
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ht
	kH = Fn2487(m, b+544)
	a = m.M
	if kH == 0 {
		goto aj
	}
	goto ai
G:
	ap = bU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto aF
db:
	if base.F64_ge(t, float64(0)) == 0 {
		goto dR
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto G
	}
dR:
	hu = Fn2603(m, t)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	ap = hu
	goto aF
dc:
	bX = 9221120237041090560
	goto dd
H:
	aq = bY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aG
de:
	if base.F64_ge(u, float64(0)) == 0 {
		goto dS
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto H
	}
dS:
	hv = Fn2603(m, u)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	aq = hv
	goto aG
df:
	b1 = 9221120237041090560
	goto dg
I:
	ar = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto aH
dh:
	if base.F64_ge(d, float64(0)) == 0 {
		goto dT
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto I
	}
dT:
	hw = Fn2603(m, d)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	ar = hw
	goto aH
di:
	b4 = 9221120237041090560
	goto dj
J:
	as = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto aI
dk:
	if base.F64_ge(v, float64(0)) == 0 {
		goto dU
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto J
	}
dU:
	hx = Fn2603(m, v)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	as = hx
	goto aI
dl:
	b8 = 9221120237041090560
	goto dm
K:
	at = b9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto aJ
dn:
	if base.F64_ge(w, float64(0)) == 0 {
		goto dV
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto K
	}
dV:
	hy = Fn2603(m, w)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	at = hy
	goto aJ
do:
	cc = 9221120237041090560
	goto dp
L:
	au = cd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto aK
dq:
	if base.F64_ge(x, float64(0)) == 0 {
		goto dW
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto L
	}
dW:
	hz = Fn2603(m, x)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	au = hz
	goto aK
dr:
	cg = 9221120237041090560
	goto ds
M:
	av = ch<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto aL
dt:
	if base.F64_ge(y, float64(0)) == 0 {
		goto dX
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto M
	}
dX:
	hA = Fn2603(m, y)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	av = hA
	goto aL
du:
	ck = 9221120237041090560
	goto dv
N:
	aw = cl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto aM
dw:
	if base.F64_ge(z, float64(0)) == 0 {
		goto dY
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto N
	}
dY:
	hB = Fn2603(m, z)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	aw = hB
	goto aM
dx:
	co = 9221120237041090560
	goto dy
O:
	ax = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto aN
dz:
	if base.F64_ge(A, float64(0)) == 0 {
		goto dZ
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto O
	}
dZ:
	hC = Fn2603(m, A)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	ax = hC
	goto aN
dA:
	cs = 9221120237041090560
	goto dB
P:
	ay = ct<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aO
dC:
	if base.F64_ge(B, float64(0)) == 0 {
		goto d0
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto P
	}
d0:
	hD = Fn2603(m, B)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	ay = hD
	goto aO
dD:
	cw = 9221120237041090560
	goto dE
Q:
	az = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto aP
dF:
	if base.F64_ge(C, float64(0)) == 0 {
		goto d1
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto Q
	}
d1:
	hE = Fn2603(m, C)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	az = hE
	goto aP
dG:
	cA = 9221120237041090560
	goto dH
R:
	aA = cB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto aQ
dI:
	if base.F64_ge(D, float64(0)) == 0 {
		goto d2
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto R
	}
d2:
	hF = Fn2603(m, D)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	aA = hF
	goto aQ
dJ:
	cE = 9221120237041090560
	goto dK
S:
	aB = cF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto aR
dL:
	if base.F64_ge(E, float64(0)) == 0 {
		goto d3
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto S
	}
d3:
	hG = Fn2603(m, E)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	aB = hG
	goto aR
dM:
	cI = 9221120237041090560
	goto dN
T:
	aC = cJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto aS
dO:
	if base.F64_ge(F, float64(0)) == 0 {
		goto d4
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto T
	}
d4:
	hH = Fn2603(m, F)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	aC = hH
	goto aS
dP:
	cM = 9221120237041090560
	goto dQ
s:
	aD = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto ar
cv:
	if base.F64_ge(G, float64(0)) == 0 {
		goto d5
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto s
	}
d5:
	hU = Fn2603(m, G)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	aD = hU
	goto ar
cw:
	cR = 9221120237041090560
	goto cx
t:
	aE = cS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto as
cy:
	if base.F64_ge(H, float64(0)) == 0 {
		goto d6
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto t
	}
d6:
	hV = Fn2603(m, H)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	aE = hV
	goto as
cz:
	cV = 9221120237041090560
	goto cA
u:
	aF = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto at
cB:
	if base.F64_ge(d, float64(0)) == 0 {
		goto d7
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto u
	}
d7:
	hW = Fn2603(m, d)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	aF = hW
	goto at
cC:
	cY = 9221120237041090560
	goto cD
v:
	aG = cZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto au
cE:
	if base.F64_ge(I, float64(0)) == 0 {
		goto d8
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto v
	}
d8:
	hX = Fn2603(m, I)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	aG = hX
	goto au
cF:
	c2 = 9221120237041090560
	goto cG
w:
	aH = c3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto av
cH:
	if base.F64_ge(J, float64(0)) == 0 {
		goto d9
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto w
	}
d9:
	hY = Fn2603(m, J)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	aH = hY
	goto av
cI:
	c6 = 9221120237041090560
	goto cJ
x:
	aI = c7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto aw
cK:
	if base.F64_ge(K, float64(0)) == 0 {
		goto ea
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto x
	}
ea:
	hZ = Fn2603(m, K)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	aI = hZ
	goto aw
cL:
	da = 9221120237041090560
	goto cM
y:
	aJ = db<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto ax
cN:
	if base.F64_ge(L, float64(0)) == 0 {
		goto eb
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto y
	}
eb:
	h0 = Fn2603(m, L)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	aJ = h0
	goto ax
cO:
	de = 9221120237041090560
	goto cP
z:
	aK = df<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto ay
cQ:
	if base.F64_ge(N, float64(0)) == 0 {
		goto ec
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto z
	}
ec:
	h1 = Fn2603(m, N)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	aK = h1
	goto ay
cR:
	di = 9221120237041090560
	goto cS
A:
	aL = dj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto az
cT:
	if base.F64_ge(O, float64(0)) == 0 {
		goto ed
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto A
	}
ed:
	h2 = Fn2603(m, O)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	aL = h2
	goto az
cU:
	dm = 9221120237041090560
	goto cV
B:
	aM = dn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto aA
cW:
	if base.F64_ge(P, float64(0)) == 0 {
		goto ee
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto B
	}
ee:
	h3 = Fn2603(m, P)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	aM = h3
	goto aA
cX:
	dq = 9221120237041090560
	goto cY
C:
	aN = dr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Q)) | -2251799813685248
	goto aB
cZ:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto ef
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto C
	}
ef:
	h4 = Fn2603(m, Q)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	aN = h4
	goto aB
c0:
	du = 9221120237041090560
	goto c1
D:
	aO = dv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(R)) | -2251799813685248
	goto aC
c2:
	if base.F64_ge(R, float64(0)) == 0 {
		goto eg
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto D
	}
eg:
	h5 = Fn2603(m, R)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	aO = h5
	goto aC
c3:
	dy = 9221120237041090560
	goto c4
E:
	aP = dz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto aD
c5:
	if base.F64_ge(S, float64(0)) == 0 {
		goto eh
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto E
	}
eh:
	h6 = Fn2603(m, S)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	aP = h6
	goto aD
c6:
	dC = 9221120237041090560
	goto c7
F:
	aQ = dD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto aE
c8:
	if base.F64_ge(T, float64(0)) == 0 {
		goto ei
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto F
	}
ei:
	h7 = Fn2603(m, T)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	aQ = h7
	goto aE
c9:
	dG = 9221120237041090560
	goto da
bP:
	Fn2501(m, 42, 67560)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if dK == 0 {
		a9 = e9
		goto ak
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i5
	ly = Fn2487(m, b+112)
	a = m.M
	a9 = base.B2i32(ly == 0)
	goto ak
bR:
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dM
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
	goto p
d:
	aR = dN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto U
a4:
	if base.F64_ge(U, float64(0)) == 0 {
		goto ej
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto d
	}
ej:
	jg = Fn2603(m, U)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	aR = jg
	goto U
a5:
	dQ = 9221120237041090560
	goto a6
e:
	aS = dR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto V
a7:
	if base.F64_ge(V, float64(0)) == 0 {
		goto ek
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto e
	}
ek:
	jh = Fn2603(m, V)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	aS = jh
	goto V
a8:
	dU = 9221120237041090560
	goto a9
f:
	aT = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto W
ba:
	if base.F64_ge(d, float64(0)) == 0 {
		goto el
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
el:
	ji = Fn2603(m, d)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	aT = ji
	goto W
bb:
	dX = 9221120237041090560
	goto bc
g:
	aU = dY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto X
bd:
	if base.F64_ge(W, float64(0)) == 0 {
		goto em
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto g
	}
em:
	jj = Fn2603(m, W)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	aU = jj
	goto X
be:
	d1 = 9221120237041090560
	goto bf
h:
	aV = d2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto Y
bg:
	if base.F64_ge(X, float64(0)) == 0 {
		goto en
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto h
	}
en:
	jk = Fn2603(m, X)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	aV = jk
	goto Y
bh:
	d5 = 9221120237041090560
	goto bi
i:
	aW = d6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto Z
bj:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto eo
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto i
	}
eo:
	jl = Fn2603(m, Y)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	aW = jl
	goto Z
bk:
	d9 = 9221120237041090560
	goto bl
j:
	aX = ea<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto aa
bm:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto ep
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto j
	}
ep:
	jm = Fn2603(m, Z)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	aX = jm
	goto aa
bn:
	ed = 9221120237041090560
	goto bo
k:
	aY = ee<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto ab
bp:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto eq
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto k
	}
eq:
	jn = Fn2603(m, aa)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	aY = jn
	goto ab
bq:
	eh = 9221120237041090560
	goto br
l:
	aZ = ei<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto ac
bs:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto er
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto l
	}
er:
	jo = Fn2603(m, ab)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	aZ = jo
	goto ac
bt:
	el = 9221120237041090560
	goto bu
m:
	a0 = em<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto ad
bv:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto es
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto m
	}
es:
	jp = Fn2603(m, ac)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	a0 = jp
	goto ad
bw:
	ep = 9221120237041090560
	goto bx
n:
	a1 = eq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto ae
by:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto et
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto n
	}
et:
	jq = Fn2603(m, ad)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	a1 = jq
	goto ae
bz:
	et = 9221120237041090560
	goto bA
o:
	a2 = eu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	goto af
bB:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto eu
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto o
	}
eu:
	jr = Fn2603(m, ae)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	a2 = jr
	goto af
bC:
	ex = 9221120237041090560
	goto bD
bE:
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	*(*int64)(unsafe.Add(a, uint32(l0))) = ey
	goto p
}
func Fn521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, ad, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var ae, af, ag, dZ, d0, ah, ai, aj, d1, d2, ak, al, am, an, ao, ap int64
	var aq, ar, as, d3, d4, at, au, av, d5, d6, aw, ax, ay, d7, d8, az int64
	var aA, aB, aC, aD, d9, ea, aE, aF, aG, eb, ec, aH, aI, aJ, aK, aL int64
	var ed, ee, ef, eg, aM, eh, ei, ej, aN, ek, el, em, en, P, eo, ep int64
	var eq, aO, aP, aQ, er, es, et, eu, ev, ew, ex, ey, ez, aR, aS, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, aT, aU, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, aV, eU, aW, aX, eV, eW, aY, aZ, a0, a1, eX int64
	var eY, a2, eZ, e0, e1, a3, a4, e2, e3, e4, e5, e6, e7, a5, a6, a7 int64
	var a8, e8, e9, fa, fb, fc, fd, a9, ba, fe, ff, bb, bc, n, fg, fh int64
	var fi, fj, bd, be, fk, fl, fm, fn, fo, fp, fq, fr, o, bf, fs, ft int64
	var fu, fv, Q, fw, fx, bg, fy, bh, fz, fA, bi, p, bj, bk, fB, fC int64
	var fD, fE, bl, fF, fG, fH, bm, k, bn, bo, fI, fJ, fK, fL, fM, fN int64
	var fO, R, fP, fQ, fR, fS, fT, bp, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, gT, gU, gV, bq, br, bs, bt, bu, bv, bw, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, bx, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, by, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int64
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, bz, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int64
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int64
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int64
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var k4, bA, bB, k5, k6, bC int64
	var k7, b, bD, bE, S, q, k8, k9, la, lb, c, lc, r, bF, bG, ld int32
	var bH, le, bI, T, lf, lg, bJ, lh, li, e, lj, lk, ll, h, d, lm int32
	var bK, ln, bL, bM, lo, lp, lq, lr, ls, lt, bN, lu, bO, bP, lv, lw int32
	var lx, ly, lz, lA, bQ, lB, bR, bS, lC, lD, lE, lF, lG, lH, bT, lI int32
	var bU, bV, lJ, lK, lL, lM, lN, lO, bW, lP, bX, bY, lQ, lR, lS, lT int32
	var lU, lV, bZ, lW, b0, b1, lX, lY, lZ, l3, l4, l5, b2, l6, b3, b4 int32
	var l7, l8, l9, ma, b5, mb, b6, b7, mc, md, me, mf, b8, mg, b9, ca int32
	var mh, mi, mj, mk, ml, mm, mn, cb, mo, cc, cd, mp, mq, mr, ms, ce int32
	var mt, cf, cg, mu, mv, mw, mx, ch, my, ci, cj, mz, mA, mB, mC, mD int32
	var ck, mE, cl, cm, mF, mG, mH, mI, cn, mJ, co, cp, mK, mL, mM, mN int32
	var mO, cq, mP, cr, cs, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, ct int32
	var m0, cu, cv, U, s, m1, m2, m3, m4, t, m5, m6, u, cw, cx, cy int32
	var j, m7, m8, cz, m9, na, nb, nc, cA, nd, cB, cC, ne, nf, ng, nh int32
	var cD, ni, cE, cF, nj, nk, cG, nl, cH, cI, V, v, nm, nn, no, np int32
	var w, nq, nr, x, cJ, cK, cL, ns, cM, nt, cN, cO, nu, nv, nw, nx int32
	var ny, cP, nz, cQ, cR, W, y, nA, nB, nC, nD, z, nE, nF, A, cS int32
	var cT, cU, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT int32
	var nU, nV, nW, nX, cV, nY, cW, cX, X, B, nZ, n0, n1, n2, C, n3 int32
	var n4, D, cY, cZ, c0, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, c1 int32
	var of, c2, c3, og, oh, c4, oi, c5, c6, Y, E, oj, ok, ol, om, F int32
	var on, oo, G, c7, c8, c9, H, da, op, db, oq, or, os, ot, dc, ou int32
	var dd, de, ov, ow, ox, oy, oz, oA, df, oB, dg, dh, oC, oD, oE, oF int32
	var di, oG, dj, dk, oH, oI, oJ, dl, l, oK, oL, g, dm, Z, oM, oN int32
	var oO, dn, oP, oQ, oR, oS, oT, oU, do, oV, dp, dq, oW, oX, oY, oZ int32
	var o0, o1, o2, o3, o4, o5, dr, o6, ds, dt, aa, I, o7, o8, o9, pa int32
	var J, pb, pc, K, du, dv, dw, i, pd, pe, pf, dx, pg, ph, pi, pj int32
	var pk, pl, pm, pn, po, pp, pq, pr, ps, pt, dy, pu, dz, dA, ab, L int32
	var pv, pw, px, py, N, pz, pA, O, dB, dC, dD, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV int32
	var pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd int32
	var re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt int32
	var ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ int32
	var rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ int32
	var r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb int32
	var sc, sd, se, sf, sg, sh, si, sj, dE, dF, sk, sl, sm, sn, so, sp float64
	var sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, dG, ac, dH, dI, sB float64
	var dJ, dK, sC, sD, sE, sF, sG, sH float64
	f = 0
	k7 = m.G0
	b = k7 - 3264
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[13]))))
	S = bD * 12
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	k8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	if uint32(k8) <= uint32(q) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14]))) = q + bE
	k9 = *(*int32)(unsafe.Add(a, _consts[16]))
	la = 37
	*(*uint8)(unsafe.Add(a, uint32(k9+int32(uint32(q)>>4)))) = uint8(la)
	c = q
B:
	lc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lc+c))) = 0
	r = c + 32
	bF = 0
C:
	bG = 0
	ld = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = ld + r
	*(*uint8)(unsafe.Add(a, uint32(bH+-16))) = uint8(bG)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(bH+-24))) = ad
	le = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = le + r
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(bI+-8))) = ad
	T = bF + 2
	if 22 != T {
		r = r + 32
		bF = T
		goto C
	}
	lf = 0
	lg = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = lg + c + T<<4
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ)+16)) = uint8(lf)
	lh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lh+c)+4)) = 23
	li = 0
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	lj = Fn2579(m, e+18, li)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ll = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + h
	lm = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(lm)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(lj)
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	if bK == ll {
		goto q
	}
	if uint32(c) < uint32(bK) {
		goto D
	}
	ln = *(*int32)(unsafe.Add(a, _consts[8]))
	bL = int32(uint32(c) >> 5)
	bM = ln + bL&134217472 + bL&224
	dL = *(*int64)(unsafe.Add(a, uint32(bM)))
	dM = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	if dL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dM^-1) == 0 {
		goto q
	}
D:
	lo = *(*int32)(unsafe.Add(a, _consts[9]))
	lp = 1
	*(*uint8)(unsafe.Add(a, uint32(lo+int32(uint32(c)>>9)))) = uint8(lp)
q:
	lq = Fn2579(m, e+21, c)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	ls = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(ls)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(lq)
	lt = 0
	bN = *(*int32)(unsafe.Add(a, _consts[7]))
	if bN == lt {
		goto r
	}
	if uint32(c) < uint32(bN) {
		goto E
	}
	lu = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = int32(uint32(c) >> 5)
	bP = lu + bO&134217472 + bO&224
	dN = *(*int64)(unsafe.Add(a, uint32(bP)))
	dO = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if dN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dO^-1) == 0 {
		goto r
	}
E:
	lv = *(*int32)(unsafe.Add(a, _consts[9]))
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(c)>>9)))) = uint8(lw)
r:
	lx = Fn2579(m, e+28, c)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(lz)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(lx)
	lA = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if bQ == lA {
		goto s
	}
	if uint32(c) < uint32(bQ) {
		goto F
	}
	lB = *(*int32)(unsafe.Add(a, _consts[8]))
	bR = int32(uint32(c) >> 5)
	bS = lB + bR&134217472 + bR&224
	dP = *(*int64)(unsafe.Add(a, uint32(bS)))
	dQ = *(*int64)(unsafe.Add(a, uint32(bS)+16))
	if dP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dQ^-1) == 0 {
		goto s
	}
F:
	lC = *(*int32)(unsafe.Add(a, _consts[9]))
	lD = 1
	*(*uint8)(unsafe.Add(a, uint32(lC+int32(uint32(c)>>9)))) = uint8(lD)
s:
	lE = Fn2579(m, e+30, c)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	lG = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(lG)
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = base.F64_convert_i32_u(lE)
	lH = 0
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	if bT == lH {
		goto t
	}
	if uint32(c) < uint32(bT) {
		goto G
	}
	lI = *(*int32)(unsafe.Add(a, _consts[8]))
	bU = int32(uint32(c) >> 5)
	bV = lI + bU&134217472 + bU&224
	dR = *(*int64)(unsafe.Add(a, uint32(bV)))
	dS = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	if dR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dS^-1) == 0 {
		goto t
	}
G:
	lJ = *(*int32)(unsafe.Add(a, _consts[9]))
	lK = 1
	*(*uint8)(unsafe.Add(a, uint32(lJ+int32(uint32(c)>>9)))) = uint8(lK)
t:
	lL = Fn2579(m, e+32, 0)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(lN)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = base.F64_convert_i32_u(lL)
	lO = 0
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	if bW == lO {
		goto u
	}
	if uint32(c) < uint32(bW) {
		goto H
	}
	lP = *(*int32)(unsafe.Add(a, _consts[8]))
	bX = int32(uint32(c) >> 5)
	bY = lP + bX&134217472 + bX&224
	dT = *(*int64)(unsafe.Add(a, uint32(bY)))
	dU = *(*int64)(unsafe.Add(a, uint32(bY)+16))
	if dT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dU^-1) == 0 {
		goto u
	}
H:
	lQ = *(*int32)(unsafe.Add(a, _consts[9]))
	lR = 1
	*(*uint8)(unsafe.Add(a, uint32(lQ+int32(uint32(c)>>9)))) = uint8(lR)
u:
	lS = Fn2579(m, e+36, c)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(lU)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(lS)
	lV = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	if bZ == lV {
		goto v
	}
	if uint32(c) < uint32(bZ) {
		goto I
	}
	lW = *(*int32)(unsafe.Add(a, _consts[8]))
	b0 = int32(uint32(c) >> 5)
	b1 = lW + b0&134217472 + b0&224
	dV = *(*int64)(unsafe.Add(a, uint32(b1)))
	dW = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	if dV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dW^-1) == 0 {
		goto v
	}
I:
	lX = *(*int32)(unsafe.Add(a, _consts[9]))
	lY = 1
	*(*uint8)(unsafe.Add(a, uint32(lX+int32(uint32(c)>>9)))) = uint8(lY)
v:
	lZ = Fn2579(m, e+37, c)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	l4 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(l4)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(lZ)
	l5 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b2 == l5 {
		goto w
	}
	if uint32(c) < uint32(b2) {
		goto J
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[8]))
	b3 = int32(uint32(c) >> 5)
	b4 = l6 + b3&134217472 + b3&224
	dX = *(*int64)(unsafe.Add(a, uint32(b4)))
	dY = *(*int64)(unsafe.Add(a, uint32(b4)+16))
	if dX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dY^-1) == 0 {
		goto w
	}
J:
	l7 = *(*int32)(unsafe.Add(a, _consts[9]))
	l8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(c)>>9)))) = uint8(l8)
w:
	ae = 4679347764977467392
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = af
	Fn1437(m, b+2992, b+2432)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	sc = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = sc
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto c
	}
	ma = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b5 == ma {
		goto c
	}
	if uint32(c) < uint32(b5) {
		goto K
	}
	mb = *(*int32)(unsafe.Add(a, _consts[8]))
	b6 = int32(uint32(c) >> 5)
	b7 = mb + b6&134217472 + b6&224
	dZ = *(*int64)(unsafe.Add(a, uint32(b7)))
	d0 = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if dZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d0^-1) == 0 {
		goto c
	}
K:
	mc = *(*int32)(unsafe.Add(a, _consts[9]))
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(mc+int32(uint32(c)>>9)))) = uint8(md)
c:
	ah = 4679349964000722944
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ai
	Fn1437(m, b+2992, b+2416)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	sd = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = sd
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto d
	}
	mf = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b8 == mf {
		goto d
	}
	if uint32(c) < uint32(b8) {
		goto L
	}
	mg = *(*int32)(unsafe.Add(a, _consts[8]))
	b9 = int32(uint32(c) >> 5)
	ca = mg + b9&134217472 + b9&224
	d1 = *(*int64)(unsafe.Add(a, uint32(ca)))
	d2 = *(*int64)(unsafe.Add(a, uint32(ca)+16))
	if d1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d2^-1) == 0 {
		goto d
	}
L:
	mh = *(*int32)(unsafe.Add(a, _consts[9]))
	mi = 1
	*(*uint8)(unsafe.Add(a, uint32(mh+int32(uint32(c)>>9)))) = uint8(mi)
d:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ak
	al = 4679351063512350720
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ak
	Fn1437(m, b+3248, b+2400)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = am
	an = 4679352712779792384
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = am
	Fn1437(m, b+3232, b+2384)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ao
	ap = 4679354362047234048
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ao
	Fn1437(m, b+3216, b+2368)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	aq = 4679356011314675712
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ar
	Fn1437(m, b+2992, b+2352)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	se = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	as = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = se
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto e
	}
	mn = 0
	cb = *(*int32)(unsafe.Add(a, _consts[7]))
	if cb == mn {
		goto e
	}
	if uint32(c) < uint32(cb) {
		goto M
	}
	mo = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = int32(uint32(c) >> 5)
	cd = mo + cc&134217472 + cc&224
	d3 = *(*int64)(unsafe.Add(a, uint32(cd)))
	d4 = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	if d3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d4^-1) == 0 {
		goto e
	}
M:
	mp = *(*int32)(unsafe.Add(a, _consts[9]))
	mq = 1
	*(*uint8)(unsafe.Add(a, uint32(mp+int32(uint32(c)>>9)))) = uint8(mq)
e:
	at = 4679357660582117376
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = au
	Fn1437(m, b+2992, b+2336)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	sf = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	av = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = sf
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto f
	}
	ms = 0
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	if ce == ms {
		goto f
	}
	if uint32(c) < uint32(ce) {
		goto N
	}
	mt = *(*int32)(unsafe.Add(a, _consts[8]))
	cf = int32(uint32(c) >> 5)
	cg = mt + cf&134217472 + cf&224
	d5 = *(*int64)(unsafe.Add(a, uint32(cg)))
	d6 = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	if d5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d6^-1) == 0 {
		goto f
	}
N:
	mu = *(*int32)(unsafe.Add(a, _consts[9]))
	mv = 1
	*(*uint8)(unsafe.Add(a, uint32(mu+int32(uint32(c)>>9)))) = uint8(mv)
f:
	aw = 4679359309849559040
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ax
	Fn1437(m, b+2992, b+2320)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	sg = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = sg
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto g
	}
	mx = 0
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	if ch == mx {
		goto g
	}
	if uint32(c) < uint32(ch) {
		goto O
	}
	my = *(*int32)(unsafe.Add(a, _consts[8]))
	ci = int32(uint32(c) >> 5)
	cj = my + ci&134217472 + ci&224
	d7 = *(*int64)(unsafe.Add(a, uint32(cj)))
	d8 = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	if d7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d8^-1) == 0 {
		goto g
	}
O:
	mz = *(*int32)(unsafe.Add(a, _consts[9]))
	mA = 1
	*(*uint8)(unsafe.Add(a, uint32(mz+int32(uint32(c)>>9)))) = uint8(mA)
g:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = az
	aA = 4679360959117000704
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = az
	Fn1437(m, b+3200, b+2304)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	aB = 4679362608384442368
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aC
	Fn1437(m, b+2992, b+2288)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	sh = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = sh
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto h
	}
	mD = 0
	ck = *(*int32)(unsafe.Add(a, _consts[7]))
	if ck == mD {
		goto h
	}
	if uint32(c) < uint32(ck) {
		goto P
	}
	mE = *(*int32)(unsafe.Add(a, _consts[8]))
	cl = int32(uint32(c) >> 5)
	cm = mE + cl&134217472 + cl&224
	d9 = *(*int64)(unsafe.Add(a, uint32(cm)))
	ea = *(*int64)(unsafe.Add(a, uint32(cm)+16))
	if d9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ea^-1) == 0 {
		goto h
	}
P:
	mF = *(*int32)(unsafe.Add(a, _consts[9]))
	mG = 1
	*(*uint8)(unsafe.Add(a, uint32(mF+int32(uint32(c)>>9)))) = uint8(mG)
h:
	aE = 4679363707896070144
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aF
	Fn1437(m, b+2992, b+2272)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	si = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = si
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto i
	}
	mI = 0
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	if cn == mI {
		goto i
	}
	if uint32(c) < uint32(cn) {
		goto Q
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[8]))
	co = int32(uint32(c) >> 5)
	cp = mJ + co&134217472 + co&224
	eb = *(*int64)(unsafe.Add(a, uint32(cp)))
	ec = *(*int64)(unsafe.Add(a, uint32(cp)+16))
	if eb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ec^-1) == 0 {
		goto i
	}
Q:
	mK = *(*int32)(unsafe.Add(a, _consts[9]))
	mL = 1
	*(*uint8)(unsafe.Add(a, uint32(mK+int32(uint32(c)>>9)))) = uint8(mL)
i:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aH
	aI = 4679364807407697920
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aH
	Fn1437(m, b+3184, b+2256)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aJ
	aK = 4679366456675139584
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aJ
	Fn1437(m, b+3168, b+2240)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	sj = *(*float64)(unsafe.Add(a, _consts[23]))
	aL = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = sj
	if uint32(base.I32_wrap_i64(aL)) < 3 {
		goto j
	}
	mO = 0
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	if cq == mO {
		goto j
	}
	if uint32(c) < uint32(cq) {
		goto R
	}
	mP = *(*int32)(unsafe.Add(a, _consts[8]))
	cr = int32(uint32(c) >> 5)
	cs = mP + cr&134217472 + cr&224
	ed = *(*int64)(unsafe.Add(a, uint32(cs)))
	ee = *(*int64)(unsafe.Add(a, uint32(cs)+16))
	if ed&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ee^-1) == 0 {
		goto j
	}
R:
	mQ = *(*int32)(unsafe.Add(a, _consts[9]))
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(mQ+int32(uint32(c)>>9)))) = uint8(mR)
j:
	mS = Fn2579(m, e+9, 0)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(mS)
	mU = Fn2579(m, e+10, 0)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(mU)
	mW = Fn2579(m, e+11, 0)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	dE = base.F64_convert_i32_u(mW)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dE
	mY = Fn2579(m, e+12, 0)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	ct = b + 3104
	m0 = 4
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[13]))))
	U = cu * 12
	s = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	m1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	if uint32(m1) <= uint32(s) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))) = s + cv
	m2 = *(*int32)(unsafe.Add(a, _consts[16]))
	m3 = 7
	*(*uint8)(unsafe.Add(a, uint32(m2+int32(uint32(s)>>4)))) = uint8(m3)
	t = s
T:
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ct))) = base.F64_convert_i32_u(t)
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = m6 + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(m0)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(m5)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	cw = t + 16
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto U
	}
	cy = cx
V:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cy
	dF = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	j = h + base.I32_trunc_sat_f64_u(dF)
	sk = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = sk
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ef)
	sl = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = sl
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(eg)
	m7 = 1542
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(m7)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = dE
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = base.F64_convert_i32_u(mY)
	m8 = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(m8)
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if cz != 0 {
		goto W
	}
	m9 = Fn2581(m, 67496)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(m9)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aM
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ej
	Fn1456(m, b+2992, b+2224, 1052504, b+2208)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
X:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dF
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto k
	}
	nc = 0
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	if cA == nc {
		goto k
	}
	if uint32(c) < uint32(cA) {
		goto Y
	}
	nd = *(*int32)(unsafe.Add(a, _consts[8]))
	cB = int32(uint32(c) >> 5)
	cC = nd + cB&134217472 + cB&224
	ek = *(*int64)(unsafe.Add(a, uint32(cC)))
	el = *(*int64)(unsafe.Add(a, uint32(cC)+16))
	if ek&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(el^-1) == 0 {
		goto k
	}
Y:
	ne = *(*int32)(unsafe.Add(a, _consts[9]))
	nf = 1
	*(*uint8)(unsafe.Add(a, uint32(ne+int32(uint32(c)>>9)))) = uint8(nf)
k:
	ng = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(ng)
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = 4678295532349685760
	nh = 0
	cD = *(*int32)(unsafe.Add(a, _consts[7]))
	if cD == nh {
		goto x
	}
	if uint32(c) < uint32(cD) {
		goto Z
	}
	ni = *(*int32)(unsafe.Add(a, _consts[8]))
	cE = int32(uint32(c) >> 5)
	cF = ni + cE&134217472 + cE&224
	em = *(*int64)(unsafe.Add(a, uint32(cF)))
	en = *(*int64)(unsafe.Add(a, uint32(cF)+16))
	if em&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(en^-1) == 0 {
		goto x
	}
Z:
	nj = *(*int32)(unsafe.Add(a, _consts[9]))
	nk = 1
	*(*uint8)(unsafe.Add(a, uint32(nj+int32(uint32(c)>>9)))) = uint8(nk)
x:
	cG = b + 2992
	nl = 2
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cH<<1)+uint32(_consts[13]))))
	V = cH * 12
	v = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	nm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	if uint32(nm) <= uint32(v) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))) = v + cI
	nn = *(*int32)(unsafe.Add(a, _consts[16]))
	no = 7
	*(*uint8)(unsafe.Add(a, uint32(nn+int32(uint32(v)>>4)))) = uint8(no)
	w = v
ab:
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cG))) = base.F64_convert_i32_u(w)
	nq = 0
	nr = *(*int32)(unsafe.Add(a, _consts[0]))
	x = nr + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(nl)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(nq)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	cJ = w + 16
	cK = 2147483647
	if uint32(cJ) < uint32(cK) {
		goto ac
	}
	cL = cK
ad:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cL
	P = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = P
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eo
	sm = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = sm
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto l
	}
	ns = 0
	cM = *(*int32)(unsafe.Add(a, _consts[7]))
	if cM == ns {
		goto l
	}
	if uint32(c) < uint32(cM) {
		goto ae
	}
	nt = *(*int32)(unsafe.Add(a, _consts[8]))
	cN = int32(uint32(c) >> 5)
	cO = nt + cN&134217472 + cN&224
	ep = *(*int64)(unsafe.Add(a, uint32(cO)))
	eq = *(*int64)(unsafe.Add(a, uint32(cO)+16))
	if ep&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eq^-1) == 0 {
		goto l
	}
ae:
	nu = *(*int32)(unsafe.Add(a, _consts[9]))
	nv = 1
	*(*uint8)(unsafe.Add(a, uint32(nu+int32(uint32(c)>>9)))) = uint8(nv)
l:
	nw = Fn2579(m, e+13, c)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(nw)
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aO
	aP = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aQ
	er = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = er
	Fn1139(m, b+2992, b+2192, b+2176, 132808088)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = et
	cP = b + 2992
	nz = 2
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[13]))))
	W = cQ * 12
	y = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	nA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	if uint32(nA) <= uint32(y) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14]))) = y + cR
	nB = *(*int32)(unsafe.Add(a, _consts[16]))
	nC = 7
	*(*uint8)(unsafe.Add(a, uint32(nB+int32(uint32(y)>>4)))) = uint8(nC)
	z = y
ag:
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cP))) = base.F64_convert_i32_u(z)
	nE = 0
	nF = *(*int32)(unsafe.Add(a, _consts[0]))
	A = nF + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(nz)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(nE)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	cS = z + 16
	cT = 2147483647
	if uint32(cS) < uint32(cT) {
		goto ah
	}
	cU = cT
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cU
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ev
	nG = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if nG == 0 {
		goto aj
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ez
	Fn1531(m, b+3120, b+2160, 67640, b+2144, 1075040, 1)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	aR = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aS
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eB
	Fn1139(m, b+2992, b+2128, b+2112, 132808088)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eD
	nJ = Fn2579(m, e+14, 0)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(nJ)
	nL = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if nL == 0 {
		goto ak
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eH
	Fn1531(m, b+2992, b+2096, 67664, b+2080, 1075256, 1)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eJ
	aT = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aU
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eL
	Fn1139(m, b+2992, b+2064, b+2048, 132808088)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eN
	nO = Fn2579(m, e+15, 0)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(nO)
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if nQ == 0 {
		goto al
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eR
	Fn1531(m, b+2992, b+2032, 67792, b+2016, 1075472, 1)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eT
	nS = Fn2579(m, e+16, 0)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(nS)
	aV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aV
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eU
	aW = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aX
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eW
	Fn1139(m, b+2992, b+2000, b+1984, 132808088)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aZ
	a0 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a1
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aY
	Fn1142(m, b+2992, b+1968, b+1952, b+1936, 132808088)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	nW = Fn2579(m, e+17, c)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(nW)
	a2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = a2
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eZ
	cV = b + 2992
	nY = 2
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW<<1)+uint32(_consts[13]))))
	X = cW * 12
	B = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	nZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	if uint32(nZ) <= uint32(B) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14]))) = B + cX
	n0 = *(*int32)(unsafe.Add(a, _consts[16]))
	n1 = 7
	*(*uint8)(unsafe.Add(a, uint32(n0+int32(uint32(B)>>4)))) = uint8(n1)
	C = B
an:
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cV))) = base.F64_convert_i32_u(C)
	n3 = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[0]))
	D = n4 + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(nY)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(n3)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	cY = C + 16
	cZ = 2147483647
	if uint32(cY) < uint32(cZ) {
		goto ao
	}
	c0 = cZ
ap:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c0
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e1
	a3 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a4
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e3
	Fn1139(m, b+2672, b+1920, b+1904, 132808088)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e7
	Fn1148(m, b+2992, b+1888, b+1872)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	a5 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = a8
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a8
	Fn1142(m, b+3056, b+1856, b+1840, b+1824, 132808088)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if n8 == 0 {
		goto aq
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fd
	Fn1531(m, b+2992, b+1808, 16, b+1792, 1075832, 1)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4678295532349685760
	a9 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ba
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ff
	Fn1139(m, b+2992, b+1776, b+1760, 132808088)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bc
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = n
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bc
	Fn1689(m, b+2992, b+1744, b+1728, b+1712, b+1696)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	bd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bd
	be = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = be
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fl
	Fn1531(m, b+2992, b+1680, 67808, b+1664, 1075904, 1)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fn
	od = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(od)
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 4678169088512491520
	oe = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if c1 == oe {
		goto y
	}
	if uint32(c) < uint32(c1) {
		goto ar
	}
	of = *(*int32)(unsafe.Add(a, _consts[8]))
	c2 = int32(uint32(c) >> 5)
	c3 = of + c2&134217472 + c2&224
	fo = *(*int64)(unsafe.Add(a, uint32(c3)))
	fp = *(*int64)(unsafe.Add(a, uint32(c3)+16))
	if fo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fp^-1) == 0 {
		goto y
	}
ar:
	og = *(*int32)(unsafe.Add(a, _consts[9]))
	oh = 1
	*(*uint8)(unsafe.Add(a, uint32(og+int32(uint32(c)>>9)))) = uint8(oh)
y:
	c4 = b + 2992
	oi = 4
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5<<1)+uint32(_consts[13]))))
	Y = c5 * 12
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	oj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	if uint32(oj) <= uint32(E) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14]))) = E + c6
	ok = *(*int32)(unsafe.Add(a, _consts[16]))
	ol = 7
	*(*uint8)(unsafe.Add(a, uint32(ok+int32(uint32(E)>>4)))) = uint8(ol)
	F = E
at:
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(c4))) = base.F64_convert_i32_u(F)
	on = 0
	oo = *(*int32)(unsafe.Add(a, _consts[0]))
	G = oo + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(oi)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(on)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	c7 = F + 16
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto au
	}
	c9 = c8
av:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c9
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fr
	sn = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(sn))+24)) = o
	so = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(so))+16)) = uint8(H)
	sp = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(sp))+32)) = o
	sq = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(sq))+17)) = uint8(H)
	sr = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(sr))+40)) = o
	ss = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ss))+18)) = uint8(H)
	st = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(st))+48)) = o
	su = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(su))+19)) = uint8(H)
	sv = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	da = h + base.I32_trunc_sat_f64_u(sv)
	op = 4
	*(*uint16)(unsafe.Add(a, uint32(da))) = uint16(op)
	db = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if db != 0 {
		goto aw
	}
	oq = Fn2581(m, 67864)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(oq)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bf
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fu
	Fn1456(m, b+2992, b+1648, 1052576, b+1632)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
ax:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fv
	sw = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = Q
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto m
	}
	ot = 0
	dc = *(*int32)(unsafe.Add(a, _consts[7]))
	if dc == ot {
		goto m
	}
	if uint32(c) < uint32(dc) {
		goto ay
	}
	ou = *(*int32)(unsafe.Add(a, _consts[8]))
	dd = int32(uint32(c) >> 5)
	de = ou + dd&134217472 + dd&224
	fw = *(*int64)(unsafe.Add(a, uint32(de)))
	fx = *(*int64)(unsafe.Add(a, uint32(de)+16))
	if fw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fx^-1) == 0 {
		goto m
	}
ay:
	ov = *(*int32)(unsafe.Add(a, _consts[9]))
	ow = 1
	*(*uint8)(unsafe.Add(a, uint32(ov+int32(uint32(c)>>9)))) = uint8(ow)
m:
	ox = Fn1328(m)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(ox)
	bg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bg
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fy
	Fn2612(m, b+2992, b+1616, 67016, 1052648)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	sx = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = sx
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto n
	}
	oA = 0
	df = *(*int32)(unsafe.Add(a, _consts[7]))
	if df == oA {
		goto n
	}
	if uint32(c) < uint32(df) {
		goto az
	}
	oB = *(*int32)(unsafe.Add(a, _consts[8]))
	dg = int32(uint32(c) >> 5)
	dh = oB + dg&134217472 + dg&224
	fz = *(*int64)(unsafe.Add(a, uint32(dh)))
	fA = *(*int64)(unsafe.Add(a, uint32(dh)+16))
	if fz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fA^-1) == 0 {
		goto n
	}
az:
	oC = *(*int32)(unsafe.Add(a, _consts[9]))
	oD = 1
	*(*uint8)(unsafe.Add(a, uint32(oC+int32(uint32(c)>>9)))) = uint8(oD)
n:
	bi = 4679403290314670080
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bi
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = p
	bj = 4679403840070483968
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = p
	Fn1163(m, b+2992, b+1600, b+1584)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	sy = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = sy
	if uint32(base.I32_wrap_i64(bk)) < 3 {
		goto o
	}
	oF = 0
	di = *(*int32)(unsafe.Add(a, _consts[7]))
	if di == oF {
		goto o
	}
	if uint32(c) < uint32(di) {
		goto aA
	}
	oG = *(*int32)(unsafe.Add(a, _consts[8]))
	dj = int32(uint32(c) >> 5)
	dk = oG + dj&134217472 + dj&224
	fB = *(*int64)(unsafe.Add(a, uint32(dk)))
	fC = *(*int64)(unsafe.Add(a, uint32(dk)+16))
	if fB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fC^-1) == 0 {
		goto o
	}
aA:
	oH = *(*int32)(unsafe.Add(a, _consts[9]))
	oI = 1
	*(*uint8)(unsafe.Add(a, uint32(oH+int32(uint32(c)>>9)))) = uint8(oI)
o:
	fD = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fD
	fE = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fE
	Fn2612(m, b+2992, b+1568, 67928, 1075976)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bl
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fF
	dl = base.I32_wrap_i64(bl)
	if dl != 33 {
		goto aB
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fH
	l = b + 2528
	oK = 0
	oL = m.G0
	g = oL - 48
	m.G0 = g
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	sz = *(*float64)(unsafe.Add(a, uint32(b+1552)))
	Z = dm + base.I32_trunc_sat_f64_u(sz)
	oM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if oM == oK {
		goto aC
	}
	oN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if oN != 0 {
		goto aD
	}
aC:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bm
b:
	bo = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bo
	fI = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fI
	dn = base.I32_wrap_i64(bo)
	if dn == 33 {
		goto aE
	}
	if dn != 6 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
z:
	m.G0 = g + 48
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fM
	oP = Fn2593(m, b+1536, 7560, 8)
	a = m.M
	ac = base.F64_convert_i32_s(oP)
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ac
	if base.F64_ne(ac, float64(0)) != 0 {
		goto aH
	}
	oQ = Fn2579(m, e+35, 0)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	dH = base.F64_convert_i32_u(oQ)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dH
	oS = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(oS)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = dH
aI:
	oU = 0
	do = *(*int32)(unsafe.Add(a, _consts[7]))
	if do == oU {
		goto p
	}
	if uint32(c) < uint32(do) {
		goto aJ
	}
	oV = *(*int32)(unsafe.Add(a, _consts[8]))
	dp = int32(uint32(c) >> 5)
	dq = oV + dp&134217472 + dp&224
	fP = *(*int64)(unsafe.Add(a, uint32(dq)))
	fQ = *(*int64)(unsafe.Add(a, uint32(dq)+16))
	if fP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fQ^-1) == 0 {
		goto p
	}
aJ:
	oW = *(*int32)(unsafe.Add(a, _consts[9]))
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(oW+int32(uint32(c)>>9)))) = uint8(oX)
p:
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fR
	sB = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = sB
	oY = Fn2579(m, e+38, c)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(oY)
	o0 = Fn2579(m, e+40, c)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	dJ = base.F64_convert_i32_u(o0)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dJ
	o2 = Fn2579(m, e+42, c)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	o4 = Fn2579(m, e+44, c)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	dK = base.F64_convert_i32_u(o4)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = dK
	dr = b + 3008
	o6 = 5
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[13]))))
	aa = ds * 12
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	o7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	if uint32(o7) <= uint32(I) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14]))) = I + dt
	o8 = *(*int32)(unsafe.Add(a, _consts[16]))
	o9 = 7
	*(*uint8)(unsafe.Add(a, uint32(o8+int32(uint32(I)>>4)))) = uint8(o9)
	J = I
aL:
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dr))) = base.F64_convert_i32_u(J)
	pb = 0
	pc = *(*int32)(unsafe.Add(a, _consts[0]))
	K = pc + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(o6)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(pb)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	du = J + 16
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto aM
	}
	dw = dv
aN:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dw
	sC = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	i = h + base.I32_trunc_sat_f64_u(sC)
	sD = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = sD
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(fS)
	sE = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = sE
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(fT)
	pd = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(pd)
	pe = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+19)) = uint16(pe)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dJ
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = base.F64_convert_i32_u(o2)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = dK
	pf = 5
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(pf)
	dx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	if dx != 0 {
		goto aO
	}
	pg = Fn2581(m, 68960)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(pg)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bp
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fW
	Fn1456(m, b+2992, b+1504, 1053008, b+1488)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
aP:
	pj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pj == 0 {
		goto aQ
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f0
	Fn1531(m, b+2992, b+1472, 69016, b+1456, 1079576, 1)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f6
	Fn1531(m, b+2992, b+1440, 69032, b+1424, 1079648, 1)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gc
	Fn1531(m, b+2992, b+1408, 69048, b+1392, 1079720, 1)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gi
	Fn1531(m, b+2992, b+1376, 69064, b+1360, 1079792, 1)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gp
	Fn1531(m, b+2992, b+1344, 69080, b+1328, 1079864, 1)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gv
	Fn1531(m, b+2992, b+1312, 69096, b+1296, 1079936, 1)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gB
	Fn1531(m, b+2992, b+1280, 69120, b+1264, 1080008, 1)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gH
	Fn1531(m, b+2992, b+1248, 69136, b+1232, 1080080, 1)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gN
	Fn1531(m, b+2992, b+1216, 69152, b+1200, 1080152, 1)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gT
	Fn1531(m, b+2992, b+1184, 69176, b+1168, 1080224, 1)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gV
	dy = b + 2992
	pu = 2
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dz<<1)+uint32(_consts[13]))))
	ab = dz * 12
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	pv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[15])))
	if uint32(pv) <= uint32(L) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14]))) = L + dA
	pw = *(*int32)(unsafe.Add(a, _consts[16]))
	px = 7
	*(*uint8)(unsafe.Add(a, uint32(pw+int32(uint32(L)>>4)))) = uint8(px)
	N = L
aS:
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dy))) = base.F64_convert_i32_u(N)
	pz = 0
	pA = *(*int32)(unsafe.Add(a, _consts[0]))
	O = pA + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(pu)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(pz)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	dB = N + 16
	dC = 2147483647
	if uint32(dB) < uint32(dC) {
		goto aT
	}
	dD = dC
aU:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dD
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bs
	bt = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bq
	Fn1148(m, b+2992, b+1152, b+1136)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	pC = Fn2579(m, e+45, c)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(pC)
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bu
	bv = 4679496748803031040
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bv
	bw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bw
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gY
	Fn1522(m, b+2992, b+1120, b+1104, b+1088)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if pF == 0 {
		goto aV
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g2
	Fn1531(m, b+2992, b+1072, 69248, b+1056, 1080440, 1)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = g4
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bx
	sF = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = sF
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bx
	Fn1531(m, b+2992, b+1040, 69296, b+1024, 1081376, 1)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hb
	pI = Fn2579(m, e+46, 0)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(pI)
	pK = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if pK == 0 {
		goto aW
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hf
	Fn1531(m, b+2992, b+1008, 69344, b+992, 1081520, 1)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hj
	pM = Fn2579(m, e+48, 0)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(pM)
	pO = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if pO == 0 {
		goto aX
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hn
	Fn1531(m, b+2992, b+976, 69360, b+960, 1081592, 1)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hr
	pQ = Fn2579(m, e+49, c)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(pQ)
	pS = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if pS == 0 {
		goto aY
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hv
	Fn1531(m, b+2992, b+944, 69376, b+928, 1082312, 1)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hz
	pU = Fn2579(m, e+50, c)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(pU)
	pW = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if pW == 0 {
		goto aZ
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hD
	Fn1531(m, b+2992, b+912, 69504, b+896, 1082384, 1)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hH
	pY = Fn2579(m, e+51, c)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(pY)
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if p0 == 0 {
		goto a0
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hL
	Fn1531(m, b+2992, b+880, 69736, b+864, 1082816, 1)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hP
	p2 = Fn2579(m, e+52, 0)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(p2)
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if p4 == 0 {
		goto a1
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hT
	Fn1531(m, b+2992, b+848, 69776, b+832, 1082888, 1)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hX
	p6 = Fn2579(m, e+53, c)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(p6)
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if p8 == 0 {
		goto a2
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h1
	Fn1531(m, b+2992, b+816, 69832, b+800, 1082960, 1)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = h3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = by
	sG = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = sG
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = by
	Fn1531(m, b+2992, b+784, 69896, b+768, 1083032, 1)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ia
	qb = Fn2579(m, e+54, c)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qb)
	qd = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qd == 0 {
		goto a3
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ie
	Fn1531(m, b+2992, b+752, 69920, b+736, 1084760, 1)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ij
	qf = Fn2579(m, e+55, c)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qf)
	qh = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qh == 0 {
		goto a4
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = in
	Fn1531(m, b+2992, b+720, 70032, b+704, 1084832, 1)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ip
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bz
	sH = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = sH
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	Fn1531(m, b+2992, b+688, 70096, b+672, 1084904, 1)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iw
	qk = Fn2579(m, e+56, c)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qk)
	qm = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qm == 0 {
		goto a5
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iA
	Fn1531(m, b+2992, b+656, 70120, b+640, 1085120, 1)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iE
	qo = Fn2579(m, e+57, c)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qo)
	qq = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qq == 0 {
		goto a6
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iI
	Fn1531(m, b+2992, b+624, 70176, b+608, 1085264, 1)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iM
	qs = Fn2579(m, e+58, c)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qs)
	qu = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qu == 0 {
		goto a7
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iQ
	Fn1531(m, b+2992, b+592, 70184, b+576, 1085480, 1)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iU
	qw = Fn2579(m, e+59, c)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qw)
	qy = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qy == 0 {
		goto a8
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iY
	Fn1531(m, b+2992, b+560, 70208, b+544, 1085696, 1)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = i2
	qA = Fn2579(m, e+60, c)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qA)
	qC = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qC == 0 {
		goto a9
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i6
	Fn1531(m, b+2992, b+528, 70224, b+512, 1085912, 1)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ja
	qE = Fn2579(m, e+61, 0)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qE)
	qG = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qG == 0 {
		goto ba
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = je
	Fn1531(m, b+2992, b+496, 70240, b+480, 1085984, 1)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ji
	qI = Fn2579(m, e+62, c)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qI)
	qK = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qK == 0 {
		goto bb
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jm
	Fn1531(m, b+2992, b+464, 70264, b+448, 1086200, 1)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jq
	qM = Fn2579(m, e+63, c)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qM)
	qO = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qO == 0 {
		goto bc
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ju
	Fn1531(m, b+2992, b+432, 70288, b+416, 1086416, 1)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jy
	qQ = Fn2579(m, e+64, c)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qQ)
	qS = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qS == 0 {
		goto bd
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jC
	Fn1531(m, b+2992, b+400, 70304, b+384, 1086632, 1)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jG
	qU = Fn2579(m, e+65, c)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qU)
	qW = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if qW == 0 {
		goto be
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jK
	Fn1531(m, b+2992, b+368, 70328, b+352, 1086848, 1)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jO
	qY = Fn2579(m, e+66, c)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(qY)
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if q0 == 0 {
		goto bf
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jS
	Fn1531(m, b+2992, b+336, 70344, b+320, 1087064, 1)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jW
	q2 = Fn2579(m, e+67, c)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(q2)
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if q4 == 0 {
		goto bg
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j0
	Fn1531(m, b+2992, b+304, 70368, b+288, 1087280, 1)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = j4
	q6 = Fn2579(m, e+68, c)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(q6)
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if q8 == 0 {
		goto bh
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j8
	Fn1531(m, b+2992, b+272, 70392, b+256, 1087496, 1)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kc
	ra = Fn2579(m, e+69, c)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(ra)
	rc = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if rc == 0 {
		goto bi
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kg
	Fn1531(m, b+2992, b+240, 70416, b+224, 1087712, 1)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kk
	re = Fn2579(m, e+70, c)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(re)
	rg = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if rg == 0 {
		goto bj
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ko
	Fn1531(m, b+2992, b+208, 70432, b+192, 1087928, 1)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ks
	ri = Fn2579(m, e+71, c)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(ri)
	rk = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if rk == 0 {
		goto bk
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kw
	Fn1531(m, b+2992, b+176, 70456, b+160, 1088144, 1)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kA
	rm = Fn2579(m, e+72, c)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(rm)
	ro = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if ro == 0 {
		goto bl
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kE
	Fn1531(m, b+2992, b+144, 70472, b+128, 1088360, 1)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kI
	rq = Fn2579(m, e+73, c)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(rq)
	rs = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if rs == 0 {
		goto bm
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kM
	Fn1531(m, b+2992, b+112, 70488, b+96, 1088576, 1)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kQ
	ru = Fn2579(m, e+74, c)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(ru)
	rw = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if rw == 0 {
		goto bn
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kU
	Fn1531(m, b+2992, b+80, 70504, b+64, 1088792, 1)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kY
	ry = Fn2579(m, e+75, c)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(ry)
	rA = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if rA == 0 {
		goto bo
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k2
	Fn1531(m, b+2992, b+48, 70528, b+32, 1089008, 1)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = k4
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bA
	bB = 4679585809244880896
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bB
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k5
	Fn1531(m, b+2992, b+16, 70552, b, 1089080, 1)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	m.G0 = b + 3264
	return
A:
	lb = Fn2503(m, bE, 37)
	a = m.M
	c = lb
	goto B
a:
	return
S:
	m4 = Fn2503(m, cv, 7)
	a = m.M
	t = m4
	goto T
U:
	cy = cw
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(cz)
	goto X
aa:
	np = Fn2503(m, cI, 7)
	a = m.M
	w = np
	goto ab
ac:
	cL = cJ
	goto ad
af:
	nD = Fn2503(m, cR, 7)
	a = m.M
	z = nD
	goto ag
ah:
	cU = cS
	goto ai
bo:
	Fn2501(m, 42, 67560)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn2501(m, 42, 67560)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn2501(m, 42, 67560)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn2501(m, 42, 67560)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn2501(m, 42, 67560)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn2501(m, 42, 67560)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn2501(m, 42, 67560)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn2501(m, 42, 67560)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn2501(m, 42, 67560)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn2501(m, 42, 67560)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn2501(m, 42, 67560)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn2501(m, 42, 67560)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn2501(m, 42, 67560)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn2501(m, 42, 67560)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn2501(m, 42, 67560)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn2501(m, 42, 67560)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn2501(m, 42, 67560)
	a = m.M
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn2501(m, 42, 67560)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn2501(m, 42, 67560)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn2501(m, 42, 67560)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn2501(m, 42, 67560)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn2501(m, 42, 67560)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn2501(m, 42, 67560)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn2501(m, 42, 67560)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn2501(m, 42, 67560)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn2501(m, 42, 67560)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn2501(m, 42, 67560)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn2501(m, 42, 67560)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn2501(m, 42, 67560)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn2501(m, 42, 67560)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn2501(m, 42, 67560)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2501(m, 42, 67560)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2501(m, 42, 67560)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2501(m, 42, 67560)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2501(m, 42, 67560)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	n2 = Fn2503(m, cX, 7)
	a = m.M
	C = n2
	goto an
ao:
	c0 = cY
	goto ap
as:
	om = Fn2503(m, c6, 7)
	a = m.M
	F = om
	goto at
au:
	c9 = c7
	goto av
aw:
	*(*uint16)(unsafe.Add(a, uint32(da)+6)) = uint16(db)
	goto ax
aB:
	if dl == 6 {
		goto bp
	}
	dG = float64(0)
bq:
	ac = dG
	goto aG
aD:
	oO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(dm+oO)))
	if k == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = bn
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bn
		goto b
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = k
		goto b
	}
	if k&4398046511104 != 0 {
		Fn2482(m, g+32, k)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto b
aF:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto z
aE:
	fJ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fK
	Fn1283(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	sA = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(sA))
	goto z
bp:
	dG = float64(1)
	goto bq
aH:
	fN = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fN
	fO = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fO
	Fn2612(m, b+2992, b+1520, 67928, 1076048)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = R
	dI = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dI
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = dI
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto p
	}
	goto aI
aK:
	pa = Fn2503(m, dt, 7)
	a = m.M
	J = pa
	goto aL
aM:
	dw = du
	goto aN
aO:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(dx)
	goto aP
aR:
	py = Fn2503(m, dA, 7)
	a = m.M
	N = py
	goto aS
aT:
	dD = dB
	goto aU
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, aP, dp, iI, iJ, dq, iK, iL, dr, iM, iN, iO, iP, ds, iQ int64
	var iR, iS, iT, ai, dt, iU, iV, iW, du, dv, iX, iY, iZ, i0, dw, dx int64
	var i1, i2, dy, i3, i4, dz, i5, i6, i7, i8, aj, dA, i9, ja, jb, dB int64
	var dC, dD, jc, jd, ak, je, jf, jg, jh, dE, dF, ji, jj, jk, jl, dG int64
	var dH, jm, jn, jo, jp, jq, jr, js, B, dI, dJ, jt, ju, al, jv, jw int64
	var jx, jy, jz, jA, jB, dK, jC, jD, aQ, jE, jF, jG, dL, C, dM, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, dN, jR, jS, jT, dO, D, dP int64
	var jU, jV, dQ, jW, jX, jY, jZ, j0, j1, j2, dR, dS, j3, j4, dT, j5 int64
	var j6, dU, dV, dW, j7, j8, dX, dY, j9, ka, dZ, kb, kc, d0, d1, d2 int64
	var kd, ke, kf, kg, aR, kh, w, d3, ki, kj, kk, kl, d4, d5, km, kn int64
	var d6, ko, kp, d7, kq, kr, ks, kt, ku, d8, kv, kw, bJ, d9, kx, ky int64
	var kz, kA, kB, kC, kD, bK, kE, kF, ea, am, eb, ec, kG, kH, ed, kI int64
	var kJ, bL, kK, kL, kM, ee, E, ef, eg, kN, kO, kP, kQ, kR, kS, kT int64
	var eh, ei, kU, kV, kW, bM, kX, ej, kY, kZ, ek, el, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, bN, k8, bO, x, em, k9, la, lb, lc, en, eo, ld int64
	var le, ep, lf, lg, eq, lh, li, lj, lk, ll, er, lm, ln, bP, lo, lp int64
	var lq, bQ, lr, ls, lt, lu, lv, lw, es, et, lx, ly, eu, lz, lA, lB int64
	var lC, an, ev, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT int64
	var lU, b, aS, j, e, r, ew, P, c, bR, ex, ey, ez, eA, eB, bS int32
	var bT, ao, eC, eD, eE, eF, bU, aT, ap, eG, eH, eI, bV, bW, eJ, eK int32
	var eL, eM, eN, bX, aU, eO, eP, lV, eQ, aV, bY, lW, eR, F, eS, eT int32
	var k, s, eU, bZ, aq, eV, eW, ar, b0, lX, eX, lY, eY, b1, b2, aW int32
	var eZ, e0, e1, aX, b3, aY, lZ, e2, as, e3, e4, l3, e5, e6, l4, e7 int32
	var b4, l5, l6, e8, b5, e9, fa, at, fb, l7, l8, b6, b7, b8, l9, fc int32
	var ma, au, mb, fd, fe, ff, fg, aZ, mc, b9, ca, md, fh, fi, me, a0 int32
	var fj, mf, fk, fl, mg, fm, fn, cb, cc, G, a1, fo, fp, fq, cd, mh int32
	var mi, mj, mk, ml, mm, fr, fs, ft, mn, mo, fu, fv, fw, mp, ce, mq int32
	var av, fx, a2, fy, mr, fz, aw, cf, ms, fA, mt, fB, fC, mu, fD, a3 int32
	var mv, cg, ch, a4, fE, fF, mw, a5, ci, a6, mx, fG, ax, fH, fI, my int32
	var fJ, fK, mz, fL, cj, mA, mB, fM, ck, fN, fO, ay, fP, mC, mD, cl int32
	var cm, cn, mE, fQ, mF, az, mG, fR, fS, fT, fU, a7, mH, co, cp, mI int32
	var fV, fW, mJ, a8, fX, mK, fY, fZ, mL, f0, f1, cq, cr, H, mM, mN int32
	var a9, f2, cs, ct, mO, mP, mQ, mR, mS, mT, f3, f4, f5, mU, mV, g int32
	var mW, f6, mX, f7, f8, mY, mZ, m0, m1, m2, m3, m4, f9, m5, m6, m7 int32
	var ga, m8, m9, na, nb, nc, nd, gb, ne, nf, ng, nh, gc, ba, ni, bb int32
	var bc, gd, ge, gf, aA, cu, gg, gh, cv, cw, gi, gj, gk, gl, gm, Q int32
	var t, gn, cx, nj, nk, nl, nm, nn, I, no, cy, R, np, nq, nr, gp int32
	var S, ns, nt, nu, gq, nv, nw, T, bd, nx, o, ny, nz, nA, nB, nC int32
	var nD, gr, gs, cz, nE, nF, nG, nH, nI, nJ, gt, cA, gu, U, be, cB int32
	var gv, gw, gx, gy, gz, cC, aB, cD, gA, gB, gC, gD, cE, bf, aC, gE int32
	var gF, gG, cF, cG, gH, gI, gJ, gK, gL, cH, bg, gM, gN, nK, gO, bh int32
	var cI, nL, gP, cJ, gQ, gR, aD, gS, gT, h, cK, gU, l, V, bi, nM int32
	var cL, aE, gV, gW, gX, gY, bj, gZ, nN, nO, g0, g1, aF, cM, nP, g2 int32
	var nQ, g3, g4, nR, g5, bk, nS, cN, cO, bl, g6, g7, nT, bm, cP, bn int32
	var nU, g8, aG, g9, ha, nV, hb, hc, nW, hd, cQ, nX, nY, he, cR, hf int32
	var hg, aH, hh, nZ, n0, cS, cT, cU, n1, hi, n2, W, n3, hj, n4, n5 int32
	var n6, bo, cV, n7, n8, hk, hl, hm, hn, ho, bp, n9, cW, cX, oa, hp int32
	var hq, ob, hr, bq, oc, hs, ht, od, hu, hv, cY, hw, oe, of, og, oh int32
	var hx, oi, oj, ok, ol, hy, om, on, oo, op, hz, oq, or, os, f, br int32
	var J, ot, cZ, c0, ou, ov, ow, hA, X, u, hB, c1, ox, oy, oz, oA int32
	var oB, Y, bs, oC, p, oD, oE, oF, oG, oH, hC, hD, c2, oI, oJ, oK int32
	var c3, oL, oM, oN, c4, Z, bt, oO, c5, aI, hE, hF, hG, hH, bu, hI int32
	var oP, oQ, hJ, hK, aJ, c6, oR, hL, oS, hM, hN, oT, hO, bv, oU, c7 int32
	var c8, bw, hP, hQ, oV, bx, c9, by, oW, hR, aK, hS, hT, oX, hU, hV int32
	var oY, hW, da, oZ, o0, hX, db, hY, hZ, aL, h0, o1, o2, dc, dd, de int32
	var o3, h1, o4, aa, o5, h2, o6, o7, o8, bz, df, o9, pa, h3, h4, h5 int32
	var h6, h7, bA, pb, dg, dh, pc, h8, h9, pd, ia, bB, pe, ib, ic, pf int32
	var id, ie, di, ig, pg, ph, pi, ih, pj, pk, ii, pl, pm, pn, ij, y int32
	var K, ab, bC, ik, dj, dk, po, pp, pq, pr, ps, pt, il, im, in, pu int32
	var pv, i, pw, io, px, ip, iq, py, pz int32
	var bD, L, N, ac, pA, ir, pB, is, pC, aM, ad, it, pD, bE, pE, bF float64
	var pF, iu, bG, pG, bH, v, pH, O, bI, ae, q, dl, pI, iv, pJ, iw float64
	var ix, iy, pK, iz, z, pL, aN, af, pM, pN, pO, pP, iA, iB, ag, dm float64
	var pQ, iC, pR, iD, pS, iE, pT, iF, pU, dn, A, pV, aO, ah, pW, pX float64
	var pY, iG, do, pZ, iH, p0 float64
	n = 0
	lU = m.G0
	b = lU - 1712
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = base.I32_wrap_i64(d)
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(bD)
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(aP)
	if e != 7 {
		goto i
	}
	if j == 0 {
		goto i
	}
	if aS&-129 != 67 {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.I32_trunc_sat_f64_u(L)
	ew = 2147483647
	if uint32(r) < uint32(ew) {
		goto aJ
	}
	P = ew
aK:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(c+r)))
	if aS != 67 {
		goto aL
	}
	ex = 1
	ey = bR << (uint(ex) % 32)
	if ex <= ey {
		goto aM
	}
	F = 374761393
k:
	eS = (int32(uint32(F)>>15) ^ F) * -2048144777
	eT = (int32(uint32(eS)>>13) ^ eS) * -1028477379
	k = int32(uint32(eT)>>16) ^ eT
	s = c + j
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	switch eU {
	case 0:
		goto aN
	case 1:
		goto e
	default:
	}
	fd = *(*int32)(unsafe.Add(a, _consts[33]))
	fe = eU * 24
	ff = fd + fe
	fg = c + ff
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(fg)+6)))
	if 11 < uint32(aZ) {
		goto aO
	}
	if aZ == 0 {
		goto e
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	b9 = 0
	ca = c + mc + 8
aP:
	md = *(*int32)(unsafe.Add(a, uint32(ca)))
	if md == k {
		goto aQ
	}
	fh = b9 + 1
	if aZ == fh {
		goto e
	}
	b9 = fh
	ca = ca + 12
	goto aP
b:
	m.G0 = b + 1712
	return
i:
	if e == 9 {
		goto aR
	}
	if e != 33 {
		goto aS
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aS != 7 {
		ak = d
		bF = bE
		goto G
	}
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		ak = d
		bF = bE
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	dC = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dD
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jc
	Fn1127(m, b+1664, b+1104, b+1088)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	pE = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	ak = jd
	bF = pE
G:
	f9 = base.I32_wrap_i64(ak)
	if f9 != 5 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bF
H:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dF
	ji = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dE
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jl
	Fn1128(m, l0, b+1056, b+1040, b+1024)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto b
aJ:
	P = r
	goto aK
aL:
	bX = P + bR
	if bR < 4 {
		aV = P
		bY = 374761393
		goto aU
	}
	aU = P
	eO = 374761393
aV:
	eP = aU + 4
	lV = *(*int32)(unsafe.Add(a, uint32(c+4+aU)))
	eQ = base.I32_rotl(lV*-1028477379+eO, int32(17)) * 668265263
	if aU+8 <= bX {
		aU = eP
		eO = eQ
		goto aV
	}
	aV = eP
	bY = eQ
aU:
	if bX == aV {
		F = bY
		goto k
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c+aV)+4))
	eR = -1
	F = base.I32_rotl(lW&int32(int64(eR<<(uint((bX-aV)<<3)%32))^int64(eR))*-1028477379+bY, int32(17)) * 668265263
	goto k
aM:
	ez = ey + P
	eA = 0
	eB = eA
	bS = eA
	bT = 374761393
	ao = P + 2
aW:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao+2))))
	eD = int32(int64(eC&255<<(uint(bS)%32)) | int64(eB))
	eE = bS + 8
	if eE != 32 {
		bU = eD
		aT = eE
		ap = bT
		goto aX
	}
	eF = 0
	bU = eF
	aT = eF
	ap = base.I32_rotl(eD*-1028477379+bT, int32(17)) * 668265263
aX:
	eG = int32(uint32(eC) >> 8)
	if eG == 0 {
		bV = bU
		bW = aT
		goto aY
	}
	eH = int32(int64(eG<<(uint(aT)%32)) | int64(bU))
	eI = aT + 8
	if eI == 32 {
		goto aZ
	}
	bV = eH
	bW = eI
aY:
	if ez <= ao {
		goto a0
	}
	eL = bV
	eM = bW
	eN = ap
a1:
	eB = eL
	bS = eM
	bT = eN
	ao = ao + 2
	goto aW
a0:
	if bW == 0 {
		F = ap
		goto k
	}
	F = base.I32_rotl(bV*-1028477379+ap, int32(17)) * 668265263
	goto k
aZ:
	eJ = base.I32_rotl(eH*-1028477379+ap, int32(17)) * 668265263
	eK = 0
	if ao < ez {
		eL = eK
		eM = eK
		eN = eJ
		goto a1
	}
	F = eJ
	goto k
e:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if fw != 7 {
		goto a2
	}
	mp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if mp != 0 {
		goto i
	}
	du = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto b
v:
	iO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iP
	G = cc + -1
	pA = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a1 = c + base.I32_trunc_sat_f64_u(pA)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+6)))
	if fo != 0 {
		goto a3
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fq = G * 20
	cd = c + fp + fq
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(cd+16))))
	if mh&1 == 0 {
		goto a4
	}
	fr = fp
	fs = fq + 8
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	ft = *(*int32)(unsafe.Add(a, uint32(c+fs+fr)))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(ft)
	if ft != 0 {
		goto a6
	}
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto b
I:
	if cb == 0 {
		goto e
	}
	cc = cb
	goto v
J:
	if base.F64_lt(ac, float64(0)) != 0 {
		goto a7
	}
	fm = 2147483647
a8:
	if base.F64_ne(ac, ac) != 0 {
		goto a9
	}
	fn = fm
ba:
	cb = fn
	goto I
aN:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if eV&8 != 0 {
		goto bb
	}
	eW = bZ * 20
	if eW < 1 {
		goto e
	}
	ar = aq
bc:
	b0 = c + ar
	lX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if lX != k {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if eX == r {
		au = ar
		goto p
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(b0+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eX)
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dp
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	lY = Fn2594(m, b+1392, b+1376)
	a = m.M
	if lY != 0 {
		au = ar
		goto p
	}
bd:
	eY = ar + 20
	if eY < eW+aq {
		ar = eY
		goto bc
	}
	goto e
p:
	if au == 0 {
		goto e
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ac = base.F64_add(base.F64_div(base.F64_convert_i32_s(au-mb), float64(20)), float64(1))
	if base.F64_gt(ac, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ac, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cb = base.I32_trunc_sat_f64_s(ac)
	goto I
bb:
	if eV&32 == 0 {
		goto be
	}
	b1 = c + aq
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+19)))
	aW = b2 & 31
	eZ = int32(1) << (uint(b2) % 32)
	if eZ < 16 {
		aX = 0
		goto K
	}
	if 15 < uint32(aW) {
		goto bf
	}
	N = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
bg:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aX = base.I32_trunc_sat_f64_s(N)
K:
	b3 = int32(int64(b1) + int64(int32(20)<<(uint(b2)%32)))
	if aX == 0 {
		goto bh
	}
	base.MemoryFill(m, b3, int32(0), aX)
bh:
	if bZ < 1 {
		goto bi
	}
	aY = 0
bj:
	lZ = *(*int32)(unsafe.Add(a, uint32(b1+aY*20)))
	e2 = lZ
bk:
	as = e2 & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if eZ < 32769 {
		goto bl
	}
	e3 = 2
	e4 = b3 + int32(uint32(as)>>(uint(e3)%32))*20 + as<<(uint(e3)%32)&12
	l3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if l3 != 0 {
		goto M
	}
	e5 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	b4 = e5
bm:
	if b4 != bZ {
		aY = b4
		goto bj
	}
bi:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	l6 = l5 & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(l6)
be:
	e8 = c + aq
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+19)))
	e9 = int32(int64(e8) + int64(int32(20)<<(uint(b5)%32)))
	fa = k
bn:
	at = fa & int32(int64(int32(2)<<(uint(b5)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b5)%32) < 32769 {
		goto bo
	}
	fb = 2
	l7 = *(*int32)(unsafe.Add(a, uint32(e9+int32(uint32(at)>>(uint(fb)%32))*20+at<<(uint(fb)%32)&12)))
	b6 = l7
bp:
	if b6 == 0 {
		goto e
	}
	b7 = aq + -20 + b6*20
	b8 = c + b7
	l9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if l9 != k {
		goto bq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if fc == r {
		au = b7
		goto p
	}
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(b8)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dq
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iL
	ma = Fn2594(m, b+1424, b+1408)
	a = m.M
	if ma != 0 {
		au = b7
		goto p
	}
bq:
	fa = at + 1
	goto bn
L:
	if base.F64_lt(N, float64(0)) != 0 {
		goto br
	}
	e0 = 2147483647
bs:
	if base.F64_ne(N, N) != 0 {
		goto bt
	}
	e1 = e0
bu:
	aX = e1
	goto K
bf:
	N = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto bg
br:
	e0 = -2147483648
	goto bs
bt:
	e1 = 0
	goto bu
bv:
	e7 = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(e7)
	b4 = e7
	goto bm
M:
	e2 = as + 1
	goto bk
bl:
	e6 = b3 + as>>3*20 + as<<1&14
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if l4 == 0 {
		goto bv
	}
	goto M
bo:
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+at>>3*20+at<<1&14))))
	b6 = l8
	goto bp
N:
	mf = *(*int32)(unsafe.Add(a, uint32(c+fj+fe)+8))
	fk = c + mf + a0*12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl == r {
		cc = a0
		goto v
	}
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(fk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fl)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dr
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iN
	mg = Fn2594(m, b+1360, b+1344)
	a = m.M
	if mg == 0 {
		goto e
	}
	cc = a0
	goto v
aQ:
	a0 = b9 + 1
	fj = fd
	goto N
aO:
	fi = Fn1585(m, ff, aZ, k)
	a = m.M
	if fi == 0 {
		goto e
	}
	me = *(*int32)(unsafe.Add(a, _consts[33]))
	a0 = fi
	fj = me
	goto N
a7:
	fm = -2147483648
	goto a8
a9:
	fn = 0
	goto ba
bw:
	mo = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fu = c + mo
	fv = G << 3
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(fu+G+fv&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iW
	pB = *(*float64)(unsafe.Add(a, uint32(fu+fv+G&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = pB
	goto b
a4:
	ir = *(*float64)(unsafe.Add(a, uint32(cd)+8))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+17)))
	if ai != 58 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ai
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dt
	Fn2591(m, b+1696, b+1296)
	a = m.M
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iV
	goto b
a3:
	mi = 0
	mj = *(*int32)(unsafe.Add(a, _consts[33]))
	mk = *(*int32)(unsafe.Add(a, uint32(c+mj+fo*24)+8))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(c+mk+G*12+16))))
	if ml&1 == mi {
		goto bw
	}
	mm = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fr = mm
	fs = G<<3 + G&-8 + 8
	goto a5
a6:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iT
	Fn1693(m, l0, b+1328, b+1312)
	a = m.M
	mn = m.ExcPending
	if mn == 0 {
		goto b
	}
a:
	return
bx:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(l0))) = ir
	goto b
a2:
	if k == 212292208 {
		goto i
	}
	if fw != 0 {
		goto i
	}
	ce = Fn1328(m)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 7
	is = base.F64_convert_i32_u(ce)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = is
	if ce == 0 {
		goto f
	}
	av = c + ce
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(av)+6)))
	switch fx {
	case 0:
		goto by
	case 1:
		goto f
	default:
	}
	fR = *(*int32)(unsafe.Add(a, _consts[33]))
	fS = fx * 24
	fT = fR + fS
	fU = c + fT
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fU)+6)))
	if 11 < uint32(a7) {
		goto bz
	}
	if a7 == 0 {
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	co = 0
	cp = c + mH + 8
bA:
	mI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if mI == k {
		goto bB
	}
	fV = co + 1
	if a7 != fV {
		co = fV
		cp = cp + 12
		goto bA
	}
f:
	mY = Fn1328(m)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+mY)+5)))
	m1 = Fn1328(m)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if m0 == 0 {
		goto bC
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c+m1)+8))
	if m3 != 0 {
		goto i
	}
bC:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	*(*int64)(unsafe.Add(a, uint32(l0))) = dB
	goto b
w:
	H = cr + -1
	mM = Fn1328(m)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	a9 = c + mM
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+6)))
	if f2 != 0 {
		goto bD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ct = H * 20
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(c+cs+ct+16))))
	if mO&1 == 0 {
		goto bE
	}
	f3 = cs
	f4 = ct + 8
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	f5 = *(*int32)(unsafe.Add(a, uint32(c+f4+f3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(f5)
	if f5 != 0 {
		goto bG
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto b
O:
	if cq == 0 {
		goto f
	}
	cr = cq
	goto w
P:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bH
	}
	f0 = 2147483647
bI:
	if base.F64_ne(ad, ad) != 0 {
		goto bJ
	}
	f1 = f0
bK:
	cq = f1
	goto O
by:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = is
	a2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if fy&8 != 0 {
		goto bL
	}
	mr = *(*int32)(unsafe.Add(a, uint32(av)))
	fz = mr * 20
	if fz < 1 {
		goto f
	}
	aw = a2
bM:
	cf = c + aw
	ms = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ms != k {
		goto bN
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	if fA == r {
		az = aw
		goto q
	}
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(cf+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dv
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iY
	mt = Fn2594(m, b+1232, b+1216)
	a = m.M
	if mt != 0 {
		az = aw
		goto q
	}
bN:
	fB = aw + 20
	if fB < fz+a2 {
		aw = fB
		goto bM
	}
	goto f
q:
	if az == 0 {
		goto f
	}
	mG = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ad = base.F64_add(base.F64_div(base.F64_convert_i32_s(az-mG), float64(20)), float64(1))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto P
	}
	cq = base.I32_trunc_sat_f64_s(ad)
	goto O
bL:
	if fy&32 == 0 {
		goto bO
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i0
	fC = b + 1696
	mu = 0
	fD = *(*int32)(unsafe.Add(a, _consts[0]))
	pC = *(*float64)(unsafe.Add(a, uint32(b+1280)))
	a3 = fD + base.I32_trunc_sat_f64_u(pC)
	mv = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cg = fD + mv
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+19)))
	a4 = ch & 31
	fE = *(*int32)(unsafe.Add(a, uint32(a3)))
	fF = int32(1) << (uint(ch) % 32)
	if fF < 16 {
		a5 = mu
		goto Q
	}
	if 15 < uint32(a4) {
		goto bP
	}
	aM = base.F64_convert_i32_u(int32(5) << (uint(a4) % 32))
bQ:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto R
	}
	a5 = base.I32_trunc_sat_f64_s(aM)
Q:
	ci = int32(int64(cg) + int64(int32(20)<<(uint(ch)%32)))
	if a5 == 0 {
		goto bR
	}
	base.MemoryFill(m, ci, int32(0), a5)
bR:
	if fE < 1 {
		goto bS
	}
	a6 = 0
bT:
	mx = *(*int32)(unsafe.Add(a, uint32(cg+a6*20)))
	fG = mx
bU:
	ax = fG & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if fF < 32769 {
		goto bV
	}
	fH = 2
	fI = ci + int32(uint32(ax)>>(uint(fH)%32))*20 + ax<<(uint(fH)%32)&12
	my = *(*int32)(unsafe.Add(a, uint32(fI)))
	if my != 0 {
		goto S
	}
	fJ = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	cj = fJ
bW:
	if cj != fE {
		a6 = cj
		goto bT
	}
bS:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(fC))) = dw
	*(*int64)(unsafe.Add(a, uint32(fC)+8)) = dw
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	mB = mA & 223
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(mB)
bO:
	fM = c + a2
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+19)))
	fN = int32(int64(fM) + int64(int32(20)<<(uint(ck)%32)))
	fO = k
bX:
	ay = fO & int32(int64(int32(2)<<(uint(ck)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ck)%32) < 32769 {
		goto bY
	}
	fP = 2
	mC = *(*int32)(unsafe.Add(a, uint32(fN+int32(uint32(ay)>>(uint(fP)%32))*20+ay<<(uint(fP)%32)&12)))
	cl = mC
bZ:
	if cl == 0 {
		goto f
	}
	cm = a2 + -20 + cl*20
	cn = c + cm
	mE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if mE != k {
		goto b0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if fQ == r {
		az = cm
		goto q
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dx
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i2
	mF = Fn2594(m, b+1264, b+1248)
	a = m.M
	if mF != 0 {
		az = cm
		goto q
	}
b0:
	fO = ay + 1
	goto bX
R:
	mw = Fn2490(m, aM)
	a = m.M
	a5 = mw
	goto Q
bP:
	aM = base.F64_convert_i32_s(int32(10) << (uint(a4) % 32))
	goto bQ
b1:
	fL = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(fK))) = uint16(fL)
	cj = fL
	goto bW
S:
	fG = ax + 1
	goto bU
bV:
	fK = ci + ax>>3*20 + ax<<1&14
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	if mz == 0 {
		goto b1
	}
	goto S
bY:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(fN+ay>>3*20+ay<<1&14))))
	cl = mD
	goto bZ
T:
	mK = *(*int32)(unsafe.Add(a, uint32(c+fX+fS)+8))
	fY = c + mK + a8*12
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ == r {
		cr = a8
		goto w
	}
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(fY+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fZ)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dy
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i4
	mL = Fn2594(m, b+1200, b+1184)
	a = m.M
	if mL == 0 {
		goto f
	}
	cr = a8
	goto w
bB:
	a8 = co + 1
	fX = fR
	goto T
bz:
	fW = Fn1585(m, fT, a7, k)
	a = m.M
	if fW == 0 {
		goto f
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[33]))
	a8 = fW
	fX = mJ
	goto T
bH:
	f0 = -2147483648
	goto bI
bJ:
	f1 = 0
	goto bK
b2:
	mX = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	f7 = c + mX
	f8 = H << 3
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(f7+H+f8&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
	pD = *(*float64)(unsafe.Add(a, uint32(f7+f8+H&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = pD
	goto b
bE:
	mV = m.G0
	g = mV - 48
	m.G0 = g
	mW = *(*int32)(unsafe.Add(a, _consts[0]))
	f6 = mW + (cs + ct)
	it = *(*float64)(unsafe.Add(a, uint32(f6)+8))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(f6)+17)))
	if aj != 58 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = it
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aj
	dA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dA
	*(*int64)(unsafe.Add(a, uint32(g))) = dA
	Fn2591(m, g+32, g)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
b4:
	m.G0 = g + 48
	goto b
bD:
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[33]))
	mR = *(*int32)(unsafe.Add(a, uint32(c+mQ+f2*24)+8))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(c+mR+H*12+16))))
	if mS&1 == mP {
		goto b2
	}
	mT = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	f3 = mT
	f4 = H<<3 + H&-8 + 8
	goto bF
bG:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i8
	Fn1693(m, l0, b+1168, b+1152)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto b
b3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l0))) = it
	goto b4
U:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lT
	goto b
x:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lR
	goto U
V:
	lM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lP
	Fn1086(m, b+1472, b+80, b+64)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto x
g:
	gt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gt == 5 {
		h = 0
		goto W
	}
	pK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = base.I32_trunc_sat_f64_u(pK)
	gu = 2147483647
	if uint32(cA) < uint32(gu) {
		goto b5
	}
	U = gu
b6:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = *(*int32)(unsafe.Add(a, uint32(be+cA)))
	if gt != 67 {
		goto b7
	}
	gv = 1
	gw = cB << (uint(gv) % 32)
	if gv <= gw {
		goto b8
	}
	aD = 374761393
y:
	gS = (int32(uint32(aD)>>15) ^ aD) * -2048144777
	gT = (int32(uint32(gS)>>13) ^ gS) * -1028477379
	h = int32(uint32(gT)>>16) ^ gT
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = B
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kg
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aR
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = B
	cK = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if base.I32_wrap_i64(B) != 7 {
		goto c
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	gU = base.I32_trunc_sat_f64_u(iz)
	if gU == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	z = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	V = l + gU
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(V)+6)))
	if bi != 0 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = iz
	nM = *(*int32)(unsafe.Add(a, uint32(V)))
	cL = nM * 20
	aE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gV = cL + aE
	if base.I32_wrap_i64(w) != 5 {
		goto ca
	}
	if cL < 1 {
		goto c
	}
	gW = base.I32_trunc_sat_f64_u(z)
	gX = 2147483647
	if uint32(gW) < uint32(gX) {
		goto cb
	}
	gY = gX
cc:
	bj = aE
cd:
	gZ = l + bj
	nN = *(*int32)(unsafe.Add(a, uint32(gZ+4)))
	if nN != gY {
		goto ce
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+18))))
	if nO&255 == 5 {
		W = bj
		goto l
	}
ce:
	g0 = bj + 20
	if g0 < gV {
		bj = g0
		goto cd
	}
c:
	if cK != 7 {
		goto cf
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d7
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kq
	hw = base.I32_wrap_i64(d7)
	if hw == 7 {
		goto X
	}
	if hw != 33 {
		goto cg
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ks
	Fn1131(m, b+1680, b+592)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
Y:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kw
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bJ
	if base.I32_wrap_i64(bJ) != 0 {
		am = bJ
		goto Z
	}
	oj = Fn1328(m)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(oj)
	am = 7
Z:
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if am != 7 {
		goto aa
	}
	if base.I32_trunc_sat_f64_u(iB) != 0 {
		goto aa
	}
ch:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
	goto b
ci:
	Fn2501(m, 42, 2872)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aS != 7 {
		al = d
		bH = bG
		goto ac
	}
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		al = d
		bH = bG
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	dI = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dI
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dJ
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jt
	Fn1127(m, b+1664, b+976, b+960)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	pG = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	al = ju
	bH = pG
ac:
	gb = base.I32_wrap_i64(al)
	if gb != 5 {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bH
ad:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jA
	if 11 < uint32(e+-80) {
		goto ck
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jB&4294967167 == 67 {
		goto cl
	}
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dK
cm:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aQ
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jE
	if base.I32_wrap_i64(aQ) != 1 {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aQ
	if aQ == 1 {
		O = v
		goto cn
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jG
	Fn1001(m, b+1696, b+96)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	pH = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	O = pH
cn:
	if base.F64_gt(O, float64(0)) == 0 {
		goto ae
	}
	if base.F64_le(O, float64(2.147483647e+09)) == 0 {
		goto ae
	}
	if base.F64_eq(O, base.F64_trunc(O)) != 0 {
		goto co
	}
ae:
	if base.F64_ne(base.F64_sub(O, base.F64_trunc(O)), float64(0)) != 0 {
		goto z
	}
co:
	bI = float64(0)
	nh = 0
	gc = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = gc + j
	ni = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(gc+(ni-bb)+-4)))
	if bc < nh {
		q = bI
		goto r
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if -1 < gd {
		cw = gd
		goto af
	}
	if 83 <= uint32(e) {
		goto cp
	}
	aA = 1
A:
	cu = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if -1 < cu {
		goto cq
	}
	if bc < bb {
		q = bI
		goto r
	}
	ae = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bc-bb), base.F64_convert_i32_u(aA)))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	cv = base.I32_trunc_sat_f64_s(ae)
cr:
	if cv < 0 {
		q = bI
		goto r
	}
	cw = cv
af:
	q = base.F64_convert_i32_u(cw)
r:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	gk = base.I32_trunc_sat_f64_s(q)
cs:
	if base.F64_ge(v, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(v, base.F64_convert_i32_s(gk)) == 0 {
		goto z
	}
	gl = e & 255
	switch gl + -67 {
	case 0:
		goto V
	case 1, 2, 3, 4:
		goto ct
	case 5:
		goto cu
	default:
	}
	if gl == 195 {
		goto V
	}
ct:
	jN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jQ
	Fn1121(m, b+1472, b+16, b)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto x
ai:
	pF = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	js = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	iu = pF
	B = js
	goto ab
cv:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jr
	Fn1507(m, b+1680, b+1008)
	a = m.M
	goto ai
B:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jp
	Fn1129(m, b+1680, b+992)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto ai
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bD
	goto B
aS:
	if e != 7 {
		goto cw
	}
	if j != 0 {
		iu = bD
		B = aP
		goto ab
	}
	Fn2501(m, 42, 2872)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if d&4294967167 != 67 {
		goto C
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = m7 + j
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+20)))
	if m8&255 != 0 {
		goto C
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dG
	dH = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dH
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	m9 = Fn2594(m, b+1136, b+1120)
	a = m.M
	if m9 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	na = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(na)
	goto b
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bF
	if f9&-129 == 67 {
		je = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = je
		jf = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jf
		goto H
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jh
	Fn982(m, b+1680, b+1072)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto H
cw:
	if e == 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bD
	if uint32(e+-38) < 11 {
		goto B
	}
	switch e + -6 {
	case 0, 3:
		goto B
	default:
		goto cv
	}
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bH
	if gb&-129 == 67 {
		jv = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jw
		goto ad
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jy
	Fn982(m, b+1680, b+944)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	goto ad
ck:
	switch e + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto g
	case 5:
		goto cx
	default:
	}
	if e == 36 {
		goto D
	}
	if e == 195 {
		goto D
	}
	goto g
cl:
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jD
	Fn1605(m, b+1696, b+752)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto cm
z:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dN
	goto U
cp:
	if !(85 <= uint32(e)) {
		aA = 2
		goto A
	}
	if !(87 <= uint32(e)) {
		aA = 4
		goto A
	}
	if e == 90 {
		goto cy
	}
	ge = 8
cz:
	if e == 89 {
		goto cA
	}
	gf = ge
cB:
	aA = gf
	goto A
cy:
	ge = 4
	goto cz
cA:
	gf = 2
	goto cB
ag:
	if base.F64_lt(ae, float64(0)) != 0 {
		goto cC
	}
	gg = 2147483647
cD:
	if base.F64_ne(ae, ae) != 0 {
		goto cE
	}
	gh = gg
cF:
	cv = gh
	goto cr
cq:
	if cu*aA+bb <= bc {
		cw = cu
		goto af
	}
	q = bI
	goto r
cC:
	gg = -2147483648
	goto cD
cE:
	gh = 0
	goto cF
ah:
	if base.F64_lt(q, float64(0)) != 0 {
		goto cG
	}
	gi = 2147483647
cH:
	if base.F64_ne(q, q) != 0 {
		goto cI
	}
	gj = gi
cJ:
	gk = gj
	goto cs
cG:
	gi = -2147483648
	goto cH
cI:
	gj = 0
	goto cJ
cu:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	Q = base.I32_trunc_sat_f64_u(v)
cK:
	if 2147483646 < uint32(Q) {
		goto ak
	}
	if base.F64_ne(v, base.F64_convert_i32_u(Q)) != 0 {
		goto ak
	}
	t = b + 1456
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = gn + j
	nj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(nj) <= uint32(Q) {
		goto cL
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(Q) < uint32(nk) {
		goto cM
	}
cL:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(t))) = dL
m:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jM
	goto x
aj:
	if base.F64_gt(v, float64(0)) != 0 {
		goto cN
	}
	gm = 0
cO:
	Q = gm
	goto cK
cN:
	gm = -1
	goto cO
ak:
	jH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jK
	Fn1121(m, b+1456, b+48, b+32)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto m
cM:
	nl = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	C = *(*int64)(unsafe.Add(a, uint32(gn+nl+Q<<3)))
	if C == 0 {
		dM = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = dM
		*(*int64)(unsafe.Add(a, uint32(t))) = dM
		goto m
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = C
		goto m
	}
	if C&4398046511104 != 0 {
		Fn2482(m, t, C)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto m
D:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 0
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+j)))
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j6
	cz = Fn1083(m, b+928)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if cz == -1 {
		goto cP
	}
	if cz < gs {
		goto cQ
	}
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dU
s:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if base.I32_wrap_i64(d2) != 0 {
		goto cR
	}
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		goto g
	}
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*float64)(unsafe.Add(a, uint32(l0))) = iy
	goto b
cx:
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jS
	I = Fn1083(m, b+816)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if I == -1 {
		goto cS
	}
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cy + j
	np = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(np) <= uint32(I) {
		goto g
	}
	nq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(nq) <= uint32(I) {
		goto g
	}
	nr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jT = *(*int64)(unsafe.Add(a, uint32(cy+nr+I<<3)))
	if jT == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(j)
	dl = base.F64_convert_i32_s(I)
	if -1 < I {
		S = I
		goto cT
	}
	if base.F64_gt(dl, float64(0)) != 0 {
		goto cU
	}
	gp = 0
cV:
	S = gp
cT:
	if 2147483646 < uint32(S) {
		goto al
	}
	if base.F64_ne(dl, base.F64_convert_i32_u(S)) != 0 {
		goto al
	}
	ns = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(ns) <= uint32(S) {
		goto cW
	}
	nt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(S) < uint32(nt) {
		goto cX
	}
cW:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dO
t:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jV
cY:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j0
	goto b
cS:
	nw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nw != 195 {
		goto g
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j2
	T = b + 1696
	bd = b + 768
	nx = m.G0
	o = nx - 48
	m.G0 = o
	ny = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if ny == 195 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
am:
	m.G0 = o + 48
	pJ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(pJ, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	nC = *(*int32)(unsafe.Add(a, _consts[0]))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+j)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(nD)
	goto b
cU:
	gp = -1
	goto cV
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dl
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dQ
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jY
	Fn1121(m, b+1504, b+800, b+784)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto cY
cX:
	nu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cy+nu+S<<3)))
	if D == 0 {
		dP = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dP
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dP
		goto t
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = D
		goto t
	}
	if D&4398046511104 != 0 {
		gq = b + 1696
		*(*int64)(unsafe.Add(a, uint32(gq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto t
cZ:
	nz = *(*int32)(unsafe.Add(a, _consts[0]))
	pI = *(*float64)(unsafe.Add(a, uint32(bd)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+base.I32_trunc_sat_f64_u(pI))))
	if nA != 6 {
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(T))) = 0
		goto am
	}
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = dR
	dS = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = dS
	j3 = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = j4
	*(*int64)(unsafe.Add(a, uint32(o))) = dS
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dR
	nB = Fn2594(m, o+16, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	if nB != 0 {
		goto c0
	}
	iv = float64(0)
c1:
	*(*float64)(unsafe.Add(a, uint32(T))) = iv
	goto am
c0:
	iv = float64(1)
	goto c1
cP:
	if base.I32_wrap_i64(dT) != 195 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dT
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iw
	nH = *(*int32)(unsafe.Add(a, uint32(gr+base.I32_trunc_sat_f64_u(iw))))
	if nH != 6 {
		goto E
	}
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dZ
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kc
	d0 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dZ
	nI = Fn2594(m, b+848, b+832)
	a = m.M
	if nI == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(gs)
	goto s
cQ:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(j)
	ix = base.F64_convert_i32_s(cz)
	if e != 195 {
		goto c2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ix
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dW
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dW
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j8
	Fn1086(m, b+1680, b+880, b+864)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto s
c2:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ix
	dX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dX
	dY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dY
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dY
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ka
	Fn1086(m, b+1680, b+912, b+896)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto s
E:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d1
	goto s
b5:
	U = cA
	goto b6
b7:
	cH = U + cB
	if cB < 4 {
		bh = U
		cI = 374761393
		goto c3
	}
	bg = U
	gM = 374761393
c4:
	gN = bg + 4
	nK = *(*int32)(unsafe.Add(a, uint32(be+4+bg)))
	gO = base.I32_rotl(nK*-1028477379+gM, int32(17)) * 668265263
	if bg+8 <= cH {
		bg = gN
		gM = gO
		goto c4
	}
	bh = gN
	cI = gO
c3:
	if cH == bh {
		cJ = cI
		goto c5
	}
	nL = *(*int32)(unsafe.Add(a, uint32(be+bh)+4))
	gP = -1
	cJ = base.I32_rotl(nL&int32(int64(gP<<(uint((cH-bh)<<3)%32))^int64(gP))*-1028477379+cI, int32(17)) * 668265263
c5:
	gQ = (int32(uint32(cJ)>>15) ^ cJ) * -2048144777
	gR = (int32(uint32(gQ)>>13) ^ gQ) * -1028477379
	h = int32(uint32(gR)>>16) ^ gR
	goto W
b8:
	gx = gw + U
	gy = 0
	gz = gy
	cC = gy
	aB = U + 2
	cD = 374761393
c6:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(be+aB+2))))
	gB = int32(int64(gA&255<<(uint(cC)%32)) | int64(gz))
	gC = cC + 8
	if gC != 32 {
		cE = gB
		bf = gC
		aC = cD
		goto c7
	}
	gD = 0
	cE = gD
	bf = gD
	aC = base.I32_rotl(gB*-1028477379+cD, int32(17)) * 668265263
c7:
	gE = int32(uint32(gA) >> 8)
	if gE == 0 {
		cF = cE
		cG = bf
		goto c8
	}
	gF = int32(int64(gE<<(uint(bf)%32)) | int64(cE))
	gG = bf + 8
	if gG == 32 {
		goto c9
	}
	cF = gF
	cG = gG
c8:
	if gx <= aB {
		goto da
	}
	gJ = cF
	gK = cG
	gL = aC
db:
	gz = gJ
	cC = gK
	aB = aB + 2
	cD = gL
	goto c6
da:
	if cG == 0 {
		aD = aC
		goto y
	}
	aD = base.I32_rotl(cF*-1028477379+aC, int32(17)) * 668265263
	goto y
c9:
	gH = base.I32_rotl(gF*-1028477379+aC, int32(17)) * 668265263
	gI = 0
	if aB < gx {
		gJ = gI
		gK = gI
		gL = gH
		goto db
	}
	aD = gH
	goto y
dc:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lL
	Fn1128(m, l0, b+144, b+128, b+112)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto b
h:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ly
	K = y + -1
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	pZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bC = ab + base.I32_trunc_sat_f64_u(pZ)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if ik != 0 {
		goto dd
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	dk = K * 20
	po = int32(*(*uint8)(unsafe.Add(a, uint32(ab+dj+dk+16))))
	if po&1 == 0 {
		goto de
	}
	il = dk + 8
	im = dj
df:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	in = *(*int32)(unsafe.Add(a, uint32(ab+il+im)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(in)
	if in != 0 {
		goto dg
	}
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	goto b
dh:
	y = cV + 1
	goto h
an:
	if cY != 0 {
		y = cY
		goto h
	}
	goto c
ao:
	if base.F64_lt(af, float64(0)) != 0 {
		goto di
	}
	hu = 2147483647
dj:
	if base.F64_ne(af, af) != 0 {
		goto dk
	}
	hv = hu
dl:
	cY = hv
	goto an
b9:
	if base.I32_wrap_i64(w) != 5 {
		goto dm
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if hj == 0 {
		goto c
	}
	n4 = 0
	n5 = *(*int32)(unsafe.Add(a, _consts[33]))
	n6 = *(*int32)(unsafe.Add(a, uint32(l+n5+bi*24)+8))
	bo = n6 + l + 17
	cV = n4
dn:
	n7 = *(*int32)(unsafe.Add(a, uint32(bo+-5)))
	if n7 != base.I32_trunc_sat_f64_u(z) {
		goto do
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if n8&255 == 5 {
		goto dh
	}
do:
	hk = cV + 1
	if hj != hk {
		bo = bo + 12
		cV = hk
		goto dn
	}
	goto c
l:
	if W == 0 {
		goto c
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	af = base.F64_add(base.F64_div(base.F64_convert_i32_s(W-n3), float64(20)), float64(1))
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	cY = base.I32_trunc_sat_f64_s(af)
	goto an
ca:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if g1&8 != 0 {
		goto dp
	}
	if cL < 1 {
		goto c
	}
	aF = aE
dq:
	cM = l + aF
	nP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if nP != h {
		goto dr
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	if g2 == base.I32_trunc_sat_f64_u(z) {
		W = aF
		goto l
	}
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(cM+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(g2)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d3
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kj
	nQ = Fn2594(m, b+656, b+640)
	a = m.M
	if nQ != 0 {
		W = aF
		goto l
	}
dr:
	g3 = aF + 20
	if g3 < gV {
		aF = g3
		goto dq
	}
	goto c
cb:
	gY = gW
	goto cc
dp:
	if g1&32 == 0 {
		goto ds
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kl
	g4 = b + 1696
	nR = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[0]))
	pL = *(*float64)(unsafe.Add(a, uint32(b+704)))
	bk = g5 + base.I32_trunc_sat_f64_u(pL)
	nS = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cN = g5 + nS
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+19)))
	bl = cO & 31
	g6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	g7 = int32(1) << (uint(cO) % 32)
	if g7 < 16 {
		bm = nR
		goto ap
	}
	if 15 < uint32(bl) {
		goto dt
	}
	aN = base.F64_convert_i32_u(int32(5) << (uint(bl) % 32))
du:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	bm = base.I32_trunc_sat_f64_s(aN)
ap:
	cP = int32(int64(cN) + int64(int32(20)<<(uint(cO)%32)))
	if bm == 0 {
		goto dv
	}
	base.MemoryFill(m, cP, int32(0), bm)
dv:
	if g6 < 1 {
		goto dw
	}
	bn = 0
dx:
	nU = *(*int32)(unsafe.Add(a, uint32(cN+bn*20)))
	g8 = nU
dy:
	aG = g8 & int32(int64(int32(2)<<(uint(bl)%32))+int64(int32(-1)))
	if g7 < 32769 {
		goto dz
	}
	g9 = 2
	ha = cP + int32(uint32(aG)>>(uint(g9)%32))*20 + aG<<(uint(g9)%32)&12
	nV = *(*int32)(unsafe.Add(a, uint32(ha)))
	if nV != 0 {
		goto ar
	}
	hb = bn + 1
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	cQ = hb
dA:
	if cQ != g6 {
		bn = cQ
		goto dx
	}
dw:
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(g4))) = d4
	*(*int64)(unsafe.Add(a, uint32(g4)+8)) = d4
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	nY = nX & 223
	*(*uint8)(unsafe.Add(a, uint32(bk)+4)) = uint8(nY)
ds:
	he = l + aE
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(he)+19)))
	hf = int32(int64(he) + int64(int32(20)<<(uint(cR)%32)))
	hg = h
dB:
	aH = hg & int32(int64(int32(2)<<(uint(cR)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cR)%32) < 32769 {
		goto dC
	}
	hh = 2
	nZ = *(*int32)(unsafe.Add(a, uint32(hf+int32(uint32(aH)>>(uint(hh)%32))*20+aH<<(uint(hh)%32)&12)))
	cS = nZ
dD:
	if cS == 0 {
		goto c
	}
	cT = aE + -20 + cS*20
	cU = l + cT
	n1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if n1 != h {
		goto dE
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if hi == base.I32_trunc_sat_f64_u(z) {
		W = cT
		goto l
	}
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(hi)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d5
	km = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kn
	n2 = Fn2594(m, b+688, b+672)
	a = m.M
	if n2 != 0 {
		W = cT
		goto l
	}
dE:
	hg = aH + 1
	goto dB
aq:
	nT = Fn2490(m, aN)
	a = m.M
	bm = nT
	goto ap
dt:
	aN = base.F64_convert_i32_s(int32(10) << (uint(bl) % 32))
	goto du
dF:
	hd = bn + 1
	*(*uint16)(unsafe.Add(a, uint32(hc))) = uint16(hd)
	cQ = hd
	goto dA
ar:
	g8 = aG + 1
	goto dy
dz:
	hc = cP + aG>>3*20 + aG<<1&14
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	if nW == 0 {
		goto dF
	}
	goto ar
dC:
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(hf+aH>>3*20+aH<<1&14))))
	cS = n0
	goto dD
dm:
	if bi == 1 {
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, _consts[33]))
	hm = bi * 24
	hn = hl + hm
	ho = l + hn
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ho)+6)))
	if 11 < uint32(bp) {
		goto dG
	}
	if bp == 0 {
		goto c
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	cW = l + n9 + 8
	cX = 0
dH:
	oa = *(*int32)(unsafe.Add(a, uint32(cW)))
	if oa == h {
		goto dI
	}
	hp = cX + 1
	if bp != hp {
		cW = cW + 12
		cX = hp
		goto dH
	}
	goto c
as:
	oc = *(*int32)(unsafe.Add(a, uint32(l+hr+hm)+8))
	hs = l + oc + bq*12
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if ht == base.I32_trunc_sat_f64_u(z) {
		y = bq
		goto h
	}
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(hs+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ht)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d6
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kp
	od = Fn2594(m, b+736, b+720)
	a = m.M
	if od == 0 {
		goto c
	}
	y = bq
	goto h
dI:
	hr = hl
	bq = cX + 1
	goto as
dG:
	hq = Fn1585(m, hn, bp, h)
	a = m.M
	if hq == 0 {
		goto c
	}
	ob = *(*int32)(unsafe.Add(a, _consts[33]))
	hr = ob
	bq = hq
	goto as
di:
	hu = -2147483648
	goto dj
dk:
	hv = 0
	goto dl
aa:
	if h != 212292208 {
		goto at
	}
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ec
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kH
	ed = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ec
	os = Fn2594(m, b+560, b+544)
	a = m.M
	if os == 0 {
		goto at
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kJ
	goto b
cf:
	if B == 0 {
		goto dJ
	}
	if B != 7 {
		goto au
	}
	pN = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(pN) != 0 {
		goto au
	}
dJ:
	Fn1412(m, b+1616, cK)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
dK:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if ea == 0 {
		goto ch
	}
	am = ea
	goto Z
X:
	oh = *(*int32)(unsafe.Add(a, _consts[0]))
	pM = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hx = oh + base.I32_trunc_sat_f64_u(pM)
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(hx)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kv
	oi = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(oi)
	goto Y
cg:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ku
	Fn1129(m, b+1696, b+576)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if og == 7 {
		goto X
	}
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d8
	goto Y
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d9
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kx
	hy = base.I32_wrap_i64(d9)
	if hy == 7 {
		goto av
	}
	if hy != 33 {
		goto dL
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kz
	Fn1131(m, b+1680, b+624)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	pO = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bK = kA
	iA = pO
dM:
	if base.I32_wrap_i64(bK) == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = iA
dN:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kF
	goto dK
aw:
	Fn1412(m, b+1696, cK)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto dN
av:
	op = *(*int32)(unsafe.Add(a, _consts[0]))
	pP = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hz = op + base.I32_trunc_sat_f64_u(pP)
	kD = int64(*(*uint8)(unsafe.Add(a, uint32(hz)+5)))
	oq = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	bK = kD
	iA = base.F64_convert_i32_s(oq)
	goto dM
dL:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kC
	Fn1129(m, b+1696, b+608)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if oo != 7 {
		goto aw
	}
	goto av
at:
	if base.I32_wrap_i64(am) == 33 {
		goto dc
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = am
	ag = iB
dO:
	br = base.I32_wrap_i64(bL)
	if br == 7 {
		bO = bL
		dn = ag
		goto ax
	}
	if br == 36 {
		goto dP
	}
	if br != 72 {
		goto j
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kL
	J = Fn1083(m, b+448)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if J == -1 {
		goto dQ
	}
	cZ = base.I32_trunc_sat_f64_u(ag)
	c0 = f + cZ
	ou = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(ou) <= uint32(J) {
		goto j
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if uint32(ov) <= uint32(J) {
		goto j
	}
	ow = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	kM = *(*int64)(unsafe.Add(a, uint32(f+ow+J<<3)))
	if kM == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(cZ)
	dm = base.F64_convert_i32_s(J)
	if -1 < J {
		X = J
		goto dR
	}
	if base.F64_gt(dm, float64(0)) != 0 {
		goto dS
	}
	hA = 0
dT:
	X = hA
dR:
	if 2147483646 < uint32(X) {
		goto ay
	}
	if base.F64_ne(dm, base.F64_convert_i32_u(X)) != 0 {
		goto ay
	}
	u = b + 1584
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = hB + cZ
	ox = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(ox) <= uint32(X) {
		goto dU
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if uint32(X) < uint32(oy) {
		goto dV
	}
dU:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(u))) = ee
n:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kR
	goto b
dW:
	y = df + 1
	goto h
F:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
ax:
	c4 = base.I32_trunc_sat_f64_u(dn)
	if bO != 7 {
		goto dX
	}
	if c4 == 0 {
		goto F
	}
dX:
	if c4 == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	A = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	Z = f + c4
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if bt != 0 {
		goto dY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = dn
	oO = *(*int32)(unsafe.Add(a, uint32(Z)))
	c5 = oO * 20
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hE = c5 + aI
	if base.I32_wrap_i64(x) != 5 {
		goto dZ
	}
	if c5 < 1 {
		goto d
	}
	hF = base.I32_trunc_sat_f64_u(A)
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto d0
	}
	hH = hG
d1:
	bu = aI
d2:
	hI = f + bu
	oP = *(*int32)(unsafe.Add(a, uint32(hI+4)))
	if oP != hH {
		goto d3
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+18))))
	if oQ&255 == 5 {
		aa = bu
		goto o
	}
d3:
	hJ = bu + 20
	if hJ < hE {
		bu = hJ
		goto d2
	}
d:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eq
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lh
	ig = base.I32_wrap_i64(eq)
	if ig == 7 {
		goto az
	}
	if ig != 33 {
		goto d4
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lj
	Fn1131(m, b+1680, b+224)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
aA:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ln
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bP
	if base.I32_wrap_i64(bP) != 0 {
		bQ = bP
		goto d5
	}
	Fn1412(m, b+1696, br)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lp
	pX = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ii = base.I32_trunc_sat_f64_u(ag)
	if base.I32_trunc_sat_f64_u(pX) == ii {
		goto d6
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	bQ = lq
d5:
	if base.I32_wrap_i64(bQ) == 33 {
		goto d7
	}
	pY = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	es = bQ
	do = pY
	ij = base.I32_trunc_sat_f64_u(ag)
d8:
	if ij != base.I32_trunc_sat_f64_u(do) {
		bL = es
		ag = do
		goto dO
	}
	goto F
j:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k7
	Fn1129(m, b+1696, b+384)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bN
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = k8
	if bN == 0 {
		goto F
	}
	pU = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bO = bN
	dn = pU
	goto ax
dP:
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	kW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1624)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	pS = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 0
	hC = base.I32_trunc_sat_f64_u(pS)
	hD = *(*int32)(unsafe.Add(a, uint32(f+hC)))
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	c2 = Fn1083(m, b+528)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if c2 == -1 {
		goto d9
	}
	if hD <= c2 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(hC)
	iE = base.F64_convert_i32_s(c2)
	if kW != 195 {
		goto ea
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 195
	c3 = b + 1648
eb:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(c3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k3
	Fn1086(m, b+1552, b+512, b+496)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if oM != 0 {
		goto aB
	}
	pT = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	iF = pT
ec:
	if base.I32_trunc_sat_f64_u(iF) == 0 {
		goto j
	}
aB:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k5
	goto b
dQ:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if oB != 195 {
		goto j
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kT
	Y = b + 1696
	bs = b + 400
	oC = m.G0
	p = oC - 48
	m.G0 = p
	oD = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if oD == 195 {
		goto ed
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
aC:
	m.G0 = p + 48
	pR = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(pR, float64(0)) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	oH = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ag))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(oH)
	goto b
dS:
	hA = -1
	goto dT
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = dm
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eg
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eg
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kP
	Fn1121(m, b+1584, b+432, b+416)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto n
dV:
	oz = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	E = *(*int64)(unsafe.Add(a, uint32(hB+oz+X<<3)))
	if E == 0 {
		ef = 0
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = ef
		*(*int64)(unsafe.Add(a, uint32(u))) = ef
		goto n
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(u))) = E
		goto n
	}
	if E&4398046511104 != 0 {
		Fn2482(m, u, E)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto n
ed:
	oE = *(*int32)(unsafe.Add(a, _consts[0]))
	pQ = *(*float64)(unsafe.Add(a, uint32(bs)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+base.I32_trunc_sat_f64_u(pQ))))
	if oF != 6 {
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(Y))) = 0
		goto aC
	}
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = eh
	ei = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ei
	kU = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kV
	*(*int64)(unsafe.Add(a, uint32(p))) = ei
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eh
	oG = Fn2594(m, p+16, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	if oG != 0 {
		goto ee
	}
	iC = float64(0)
ef:
	*(*float64)(unsafe.Add(a, uint32(Y))) = iC
	goto aC
ee:
	iC = float64(1)
	goto ef
ea:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 67
	c3 = b + 1632
	goto eb
u:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = el
	iF = float64(0)
	goto ec
d9:
	if base.I32_wrap_i64(bM) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iD
	oJ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(iD))))
	if oJ != 6 {
		goto u
	}
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ej
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kZ
	ek = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	oK = Fn2594(m, b+480, b+464)
	a = m.M
	if oK == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_s(hD)
	goto aB
aD:
	if di != 0 {
		y = di
		goto h
	}
	goto d
aE:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto eg
	}
	id = 2147483647
eh:
	if base.F64_ne(ah, ah) != 0 {
		goto ei
	}
	ie = id
ej:
	di = ie
	goto aD
dY:
	if base.I32_wrap_i64(x) != 5 {
		goto ek
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if h2 == 0 {
		goto d
	}
	o6 = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[33]))
	o8 = *(*int32)(unsafe.Add(a, uint32(f+o7+bt*24)+8))
	bz = f + 17 + o8
	df = o6
el:
	o9 = *(*int32)(unsafe.Add(a, uint32(bz+-5)))
	if o9 != base.I32_trunc_sat_f64_u(A) {
		goto em
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if pa&255 == 5 {
		goto dW
	}
em:
	h3 = df + 1
	if h2 != h3 {
		bz = bz + 12
		df = h3
		goto el
	}
	goto d
o:
	if aa == 0 {
		goto d
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ah = base.F64_add(base.F64_div(base.F64_convert_i32_s(aa-o5), float64(20)), float64(1))
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto aE
	}
	di = base.I32_trunc_sat_f64_s(ah)
	goto aD
dZ:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hK&8 != 0 {
		goto en
	}
	if c5 < 1 {
		goto d
	}
	aJ = aI
eo:
	c6 = f + aJ
	oR = *(*int32)(unsafe.Add(a, uint32(c6)))
	if oR != h {
		goto ep
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	if hL == base.I32_trunc_sat_f64_u(A) {
		aa = aJ
		goto o
	}
	em = int64(*(*uint8)(unsafe.Add(a, uint32(c6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(hL)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = em
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = la
	oS = Fn2594(m, b+288, b+272)
	a = m.M
	if oS != 0 {
		aa = aJ
		goto o
	}
ep:
	hM = aJ + 20
	if hM < hE {
		aJ = hM
		goto eo
	}
	goto d
d0:
	hH = hF
	goto d1
en:
	if hK&32 == 0 {
		goto eq
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lc
	hN = b + 1696
	oT = 0
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	pV = *(*float64)(unsafe.Add(a, uint32(b+336)))
	bv = hO + base.I32_trunc_sat_f64_u(pV)
	oU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c7 = hO + oU
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+19)))
	bw = c8 & 31
	hP = *(*int32)(unsafe.Add(a, uint32(bv)))
	hQ = int32(1) << (uint(c8) % 32)
	if hQ < 16 {
		bx = oT
		goto aF
	}
	if 15 < uint32(bw) {
		goto er
	}
	aO = base.F64_convert_i32_u(int32(5) << (uint(bw) % 32))
es:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aG
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aG
	}
	bx = base.I32_trunc_sat_f64_s(aO)
aF:
	c9 = int32(int64(c7) + int64(int32(20)<<(uint(c8)%32)))
	if bx == 0 {
		goto et
	}
	base.MemoryFill(m, c9, int32(0), bx)
et:
	if hP < 1 {
		goto eu
	}
	by = 0
ev:
	oW = *(*int32)(unsafe.Add(a, uint32(c7+by*20)))
	hR = oW
ew:
	aK = hR & int32(int64(int32(2)<<(uint(bw)%32))+int64(int32(-1)))
	if hQ < 32769 {
		goto ex
	}
	hS = 2
	hT = c9 + int32(uint32(aK)>>(uint(hS)%32))*20 + aK<<(uint(hS)%32)&12
	oX = *(*int32)(unsafe.Add(a, uint32(hT)))
	if oX != 0 {
		goto aH
	}
	hU = by + 1
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	da = hU
ey:
	if da != hP {
		by = da
		goto ev
	}
eu:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(hN))) = en
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = en
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	o0 = oZ & 223
	*(*uint8)(unsafe.Add(a, uint32(bv)+4)) = uint8(o0)
eq:
	hX = f + aI
	db = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+19)))
	hY = int32(int64(hX) + int64(int32(20)<<(uint(db)%32)))
	hZ = h
ez:
	aL = hZ & int32(int64(int32(2)<<(uint(db)%32))+int64(int32(-1)))
	if int32(1)<<(uint(db)%32) < 32769 {
		goto eA
	}
	h0 = 2
	o1 = *(*int32)(unsafe.Add(a, uint32(hY+int32(uint32(aL)>>(uint(h0)%32))*20+aL<<(uint(h0)%32)&12)))
	dc = o1
eB:
	if dc == 0 {
		goto d
	}
	dd = aI + -20 + dc*20
	de = f + dd
	o3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if o3 != h {
		goto eC
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if h1 == base.I32_trunc_sat_f64_u(A) {
		aa = dd
		goto o
	}
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(de)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(h1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eo
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = le
	o4 = Fn2594(m, b+320, b+304)
	a = m.M
	if o4 != 0 {
		aa = dd
		goto o
	}
eC:
	hZ = aL + 1
	goto ez
aG:
	oV = Fn2490(m, aO)
	a = m.M
	bx = oV
	goto aF
er:
	aO = base.F64_convert_i32_s(int32(10) << (uint(bw) % 32))
	goto es
eD:
	hW = by + 1
	*(*uint16)(unsafe.Add(a, uint32(hV))) = uint16(hW)
	da = hW
	goto ey
aH:
	hR = aK + 1
	goto ew
ex:
	hV = c9 + aK>>3*20 + aK<<1&14
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	if oY == 0 {
		goto eD
	}
	goto aH
eA:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(hY+aL>>3*20+aL<<1&14))))
	dc = o2
	goto eB
ek:
	if bt == 1 {
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[33]))
	h5 = bt * 24
	h6 = h4 + h5
	h7 = f + h6
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(h7)+6)))
	if 11 < uint32(bA) {
		goto eE
	}
	if bA == 0 {
		goto d
	}
	pb = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	dg = f + pb + 8
	dh = 0
eF:
	pc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if pc == h {
		goto eG
	}
	h8 = dh + 1
	if bA != h8 {
		dg = dg + 12
		dh = h8
		goto eF
	}
	goto d
aI:
	pe = *(*int32)(unsafe.Add(a, uint32(f+ia+h5)+8))
	ib = f + pe + bB*12
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if ic == base.I32_trunc_sat_f64_u(A) {
		y = bB
		goto h
	}
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(ib+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ic)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ep
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lg
	pf = Fn2594(m, b+368, b+352)
	a = m.M
	if pf == 0 {
		goto d
	}
	y = bB
	goto h
eG:
	ia = h4
	bB = dh + 1
	goto aI
eE:
	h9 = Fn1585(m, h6, bA, h)
	a = m.M
	if h9 == 0 {
		goto d
	}
	pd = *(*int32)(unsafe.Add(a, _consts[33]))
	ia = pd
	bB = h9
	goto aI
eg:
	id = -2147483648
	goto eh
ei:
	ie = 0
	goto ej
az:
	pW = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ih = f + base.I32_trunc_sat_f64_u(pW)
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(ih)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lm
	pj = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(pj)
	goto aA
d4:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ll
	Fn1129(m, b+1696, b+208)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if pi == 7 {
		goto az
	}
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = er
	goto aA
d6:
	pm = Fn1328(m)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 7
	iG = base.F64_convert_i32_u(pm)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = iG
	es = 7
	do = iG
	ij = ii
	goto d8
d7:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lw
	Fn1128(m, l0, b+192, b+176, b+160)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto b
eH:
	px = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ip = ab + px
	iq = K << 3
	lF = int64(*(*uint8)(unsafe.Add(a, uint32(ip+K+iq&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lF
	p0 = *(*float64)(unsafe.Add(a, uint32(ip+iq+K&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = p0
	goto b
de:
	pv = m.G0
	i = pv - 48
	m.G0 = i
	pw = *(*int32)(unsafe.Add(a, _consts[0]))
	io = pw + (dj + dk)
	iH = *(*float64)(unsafe.Add(a, uint32(io)+8))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(io)+17)))
	if an != 58 {
		goto eI
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = iH
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = an
	ev = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ev
	*(*int64)(unsafe.Add(a, uint32(i))) = ev
	Fn2591(m, i+32, i)
	a = m.M
	lD = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lE
eJ:
	m.G0 = i + 48
	goto b
dd:
	pp = 0
	pq = *(*int32)(unsafe.Add(a, _consts[33]))
	pr = *(*int32)(unsafe.Add(a, uint32(ab+pq+ik*24)+8))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(ab+pr+K*12+16))))
	if ps&1 == pp {
		goto eH
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	il = K<<3 + K&-8 + 8
	im = pt
	goto df
dg:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lC
	Fn1693(m, l0, b+256, b+240)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto b
eI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*float64)(unsafe.Add(a, uint32(l0))) = iH
	goto eJ
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, e, dm, i1, i2, dn, i3, i4, do, i5, i6, i7, i8, i9, ja, bF int64
	var jb, jc, jd, je, dp, dq, jf, jg, Y, jh, ji, jj, jk, dr, ds, jl int64
	var jm, jn, jo, jp, jq, jr, js, bG, jt, dt, du, ju, jv, Z, jw, jx int64
	var jy, jz, aI, jA, jB, jC, bH, jD, jE, jF, jG, jH, jI, jJ, dv, dw int64
	var jK, jL, jM, jN, p, jO, jP, dx, jQ, jR, I, bI, dy, dz, jS, jT int64
	var aa, jU, jV, jW, jX, jY, jZ, bJ, j0, dA, dB, dC, j1, j2, dD, j3 int64
	var j4, dE, dF, aJ, bK, x, dG, j5, j6, dH, dI, dJ, dK, j7, j8, j9 int64
	var ka, kb, k, kc, kd, dL, ke, kf, kg, kh, dM, dN, ki, kj, dO, kk int64
	var kl, km, dP, dQ, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, dR, kx int64
	var ky, dS, kz, kA, kB, kC, aK, kD, kE, dT, bL, kF, kG, dU, kH, kI int64
	var kJ, kK, kL, dV, dW, dX, kM, kN, kO, kP, kQ, dY, f, dZ, kR, kS int64
	var kT, kU, d0, d1, kV, kW, d2, kX, kY, d3, kZ, k0, k1, k2, k3, d4 int64
	var k4, k5, k6, d5, k7, k8, k9, la, lb, lc, ld, bM, le, lf, lg, lh int64
	var li, d6, d7, lj, lk, aL, ll, lm, ln, lo, lp, lq, lr, ls, d8, lt int64
	var lu, lv, lw, lx, ly, lz, bN, ab, lA, lB, lC, lD, lE, lF, lG, lH int64
	var lI, lJ, lK, lL, lM, d9, ea, eb, ec, lN, lO, lP, lQ, ed, ee, lR int64
	var lS, ef, lT, lU, eg, lV, lW, lX, lY, lZ, eh, l4, l5, bO, l6, l7 int64
	var l8, l9, ma, mb, mc, md, me, mf, mg, mh, bP, mi, bQ, mj, mk, ei int64
	var ml, mm, mn, mo, mp, mq, mr, ms, ej, mt, mu, ek, mv, mw, mx, my int64
	var mz, mA, mB, mC, mD, mE, bR, mF, mG, mH, mI int64
	var mJ, b, aM, r, w, J, el, K, g, bS, em, en, eo, ep, eq, bT int32
	var bU, ac, er, es, et, eu, bV, aN, ad, ev, ew, ex, bW, bX, ey, ez int32
	var eA, eB, eC, bY, aO, eD, eE, mK, eF, aP, bZ, mL, eG, C, eH, eI int32
	var ae, D, eJ, b0, af, eK, eL, ag, b1, mM, eM, mN, eN, b2, b3, aQ int32
	var eO, eP, eQ, aR, b4, aS, mO, eR, ah, eS, eT, mP, eU, eV, mQ, eW int32
	var b5, mR, mS, eX, b6, eY, eZ, ai, e0, mT, mU, b7, b8, b9, mV, e1 int32
	var mW, aj, mX, e2, e3, e4, e5, aT, mY, ca, cb, mZ, e6, e7, m0, aU int32
	var e8, m1, e9, fa, m2, fb, fc, cc, cd, m3, fd, ce, fe, m4, ff, ak int32
	var m5, s, fg, fh, m6, fi, fj, fk, m7, fl, fm, m8, fn, fo, m9, na int32
	var nb, fp, nc, nd, cf, ne, nf, ng, cg, nh, ni, fq, nj, nk, nl, nm int32
	var fr, nn, no, np, fs, nq, nr, ns, nt, ft, nu, nv, nw, fu, fv, fw int32
	var nx, ch, ny, fx, nz, aV, fy, ci, nA, nB, nC, nD, nE, nF, fz, cj int32
	var fA, fB, fC, t, ck, cl, fD, L, aW, fE, fF, fG, fH, fI, cm, al int32
	var cn, fJ, fK, fL, fM, co, aX, am, fN, fO, fP, cp, cq, fQ, fR, fS int32
	var fT, fU, nG, nH, cr, aY, fV, fW, nI, fX, aZ, cs, nJ, fY, E, fZ int32
	var f0, an, a0, nK, nL, l, d, y, u, nM, F, a1, nN, ct, ao, f1 int32
	var f2, f3, f4, a2, f5, nO, nP, f6, f7, ap, cu, nQ, f8, nR, f9, ga int32
	var nS, gb, a3, nT, cv, cw, a4, gc, gd, nU, a5, cx, a6, nV, ge, aq int32
	var gf, gg, nW, gh, gi, nX, gj, cy, nY, nZ, gk, cz, gl, gm, ar, gn int32
	var n0, n1, cA, cB, cC, n2, gp, n3, N, n4, gq, gr, gs, n5, n6, a7 int32
	var gt, n7, n8, gu, gv, gw, gx, gy, gz, a8, n9, cD, cE, oa, gA, gB int32
	var ob, gC, gD, oc, gE, gF, gG, od, q, oe, of, cF, og, oh, oi, oj int32
	var cG, ok, ol, om, gH, on, oo, op, oq, or, gI, n, gJ, gK, gL, gM int32
	var gN, os, a9, gO, ot, gP, as, O, ou, z, gQ, gR, ov, ba, ow, ox int32
	var oy, gS, oz, gT, gU, oA, oB, oC, gV, gW, oD, cH, oE, oF, oG, cI int32
	var oH, oI, gX, oJ, oK, oL, gY, gZ, h, c, A, P, bb, oM, cJ, at int32
	var g0, g1, g2, g3, bc, g4, oN, oO, g5, g6, au, cK, oP, g7, oQ, g8 int32
	var g9, oR, ha, bd, oS, cL, cM, be, hb, hc, oT, bf, cN, bg, oU, hd int32
	var av, he, hf, oV, hg, hh, oW, hi, cO, oX, oY, hj, cP, hk, hl, aw int32
	var hm, oZ, o0, cQ, cR, cS, o1, hn, o2, Q, o3, ho, o4, o5, o6, bh int32
	var cT, o7, o8, hp, hq, hr, hs, ht, bi, o9, cU, cV, pa, hu, hv, pb int32
	var hw, bj, pc, hx, hy, pd, hz, hA, cW, hB, pe, pf, pg, hC, ph, hD int32
	var pi, pj, pk, hE, pl, pm, hF, cX, hG, pn, bk, po, hH, bl, hI, hJ int32
	var pp, hK, ax, hL, pq, hM, hN, pr, ps, pt, cY, hO, pu, pv, R, hP int32
	var hQ, cZ, S, bm, pw, c0, ay, hR, bn, hS, px, py, hT, hU, az, c1 int32
	var pz, hV, pA, hW, hX, pB, hY, bo, pC, c2, c3, bp, hZ, h0, pD, bq int32
	var c4, br, pE, h1, aA, h2, h3, pF, h4, h5, pG, h6, c5, pH, pI, h7 int32
	var c6, h8, h9, aB, ia, pJ, pK, c7, c8, c9, pL, ib, pM, T, pN, ic int32
	var pO, pP, pQ, bs, da, pR, pS, id, ie, ig, ih, ii, bt, pT, db, dc int32
	var pU, ij, ik, pV, bu, il, pW, im, in, pX, io, ip, dd, iq, pY, pZ int32
	var p0, ir, p1, is, p2, p3, it, iu, de, aC, p4, iv, bv, iw, ix, p5 int32
	var iy, iz, p6, iA, iB, p7, iC, p8, p9, qa, qb, qc, qd, qe, aD, v int32
	var iD, iE, qf, iF, iG, iH, qg, iI, iJ, qh, iK, iL, qi, qj, qk, iM int32
	var ql, qm, df, qn, qo, qp, dg, qq, qr, iN, qs, qt, qu, qv, qw, qx int32
	var qy, bw, G, U, qz, qA, iO, bx, qB, by, qC, bz, qD, bA, qE, o float64
	var dh, bB, qF, bC, iP, qG, di, iQ, B, j, qH, aE, V, qI, iR, iS float64
	var qJ, bD, qK, qL, qM, qN, qO, aF, iT, i, qP, aG, W, qQ, qR, qS float64
	var iU, dj, qT, iV, dk, qU, iW, dl, qV, aH, X, qW, iX, qX, iY, iZ float64
	var qY, bE, qZ, i0 float64
	H = 0
	mJ = m.G0
	b = mJ - 1760
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = H
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = base.I32_wrap_i64(e)
	qy = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(qy)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 7 {
		goto b
	}
	if r == 0 {
		goto b
	}
	if aM&-129 != 67 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = base.I32_trunc_sat_f64_u(bw)
	el = 2147483647
	if uint32(J) < uint32(el) {
		goto aH
	}
	K = el
aI:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*int32)(unsafe.Add(a, uint32(g+J)))
	if aM != 67 {
		goto aJ
	}
	em = 1
	en = bS << (uint(em) % 32)
	if em <= en {
		goto aK
	}
	C = 374761393
n:
	eH = (int32(uint32(C)>>15) ^ C) * -2048144777
	eI = (int32(uint32(eH)>>13) ^ eH) * -1028477379
	ae = int32(uint32(eI)>>16) ^ eI
	D = g + r
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	switch eJ {
	case 0:
		goto aL
	case 1:
		goto b
	default:
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[33]))
	e3 = eJ * 24
	e4 = e2 + e3
	e5 = g + e4
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e5)+6)))
	if 11 < uint32(aT) {
		goto aM
	}
	if aT == 0 {
		goto b
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	ca = 0
	cb = g + mY + 8
aN:
	mZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if mZ == ae {
		goto aO
	}
	e6 = ca + 1
	if aT == e6 {
		goto b
	}
	ca = e6
	cb = cb + 12
	goto aN
aP:
	Fn2501(m, 42, 3360)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn2501(m, 42, 3672)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn2501(m, 42, 3632)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 1760
	return
b:
	if w != 33 {
		goto aS
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aM != 7 {
		Y = e
		by = bx
		goto G
	}
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		Y = e
		by = bx
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	dp = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dq
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jf
	Fn1127(m, b+1712, b+96, b+80)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	qB = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	Y = jg
	by = qB
G:
	fr = base.I32_wrap_i64(Y)
	if fr != 5 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = by
H:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ds
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jq
	Fn1132(m, b+1744, b+48, b+32, b+16, b)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	qC = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(qC, float64(0)) != 0 {
		goto aU
	}
	jr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = js
	goto c
aH:
	K = J
	goto aI
aJ:
	bY = K + bS
	if bS < 4 {
		aP = K
		bZ = 374761393
		goto aV
	}
	aO = K
	eD = 374761393
aW:
	eE = aO + 4
	mK = *(*int32)(unsafe.Add(a, uint32(g+4+aO)))
	eF = base.I32_rotl(mK*-1028477379+eD, int32(17)) * 668265263
	if aO+8 <= bY {
		aO = eE
		eD = eF
		goto aW
	}
	aP = eE
	bZ = eF
aV:
	if bY == aP {
		C = bZ
		goto n
	}
	mL = *(*int32)(unsafe.Add(a, uint32(g+aP)+4))
	eG = -1
	C = base.I32_rotl(mL&int32(int64(eG<<(uint((bY-aP)<<3)%32))^int64(eG))*-1028477379+bZ, int32(17)) * 668265263
	goto n
aK:
	eo = en + K
	ep = 0
	eq = ep
	bT = ep
	bU = 374761393
	ac = K + 2
aX:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(g+ac+2))))
	es = int32(int64(er&255<<(uint(bT)%32)) | int64(eq))
	et = bT + 8
	if et != 32 {
		bV = es
		aN = et
		ad = bU
		goto aY
	}
	eu = 0
	bV = eu
	aN = eu
	ad = base.I32_rotl(es*-1028477379+bU, int32(17)) * 668265263
aY:
	ev = int32(uint32(er) >> 8)
	if ev == 0 {
		bW = bV
		bX = aN
		goto aZ
	}
	ew = int32(int64(ev<<(uint(aN)%32)) | int64(bV))
	ex = aN + 8
	if ex == 32 {
		goto a0
	}
	bW = ew
	bX = ex
aZ:
	if eo <= ac {
		goto a1
	}
	eA = bW
	eB = bX
	eC = ad
a2:
	eq = eA
	bT = eB
	bU = eC
	ac = ac + 2
	goto aX
a1:
	if bX == 0 {
		C = ad
		goto n
	}
	C = base.I32_rotl(bW*-1028477379+ad, int32(17)) * 668265263
	goto n
a0:
	ey = base.I32_rotl(ew*-1028477379+ad, int32(17)) * 668265263
	ez = 0
	if ac < eo {
		eA = ez
		eB = ez
		eC = ey
		goto a2
	}
	C = ey
	goto n
v:
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i8
	m3 = *(*int32)(unsafe.Add(a, _consts[33]))
	qz = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fd = g + base.I32_trunc_sat_f64_u(qz)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+6)))
	if ce != 0 {
		goto a3
	}
	fe = fd + 12
a4:
	m4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if ce != 0 {
		goto a5
	}
	ff = 20
a6:
	ak = cd + -1
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+m4+ff*ak+16))))
	if m5&9 != 8 {
		goto b
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ja
	qA = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	s = base.I32_trunc_sat_f64_u(qA)
	fg = g + s
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iO = *(*float64)(unsafe.Add(a, uint32(l3)))
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(fg)+6)))
	if m6 != 0 {
		goto a7
	}
	fi = g + fh + ak*20
	*(*uint8)(unsafe.Add(a, uint32(fi)+17)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(fi)+8)) = iO
a8:
	if uint32(base.I32_wrap_i64(bF)) < 3 {
		goto i
	}
	if s == 0 {
		goto i
	}
	m7 = 0
	fl = *(*int32)(unsafe.Add(a, _consts[7]))
	if fl == m7 {
		goto i
	}
	fm = int32(uint32(s) >> 4)
	if uint32(s) < uint32(fl) {
		goto a9
	}
	m8 = *(*int32)(unsafe.Add(a, _consts[8]))
	fn = int32(uint32(s) >> 5)
	fo = m8 + fn&134217472 + fn&224
	jb = *(*int64)(unsafe.Add(a, uint32(fo)))
	jc = *(*int64)(unsafe.Add(a, uint32(fo)+16))
	if jb&(int64(1)<<(uint(base.I64_extend_i32_u(fm))%64))&(jc^-1) == 0 {
		goto ba
	}
a9:
	m9 = *(*int32)(unsafe.Add(a, _consts[9]))
	na = 1
	*(*uint8)(unsafe.Add(a, uint32(m9+int32(uint32(s)>>9)))) = uint8(na)
ba:
	nb = *(*int32)(unsafe.Add(a, _consts[16]))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(nb+fm))))
	if fp == 7 {
		goto i
	}
	if fp == 246 {
		goto i
	}
	nc = 7
	nd = *(*int32)(unsafe.Add(a, _consts[34]))
	cf = int32(uint32(s) >> 13)
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(nd+cf))))
	switch ne + -1 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
i:
	jd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = je
	goto c
I:
	if cc == 0 {
		goto b
	}
	cd = cc
	goto v
J:
	if base.F64_lt(U, float64(0)) != 0 {
		goto bd
	}
	fb = 2147483647
be:
	if base.F64_ne(U, U) != 0 {
		goto bf
	}
	fc = fb
bg:
	cc = fc
	goto I
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	af = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if eK&8 != 0 {
		goto bh
	}
	eL = b0 * 20
	if eL < 1 {
		goto b
	}
	ag = af
bi:
	b1 = g + ag
	mM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if mM != ae {
		goto bj
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	if eM == J {
		aj = ag
		goto s
	}
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(b1+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(eM)
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dm
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = i2
	mN = Fn2594(m, b+1536, b+1520)
	a = m.M
	if mN != 0 {
		aj = ag
		goto s
	}
bj:
	eN = ag + 20
	if eN < eL+af {
		ag = eN
		goto bi
	}
	goto b
s:
	if aj == 0 {
		goto b
	}
	mX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	U = base.F64_add(base.F64_div(base.F64_convert_i32_s(aj-mX), float64(20)), float64(1))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cc = base.I32_trunc_sat_f64_s(U)
	goto I
bh:
	if eK&32 == 0 {
		goto bk
	}
	b2 = g + af
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+19)))
	aQ = b3 & 31
	eO = int32(1) << (uint(b3) % 32)
	if eO < 16 {
		aR = 0
		goto K
	}
	if 15 < uint32(aQ) {
		goto bl
	}
	G = base.F64_convert_i32_u(int32(5) << (uint(aQ) % 32))
bm:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aR = base.I32_trunc_sat_f64_s(G)
K:
	b4 = int32(int64(b2) + int64(int32(20)<<(uint(b3)%32)))
	if aR == 0 {
		goto bn
	}
	base.MemoryFill(m, b4, int32(0), aR)
bn:
	if b0 < 1 {
		goto bo
	}
	aS = 0
bp:
	mO = *(*int32)(unsafe.Add(a, uint32(b2+aS*20)))
	eR = mO
bq:
	ah = eR & int32(int64(int32(2)<<(uint(aQ)%32))+int64(int32(-1)))
	if eO < 32769 {
		goto br
	}
	eS = 2
	eT = b4 + int32(uint32(ah)>>(uint(eS)%32))*20 + ah<<(uint(eS)%32)&12
	mP = *(*int32)(unsafe.Add(a, uint32(eT)))
	if mP != 0 {
		goto M
	}
	eU = aS + 1
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	b5 = eU
bs:
	if b5 != b0 {
		aS = b5
		goto bp
	}
bo:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	mS = mR & 223
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(mS)
bk:
	eX = g + af
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+19)))
	eY = int32(int64(eX) + int64(int32(20)<<(uint(b6)%32)))
	eZ = ae
bt:
	ai = eZ & int32(int64(int32(2)<<(uint(b6)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b6)%32) < 32769 {
		goto bu
	}
	e0 = 2
	mT = *(*int32)(unsafe.Add(a, uint32(eY+int32(uint32(ai)>>(uint(e0)%32))*20+ai<<(uint(e0)%32)&12)))
	b7 = mT
bv:
	if b7 == 0 {
		goto b
	}
	b8 = af + -20 + b7*20
	b9 = g + b8
	mV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if mV != ae {
		goto bw
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if e1 == J {
		aj = b8
		goto s
	}
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(e1)
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dn
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i4
	mW = Fn2594(m, b+1568, b+1552)
	a = m.M
	if mW != 0 {
		aj = b8
		goto s
	}
bw:
	eZ = ai + 1
	goto bt
L:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bx
	}
	eP = 2147483647
by:
	if base.F64_ne(G, G) != 0 {
		goto bz
	}
	eQ = eP
bA:
	aR = eQ
	goto K
bl:
	G = base.F64_convert_i32_s(int32(10) << (uint(aQ) % 32))
	goto bm
bx:
	eP = -2147483648
	goto by
bz:
	eQ = 0
	goto bA
bB:
	eW = aS + 1
	*(*uint16)(unsafe.Add(a, uint32(eV))) = uint16(eW)
	b5 = eW
	goto bs
M:
	eR = ah + 1
	goto bq
br:
	eV = b4 + ah>>3*20 + ah<<1&14
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(eV))))
	if mQ == 0 {
		goto bB
	}
	goto M
bu:
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(eY+ai>>3*20+ai<<1&14))))
	b7 = mU
	goto bv
N:
	m1 = *(*int32)(unsafe.Add(a, uint32(g+e8+e3)+8))
	e9 = g + m1 + aU*12
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if fa == J {
		cd = aU
		goto v
	}
	do = int64(*(*uint8)(unsafe.Add(a, uint32(e9+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = do
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i6
	m2 = Fn2594(m, b+1504, b+1488)
	a = m.M
	if m2 == 0 {
		goto b
	}
	cd = aU
	goto v
aO:
	aU = ca + 1
	e8 = e2
	goto N
aM:
	e7 = Fn1585(m, e4, aT, ae)
	a = m.M
	if e7 == 0 {
		goto b
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[33]))
	aU = e7
	e8 = m0
	goto N
bd:
	fb = -2147483648
	goto be
bf:
	fc = 0
	goto bg
a3:
	fe = g + m3 + ce*24 + 8
	goto a4
a5:
	ff = 12
	goto a6
a7:
	fj = g + fh
	fk = ak << 3
	*(*float64)(unsafe.Add(a, uint32(fj+fk+ak&-8+8))) = iO
	*(*uint8)(unsafe.Add(a, uint32(fj+ak+fk&-64))) = uint8(bF)
	goto a8
O:
	nl = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(nl+int32(uint32(s)>>4)))) = uint8(nc)
	goto i
bc:
	if s&8191 != 0 {
		goto i
	}
	goto O
bb:
	nf = 0
	ng = *(*int32)(unsafe.Add(a, _consts[35]))
	cg = ng + cf*12
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+2)))
	if nh&8 == nf {
		fq = cf
		goto bC
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	fq = ni
bC:
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	nk = base.I32_rem_u_s(s-fq<<13, nj)
	if nk == 0 {
		goto O
	}
	goto i
j:
	P = c + ch
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	if bb != 0 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dh
	oM = *(*int32)(unsafe.Add(a, uint32(P)))
	cJ = oM * 20
	at = *(*int32)(unsafe.Add(a, uint32(P)+12))
	g0 = cJ + at
	if A == 0 {
		goto bE
	}
	if cJ < 1 {
		goto e
	}
	g1 = base.I32_trunc_sat_f64_u(i)
	g2 = 2147483647
	if uint32(g1) < uint32(g2) {
		goto bF
	}
	g3 = g2
bG:
	bc = at
bH:
	g4 = c + bc
	oN = *(*int32)(unsafe.Add(a, uint32(g4+4)))
	if oN != g3 {
		goto bI
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(g4+18))))
	if oO&255 == 5 {
		Q = bc
		goto o
	}
bI:
	g5 = bc + 20
	if g5 < g0 {
		bc = g5
		goto bH
	}
e:
	if w != 7 {
		goto bJ
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d3
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kZ
	hB = base.I32_wrap_i64(d3)
	if hB == 7 {
		goto P
	}
	if hB != 33 {
		goto bK
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k1
	Fn1131(m, b+1728, b+624)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
Q:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k6
bL:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lh
	if h == 212292208 {
		goto bM
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	bN = li
bN:
	if bN == 0 {
		goto l
	}
	iV = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cY = base.I32_trunc_sat_f64_u(iV)
	ab = bN
	dk = iV
R:
	if ab != 7 {
		goto bO
	}
	if cY == 0 {
		goto l
	}
bO:
	hO = base.I32_wrap_i64(ab)
	if hO == 7 {
		d9 = ab
		iW = dk
		goto S
	}
	if hO != 33 {
		goto bP
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lH
	Fn1132(m, b+1744, b+528, b+512, b+496, b+480)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lJ
	goto c
T:
	f = dY
	i = iT
	h = gY
	c = gZ
	A = 1
	goto j
p:
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kd
	u = Fn1083(m, b+1104)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	F = d + ch
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if a1 != 0 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dh
	nN = *(*int32)(unsafe.Add(a, uint32(F)))
	ct = nN * 20
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	f1 = ct + ao
	if y == 0 {
		goto bR
	}
	if ct < 1 {
		goto t
	}
	f2 = base.I32_trunc_sat_f64_u(j)
	f3 = 2147483647
	if uint32(f2) < uint32(f3) {
		goto bS
	}
	f4 = f3
bT:
	a2 = ao
bU:
	f5 = d + a2
	nO = *(*int32)(unsafe.Add(a, uint32(f5+4)))
	if nO != f4 {
		goto bV
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f5+18))))
	if nP&255 == 5 {
		N = a2
		goto q
	}
bV:
	f6 = a2 + 20
	if f6 < f1 {
		a2 = f6
		goto bU
	}
t:
	q = 0
g:
	if u == -1 {
		f = k
		i = j
		h = l
		c = d
		A = y
		goto j
	}
	if q != 0 {
		f = k
		i = j
		h = l
		c = d
		A = y
		goto j
	}
	oe = *(*int32)(unsafe.Add(a, _consts[36]))
	if oe != 0 {
		goto bW
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if of&255 == 0 {
		goto w
	}
bW:
	cF = d + r
	og = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(og) <= uint32(u) {
		goto U
	}
	oh = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if uint32(oh) <= uint32(u) {
		goto U
	}
	oi = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	km = *(*int64)(unsafe.Add(a, uint32(d+oi+u<<3)))
	if km != 0 {
		goto w
	}
U:
	dP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dP
	dQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dQ
	kn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kr
	Fn1273(m, b+1744, b+976, b+960, l, b+944, b+928)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	qI = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(qI, float64(0)) != 0 {
		goto w
	}
	kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ku
	goto c
m:
	fZ = (int32(uint32(E)>>15) ^ E) * -2048144777
	f0 = (int32(uint32(fZ)>>13) ^ fZ) * -1028477379
	an = int32(uint32(f0)>>16) ^ f0
	if w == 72 {
		goto bX
	}
	f = x
	i = B
	h = an
	c = t
	A = 0
	goto j
bY:
	cr = L + aW
	if aW < 4 {
		aZ = L
		cs = 374761393
		goto bZ
	}
	aY = L
	fV = 374761393
b0:
	fW = aY + 4
	nI = *(*int32)(unsafe.Add(a, uint32(t+4+aY)))
	fX = base.I32_rotl(nI*-1028477379+fV, int32(17)) * 668265263
	if aY+8 <= cr {
		aY = fW
		fV = fX
		goto b0
	}
	aZ = fW
	cs = fX
bZ:
	if cr == aZ {
		E = cs
		goto m
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(t+aZ)+4))
	fY = -1
	E = base.I32_rotl(nJ&int32(int64(fY<<(uint((cr-aZ)<<3)%32))^int64(fY))*-1028477379+cs, int32(17)) * 668265263
	goto m
aU:
	Fn2501(m, 42, 46432)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bG
	jt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jt
	if base.I32_wrap_i64(bG) == 7 {
		I = e
		bI = bG
		goto V
	}
	if 11 < uint32(w+-80) {
		goto b1
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aM != 7 {
		Z = e
		bA = bz
		goto W
	}
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		Z = e
		bA = bz
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	dt = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dt
	du = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = du
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ju
	Fn1127(m, b+1712, b+1440, b+1424)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	qD = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	Z = jv
	bA = qD
W:
	fs = base.I32_wrap_i64(Z)
	if fs != 5 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bA
X:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aI
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jA
	if aI&4294967167 != 67 {
		p = aI
		goto f
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jC
	Fn1605(m, b+1744, b+1392)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if base.I32_wrap_i64(bH) != 1 {
		p = aI
		goto f
	}
	qE = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = qE
	jD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bH
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jH
	Fn1126(m, b+1744, b+1360, b+1344, b+1328)
	a = m.M
	ns = m.ExcPending
	if ns == 0 {
		jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jI
		jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = jJ
		goto c
	}
a:
	return
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = by
	if fr&-129 == 67 {
		jh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jh
		ji = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ji
		goto H
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jk
	Fn982(m, b+1728, b+64)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto H
V:
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ch = base.I32_trunc_sat_f64_u(dh)
	if ch == 0 {
		goto b3
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_wrap_i64(I) != 7 {
		aa = I
		bC = bB
		goto Y
	}
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		aa = I
		bC = bB
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	dy = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dy
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dz
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jS
	Fn1127(m, b+1712, b+1312, b+1296)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	qF = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	aa = jT
	bC = qF
Y:
	fx = base.I32_wrap_i64(aa)
	if fx != 5 {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bC
Z:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jZ
	if w != 36 {
		goto b5
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iP = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	fy = *(*int32)(unsafe.Add(a, uint32(aV+r)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bJ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j0
	ci = Fn1083(m, b+1264)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	if ci == -1 {
		goto b6
	}
	if ci < fy {
		goto b7
	}
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dA
x:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if nE != 0 {
		goto b8
	}
	qG = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(qG) == 0 {
		goto b9
	}
b8:
	Fn2501(m, 42, 3016)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jP
	Fn1129(m, b+1664, b+1376)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if base.I32_wrap_i64(dx) == 7 {
		I = p
		bI = dx
		goto V
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jR
	goto c
b1:
	if w != 9 {
		p = e
		goto f
	}
	if e&4294967167 != 67 {
		p = e
		goto f
	}
	nt = *(*int32)(unsafe.Add(a, _consts[0]))
	ft = nt + r
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+20)))
	if nu&255 != 0 {
		p = e
		goto f
	}
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dv
	dw = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dw
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dv
	nv = Fn2594(m, b+1472, b+1456)
	a = m.M
	if nv == 0 {
		p = e
		goto f
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if nw != 1 {
		p = e
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		p = e
		goto f
	}
	if base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		p = e
		goto f
	}
	if base.F64_lt(o, float64(-2.147483648e+09)) != 0 {
		p = e
		goto f
	}
	if base.F64_ne(o, float64(0)) != 0 {
		goto ca
	}
	if base.F64_lt(base.F64_div(float64(1), o), float64(0)) != 0 {
		p = e
		goto f
	}
ca:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	fw = base.I32_trunc_sat_f64_s(o)
cb:
	*(*int32)(unsafe.Add(a, uint32(ft)+8)) = fw
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jN
	goto c
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bA
	if fs&-129 == 67 {
		jw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jw
		jx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jx
		goto X
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jz
	Fn982(m, b+1728, b+1408)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto X
aa:
	if base.F64_lt(o, float64(0)) != 0 {
		goto cc
	}
	fu = 2147483647
cd:
	if base.F64_ne(o, o) != 0 {
		goto ce
	}
	fv = fu
cf:
	fw = fv
	goto cb
cc:
	fu = -2147483648
	goto cd
ce:
	fv = 0
	goto cf
b3:
	Fn2501(m, 42, 2984)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bC
	if fx&-129 == 67 {
		jU = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jU
		jV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jV
		goto Z
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jX
	Fn982(m, b+1728, b+1280)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	goto Z
ab:
	cl = base.I32_trunc_sat_f64_u(B)
	fD = 2147483647
	if uint32(cl) < uint32(fD) {
		goto cg
	}
	L = fD
ch:
	aW = *(*int32)(unsafe.Add(a, uint32(t+cl)))
	if ck != 67 {
		goto bY
	}
	fE = 1
	fF = aW << (uint(fE) % 32)
	if fE <= fF {
		goto ci
	}
	E = 374761393
	goto m
b9:
	iQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fC = base.I32_wrap_i64(bK)
	if fC != 5 {
		x = bK
		B = iQ
		t = aV
		ck = fC
		goto ab
	}
	dY = bK
	iT = iQ
	gY = 0
	gZ = aV
	goto T
b5:
	fz = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fA = base.I32_wrap_i64(aJ)
	if fA != 5 {
		x = aJ
		B = di
		t = cj
		ck = fA
		goto ab
	}
	fB = 1
	if w != 72 {
		f = aJ
		i = di
		h = fz
		c = cj
		A = fB
		goto j
	}
	k = aJ
	j = di
	l = fz
	d = cj
	y = fB
	goto p
b6:
	if base.I32_wrap_i64(bJ) != 195 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = iP
	nC = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(iP))))
	if nC != 6 {
		goto y
	}
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dD
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j4
	dE = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dD
	nD = Fn2594(m, b+1216, b+1200)
	a = m.M
	if nD == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(fy)
	goto x
b7:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(ci)
	dB = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dB
	dC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dC
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j2
	Fn1086(m, b+1632, b+1248, b+1232)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	goto x
y:
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dF
	goto x
cg:
	L = cl
	goto ch
ci:
	fG = fF + L
	fH = 0
	fI = fH
	cm = fH
	al = L + 2
	cn = 374761393
cj:
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(t+al+2))))
	fK = int32(int64(fJ&255<<(uint(cm)%32)) | int64(fI))
	fL = cm + 8
	if fL != 32 {
		co = fK
		aX = fL
		am = cn
		goto ck
	}
	fM = 0
	co = fM
	aX = fM
	am = base.I32_rotl(fK*-1028477379+cn, int32(17)) * 668265263
ck:
	fN = int32(uint32(fJ) >> 8)
	if fN == 0 {
		cp = co
		cq = aX
		goto cl
	}
	fO = int32(int64(fN<<(uint(aX)%32)) | int64(co))
	fP = aX + 8
	if fP == 32 {
		goto cm
	}
	cp = fO
	cq = fP
cl:
	if fG <= al {
		goto cn
	}
	fS = cp
	fT = cq
	fU = am
co:
	fI = fS
	cm = fT
	al = al + 2
	cn = fU
	goto cj
cn:
	if cq == 0 {
		E = am
		goto m
	}
	E = base.I32_rotl(cp*-1028477379+am, int32(17)) * 668265263
	goto m
cm:
	fQ = base.I32_rotl(fO*-1028477379+am, int32(17)) * 668265263
	fR = 0
	if al < fG {
		fS = fR
		fT = fR
		fU = fQ
		goto co
	}
	E = fQ
	goto m
bX:
	a0 = 0
	if ck != 195 {
		k = x
		j = B
		l = an
		d = t
		y = a0
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = x
	if base.I32_wrap_i64(x) != 195 {
		k = x
		j = B
		l = an
		d = t
		y = a0
		goto p
	}
	if aW != 6 {
		k = x
		j = B
		l = an
		d = t
		y = a0
		goto p
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dG
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j6
	dH = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dG
	nK = Fn2594(m, b+1184, b+1168)
	a = m.M
	if nK == 0 {
		k = x
		j = B
		l = an
		d = t
		y = a0
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(r)
	dI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dI
	dJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dJ
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dI
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = j8
	Fn1084(m, b+1744, b+1152, b+1136, b+1120)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kb
	goto c
bQ:
	if y == 0 {
		goto cp
	}
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if gs != 0 {
		goto cq
	}
	q = 0
	goto g
q:
	if N != 0 {
		goto cr
	}
	q = 0
	goto g
bR:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if f7&8 != 0 {
		goto cs
	}
	if ct < 1 {
		goto t
	}
	ap = ao
ct:
	cu = d + ap
	nQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if nQ != l {
		goto cu
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	if f8 == base.I32_trunc_sat_f64_u(j) {
		N = ap
		goto q
	}
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(cu+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(f8)
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dL
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kf
	nR = Fn2594(m, b+1008, b+992)
	a = m.M
	if nR != 0 {
		N = ap
		goto q
	}
cu:
	f9 = ap + 20
	if f9 < f1 {
		ap = f9
		goto ct
	}
	goto t
bS:
	f4 = f2
	goto bT
cs:
	if f7&32 == 0 {
		goto cv
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kh
	ga = b + 1744
	nS = 0
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	qH = *(*float64)(unsafe.Add(a, uint32(b+1056)))
	a3 = gb + base.I32_trunc_sat_f64_u(qH)
	nT = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cv = gb + nT
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+19)))
	a4 = cw & 31
	gc = *(*int32)(unsafe.Add(a, uint32(a3)))
	gd = int32(1) << (uint(cw) % 32)
	if gd < 16 {
		a5 = nS
		goto ac
	}
	if 15 < uint32(a4) {
		goto cw
	}
	aE = base.F64_convert_i32_u(int32(5) << (uint(a4) % 32))
cx:
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	a5 = base.I32_trunc_sat_f64_s(aE)
ac:
	cx = int32(int64(cv) + int64(int32(20)<<(uint(cw)%32)))
	if a5 == 0 {
		goto cy
	}
	base.MemoryFill(m, cx, int32(0), a5)
cy:
	if gc < 1 {
		goto cz
	}
	a6 = 0
cA:
	nV = *(*int32)(unsafe.Add(a, uint32(cv+a6*20)))
	ge = nV
cB:
	aq = ge & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if gd < 32769 {
		goto cC
	}
	gf = 2
	gg = cx + int32(uint32(aq)>>(uint(gf)%32))*20 + aq<<(uint(gf)%32)&12
	nW = *(*int32)(unsafe.Add(a, uint32(gg)))
	if nW != 0 {
		goto ae
	}
	gh = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	cy = gh
cD:
	if cy != gc {
		a6 = cy
		goto cA
	}
cz:
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(ga))) = dM
	*(*int64)(unsafe.Add(a, uint32(ga)+8)) = dM
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	nZ = nY & 223
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(nZ)
cv:
	gk = d + ao
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+19)))
	gl = int32(int64(gk) + int64(int32(20)<<(uint(cz)%32)))
	gm = l
cE:
	ar = gm & int32(int64(int32(2)<<(uint(cz)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cz)%32) < 32769 {
		goto cF
	}
	gn = 2
	n0 = *(*int32)(unsafe.Add(a, uint32(gl+int32(uint32(ar)>>(uint(gn)%32))*20+ar<<(uint(gn)%32)&12)))
	cA = n0
cG:
	if cA == 0 {
		goto t
	}
	cB = ao + -20 + cA*20
	cC = d + cB
	n2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if n2 != l {
		goto cH
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if gp == base.I32_trunc_sat_f64_u(j) {
		N = cB
		goto q
	}
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(cC)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gp)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dN
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kj
	n3 = Fn2594(m, b+1040, b+1024)
	a = m.M
	if n3 != 0 {
		N = cB
		goto q
	}
cH:
	gm = ar + 1
	goto cE
ad:
	nU = Fn2490(m, aE)
	a = m.M
	a5 = nU
	goto ac
cw:
	aE = base.F64_convert_i32_s(int32(10) << (uint(a4) % 32))
	goto cx
cI:
	gj = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(gi))) = uint16(gj)
	cy = gj
	goto cD
ae:
	ge = aq + 1
	goto cB
cC:
	gi = cx + aq>>3*20 + aq<<1&14
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
	if nX == 0 {
		goto cI
	}
	goto ae
cF:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(gl+ar>>3*20+ar<<1&14))))
	cA = n1
	goto cG
cr:
	n4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	V = base.F64_add(base.F64_div(base.F64_convert_i32_s(N-n4), float64(20)), float64(1))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto cJ
	}
	if base.F64_lt(V, float64(2.147483648e+09)) != 0 {
		q = base.I32_trunc_sat_f64_s(V)
		goto g
	}
cJ:
	if base.F64_lt(V, float64(0)) != 0 {
		goto cK
	}
	gq = 2147483647
cL:
	if base.F64_ne(V, V) != 0 {
		goto cM
	}
	gr = gq
cN:
	q = gr
	goto g
cK:
	gq = -2147483648
	goto cL
cM:
	gr = 0
	goto cN
cp:
	if a1 != 1 {
		goto cO
	}
	q = 0
	goto g
cq:
	n5 = *(*int32)(unsafe.Add(a, _consts[33]))
	n6 = *(*int32)(unsafe.Add(a, uint32(d+n5+a1*24)+8))
	a7 = n6 + d + 17
	gt = gs
cP:
	n7 = *(*int32)(unsafe.Add(a, uint32(a7+-5)))
	if n7 != base.I32_trunc_sat_f64_u(j) {
		goto cQ
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if n8&255 == 5 {
		dY = k
		iT = j
		gY = l
		gZ = d
		goto T
	}
cQ:
	gu = gt + -1
	if gu != 0 {
		a7 = a7 + 12
		gt = gu
		goto cP
	}
	q = 0
	goto g
cO:
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[33]))
	gx = a1 * 24
	gy = gw + gx
	gz = d + gy
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(gz)+6)))
	if 11 < uint32(a8) {
		goto cR
	}
	if a8 == 0 {
		q = gv
		goto g
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	cD = d + n9 + 8
	cE = 0
cS:
	oa = *(*int32)(unsafe.Add(a, uint32(cD)))
	if oa == l {
		goto cT
	}
	gA = cE + 1
	if a8 != gA {
		cD = cD + 12
		cE = gA
		goto cS
	}
	q = 0
	goto g
af:
	oc = *(*int32)(unsafe.Add(a, uint32(d+gC+gx)+8))
	gE = d + oc + gD*12
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF != base.I32_trunc_sat_f64_u(j) {
		goto cU
	}
	f = k
	i = j
	h = l
	c = d
	A = 0
	goto j
cT:
	gC = gw
	gD = cE + 1
	goto af
cR:
	gB = Fn1585(m, gy, a8, l)
	a = m.M
	if gB == 0 {
		q = gv
		goto g
	}
	ob = *(*int32)(unsafe.Add(a, _consts[33]))
	gC = ob
	gD = gB
	goto af
cU:
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(gE+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gF)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dO
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kl
	gG = 0
	od = Fn2594(m, b+1088, b+1072)
	a = m.M
	if od == gG {
		q = gG
		goto g
	}
	f = k
	i = j
	h = l
	c = d
	A = 0
	goto j
w:
	cG = d + r
	ok = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(ok) <= uint32(u) {
		goto ag
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if uint32(ol) <= uint32(u) {
		goto ag
	}
	om = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	kv = *(*int64)(unsafe.Add(a, uint32(d+om+u<<3)))
	if kv != 0 {
		goto ah
	}
ag:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kw
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dR
	gH = base.I32_wrap_i64(dR)
	if gH == 7 {
		goto ai
	}
	if gH != 33 {
		goto cV
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ky
	Fn1245(m, b+1744, b+912)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(dS+-1) {
		goto cW
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	iS = float64(0)
	bD = base.F64_convert_i32_u(base.F64_gt(iR, iS) | base.F64_lt(iR, iS) ^ 1)
z:
	if base.F64_ne(bD, float64(0)) != 0 {
		goto cX
	}
ah:
	gI = 2147483647
	if uint32(r) < uint32(gI) {
		goto cY
	}
	n = gI
cZ:
	gJ = u + 1
	gK = Fn2577(m, n, gJ)
	a = m.M
	gL = 2147483647
	if uint32(gK) < uint32(gL) {
		goto c0
	}
	gM = gL
c1:
	gN = d + n
	os = *(*int32)(unsafe.Add(a, uint32(gN)))
	if u < os {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = gJ
c2:
	a9 = gM + u<<3
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gO = base.I32_wrap_i64(aK)
	if gO != 1 {
		goto A
	}
	if aK == 1 {
		gP = l3
		goto c3
	}
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kE
	Fn1001(m, b+1744, b+864)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	gP = b + 1744
c3:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dT
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bL
	qK = *(*float64)(unsafe.Add(a, uint32(gP)))
	kF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bL
	as = b + 848
	O = b + 832
	ou = m.G0
	z = ou - 32
	m.G0 = z
	dU = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if dU != bL {
		goto c4
	}
	kH = *(*int64)(unsafe.Add(a, uint32(O)+8))
	qL = *(*float64)(unsafe.Add(a, uint32(as)))
	qM = *(*float64)(unsafe.Add(a, uint32(O)))
	ba = base.B2i32(kH == 1) & base.F64_eq(qL, qM)
B:
	m.G0 = z + 32
	if base.F64_ne(base.F64_div(float64(1), qK), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	if ba == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = -2243003720663040
C:
	kP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kQ
	goto c
cX:
	Fn2501(m, 42, 3360)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	qJ = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(qJ))+4)))
	bD = base.F64_convert_i32_u(or & 1)
	goto z
cV:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kC
	Fn1129(m, b+1728, b+880)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if oq != 7 {
		goto ah
	}
	goto ai
cW:
	if base.B2i32(dS == 0) != 0 {
		bD = base.F64_convert_i32_u(int32(1))
		goto z
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kA
	oo = Fn2487(m, b+896)
	a = m.M
	bD = base.F64_convert_i32_u(base.B2i32(oo == 0))
	goto z
cY:
	n = r
	goto cZ
c0:
	gM = gK
	goto c1
A:
	aF = *(*float64)(unsafe.Add(a, uint32(l3)))
	dV = aK + -1
	if 3 < uint64(dV) {
		goto D
	}
	switch base.I32_wrap_i64(dV) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto c5
	}
	dW = base.I64_reinterpret_f64(aF)
	if 18444492273895866367 < uint64(dW) {
		goto c6
	}
	dX = dW
c7:
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = dX
	goto C
c4:
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gR = base.I32_wrap_i64(dU)
	if gR&-129 != 67 {
		goto c8
	}
	if gQ&-129 == 67 {
		kI = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = kI
		kJ = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = kJ
		kK = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(z))) = kK
		kL = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = kL
		ov = Fn2594(m, z+16, z)
		a = m.M
		ba = ov
		goto B
	}
c8:
	if gR != gQ {
		ba = 0
		goto B
	}
	qN = *(*float64)(unsafe.Add(a, uint32(as)))
	qO = *(*float64)(unsafe.Add(a, uint32(O)))
	ba = base.B2i32(base.I32_trunc_sat_f64_u(qN) == base.I32_trunc_sat_f64_u(qO))
	goto B
aj:
	ox = 72
	if n == 0 {
		goto k
	}
	oy = 0
	gS = *(*int32)(unsafe.Add(a, _consts[7]))
	if gS == oy {
		goto k
	}
	if uint32(n) < uint32(gS) {
		goto c9
	}
	oz = *(*int32)(unsafe.Add(a, _consts[8]))
	gT = int32(uint32(n) >> 5)
	gU = oz + gT&134217472 + gT&224
	kN = *(*int64)(unsafe.Add(a, uint32(gU)))
	kO = *(*int64)(unsafe.Add(a, uint32(gU)+16))
	if kN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(kO^-1) == 0 {
		goto da
	}
c9:
	oA = *(*int32)(unsafe.Add(a, _consts[9]))
	oB = 1
	*(*uint8)(unsafe.Add(a, uint32(oA+int32(uint32(n)>>9)))) = uint8(oB)
da:
	oC = *(*int32)(unsafe.Add(a, _consts[16]))
	gV = oC + int32(uint32(n)>>4)
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	if gW == 72 {
		goto k
	}
	if gW == 246 {
		goto k
	}
	oD = *(*int32)(unsafe.Add(a, _consts[34]))
	cH = int32(uint32(n) >> 13)
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(oD+cH))))
	switch oE + -1 {
	case 0:
		goto db
	case 1:
		goto dc
	default:
	}
k:
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aF)) | -2251799813685248
	if uint32(gO) < 3 {
		goto C
	}
	goto aj
c5:
	if base.F64_ge(aF, float64(0)) == 0 {
		goto dd
	}
	if base.F64_lt(aF, float64(4.294967296e+09)) != 0 {
		goto D
	}
dd:
	kM = Fn2603(m, aF)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = kM
	goto aj
c6:
	dX = 9221120237041090560
	goto c7
ak:
	*(*uint8)(unsafe.Add(a, uint32(gV))) = uint8(ox)
	goto k
dc:
	if n&8191 != 0 {
		goto k
	}
	goto ak
db:
	oF = 0
	oG = *(*int32)(unsafe.Add(a, _consts[35]))
	cI = oG + cH*12
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+2)))
	if oH&8 == oF {
		gX = cH
		goto de
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	gX = oI
de:
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	oK = base.I32_rem_u_s(n-gX<<13, oJ)
	if oK == 0 {
		goto ak
	}
	goto k
al:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mE
	qZ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	v = base.I32_trunc_sat_f64_u(qZ)
	iD = c + v
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(iD)+6)))
	if qf != 0 {
		goto df
	}
	iF = c + iE + aD*20
	*(*uint8)(unsafe.Add(a, uint32(iF)+17)) = uint8(bR)
	*(*float64)(unsafe.Add(a, uint32(iF)+8)) = i0
dg:
	if uint32(base.I32_wrap_i64(bR)) < 3 {
		goto h
	}
	if v == 0 {
		goto h
	}
	qg = 0
	iI = *(*int32)(unsafe.Add(a, _consts[7]))
	if iI == qg {
		goto h
	}
	iJ = int32(uint32(v) >> 4)
	if uint32(v) < uint32(iI) {
		goto dh
	}
	qh = *(*int32)(unsafe.Add(a, _consts[8]))
	iK = int32(uint32(v) >> 5)
	iL = qh + iK&134217472 + iK&224
	mF = *(*int64)(unsafe.Add(a, uint32(iL)))
	mG = *(*int64)(unsafe.Add(a, uint32(iL)+16))
	if mF&(int64(1)<<(uint(base.I64_extend_i32_u(iJ))%64))&(mG^-1) == 0 {
		goto di
	}
dh:
	qi = *(*int32)(unsafe.Add(a, _consts[9]))
	qj = 1
	*(*uint8)(unsafe.Add(a, uint32(qi+int32(uint32(v)>>9)))) = uint8(qj)
di:
	qk = *(*int32)(unsafe.Add(a, _consts[16]))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(qk+iJ))))
	if iM == 7 {
		goto h
	}
	if iM == 246 {
		goto h
	}
	ql = 7
	qm = *(*int32)(unsafe.Add(a, _consts[34]))
	df = int32(uint32(v) >> 13)
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm+df))))
	switch qn + -1 {
	case 0:
		goto dj
	case 1:
		goto dk
	default:
	}
h:
	mH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mI
	goto c
l:
	ms = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ms
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ej
	iC = base.I32_wrap_i64(ej)
	if iC == 7 {
		goto am
	}
	if iC != 33 {
		goto dl
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mu
	Fn1245(m, b+1744, b+176)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(ek+-1) {
		goto dm
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	iZ = float64(0)
	bE = base.F64_convert_i32_u(base.F64_gt(iY, iZ) | base.F64_lt(iY, iZ) ^ 1)
E:
	if base.F64_ne(bE, float64(0)) != 0 {
		goto aP
	}
dn:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mC
	qd = Fn1514(m, b+128, b+112, h, 14)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	aD = qd
	goto al
u:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ls
	po = *(*int32)(unsafe.Add(a, _consts[33]))
	qT = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hH = c + base.I32_trunc_sat_f64_u(qT)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(hH)+6)))
	hI = hH + 12
	if bl != 0 {
		goto do
	}
	hJ = hI
dp:
	pp = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if bl != 0 {
		goto dq
	}
	hK = 20
dr:
	ax = bk + -1
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(c+pp+hK*ax+16))))
	if hL&1 == 0 {
		goto ds
	}
	pq = *(*int32)(unsafe.Add(a, uint32(hI)))
	if bl != 0 {
		goto dt
	}
	hM = ax*20 + 8
du:
	hN = *(*int32)(unsafe.Add(a, uint32(c+hM+pq)+4))
	if hN == 0 {
		goto dv
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(hN)
	d8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d8
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lx
	Fn1682(m, b+1744, b+704, b+688, b+672)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lz
	goto c
dw:
	bk = cT + 1
	goto u
an:
	if cW != 0 {
		bk = cW
		goto u
	}
	goto e
ao:
	if base.F64_lt(W, float64(0)) != 0 {
		goto dx
	}
	hz = 2147483647
dy:
	if base.F64_ne(W, W) != 0 {
		goto dz
	}
	hA = hz
dA:
	cW = hA
	goto an
bD:
	if A == 0 {
		goto dB
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if ho == 0 {
		goto e
	}
	o4 = 0
	o5 = *(*int32)(unsafe.Add(a, _consts[33]))
	o6 = *(*int32)(unsafe.Add(a, uint32(c+o5+bb*24)+8))
	bh = o6 + c + 17
	cT = o4
dC:
	o7 = *(*int32)(unsafe.Add(a, uint32(bh+-5)))
	if o7 != base.I32_trunc_sat_f64_u(i) {
		goto dD
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if o8&255 == 5 {
		goto dw
	}
dD:
	hp = cT + 1
	if ho != hp {
		bh = bh + 12
		cT = hp
		goto dC
	}
	goto e
o:
	if Q == 0 {
		goto e
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	W = base.F64_add(base.F64_div(base.F64_convert_i32_s(Q-o3), float64(20)), float64(1))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	cW = base.I32_trunc_sat_f64_s(W)
	goto an
bE:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if g6&8 != 0 {
		goto dE
	}
	if cJ < 1 {
		goto e
	}
	au = at
dF:
	cK = c + au
	oP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if oP != h {
		goto dG
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	if g7 == base.I32_trunc_sat_f64_u(i) {
		Q = au
		goto o
	}
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(cK+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(g7)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dZ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kS
	oQ = Fn2594(m, b+736, b+720)
	a = m.M
	if oQ != 0 {
		Q = au
		goto o
	}
dG:
	g8 = au + 20
	if g8 < g0 {
		au = g8
		goto dF
	}
	goto e
bF:
	g3 = g1
	goto bG
dE:
	if g6&32 == 0 {
		goto dH
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kU
	g9 = b + 1744
	oR = 0
	ha = *(*int32)(unsafe.Add(a, _consts[0]))
	qP = *(*float64)(unsafe.Add(a, uint32(b+784)))
	bd = ha + base.I32_trunc_sat_f64_u(qP)
	oS = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	cL = ha + oS
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+19)))
	be = cM & 31
	hb = *(*int32)(unsafe.Add(a, uint32(bd)))
	hc = int32(1) << (uint(cM) % 32)
	if hc < 16 {
		bf = oR
		goto ap
	}
	if 15 < uint32(be) {
		goto dI
	}
	aG = base.F64_convert_i32_u(int32(5) << (uint(be) % 32))
dJ:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	bf = base.I32_trunc_sat_f64_s(aG)
ap:
	cN = int32(int64(cL) + int64(int32(20)<<(uint(cM)%32)))
	if bf == 0 {
		goto dK
	}
	base.MemoryFill(m, cN, int32(0), bf)
dK:
	if hb < 1 {
		goto dL
	}
	bg = 0
dM:
	oU = *(*int32)(unsafe.Add(a, uint32(cL+bg*20)))
	hd = oU
dN:
	av = hd & int32(int64(int32(2)<<(uint(be)%32))+int64(int32(-1)))
	if hc < 32769 {
		goto dO
	}
	he = 2
	hf = cN + int32(uint32(av)>>(uint(he)%32))*20 + av<<(uint(he)%32)&12
	oV = *(*int32)(unsafe.Add(a, uint32(hf)))
	if oV != 0 {
		goto ar
	}
	hg = bg + 1
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	cO = hg
dP:
	if cO != hb {
		bg = cO
		goto dM
	}
dL:
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(g9))) = d0
	*(*int64)(unsafe.Add(a, uint32(g9)+8)) = d0
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	oY = oX & 223
	*(*uint8)(unsafe.Add(a, uint32(bd)+4)) = uint8(oY)
dH:
	hj = c + at
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+19)))
	hk = int32(int64(hj) + int64(int32(20)<<(uint(cP)%32)))
	hl = h
dQ:
	aw = hl & int32(int64(int32(2)<<(uint(cP)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cP)%32) < 32769 {
		goto dR
	}
	hm = 2
	oZ = *(*int32)(unsafe.Add(a, uint32(hk+int32(uint32(aw)>>(uint(hm)%32))*20+aw<<(uint(hm)%32)&12)))
	cQ = oZ
dS:
	if cQ == 0 {
		goto e
	}
	cR = at + -20 + cQ*20
	cS = c + cR
	o1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if o1 != h {
		goto dT
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if hn == base.I32_trunc_sat_f64_u(i) {
		Q = cR
		goto o
	}
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(cS)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hn)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d1
	kV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kW
	o2 = Fn2594(m, b+768, b+752)
	a = m.M
	if o2 != 0 {
		Q = cR
		goto o
	}
dT:
	hl = aw + 1
	goto dQ
aq:
	oT = Fn2490(m, aG)
	a = m.M
	bf = oT
	goto ap
dI:
	aG = base.F64_convert_i32_s(int32(10) << (uint(be) % 32))
	goto dJ
dU:
	hi = bg + 1
	*(*uint16)(unsafe.Add(a, uint32(hh))) = uint16(hi)
	cO = hi
	goto dP
ar:
	hd = av + 1
	goto dN
dO:
	hh = cN + av>>3*20 + av<<1&14
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(hh))))
	if oW == 0 {
		goto dU
	}
	goto ar
dR:
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(hk+aw>>3*20+aw<<1&14))))
	cQ = o0
	goto dS
dB:
	if bb == 1 {
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, _consts[33]))
	hr = bb * 24
	hs = hq + hr
	ht = c + hs
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(ht)+6)))
	if 11 < uint32(bi) {
		goto dV
	}
	if bi == 0 {
		goto e
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ht)+8))
	cU = c + o9 + 8
	cV = 0
dW:
	pa = *(*int32)(unsafe.Add(a, uint32(cU)))
	if pa == h {
		goto dX
	}
	hu = cV + 1
	if bi != hu {
		cU = cU + 12
		cV = hu
		goto dW
	}
	goto e
as:
	pc = *(*int32)(unsafe.Add(a, uint32(c+hw+hr)+8))
	hx = c + pc + bj*12
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	if hy == base.I32_trunc_sat_f64_u(i) {
		bk = bj
		goto u
	}
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(hx+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hy)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d2
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kY
	pd = Fn2594(m, b+816, b+800)
	a = m.M
	if pd == 0 {
		goto e
	}
	bk = bj
	goto u
dX:
	hw = hq
	bj = cV + 1
	goto as
dV:
	hv = Fn1585(m, hs, bi, h)
	a = m.M
	if hv == 0 {
		goto e
	}
	pb = *(*int32)(unsafe.Add(a, _consts[33]))
	hw = pb
	bj = hv
	goto as
dx:
	hz = -2147483648
	goto dy
dz:
	hA = 0
	goto dA
bJ:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d5
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k7
	hD = base.I32_wrap_i64(d5)
	if hD == 7 {
		goto at
	}
	if hD != 33 {
		goto dY
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k9
	Fn1131(m, b+1728, b+656)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	qR = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bM = la
	iU = qR
dZ:
	if base.I32_wrap_i64(bM) == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = iU
d0:
	le = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lf
	goto bL
P:
	qQ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	hC = c + base.I32_trunc_sat_f64_u(qQ)
	k4 = int64(*(*uint8)(unsafe.Add(a, uint32(hC)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k4
	ph = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(ph)
	goto Q
bK:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k3
	Fn1129(m, b+1744, b+608)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if pg == 7 {
		goto P
	}
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d4
	goto Q
au:
	Fn1412(m, b+1744, w)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	goto d0
at:
	qS = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	hE = c + base.I32_trunc_sat_f64_u(qS)
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(hE)+5)))
	pl = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	bM = ld
	iU = base.F64_convert_i32_s(pl)
	goto dZ
dY:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lc
	Fn1129(m, b+1744, b+640)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	pk = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if pk != 7 {
		goto au
	}
	goto at
bM:
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d6
	d7 = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d7
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d6
	hF = Fn2594(m, b+592, b+576)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if base.I32_wrap_i64(aL) != 7 {
		goto d1
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cX = base.I32_trunc_sat_f64_u(dj)
	if cX == 0 {
		cY = cX
		ab = aL
		dk = dj
		goto R
	}
	if hF == 0 {
		cY = cX
		ab = aL
		dk = dj
		goto R
	}
d2:
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hG < 6 {
		goto av
	}
	if hG&-129 == 67 {
		goto av
	}
	ll = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lo
	Fn1133(m, b+1744, b+560, b+544)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
av:
	lp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lq
	goto c
d1:
	if hF == 0 {
		bN = aL
		goto bN
	}
	goto d2
d3:
	Fn2501(m, 42, 3016)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	Fn2501(m, 42, 3632)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	if hL&8 == 0 {
		goto d3
	}
	aD = ax
	goto al
do:
	hJ = c + po + bl*24 + 8
	goto dp
dq:
	hK = 12
	goto dr
dt:
	hM = ax<<3 + ax&-8 + 8
	goto du
S:
	R = base.I32_trunc_sat_f64_u(i)
	hP = 2147483647
	if uint32(R) < uint32(hP) {
		goto d4
	}
	hQ = hP
d5:
	ea = f & 4294967295
	eb = d9
	dl = iW
d6:
	cZ = base.I32_trunc_sat_f64_u(dl)
	if cZ == 0 {
		goto d
	}
	S = c + cZ
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if bm != 0 {
		goto d7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eb
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dl
	pw = *(*int32)(unsafe.Add(a, uint32(S)))
	c0 = pw * 20
	ay = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hR = c0 + ay
	if ea != 5 {
		goto d8
	}
	if c0 < 1 {
		goto d
	}
	bn = ay
d9:
	hS = c + bn
	px = *(*int32)(unsafe.Add(a, uint32(hS+4)))
	if px != hQ {
		goto ea
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(hS+18))))
	if py&255 == 5 {
		T = bn
		goto r
	}
ea:
	hT = bn + 20
	if hT < hR {
		bn = hT
		goto d9
	}
d:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eg
	lV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lV
	iq = base.I32_wrap_i64(eg)
	if iq == 7 {
		goto aw
	}
	if iq != 33 {
		goto eb
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lX
	Fn1131(m, b+1728, b+288)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
ax:
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = l5
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bO
	is = base.I32_wrap_i64(bO)
	if is == 7 {
		bQ = bO
		goto ay
	}
	if is != 33 {
		goto ec
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = md
	Fn1132(m, b+1744, b+256, b+240, b+224, b+208)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mf
	goto c
bP:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lL
	Fn1129(m, b+1648, b+464)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	qU = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	d9 = lM
	iW = qU
	goto S
d4:
	hQ = R
	goto d5
az:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mk
	p4 = *(*int32)(unsafe.Add(a, _consts[33]))
	qX = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	iv = c + base.I32_trunc_sat_f64_u(qX)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(iv)+6)))
	iw = iv + 12
	if bv != 0 {
		goto ed
	}
	ix = iw
ee:
	p5 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if bv != 0 {
		goto ef
	}
	iy = 20
eg:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c+p5+iy*aC+16))))
	if iz&1 == 0 {
		goto eh
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if bv != 0 {
		goto ei
	}
	iA = aC*20 + 8
ej:
	iB = *(*int32)(unsafe.Add(a, uint32(c+iA+p6)+4))
	if iB == 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(iB)
	ei = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ei
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mp
	Fn1682(m, b+1744, b+336, b+320, b+304)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mr
	goto c
F:
	aC = de + -1
	goto az
aA:
	if dd != 0 {
		de = dd
		goto F
	}
	goto d
aB:
	if base.F64_lt(X, float64(0)) != 0 {
		goto ek
	}
	io = 2147483647
el:
	if base.F64_ne(X, X) != 0 {
		goto em
	}
	ip = io
en:
	dd = ip
	goto aA
d7:
	if ea != 5 {
		goto eo
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if ic == 0 {
		goto d
	}
	pO = 0
	pP = *(*int32)(unsafe.Add(a, _consts[33]))
	pQ = *(*int32)(unsafe.Add(a, uint32(c+pP+bm*24)+8))
	bs = c + 17 + pQ
	da = pO
ep:
	pR = *(*int32)(unsafe.Add(a, uint32(bs+-5)))
	if pR != R {
		goto eq
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if pS&255 == 5 {
		aC = da
		goto az
	}
eq:
	id = da + 1
	if ic != id {
		bs = bs + 12
		da = id
		goto ep
	}
	goto d
r:
	if T == 0 {
		goto d
	}
	pN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	X = base.F64_add(base.F64_div(base.F64_convert_i32_s(T-pN), float64(20)), float64(1))
	if base.F64_gt(X, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(X, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	dd = base.I32_trunc_sat_f64_s(X)
	goto aA
d8:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if hU&8 != 0 {
		goto er
	}
	if c0 < 1 {
		goto d
	}
	az = ay
es:
	c1 = c + az
	pz = *(*int32)(unsafe.Add(a, uint32(c1)))
	if pz != h {
		goto et
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	if hV == R {
		T = az
		goto r
	}
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(c1+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hV)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ec
	lN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lO
	pA = Fn2594(m, b+368, b+352)
	a = m.M
	if pA != 0 {
		T = az
		goto r
	}
et:
	hW = az + 20
	if hW < hR {
		az = hW
		goto es
	}
	goto d
er:
	if hU&32 == 0 {
		goto eu
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lQ
	hX = b + 1744
	pB = 0
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	qV = *(*float64)(unsafe.Add(a, uint32(b+416)))
	bo = hY + base.I32_trunc_sat_f64_u(qV)
	pC = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	c2 = hY + pC
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+19)))
	bp = c3 & 31
	hZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	h0 = int32(1) << (uint(c3) % 32)
	if h0 < 16 {
		bq = pB
		goto aC
	}
	if 15 < uint32(bp) {
		goto ev
	}
	aH = base.F64_convert_i32_u(int32(5) << (uint(bp) % 32))
ew:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	bq = base.I32_trunc_sat_f64_s(aH)
aC:
	c4 = int32(int64(c2) + int64(int32(20)<<(uint(c3)%32)))
	if bq == 0 {
		goto ex
	}
	base.MemoryFill(m, c4, int32(0), bq)
ex:
	if hZ < 1 {
		goto ey
	}
	br = 0
ez:
	pE = *(*int32)(unsafe.Add(a, uint32(c2+br*20)))
	h1 = pE
eA:
	aA = h1 & int32(int64(int32(2)<<(uint(bp)%32))+int64(int32(-1)))
	if h0 < 32769 {
		goto eB
	}
	h2 = 2
	h3 = c4 + int32(uint32(aA)>>(uint(h2)%32))*20 + aA<<(uint(h2)%32)&12
	pF = *(*int32)(unsafe.Add(a, uint32(h3)))
	if pF != 0 {
		goto aE
	}
	h4 = br + 1
	*(*int32)(unsafe.Add(a, uint32(h3))) = h4
	c5 = h4
eC:
	if c5 != hZ {
		br = c5
		goto ez
	}
ey:
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(hX))) = ed
	*(*int64)(unsafe.Add(a, uint32(hX)+8)) = ed
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	pI = pH & 223
	*(*uint8)(unsafe.Add(a, uint32(bo)+4)) = uint8(pI)
eu:
	h7 = c + ay
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+19)))
	h8 = int32(int64(h7) + int64(int32(20)<<(uint(c6)%32)))
	h9 = h
eD:
	aB = h9 & int32(int64(int32(2)<<(uint(c6)%32))+int64(int32(-1)))
	if int32(1)<<(uint(c6)%32) < 32769 {
		goto eE
	}
	ia = 2
	pJ = *(*int32)(unsafe.Add(a, uint32(h8+int32(uint32(aB)>>(uint(ia)%32))*20+aB<<(uint(ia)%32)&12)))
	c7 = pJ
eF:
	if c7 == 0 {
		goto d
	}
	c8 = ay + -20 + c7*20
	c9 = c + c8
	pL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if pL != h {
		goto eG
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if ib == R {
		T = c8
		goto r
	}
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(c9)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(ib)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ee
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lS
	pM = Fn2594(m, b+400, b+384)
	a = m.M
	if pM != 0 {
		T = c8
		goto r
	}
eG:
	h9 = aB + 1
	goto eD
aD:
	pD = Fn2490(m, aH)
	a = m.M
	bq = pD
	goto aC
ev:
	aH = base.F64_convert_i32_s(int32(10) << (uint(bp) % 32))
	goto ew
eH:
	h6 = br + 1
	*(*uint16)(unsafe.Add(a, uint32(h5))) = uint16(h6)
	c5 = h6
	goto eC
aE:
	h1 = aA + 1
	goto eA
eB:
	h5 = c4 + aA>>3*20 + aA<<1&14
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(h5))))
	if pG == 0 {
		goto eH
	}
	goto aE
eE:
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(h8+aB>>3*20+aB<<1&14))))
	c7 = pK
	goto eF
eo:
	if bm == 1 {
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, _consts[33]))
	ig = bm * 24
	ih = ie + ig
	ii = c + ih
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(ii)+6)))
	if 11 < uint32(bt) {
		goto eI
	}
	if bt == 0 {
		goto d
	}
	pT = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	db = c + pT + 8
	dc = 0
eJ:
	pU = *(*int32)(unsafe.Add(a, uint32(db)))
	if pU == h {
		goto eK
	}
	ij = dc + 1
	if bt != ij {
		db = db + 12
		dc = ij
		goto eJ
	}
	goto d
aF:
	pW = *(*int32)(unsafe.Add(a, uint32(c+il+ig)+8))
	im = c + pW + bu*12
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	if in == R {
		de = bu
		goto F
	}
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(im+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(in)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ef
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lU
	pX = Fn2594(m, b+448, b+432)
	a = m.M
	if pX == 0 {
		goto d
	}
	de = bu
	goto F
eK:
	bu = dc + 1
	il = ie
	goto aF
eI:
	ik = Fn1585(m, ih, bt, h)
	a = m.M
	if ik == 0 {
		goto d
	}
	pV = *(*int32)(unsafe.Add(a, _consts[33]))
	bu = ik
	il = pV
	goto aF
ek:
	io = -2147483648
	goto el
em:
	ip = 0
	goto en
aw:
	qW = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	ir = c + base.I32_trunc_sat_f64_u(qW)
	l4 = int64(*(*uint8)(unsafe.Add(a, uint32(ir)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = l4
	p1 = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(p1)
	goto ax
eb:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lZ
	Fn1129(m, b+1744, b+272)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if p0 == 7 {
		goto aw
	}
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eh
	goto ax
ay:
	iX = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	it = base.I32_trunc_sat_f64_u(iX)
	if it == cZ {
		goto l
	}
	iu = 0
	if base.B2i32(bQ == 7)&base.B2i32(it == iu) == iu {
		eb = bQ
		dl = iX
		goto d6
	}
	goto l
ec:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mh
	Fn1129(m, b+1744, b+192)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bP
	mi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mi
	if bP == 0 {
		goto l
	}
	bQ = bP
	goto ay
eh:
	if iz&8 == 0 {
		goto aQ
	}
	goto l
ed:
	ix = c + p4 + bv*24 + 8
	goto ee
ef:
	iy = 12
	goto eg
ei:
	iA = aC<<3 + aC&-8 + 8
	goto ej
am:
	qY = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(qY))+4)))
	bE = base.F64_convert_i32_u(qc & 1)
	goto E
dl:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = my
	Fn1129(m, b+1728, b+144)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if qb != 7 {
		goto dn
	}
	goto am
dm:
	if base.B2i32(ek == 0) != 0 {
		bE = base.F64_convert_i32_u(int32(1))
		goto E
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mw
	p9 = Fn2487(m, b+160)
	a = m.M
	bE = base.F64_convert_i32_u(base.B2i32(p9 == 0))
	goto E
df:
	iG = c + iE
	iH = aD << 3
	*(*float64)(unsafe.Add(a, uint32(iG+iH+aD&-8+8))) = i0
	*(*uint8)(unsafe.Add(a, uint32(iG+aD+iH&-64))) = uint8(bR)
	goto dg
aG:
	qu = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(qu+int32(uint32(v)>>4)))) = uint8(ql)
	goto h
dk:
	if v&8191 != 0 {
		goto h
	}
	goto aG
dj:
	qo = 0
	qp = *(*int32)(unsafe.Add(a, _consts[35]))
	dg = qp + df*12
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+2)))
	if qq&8 == qo {
		iN = df
		goto eL
	}
	qr = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	iN = qr
eL:
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	qt = base.I32_rem_u_s(v-iN<<13, qs)
	if qt == 0 {
		goto aG
	}
	goto h
	goto h
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ga, k, gb, co, nq, nr, cp, gc, bo, gd, cq, ns, nt, ge, gf, gg int64
	var gh, gi, gj, gk, gl, cr, nu, nv, gm, gn, gp, bp, nw, nx, dK, ny int64
	var nz, gq, cs, bq, dL, gr, gs, gt, l, gu int64
	var nA, b, dM, gv, gw, br, dN, dO, gx, gy, t, v, gz, X, gA, Y int32
	var s, Z, D, dP, bs, d, c, f, g, e, i, j, u, ct, nB, nC int32
	var gB, gC, gD, nD, gE, cu, nE, nF, gF, gG, cv, gH, nG, gI, nH, nI int32
	var bt, bu, ah, gJ, gK, ar, nJ, nK, gL, gM, cw, dQ, nL, gN, gO, P int32
	var dR, cx, dS, nM, gP, dT, dU, nN, gQ, cy, gR, nO, gS, cz, nP, gT int32
	var A, gU, dV, aS, nQ, nR, gV, gW, cA, nS, dW, gX, cB, nT, nU, gY int32
	var gZ, dX, nV, nW, g0, aT, nX, nY, g1, g2, I, cC, g3, g4, g5, g6 int32
	var g7, J, E, g8, dY, dZ, d0, d1, g9, nZ, n0, d2, d3, ha, n1, hb int32
	var n2, hc, hd, he, hf, hg, n3, hh, hi, hj, n4, n5, hk, hl, hm, cD int32
	var n6, n7, n8, hn, n9, ho, hp, oa, hq, d4, hr, d5, ob, hs, as, oc int32
	var ht, cE, d6, aU, od, oe, of, og, oh, oi, oj, bv, hu, d7, hv, ok int32
	var hw, hx, hy, hz, hA, ol, om, on, oo, op, hB, d8, oq, hC, d9, hD int32
	var ea, or, hE, at, os, hF, cF, eb, aV, ot, ou, ov, ow, ox, oy, oz int32
	var bw, hG, ec, hH, oA, hI, hJ, hK, hL, hM, oB, hN, oC, oD, hO, hP int32
	var hQ, cG, oE, oF, cH, ed, hR, oG, hS, oH, hT, ee, hU, ef, oI, hV int32
	var au, oJ, hW, cI, eg, aW, oK, oL, oM, oN, oO, oP, oQ, bx, hX, eh int32
	var hY, oR, hZ, h0, h1, h2, h3, oS, ei, oT, oU, h4, oV, oW, h5, h6 int32
	var h7, by, ej, oX, h8, ek, h9, el, oY, ia, av, oZ, ib, cJ, em, aX int32
	var o0, o1, o2, o3, o4, o5, o6, bz, ic, en, id, o7, ie, ig, ih, ii int32
	var ij, o8, ik, o9, pa, il, im, in, cK, io, ip, iq, ir, pb, is, eo int32
	var it, ep, pc, iu, aw, pd, iv, cL, eq, aY, pe, pf, pg, ph, pi, pj int32
	var pk, bA, iw, er, ix, pl, iy, iz, iA, iB, iC, iD, pm, iE, es, iF int32
	var et, pn, iG, ax, po, iH, cM, eu, aZ, pp, pq, pr, ps, pt, pu, pv int32
	var bB, iI, ev, iJ, pw, iK, iL, iM, iN, iO, px, cN, iP, bC, a0, cO int32
	var iQ, py, iR, pz, iS, ew, iT, ex, pA, iU, ay, pB, iV, cP, ey, a1 int32
	var pC, pD, pE, pF, pG, pH, pI, bD, iW, ez, iX, pJ, iY, iZ, i0, i1 int32
	var pK, bE, eA, pL, i2, pM, i3, eB, i4, eC, pN, i5, az, pO, i6, cQ int32
	var eD, a2, pP, pQ, pR, pS, pT, pU, pV, bF, i7, eE, i8, pW, i9, ja int32
	var jb, jc, pX, eF, jd, je, pY, pZ, bG, bH, ai, jf, jg, eG, p0, jh int32
	var ji, cR, jj, jk, p1, cS, jl, eH, jm, jn, jo, cT, cU, jp, p2, jq int32
	var bI, jr, eI, aA, bJ, bK, bL, p3, p4, js, jt, K, cV, ju, jv, jw int32
	var jx, jy, L, aj, eJ, eK, eL, jz, p5, p6, eM, eN, p7, jA, a3, bM int32
	var bN, eO, bO, p8, bP, bQ, ak, jB, cW, eP, jC, jD, aB, eQ, eR, p9 int32
	var jE, a4, jF, qa, jG, cX, qb, jH, aC, jI, eS, bR, bS, a5, eT, qc int32
	var qd, jJ, jK, al, cY, jL, cZ, jM, jN, eU, qe, jO, jP, bT, a6, jQ int32
	var bU, c0, eV, jR, jS, jT, qf, qg, jU, jV, eW, eX, jW, qh, qi, jX int32
	var jY, eY, jZ, c1, eZ, j0, e0, j1, j2, qj, qk, j3, ql, qm, j4, j5 int32
	var Q, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, qn, qo, kg, kh, R int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, qp, ks, qq, qr, a7, qs int32
	var kt, qt, qu, ku, kv, kw, e1, e2, a8, kx, ky, qv, e3, qw, c2, c3 int32
	var kz, kA, kB, kC, e4, c4, kD, kE, kF, qx, qy, kG, c5, kH, kI, kJ int32
	var e5, kK, kL, qz, kM, qA, qB, qC, qD, qE, kN, qF, qG, kO, kP, kQ int32
	var bV, kR, qH, e6, aD, kS, c6, bW, a9, kT, kU, ba, bb, kV, qI, qJ int32
	var kW, kX, aE, qK, qL, kY, kZ, aF, e7, k0, k1, k2, x, bX, k3, k4 int32
	var y, bY, qM, e8, qN, k5, qO, k6, k7, k8, k9, la, lb, lc, ld, qP int32
	var le, e9, fa, lf, fb, fc, qQ, c7, fd, qR, qS, lg, lh, c8, li, fe int32
	var qT, ff, qU, qV, bZ, qW, fg, qX, lj, qY, lk, ll, lm, ln, lo, lp int32
	var lq, lr, qZ, ls, fh, fi, lt, fj, fk, q0, c9, fl, q1, q2, lu, lv int32
	var da, lw, fm, q3, fn, q4, q5, b0, lx, ly, lz, lA, db, dc, dd, de int32
	var fo, lB, fp, lC, q6, q7, lD, lE, lF, b1, am, an, ao, df, fq, lG int32
	var lH, q8, q9, lI, lJ, lK, b2, dg, lL, lM, fr, fs, dh, lN, di, ap int32
	var aa, bc, ra, rb, lO, lP, b3, rc, rd, b4, b5, ft, lQ, ab, ac, ad int32
	var fu, dj, lR, lS, re, rf, lT, lU, lV, b6, h, q, p, r, bd, be int32
	var bf, aq, lW, lX, lY, w, dk, fv, lZ, dl, l9, ma, mb, fw, dm, mc int32
	var md, me, rg, rh, fx, bg, ae, fy, mf, fz, b7, mg, ri, rj, bh, dn int32
	var fA, fB, rk, fC, bi, rl, mh, b8, do, rm, fD, S, fE, mi, dp, mj int32
	var mk, ml, fF, dq, mm, mn, fG, fH, F, fI, rn, mo, ro, mp, mq, rp int32
	var mr, rq, aG, fJ, ms, dr, mt, mu, mv, fK, ds, mw, mx, my, rr, fL int32
	var bj, rs, rt, ru, fM, mz, dt, mA, mB, mC, fN, du, mD, mE, mF, rv int32
	var rw, fO, mG, dv, mH, mI, mJ, fP, dw, mK, mL, dx, mM, mN, mO, rx int32
	var mP, fQ, mQ, fR, ry, mR, aH, rz, mS, dy, fS, bk, rA, rB, rC, rD int32
	var rE, rF, rG, b9, mT, fT, mU, rH, mV, mW, mX, mY, mZ, rI, rJ, dz int32
	var dA, rK, n, rL, T, rM, N, aI, dB, bl, rN, rO, rP, B, rQ, fU float64
	var fV, dC, ca, rR, U, rS, O, rT, dD, bm, rU, cb, m0, rV, cc, m1 float64
	var rW, rX, cd, m2, rY, rZ, ce, m3, r0, r1, cf, m4, r2, cg, m5, r3 float64
	var ch, m6, r4, ci, m7, r5, aJ, dE, bn, m8, fW, C, fX, r6, r7, V float64
	var m9, r8, G, r9, H, na, sa, aK, fY, fZ, f0, nb, f1, aL, aM, f2 float64
	var cj, sb, aN, f3, f4, f5, nc, f6, aO, aP, f7, ck, cl, sc, dF, sd float64
	var se, nd, af, ne, sf, sg, aQ, aR, sh, nf, ng, si, nh, sj, ni, nj float64
	var sk, nk, dG, cm, f8, sl, nl, dH, ag, f9, sm, nm, dI, sn, so, z float64
	var W, dJ, sp, o, nn, sq, sr, ss, st, no, su, sv, sw, cn, np, sx float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nH, nJ, nL, ok, oA, oR, o7, pl, pw, pJ, pW, pY, p1, p8, qe, qw
	_, _, _, _, _, _, _ = qN, qO, qQ, qX, qY, q0, rH
	ga = 0
	nA = m.G0
	b = nA - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	dM = l5 & 144
	if dM != 0 {
		goto a4
	}
	dA = float64(1)
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dA
	rK = *(*float64)(unsafe.Add(a, _consts[37]))
	gv = base.I32_trunc_sat_f64_u(rK)
	gw = 2147483647
	if uint32(gv) < uint32(gw) {
		goto a6
	}
	br = gw
a7:
	dN = l6 << 3
	dO = br + dN
	gx = l7 << 2
	gy = dO + gx
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if l6 < 1 {
		goto K
	}
	if dN == 0 {
		goto K
	}
	base.MemoryFill(m, t+br, int32(255), dN)
K:
	v = base.I32_trunc_sat_f64_s(dA)
	gz = t + l0
	X = t + br
	gA = 6
	Y = t + dO
	s = t + l1
	Z = s + 4
	D = t + gy
	dP = D + gx
	bs = 0
	d = bs
	c = l8
	n = dA
	k = 1
	f = bs
	g = bs
	e = bs
	i = bs
a:
	j = gz + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 8 < uint32(u) {
		goto a8
	}
	switch u + -1 {
	case 0:
		goto a9
	default:
	case 3:
		goto ba
	}
	if uint32(u) < 7 {
		goto bb
	}
	nH = base.B2i32(u != 7)
	if u != 7 {
		aI = float64(0)
		goto bc
	}
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aI = base.F64_convert_i32_u(nI)
bc:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ar = base.I32_trunc_sat_f64_s(aI)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	nJ = base.B2i32(u == 7)
	if u == 7 {
		goto be
	}
	dB = float64(38)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dB
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	nq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = nr
	Fn2604(m, b+208, b+16, b)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto c
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bl, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(bl, float64(2.147483648e+09)) == 0 {
		goto M
	}
	cw = base.I32_trunc_sat_f64_s(bl)
bg:
	dQ = l0 + gA + f
	nL = base.B2i32(bt == 65535)
	if ah != 0 {
		goto N
	}
	if u != 7 {
		goto O
	}
	rN = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rN, float64(0)) != 0 {
		goto O
	}
	if ar&-1024 == 55296 {
		goto N
	}
O:
	gN = c + bt
	if gN < l2 {
		goto bh
	}
	gO = l2
bi:
	if bt == 65535 {
		goto bj
	}
	P = gO
bk:
	rO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rO, float64(0)) != 0 {
		goto bl
	}
	if u == 7 {
		goto bm
	}
	if P <= c {
		A = c
		goto d
	}
	dR = Z + c<<1
	cx = c
bn:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if 255 < uint32(dS) {
		A = cx
		goto d
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(dS)>>3)))))
	if int32(uint32(nM)>>(uint(dS&7)%32))&1 == 0 {
		A = cx
		goto d
	}
	gP = cx + 1
	if P != gP {
		dR = dR + 2
		cx = gP
		goto bn
	}
v:
	A = P
d:
	gU = A - c
	if gU < bu {
		goto bo
	}
	dV = c + bu
bp:
	ab = gU
	ac = A
	W = base.F64_convert_i32_s(dV)
	ad = dV
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	fu = ab
	dj = ac
	dJ = W
	lR = ad
bq:
	if bu <= fu {
		goto br
	}
	h = d
	o = dJ
	l = 1
	q = g
	p = e
	r = i
b:
	if p != 0 {
		goto bs
	}
	dz = -1
w:
	m.G0 = b + 224
	return dz
a4:
	dA = float64(0)
	goto a5
a6:
	br = gv
	goto a7
bt:
	dz = -1
	goto w
N:
	if bt == 65535 {
		goto bu
	}
	dg = bt
bv:
	if dg != 0 {
		goto bw
	}
	fu = 0
	dj = c
	dJ = dB
	lR = c
	goto bq
a8:
	if 19 < uint32(u) {
		goto bx
	}
	switch u + -11 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8:
		goto bG
	default:
	}
	if 10 < base.I32_extend8_s(u) {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	pY = base.B2i32(u != 9)
	if u != 9 {
		aJ = float64(0)
		goto bH
	}
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aJ = base.F64_convert_i32_u(pZ)
bH:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto P
	}
	eG = base.I32_trunc_sat_f64_s(aJ)
bI:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	if u == 9 {
		goto bJ
	}
	dE = float64(6)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dE
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	nu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nv
	Fn2604(m, b+208, b+80, b+64)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto c
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bn, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(bn, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	cR = base.I32_trunc_sat_f64_s(bn)
bL:
	jj = f + l0
	jk = jj + 8
	p1 = base.B2i32(bG == 65535)
	m8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if ai != 0 {
		goto R
	}
	if base.F64_ne(fW, float64(0)) != 0 {
		goto R
	}
	if base.F64_eq(m8, float64(0)) != 0 {
		goto bM
	}
R:
	if bG == 65535 {
		goto bN
	}
	cS = bG
bO:
	if cS != 0 {
		goto bP
	}
	df = c
	f9 = dE
	fq = 0
	lG = c
bQ:
	if bH <= fq {
		goto bR
	}
	h = d
	o = f9
	l = 1
	q = g
	p = e
	r = i
	goto b
ba:
	cu = c - g
	if cu < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cu {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rM = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rM, float64(0)) != 0 {
		goto bS
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(s+cu<<1)+4)))
	N = base.F64_convert_i32_u(nE)
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = N
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto S
	}
	cv = base.I32_trunc_sat_f64_s(N)
bU:
	gb = 1
	if 255 < cv {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	gH = 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(j+cv>>3+gH))))
	if int32(uint32(nG)>>(uint(cv&7)%32))&gH == 0 {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto bV
	}
	gI = 1
bW:
	c = gI + c
	n = N
	k = 1
	f = f + 33
	goto a
a9:
	ct = c - g
	if ct < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= ct {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rL, float64(0)) != 0 {
		goto bX
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(s+ct<<1)+4)))
	T = base.F64_convert_i32_u(nB)
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto T
	}
	gD = base.I32_trunc_sat_f64_s(T)
bZ:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gD == nD {
		goto b0
	}
	h = d
	o = T
	l = 1
	q = g
	p = e
	r = i
	goto b
bX:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(s+ct)+4)))
	T = base.F64_convert_i32_u(nC)
	goto bY
T:
	if base.F64_lt(T, float64(0)) != 0 {
		goto b1
	}
	gB = 2147483647
b2:
	if base.F64_ne(T, T) != 0 {
		goto b3
	}
	gC = gB
b4:
	gD = gC
	goto bZ
b1:
	gB = -2147483648
	goto b2
b3:
	gC = 0
	goto b4
b0:
	if g != 0 {
		goto b5
	}
	gE = 1
b6:
	c = gE + c
	n = T
	k = 1
	f = f + 2
	goto a
b5:
	gE = -1
	goto b6
bS:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(s+cu)+4)))
	N = base.F64_convert_i32_u(nF)
	goto bT
S:
	if base.F64_lt(N, float64(0)) != 0 {
		goto b7
	}
	gF = 2147483647
b8:
	if base.F64_ne(N, N) != 0 {
		goto b9
	}
	gG = gF
ca:
	cv = gG
	goto bU
b7:
	gF = -2147483648
	goto b8
b9:
	gG = 0
	goto ca
bV:
	gI = -1
	goto bW
bb:
	switch u + -2 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
	if 1 < uint32((u+-5)&255) {
		goto cd
	}
	aT = c - g
	if aT < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aT {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rS = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rS, float64(0)) != 0 {
		goto ce
	}
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<1)+4)))
	O = base.F64_convert_i32_u(nX)
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto U
	}
	I = base.I32_trunc_sat_f64_s(O)
cg:
	cC = 1
	rT = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rT, float64(0)) != 0 {
		J = I
		E = cC
		goto g
	}
	if g != 0 {
		goto x
	}
	if uint32(I+-56320) < 4294966272 {
		goto x
	}
	if l2 <= aT+1 {
		goto x
	}
	g3 = 1
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<(uint(g3)%32)+6))))
	if g4&64512 != 56320 {
		J = I
		E = g3
		goto g
	}
	g7 = I<<10 + g4 + -56613888
ch:
	J = g7
	E = 2
g:
	if u == 5 {
		goto ci
	}
	if g != 0 {
		goto cj
	}
	g8 = E
ck:
	hf = g8
	dD = float64(1)
cl:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	ns = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nt
	hg = hf + c
	Fn2604(m, b+208, b+48, b+32)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto c
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bm, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(bm, float64(2.147483648e+09)) == 0 {
		goto V
	}
	c = hg
	n = dD
	k = 1
	f = base.I32_trunc_sat_f64_s(bm)
	goto a
L:
	if base.F64_lt(aI, float64(0)) != 0 {
		goto cm
	}
	gJ = 2147483647
cn:
	if base.F64_ne(aI, aI) != 0 {
		goto co
	}
	gK = gJ
cp:
	ar = gK
	goto bd
cm:
	gJ = -2147483648
	goto cn
co:
	gK = 0
	goto cp
be:
	dB = float64(8)
	goto bf
c:
	return 0
M:
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cq
	}
	gL = 2147483647
cr:
	if base.F64_ne(bl, bl) != 0 {
		goto cs
	}
	gM = gL
ct:
	cw = gM
	goto bg
cq:
	gL = -2147483648
	goto cr
cs:
	gM = 0
	goto ct
bh:
	gO = gN
	goto bi
bj:
	P = l2
	goto bk
bl:
	if u == 7 {
		goto cu
	}
	if P <= c {
		A = c
		goto d
	}
	cy = c
cv:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cy))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(gR)>>3)))))
	if int32(uint32(nO)>>(uint(gR&7)%32))&1 == 0 {
		A = cy
		goto d
	}
	gS = cy + 1
	if P != gS {
		cy = gS
		goto cv
	}
	goto v
bm:
	if P <= c {
		A = c
		goto d
	}
	dT = Z + c<<1
	dU = c
cw:
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if ar != nN {
		A = dU
		goto d
	}
	gQ = dU + 1
	if P != gQ {
		dT = dT + 2
		dU = gQ
		goto cw
	}
	goto v
cu:
	if 255 < ar {
		A = c
		goto d
	}
	if P <= c {
		A = c
		goto d
	}
	cz = c
cx:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cz))))
	if ar != nP {
		A = cz
		goto d
	}
	gT = cz + 1
	if P != gT {
		cz = gT
		goto cx
	}
	goto v
bo:
	dV = A
	goto bp
cc:
	cB = c - g
	if cB < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cB {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rR = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rR, float64(0)) != 0 {
		goto cy
	}
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(s+cB<<1)+4)))
	U = base.F64_convert_i32_u(nT)
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = U
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto W
	}
	dX = base.I32_trunc_sat_f64_s(U)
cA:
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dX == nV {
		goto X
	}
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if dX == nW {
		goto X
	}
	h = d
	o = U
	l = 1
	q = g
	p = e
	r = i
	goto b
cb:
	aS = c - g
	if aS < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aS {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rP, float64(0)) != 0 {
		goto cB
	}
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1)+4)))
	B = base.F64_convert_i32_u(nQ)
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	cA = base.I32_trunc_sat_f64_s(B)
cD:
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if cA == nS {
		goto cE
	}
	h = d
	o = B
	l = 1
	q = g
	p = e
	r = i
	goto b
cB:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(s+aS)+4)))
	B = base.F64_convert_i32_u(nR)
	goto cC
Y:
	if base.F64_lt(B, float64(0)) != 0 {
		goto cF
	}
	gV = 2147483647
cG:
	if base.F64_ne(B, B) != 0 {
		goto cH
	}
	gW = gV
cI:
	cA = gW
	goto cD
cF:
	gV = -2147483648
	goto cG
cH:
	gW = 0
	goto cI
cE:
	cp = 1
	if uint32(cA) < 55296 {
		ca = B
		bo = cp
		goto k
	}
	rQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rQ, float64(0)) != 0 {
		ca = B
		bo = cp
		goto k
	}
	if 56319 < uint32(cA) {
		ca = B
		bo = cp
		goto k
	}
	if l2 <= aS+1 {
		ca = B
		bo = cp
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1+6))))
	if 56319 < uint32(dW) {
		goto cJ
	}
	fU = float64(0)
cK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fU
	if uint32(dW) < 56320 {
		dC = fU
		goto cL
	}
	if uint32(dW) < 57344 {
		goto cM
	}
	fV = float64(0)
cN:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fV
	dC = fV
cL:
	gc = 2
	if base.F64_ne(dC, float64(0)) != 0 {
		h = d
		o = dC
		l = gc
		q = g
		p = e
		r = i
		goto b
	}
	ca = dC
	bo = gc
k:
	if g != 0 {
		goto cO
	}
	gX = 1
cP:
	c = gX + c
	n = ca
	k = bo
	f = f + 3
	goto a
cJ:
	fU = float64(1)
	goto cK
cM:
	fV = float64(1)
	goto cN
cO:
	gX = -1
	goto cP
cy:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(s+cB)+4)))
	U = base.F64_convert_i32_u(nU)
	goto cz
W:
	if base.F64_lt(U, float64(0)) != 0 {
		goto cQ
	}
	gY = 2147483647
cR:
	if base.F64_ne(U, U) != 0 {
		goto cS
	}
	gZ = gY
cT:
	dX = gZ
	goto cA
cQ:
	gY = -2147483648
	goto cR
cS:
	gZ = 0
	goto cT
X:
	if g != 0 {
		goto cU
	}
	g0 = 1
cV:
	c = g0 + c
	n = U
	k = 1
	f = f + 5
	goto a
cU:
	g0 = -1
	goto cV
cd:
	if u != 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = c
	dz = c
	goto w
ce:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(s+aT)+4)))
	O = base.F64_convert_i32_u(nY)
	goto cf
U:
	if base.F64_lt(O, float64(0)) != 0 {
		goto cW
	}
	g1 = 2147483647
cX:
	if base.F64_ne(O, O) != 0 {
		goto cY
	}
	g2 = g1
cZ:
	I = g2
	goto cg
cW:
	g1 = -2147483648
	goto cX
cY:
	g2 = 0
	goto cZ
x:
	if c == g {
		J = I
		E = cC
		goto g
	}
	if g == 0 {
		J = I
		E = cC
		goto g
	}
	if uint32(I+-57344) < 4294966272 {
		J = I
		E = cC
		goto g
	}
	g5 = 1
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<(uint(g5)%32)+2))))
	if g6&64512 != 55296 {
		J = I
		E = g5
		goto g
	}
	g7 = I + g6<<10 + -56613888
	goto ch
ci:
	if J < 256 {
		goto c0
	}
	gd = 1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dY == 0 {
		h = d
		o = O
		l = gd
		q = g
		p = e
		r = i
		goto b
	}
	dZ = dY + -1
	d0 = 0
c1:
	d1 = (dZ + d0) >> 1
	g9 = j + 35 + d1<<3
	nZ = *(*int32)(unsafe.Add(a, uint32(g9)))
	if nZ <= J {
		goto c2
	}
	d2 = d1 + -1
	d3 = d0
c3:
	if d3 <= d2 {
		dZ = d2
		d0 = d3
		goto c1
	}
	h = d
	o = O
	l = gd
	q = g
	p = e
	r = i
	goto b
cj:
	g8 = 0 - E
	goto ck
Z:
	hf = hd
	dD = base.F64_convert_i32_u(he<<3 + 35)
	goto cl
c4:
	if g != 0 {
		goto c5
	}
	hc = E
c6:
	hd = hc
	he = dY
	goto Z
c0:
	ha = 3
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+J>>(uint(ha)%32)+ha))))
	if int32(uint32(n1)>>(uint(J&7)%32))&1 != 0 {
		goto c7
	}
	h = d
	o = O
	l = 1
	q = g
	p = e
	r = i
	goto b
c2:
	n0 = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if J <= n0 {
		goto c4
	}
	d2 = dZ
	d3 = d1 + 1
	goto c3
c7:
	if g != 0 {
		goto c8
	}
	hb = E
c9:
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hd = hb
	he = n2
	goto Z
c8:
	hb = 0 - E
	goto c9
c5:
	hc = 0 - E
	goto c6
V:
	if base.F64_lt(bm, float64(0)) != 0 {
		goto da
	}
	hh = 2147483647
db:
	if base.F64_ne(bm, bm) != 0 {
		goto dc
	}
	hi = hh
dd:
	c = hg
	n = dD
	k = 1
	f = hi
	goto a
da:
	hh = -2147483648
	goto db
dc:
	hi = 0
	goto dd
f:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
	df = am
	f9 = ag
	fq = an
	lG = ao
	goto bQ
aa:
	am = c
	ag = dE
	an = jl
	ao = c
	goto f
bx:
	if u != 32 {
		goto de
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	p8 = base.B2i32(bO == 65535)
	fX = *(*float64)(unsafe.Add(a, uint32(l4)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ak != 0 {
		goto df
	}
	if base.F64_eq(fX, float64(0)) != 0 {
		goto dg
	}
df:
	jB = 0
	if bO == 65535 {
		goto dh
	}
	cW = bO
di:
	if cW != 0 {
		goto dj
	}
	de = c
	f8 = n
	fo = jB
	dL = k
	lB = c
dk:
	if fo < bQ {
		h = d
		o = f8
		l = dL
		q = g
		p = e
		r = i
		goto b
	}
	fp = f + 8
	if fo <= bQ {
		c = de
		n = f8
		k = dL
		f = fp
		goto a
	}
	lC = e + 1
	q6 = *(*int32)(unsafe.Add(a, _consts[39]))
	if lC*20 <= q6 {
		goto dl
	}
	Fn1010(m, b+208, e)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto c
	}
dl:
	sl = *(*float64)(unsafe.Add(a, _consts[40]))
	lD = e*20 + base.I32_trunc_sat_f64_u(sl)
	lE = 2147483647
	if uint32(lD) < uint32(lE) {
		goto dm
	}
	lF = lE
dn:
	b1 = t + lF
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = fp
	nl = float64(0)
	if base.F64_ne(fX, nl) != 0 {
		goto do
	}
	dH = nl
dp:
	*(*int32)(unsafe.Add(a, uint32(b1))) = ak + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dH))
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gr
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dH
	c = de
	n = dH
	k = gr
	f = fp
	e = lC
	goto a
bG:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if uint32(iP) <= uint32(cN) {
		je = d
		goto dq
	}
	bC = d
	a0 = X + cN<<3
	cO = cN << 1
	iQ = iP - cN
dr:
	py = *(*int32)(unsafe.Add(a, uint32(a0)))
	if py != -1 {
		goto ds
	}
	bE = bC
dt:
	eA = a0 + 4
	pL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if pL != -1 {
		goto du
	}
	eF = bE
dv:
	jd = iQ + -1
	if jd != 0 {
		bC = eF
		a0 = a0 + 8
		cO = cO + 2
		iQ = jd
		goto dr
	}
	je = eF
dq:
	d = je
	f = f + 5
	goto a
bC:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iD = d + 1
	pm = *(*int32)(unsafe.Add(a, _consts[41]))
	if iD<<3 <= pm {
		goto dw
	}
	iE = b + 208
	es = d << 3
	iF = es + 8
	et = *(*int32)(unsafe.Add(a, _consts[41]))
	if iF <= et {
		goto dx
	}
	if et != 0 {
		goto dy
	}
	cg = float64(4096)
dz:
	if base.F64_gt(cg, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(cg, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	iG = base.I32_trunc_sat_f64_s(cg)
dA:
	ax = iG
dB:
	if ax < iF {
		ax = ax << 1
		goto dB
	}
	if uint32(ax) < 8193 {
		goto dC
	}
	po = Fn2503(m, ax, 0)
	a = m.M
	bB = po
y:
	iI = 2147483647
	if uint32(bB) < uint32(iI) {
		goto dD
	}
	ev = iI
dE:
	m5 = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(m5, float64(0)) != 0 {
		goto ac
	}
	if es == 0 {
		goto ac
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iJ+ev, iJ+base.I32_trunc_sat_f64_u(m5), es)
ac:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	pw = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(ev)
	*(*int32)(unsafe.Add(a, _consts[41])) = ax
dx:
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(iE))) = gj
dw:
	r3 = *(*float64)(unsafe.Add(a, _consts[42]))
	iK = d<<3 + base.I32_trunc_sat_f64_u(r3)
	iL = 2147483647
	if uint32(iK) < uint32(iL) {
		goto dF
	}
	iM = iL
dG:
	iN = t + iM
	*(*int32)(unsafe.Add(a, uint32(iN))) = iC | 65536
	iO = Y + iC<<2
	px = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN)+4)) = px
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	d = iD
	f = f + 3
	goto a
bE:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ip = Y + io<<2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = d + 1
	pb = *(*int32)(unsafe.Add(a, _consts[41]))
	if ir<<3 <= pb {
		goto dH
	}
	is = b + 208
	eo = d << 3
	it = eo + 8
	ep = *(*int32)(unsafe.Add(a, _consts[41]))
	if it <= ep {
		goto dI
	}
	if ep != 0 {
		goto dJ
	}
	cf = float64(4096)
dK:
	if base.F64_gt(cf, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(cf, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	iu = base.I32_trunc_sat_f64_s(cf)
dL:
	aw = iu
dM:
	if aw < it {
		aw = aw << 1
		goto dM
	}
	if uint32(aw) < 8193 {
		goto dN
	}
	pd = Fn2503(m, aw, 0)
	a = m.M
	bA = pd
z:
	iw = 2147483647
	if uint32(bA) < uint32(iw) {
		goto dO
	}
	er = iw
dP:
	m4 = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(m4, float64(0)) != 0 {
		goto ae
	}
	if eo == 0 {
		goto ae
	}
	ix = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ix+er, ix+base.I32_trunc_sat_f64_u(m4), eo)
ae:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	pl = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(er)
	*(*int32)(unsafe.Add(a, _consts[41])) = aw
dI:
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(is)+8)) = gi
	*(*int64)(unsafe.Add(a, uint32(is))) = gi
dH:
	r2 = *(*float64)(unsafe.Add(a, _consts[42]))
	iy = d<<3 + base.I32_trunc_sat_f64_u(r2)
	iz = 2147483647
	if uint32(iy) < uint32(iz) {
		goto dQ
	}
	iA = iz
dR:
	iB = t + iA
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(iB))) = io | 65536
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq + 1
	d = ir
	f = f + 3
	goto a
bD:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ed = cH << 2
	hR = *(*int32)(unsafe.Add(a, uint32(Y+ed)))
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if oG <= hR {
		goto dS
	}
	hS = d + 1
	oH = *(*int32)(unsafe.Add(a, _consts[41]))
	if hS<<3 <= oH {
		goto dT
	}
	hT = b + 208
	ee = d << 3
	hU = ee + 8
	ef = *(*int32)(unsafe.Add(a, _consts[41]))
	if hU <= ef {
		goto dU
	}
	if ef != 0 {
		goto dV
	}
	cd = float64(4096)
dW:
	if base.F64_gt(cd, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(cd, float64(2.147483648e+09)) == 0 {
		goto af
	}
	hV = base.I32_trunc_sat_f64_s(cd)
dX:
	au = hV
dY:
	if au < hU {
		au = au << 1
		goto dY
	}
	if uint32(au) < 8193 {
		goto dZ
	}
	oJ = Fn2503(m, au, 0)
	a = m.M
	bx = oJ
A:
	hX = 2147483647
	if uint32(bx) < uint32(hX) {
		goto d0
	}
	eh = hX
d1:
	m2 = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(m2, float64(0)) != 0 {
		goto ag
	}
	if ee == 0 {
		goto ag
	}
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hY+eh, hY+base.I32_trunc_sat_f64_u(m2), ee)
ag:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	oR = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(eh)
	*(*int32)(unsafe.Add(a, _consts[41])) = au
dU:
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(hT)+8)) = gg
	*(*int64)(unsafe.Add(a, uint32(hT))) = gg
dT:
	rY = *(*float64)(unsafe.Add(a, _consts[42]))
	hZ = d<<3 + base.I32_trunc_sat_f64_u(rY)
	h0 = 2147483647
	if uint32(hZ) < uint32(h0) {
		goto d2
	}
	h1 = h0
d3:
	h2 = t + h1
	*(*int32)(unsafe.Add(a, uint32(h2))) = cH | 131072
	h3 = D + ed
	oS = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = oS
	*(*int32)(unsafe.Add(a, uint32(h3))) = c
	d = hS
	f = f + 12
	goto a
bA:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	d8 = d + 1
	oq = *(*int32)(unsafe.Add(a, _consts[41]))
	if d8<<3 <= oq {
		goto d4
	}
	hC = b + 208
	d9 = d << 3
	hD = d9 + 8
	ea = *(*int32)(unsafe.Add(a, _consts[41]))
	if hD <= ea {
		goto d5
	}
	if ea != 0 {
		goto d6
	}
	cc = float64(4096)
d7:
	if base.F64_gt(cc, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(cc, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	hE = base.I32_trunc_sat_f64_s(cc)
d8:
	at = hE
d9:
	if at < hD {
		at = at << 1
		goto d9
	}
	if uint32(at) < 8193 {
		goto ea
	}
	os = Fn2503(m, at, 0)
	a = m.M
	bw = os
B:
	hG = 2147483647
	if uint32(bw) < uint32(hG) {
		goto eb
	}
	ec = hG
ec:
	m1 = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(m1, float64(0)) != 0 {
		goto ai
	}
	if d9 == 0 {
		goto ai
	}
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hH+ec, hH+base.I32_trunc_sat_f64_u(m1), d9)
ai:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	oA = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(ec)
	*(*int32)(unsafe.Add(a, _consts[41])) = at
d5:
	gf = 0
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = gf
	*(*int64)(unsafe.Add(a, uint32(hC))) = gf
d4:
	rW = *(*float64)(unsafe.Add(a, _consts[42]))
	hI = d<<3 + base.I32_trunc_sat_f64_u(rW)
	hJ = 2147483647
	if uint32(hI) < uint32(hJ) {
		goto ed
	}
	hK = hJ
ee:
	hL = t + hK
	*(*int32)(unsafe.Add(a, uint32(hL))) = hB | 131072
	hM = D + hB<<2
	oB = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = oB
	*(*int32)(unsafe.Add(a, uint32(hM))) = c
	hN = e + 1
	oC = *(*int32)(unsafe.Add(a, _consts[39]))
	if hN*20 <= oC {
		goto ef
	}
	Fn1010(m, b+208, e)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto c
	}
ef:
	rX = *(*float64)(unsafe.Add(a, _consts[40]))
	hO = e*20 + base.I32_trunc_sat_f64_u(rX)
	hP = 2147483647
	if uint32(hO) < uint32(hP) {
		goto eg
	}
	hQ = hP
eh:
	cG = t + hQ
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	oE = *(*int32)(unsafe.Add(a, uint32(j)+7))
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = oE
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = d8
	oF = *(*int32)(unsafe.Add(a, uint32(j)+3))
	d = d8
	f = oF
	e = hN
	goto a
bB:
	on = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	oo = *(*int32)(unsafe.Add(a, uint32(D+on<<2)))
	if c == oo {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	op = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = op
	goto a
bz:
	om = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = om
	goto a
bF:
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hn = 1
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	ho = n8<<(uint(hn)%32) + n9
	hp = d + hn
	oa = *(*int32)(unsafe.Add(a, _consts[41]))
	if hp<<3 <= oa {
		goto ei
	}
	hq = b + 208
	d4 = d << 3
	hr = d4 + 8
	d5 = *(*int32)(unsafe.Add(a, _consts[41]))
	if hr <= d5 {
		goto ej
	}
	if d5 != 0 {
		goto ek
	}
	cb = float64(4096)
el:
	if base.F64_gt(cb, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(cb, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	hs = base.I32_trunc_sat_f64_s(cb)
em:
	as = hs
en:
	if as < hr {
		as = as << 1
		goto en
	}
	if uint32(as) < 8193 {
		goto eo
	}
	oc = Fn2503(m, as, 0)
	a = m.M
	bv = oc
C:
	hu = 2147483647
	if uint32(bv) < uint32(hu) {
		goto ep
	}
	d7 = hu
eq:
	m0 = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(m0, float64(0)) != 0 {
		goto ak
	}
	if d4 == 0 {
		goto ak
	}
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hv+d7, hv+base.I32_trunc_sat_f64_u(m0), d4)
ak:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	ok = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(d7)
	*(*int32)(unsafe.Add(a, _consts[41])) = as
ej:
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(hq))) = ge
ei:
	rV = *(*float64)(unsafe.Add(a, _consts[42]))
	hw = d<<3 + base.I32_trunc_sat_f64_u(rV)
	hx = 2147483647
	if uint32(hw) < uint32(hx) {
		goto er
	}
	hy = hx
es:
	hz = t + hy
	*(*int32)(unsafe.Add(a, uint32(hz))) = ho
	hA = X + ho<<2
	ol = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = ol
	*(*int32)(unsafe.Add(a, uint32(hA))) = c
	d = hp
	f = f + 4
	goto a
by:
	hj = e + 1
	n4 = *(*int32)(unsafe.Add(a, _consts[39]))
	if hj*20 <= n4 {
		goto et
	}
	Fn1010(m, b+208, e)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto c
	}
et:
	rU = *(*float64)(unsafe.Add(a, _consts[40]))
	hk = e*20 + base.I32_trunc_sat_f64_u(rU)
	hl = 2147483647
	if uint32(hk) < uint32(hl) {
		goto eu
	}
	hm = hl
ev:
	cD = t + hm
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(j)+5))
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = n6
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = d
	n7 = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = n7
	e = hj
	goto a
eu:
	hm = hk
	goto ev
aj:
	ob = Fn2490(m, cb)
	a = m.M
	hs = ob
	goto em
ek:
	cb = base.F64_convert_i32_s(d5)
	goto el
eo:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[44]))))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(ht<<1)+uint32(_consts[13]))))
	d6 = ht * 12
	aU = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[14])))
	od = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[15])))
	if uint32(od) <= uint32(aU) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[14]))) = aU + cE
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[16]))
	og = 254
	*(*uint8)(unsafe.Add(a, uint32(of+int32(uint32(aU)>>4)))) = uint8(og)
	if cE == oe {
		bv = aU
		goto C
	}
	oh = 0
	oi = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, oi+aU, oh, cE)
	bv = aU
	goto C
ew:
	oj = Fn2503(m, cE, 0)
	a = m.M
	bv = oj
	goto C
ep:
	d7 = bv
	goto eq
er:
	hy = hw
	goto es
ah:
	or = Fn2490(m, cc)
	a = m.M
	hE = or
	goto d8
d6:
	cc = base.F64_convert_i32_s(ea)
	goto d7
ea:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[44]))))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(hF<<1)+uint32(_consts[13]))))
	eb = hF * 12
	aV = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[14])))
	ot = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[15])))
	if uint32(ot) <= uint32(aV) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[14]))) = aV + cF
	ou = 0
	ov = *(*int32)(unsafe.Add(a, _consts[16]))
	ow = 254
	*(*uint8)(unsafe.Add(a, uint32(ov+int32(uint32(aV)>>4)))) = uint8(ow)
	if cF == ou {
		bw = aV
		goto B
	}
	ox = 0
	oy = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, oy+aV, ox, cF)
	bw = aV
	goto B
ex:
	oz = Fn2503(m, cF, 0)
	a = m.M
	bw = oz
	goto B
eb:
	ec = bw
	goto ec
ed:
	hK = hI
	goto ee
eg:
	hQ = hO
	goto eh
dS:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if uint32(oT) <= uint32(hR) {
		f = ei
		goto a
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if oU&255 == 0 {
		goto ey
	}
	h4 = e + 1
	oV = *(*int32)(unsafe.Add(a, _consts[39]))
	if h4*20 <= oV {
		goto ez
	}
	Fn1010(m, b+208, e)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto c
	}
ez:
	rZ = *(*float64)(unsafe.Add(a, _consts[40]))
	h5 = e*20 + base.I32_trunc_sat_f64_u(rZ)
	h6 = 2147483647
	if uint32(h5) < uint32(h6) {
		goto eA
	}
	h7 = h6
eB:
	by = t + h7
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(by))) = 7
	f = ei
	e = h4
	goto a
af:
	oI = Fn2490(m, cd)
	a = m.M
	hV = oI
	goto dX
dV:
	cd = base.F64_convert_i32_s(ef)
	goto dW
dZ:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[44]))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(hW<<1)+uint32(_consts[13]))))
	eg = hW * 12
	aW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[14])))
	oK = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[15])))
	if uint32(oK) <= uint32(aW) {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[14]))) = aW + cI
	oL = 0
	oM = *(*int32)(unsafe.Add(a, _consts[16]))
	oN = 254
	*(*uint8)(unsafe.Add(a, uint32(oM+int32(uint32(aW)>>4)))) = uint8(oN)
	if cI == oL {
		bx = aW
		goto A
	}
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, oP+aW, oO, cI)
	bx = aW
	goto A
eC:
	oQ = Fn2503(m, cI, 0)
	a = m.M
	bx = oQ
	goto A
d0:
	eh = bx
	goto d1
d2:
	h1 = hZ
	goto d3
ey:
	ej = d + 1
	oX = *(*int32)(unsafe.Add(a, _consts[41]))
	if ej<<3 <= oX {
		goto eD
	}
	h8 = b + 208
	ek = d << 3
	h9 = ek + 8
	el = *(*int32)(unsafe.Add(a, _consts[41]))
	if h9 <= el {
		goto eE
	}
	if el != 0 {
		goto eF
	}
	ce = float64(4096)
eG:
	if base.F64_gt(ce, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(ce, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ia = base.I32_trunc_sat_f64_s(ce)
eH:
	av = ia
eI:
	if av < h9 {
		av = av << 1
		goto eI
	}
	if uint32(av) < 8193 {
		goto eJ
	}
	oZ = Fn2503(m, av, 0)
	a = m.M
	bz = oZ
D:
	ic = 2147483647
	if uint32(bz) < uint32(ic) {
		goto eK
	}
	en = ic
eL:
	m3 = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(m3, float64(0)) != 0 {
		goto am
	}
	if ek == 0 {
		goto am
	}
	id = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, id+en, id+base.I32_trunc_sat_f64_u(m3), ek)
am:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	o7 = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(en)
	*(*int32)(unsafe.Add(a, _consts[41])) = av
eE:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = gh
	*(*int64)(unsafe.Add(a, uint32(h8))) = gh
eD:
	r0 = *(*float64)(unsafe.Add(a, _consts[42]))
	ie = d<<3 + base.I32_trunc_sat_f64_u(r0)
	ig = 2147483647
	if uint32(ie) < uint32(ig) {
		goto eM
	}
	ih = ig
eN:
	ii = t + ih
	*(*int32)(unsafe.Add(a, uint32(ii))) = cH | 131072
	ij = D + ed
	o8 = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = o8
	*(*int32)(unsafe.Add(a, uint32(ij))) = c
	ik = e + 1
	o9 = *(*int32)(unsafe.Add(a, _consts[39]))
	if ik*20 <= o9 {
		goto eO
	}
	Fn1010(m, b+208, e)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto c
	}
eO:
	r1 = *(*float64)(unsafe.Add(a, _consts[40]))
	il = e*20 + base.I32_trunc_sat_f64_u(r1)
	im = 2147483647
	if uint32(il) < uint32(im) {
		goto eP
	}
	in = im
eQ:
	cK = t + in
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	d = ej
	f = f + 12
	e = ik
	goto a
eA:
	h7 = h5
	goto eB
al:
	oY = Fn2490(m, ce)
	a = m.M
	ia = oY
	goto eH
eF:
	ce = base.F64_convert_i32_s(el)
	goto eG
eJ:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[44]))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ib<<1)+uint32(_consts[13]))))
	em = ib * 12
	aX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[14])))
	o0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[15])))
	if uint32(o0) <= uint32(aX) {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[14]))) = aX + cJ
	o1 = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[16]))
	o3 = 254
	*(*uint8)(unsafe.Add(a, uint32(o2+int32(uint32(aX)>>4)))) = uint8(o3)
	if cJ == o1 {
		bz = aX
		goto D
	}
	o4 = 0
	o5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, o5+aX, o4, cJ)
	bz = aX
	goto D
eR:
	o6 = Fn2503(m, cJ, 0)
	a = m.M
	bz = o6
	goto D
eK:
	en = bz
	goto eL
eM:
	ih = ie
	goto eN
eP:
	in = il
	goto eQ
ad:
	pc = Fn2490(m, cf)
	a = m.M
	iu = pc
	goto dL
dJ:
	cf = base.F64_convert_i32_s(ep)
	goto dK
dN:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[44]))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(iv<<1)+uint32(_consts[13]))))
	eq = iv * 12
	aY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[14])))
	pe = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[15])))
	if uint32(pe) <= uint32(aY) {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[14]))) = aY + cL
	pf = 0
	pg = *(*int32)(unsafe.Add(a, _consts[16]))
	ph = 254
	*(*uint8)(unsafe.Add(a, uint32(pg+int32(uint32(aY)>>4)))) = uint8(ph)
	if cL == pf {
		bA = aY
		goto z
	}
	pi = 0
	pj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, pj+aY, pi, cL)
	bA = aY
	goto z
eS:
	pk = Fn2503(m, cL, 0)
	a = m.M
	bA = pk
	goto z
dO:
	er = bA
	goto dP
dQ:
	iA = iy
	goto dR
ab:
	pn = Fn2490(m, cg)
	a = m.M
	iG = pn
	goto dA
dy:
	cg = base.F64_convert_i32_s(et)
	goto dz
dC:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[44]))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1)+uint32(_consts[13]))))
	eu = iH * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[14])))
	pp = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[15])))
	if uint32(pp) <= uint32(aZ) {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[14]))) = aZ + cM
	pq = 0
	pr = *(*int32)(unsafe.Add(a, _consts[16]))
	ps = 254
	*(*uint8)(unsafe.Add(a, uint32(pr+int32(uint32(aZ)>>4)))) = uint8(ps)
	if cM == pq {
		bB = aZ
		goto y
	}
	pt = 0
	pu = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, pu+aZ, pt, cM)
	bB = aZ
	goto y
eT:
	pv = Fn2503(m, cM, 0)
	a = m.M
	bB = pv
	goto y
dD:
	ev = bB
	goto dE
dF:
	iM = iK
	goto dG
ds:
	iR = bC + 1
	pz = *(*int32)(unsafe.Add(a, _consts[41]))
	if iR<<3 <= pz {
		goto eU
	}
	iS = b + 208
	ew = bC << 3
	iT = ew + 8
	ex = *(*int32)(unsafe.Add(a, _consts[41]))
	if iT <= ex {
		goto eV
	}
	if ex != 0 {
		goto eW
	}
	ch = float64(4096)
eX:
	if base.F64_gt(ch, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(ch, float64(2.147483648e+09)) == 0 {
		goto an
	}
	iU = base.I32_trunc_sat_f64_s(ch)
eY:
	ay = iU
eZ:
	if ay < iT {
		ay = ay << 1
		goto eZ
	}
	if uint32(ay) < 8193 {
		goto e0
	}
	pB = Fn2503(m, ay, 0)
	a = m.M
	bD = pB
E:
	iW = 2147483647
	if uint32(bD) < uint32(iW) {
		goto e1
	}
	ez = iW
e2:
	m6 = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(m6, float64(0)) != 0 {
		goto ao
	}
	if ew == 0 {
		goto ao
	}
	iX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iX+ez, iX+base.I32_trunc_sat_f64_u(m6), ew)
ao:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	pJ = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(ez)
	*(*int32)(unsafe.Add(a, _consts[41])) = ay
eV:
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(iS)+8)) = gk
	*(*int64)(unsafe.Add(a, uint32(iS))) = gk
eU:
	r4 = *(*float64)(unsafe.Add(a, _consts[42]))
	iY = bC<<3 + base.I32_trunc_sat_f64_u(r4)
	iZ = 2147483647
	if uint32(iY) < uint32(iZ) {
		goto e3
	}
	i0 = iZ
e4:
	i1 = t + i0
	*(*int32)(unsafe.Add(a, uint32(i1))) = cO
	pK = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = pK
	*(*int32)(unsafe.Add(a, uint32(a0))) = -1
	bE = iR
	goto dt
an:
	pA = Fn2490(m, ch)
	a = m.M
	iU = pA
	goto eY
eW:
	ch = base.F64_convert_i32_s(ex)
	goto eX
e0:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+7)>>3))+uint32(_consts[44]))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(iV<<1)+uint32(_consts[13]))))
	ey = iV * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[14])))
	pC = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[15])))
	if uint32(pC) <= uint32(a1) {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[14]))) = a1 + cP
	pD = 0
	pE = *(*int32)(unsafe.Add(a, _consts[16]))
	pF = 254
	*(*uint8)(unsafe.Add(a, uint32(pE+int32(uint32(a1)>>4)))) = uint8(pF)
	if cP == pD {
		bD = a1
		goto E
	}
	pG = 0
	pH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, pH+a1, pG, cP)
	bD = a1
	goto E
e5:
	pI = Fn2503(m, cP, 0)
	a = m.M
	bD = pI
	goto E
e1:
	ez = bD
	goto e2
e3:
	i0 = iY
	goto e4
du:
	i2 = bE + 1
	pM = *(*int32)(unsafe.Add(a, _consts[41]))
	if i2<<3 <= pM {
		goto e6
	}
	i3 = b + 208
	eB = bE << 3
	i4 = eB + 8
	eC = *(*int32)(unsafe.Add(a, _consts[41]))
	if i4 <= eC {
		goto e7
	}
	if eC != 0 {
		goto e8
	}
	ci = float64(4096)
e9:
	if base.F64_gt(ci, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(ci, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	i5 = base.I32_trunc_sat_f64_s(ci)
fa:
	az = i5
fb:
	if az < i4 {
		az = az << 1
		goto fb
	}
	if uint32(az) < 8193 {
		goto fc
	}
	pO = Fn2503(m, az, 0)
	a = m.M
	bF = pO
F:
	i7 = 2147483647
	if uint32(bF) < uint32(i7) {
		goto fd
	}
	eE = i7
fe:
	m7 = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(m7, float64(0)) != 0 {
		goto aq
	}
	if eB == 0 {
		goto aq
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, i8+eE, i8+base.I32_trunc_sat_f64_u(m7), eB)
aq:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	pW = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(eE)
	*(*int32)(unsafe.Add(a, _consts[41])) = az
e7:
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(i3)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(i3))) = gl
e6:
	r5 = *(*float64)(unsafe.Add(a, _consts[42]))
	i9 = bE<<3 + base.I32_trunc_sat_f64_u(r5)
	ja = 2147483647
	if uint32(i9) < uint32(ja) {
		goto ff
	}
	jb = ja
fg:
	jc = t + jb
	*(*int32)(unsafe.Add(a, uint32(jc))) = cO + 1
	pX = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = pX
	*(*int32)(unsafe.Add(a, uint32(eA))) = -1
	eF = i2
	goto dv
ap:
	pN = Fn2490(m, ci)
	a = m.M
	i5 = pN
	goto fa
e8:
	ci = base.F64_convert_i32_s(eC)
	goto e9
fc:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+7)>>3))+uint32(_consts[44]))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i6<<1)+uint32(_consts[13]))))
	eD = i6 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[14])))
	pP = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[15])))
	if uint32(pP) <= uint32(a2) {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[14]))) = a2 + cQ
	pQ = 0
	pR = *(*int32)(unsafe.Add(a, _consts[16]))
	pS = 254
	*(*uint8)(unsafe.Add(a, uint32(pR+int32(uint32(a2)>>4)))) = uint8(pS)
	if cQ == pQ {
		bF = a2
		goto F
	}
	pT = 0
	pU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, pU+a2, pT, cQ)
	bF = a2
	goto F
fh:
	pV = Fn2503(m, cQ, 0)
	a = m.M
	bF = pV
	goto F
fd:
	eE = bF
	goto fe
ff:
	jb = i9
	goto fg
P:
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto fi
	}
	jf = 2147483647
fj:
	if base.F64_ne(aJ, aJ) != 0 {
		goto fk
	}
	jg = jf
fl:
	eG = jg
	goto bI
fi:
	jf = -2147483648
	goto fj
fk:
	jg = 0
	goto fl
bJ:
	dE = base.F64_convert_i32_s(eG<<3 + 40)
	goto bK
Q:
	if base.F64_lt(bn, float64(0)) != 0 {
		goto fm
	}
	jh = 2147483647
fn:
	if base.F64_ne(bn, bn) != 0 {
		goto fo
	}
	ji = jh
fp:
	cR = ji
	goto bL
fm:
	jh = -2147483648
	goto fn
fo:
	ji = 0
	goto fp
fq:
	aA = c
	bJ = eH
	bK = 0
	bL = c
fr:
	if base.F64_eq(m8, float64(0)) != 0 {
		goto fs
	}
	p3 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<1)+4)))
	C = base.F64_convert_i32_u(p3)
ft:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	K = base.I32_trunc_sat_f64_s(C)
fu:
	cV = 1
	if base.F64_eq(fW, float64(0)) != 0 {
		L = K
		aj = cV
		goto h
	}
	if ai != 0 {
		goto G
	}
	if uint32(K+-56320) < 4294966272 {
		goto G
	}
	if l2 <= bJ+1 {
		goto G
	}
	ju = 1
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(s+aA<<(uint(ju)%32)+6))))
	if jv&64512 != 56320 {
		L = K
		aj = ju
		goto h
	}
	jy = K<<10 + jv + -56613888
fv:
	L = jy
	aj = 2
h:
	if u != 9 {
		goto H
	}
	if L < 256 {
		goto fw
	}
	if jm < 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	eJ = 0
	eK = jm
fx:
	eL = int32(uint32(eK+eJ) >> 1)
	jz = t + jj + 40 + eL<<3
	p5 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if p5 <= L {
		goto fy
	}
	eM = eJ
	eN = eL + -1
fz:
	if eM <= eN {
		eJ = eM
		eK = eN
		goto fx
	}
	am = aA
	ag = C
	an = bK
	ao = bL
	goto f
bM:
	jn = c + bG
	if jn < l2 {
		goto fA
	}
	jo = l2
fB:
	if bG == 65535 {
		goto fC
	}
	cT = jo
fD:
	if u != 9 {
		goto fE
	}
	if cT <= c {
		bI = c
		goto as
	}
	cU = c
fF:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cU))))
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+int32(uint32(jp)>>3)))))
	if int32(uint32(p2)>>(uint(jp&7)%32))&1 == 0 {
		bI = cU
		goto as
	}
	jq = cU + 1
	if cT != jq {
		cU = jq
		goto fF
	}
fE:
	bI = cT
as:
	jr = bI - c
	if jr < bH {
		goto fG
	}
	eI = c + bH
fH:
	am = bI
	ag = base.F64_convert_i32_s(eI)
	an = jr
	ao = eI
	goto f
bP:
	jl = 0
	eH = c - ai
	if eH < jl {
		goto aa
	}
	if l2 <= eH {
		goto aa
	}
	jm = eG + -1
	goto fq
bN:
	cS = 2147483647
	goto bO
fA:
	jo = jn
	goto fB
fC:
	cT = l2
	goto fD
fG:
	eI = bI
	goto fH
fI:
	am = a3
	ag = C
	an = cS
	ao = bN
	goto f
fs:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+bJ)+4)))
	C = base.F64_convert_i32_u(p4)
	goto ft
ar:
	if base.F64_lt(C, float64(0)) != 0 {
		goto fJ
	}
	js = 2147483647
fK:
	if base.F64_ne(C, C) != 0 {
		goto fL
	}
	jt = js
fM:
	K = jt
	goto fu
fJ:
	js = -2147483648
	goto fK
fL:
	jt = 0
	goto fM
G:
	if aA == ai {
		L = K
		aj = cV
		goto h
	}
	if ai == 0 {
		L = K
		aj = cV
		goto h
	}
	if uint32(K+-57344) < 4294966272 {
		L = K
		aj = cV
		goto h
	}
	jw = 1
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<(uint(jw)%32)+2))))
	if jx&64512 != 55296 {
		L = K
		aj = jw
		goto h
	}
	jy = K + jx<<10 + -56613888
	goto fv
H:
	if ai != 0 {
		goto fN
	}
	jA = aj
fO:
	a3 = jA + aA
	bM = bK + 1
	if bM == bH {
		goto fP
	}
	bN = bL
fQ:
	if bM == cS {
		goto fI
	}
	eO = a3 - ai
	if eO < 0 {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	if l2 <= eO {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	aA = a3
	bJ = eO
	bK = bM
	bL = bN
	goto fr
fw:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+L>>3))))
	if int32(uint32(p7)>>(uint(L&7)%32))&1 == 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	goto H
fy:
	p6 = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	if L <= p6 {
		goto H
	}
	eM = eL + 1
	eN = eK
	goto fz
fN:
	jA = 0 - aj
	goto fO
fP:
	bN = a3
	goto fQ
l:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cm
	de = db
	f8 = cm
	fo = dc
	dL = bq
	lB = dd
	goto dk
at:
	db = c
	cm = n
	dc = jB
	bq = k
	dd = c
	goto l
de:
	switch u + -22 {
	case 0, 12:
		goto fR
	default:
	}
	eX = u + -20
	if 19 < uint32(eX) {
		goto au
	}
	jW = int32(1) << (uint(eX) % 32)
	if jW&786435 != 0 {
		goto fS
	}
	if jW&32776 == 0 {
		goto au
	}
	if c != l2 {
		goto fT
	}
	c = l2
	f = f + 1
	goto a
av:
	db = jR
	cm = m9
	dc = jS
	bq = 1
	dd = jT
	goto l
fU:
	bR = c
	bS = eP
	a5 = 1
	eT = c
fV:
	if base.F64_eq(r6, float64(0)) != 0 {
		goto fW
	}
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(s+bS<<1)+4)))
	V = base.F64_convert_i32_u(qc)
fX:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto aw
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	al = base.I32_trunc_sat_f64_s(V)
fY:
	cY = 1
	if base.F64_eq(fX, float64(0)) != 0 {
		bT = al
		a6 = cY
		goto m
	}
	if base.B2i32(ak != 0)|base.B2i32(uint32(al+-56320) < 4294966272) != 0 {
		goto ax
	}
	if l2 <= bS+1 {
		goto ax
	}
	jL = bR
	cZ = 56320
	jM = 6
fZ:
	jN = 1
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s+jL<<(uint(jN)%32)+jM))))
	qe = base.B2i32(eU&64512 == cZ)
	if eU&64512 == cZ {
		goto f0
	}
	jO = jN
f1:
	if eU&64512 == cZ {
		goto f2
	}
	jP = al
f3:
	bT = jP
	a6 = jO
m:
	if bT == bP {
		goto f4
	}
	if ak != 0 {
		goto f5
	}
	jQ = a6
f6:
	bU = jQ + bR
	if bQ == a5 {
		goto f7
	}
	c0 = eT
f8:
	gm = 1
	if cW == a5 {
		goto f9
	}
	eV = bU - ak
	if eV < 0 {
		goto ay
	}
	if l2 <= eV {
		goto ay
	}
	bR = bU
	bS = eV
	a5 = a5 + 1
	eT = c0
	goto fV
dg:
	jC = c + bO
	if jC < l2 {
		goto ga
	}
	jD = l2
gb:
	if bO == 65535 {
		goto gc
	}
	aB = jD
gd:
	r7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r7, float64(0)) != 0 {
		goto ge
	}
	if aB <= c {
		aC = c
		goto n
	}
	eQ = c
	eR = Z + c<<1
gf:
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if p9 == bP {
		aC = eQ
		goto n
	}
	jE = eQ + 1
	if aB != jE {
		eQ = jE
		eR = eR + 2
		goto gf
	}
az:
	aC = aB
n:
	jI = aC - c
	if jI < bQ {
		goto gg
	}
	eS = c + bQ
gh:
	jR = aC
	m9 = base.F64_convert_i32_s(eS)
	jS = jI
	jT = eS
	goto av
dj:
	eP = c - ak
	if eP < 0 {
		goto at
	}
	if l2 <= eP {
		goto at
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	goto fU
dh:
	cW = 2147483647
	goto di
ga:
	jD = jC
	goto gb
gc:
	aB = l2
	goto gd
ge:
	if 255 < uint32(bP) {
		goto az
	}
	a4 = c
gi:
	jF = a4 + 4
	if aB < jF {
		goto gj
	}
	qa = *(*int32)(unsafe.Add(a, uint32(Z+a4)))
	jG = qa ^ bP*16843009
	if (jG^-1)&(jG+-16843009)&-2139062144 == 0 {
		a4 = jF
		goto gi
	}
gj:
	if aB <= a4 {
		aC = a4
		goto n
	}
	cX = a4
gk:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cX))))
	if bP == qb {
		aC = cX
		goto n
	}
	jH = cX + 1
	if jH < aB {
		cX = jH
		goto gk
	}
	goto az
gg:
	eS = aC
	goto gh
f4:
	jR = bR
	m9 = V
	jS = a5 + -1
	jT = eT
	goto av
ay:
	db = bU
	cm = V
	dc = a5 + 0
	bq = gm
	dd = c0
	goto l
f9:
	db = bU
	cm = V
	dc = cW
	bq = gm
	dd = c0
	goto l
fW:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(s+bS)+4)))
	V = base.F64_convert_i32_u(qd)
	goto fX
aw:
	if base.F64_lt(V, float64(0)) != 0 {
		goto gl
	}
	jJ = 2147483647
gm:
	if base.F64_ne(V, V) != 0 {
		goto gn
	}
	jK = jJ
gp:
	al = jK
	goto fY
gl:
	jJ = -2147483648
	goto gm
gn:
	jK = 0
	goto gp
ax:
	if bR == ak {
		bT = al
		a6 = cY
		goto m
	}
	if ak == 0 {
		bT = al
		a6 = cY
		goto m
	}
	if uint32(al+-57344) < 4294966272 {
		bT = al
		a6 = cY
		goto m
	}
	jL = bS
	cZ = 55296
	jM = 2
	goto fZ
f0:
	jO = 2
	goto f1
f2:
	jP = 65536
	goto f3
f5:
	jQ = 0 - a6
	goto f6
f7:
	c0 = bU
	goto f8
o:
	n = dG
	k = 1
	f = f + 1
	goto a
fR:
	if c == 0 {
		c = 0
		f = f + 1
		goto a
	}
	if u != 34 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r8, float64(0)) != 0 {
		goto gq
	}
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	G = base.F64_convert_i32_u(qf)
gr:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto aA
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto aA
	}
	eW = base.I32_trunc_sat_f64_s(G)
gs:
	gn = 1
	switch eW + -10 {
	case 0, 3:
		dG = G
		goto o
	case 1, 2:
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if 2 <= uint32(eW+-8232) {
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	}
	dG = G
	goto o
gq:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	G = base.F64_convert_i32_u(qg)
	goto gr
aA:
	if base.F64_lt(G, float64(0)) != 0 {
		goto gt
	}
	jU = 2147483647
gu:
	if base.F64_ne(G, G) != 0 {
		goto gv
	}
	jV = jU
gw:
	eW = jV
	goto gs
gt:
	jU = -2147483648
	goto gu
gv:
	jV = 0
	goto gw
aB:
	if e6 == 0 {
		f = aD
		goto a
	}
	kS = X + e6<<3
	c6 = *(*int32)(unsafe.Add(a, uint32(kS+-8)))
	if c6 == -1 {
		f = aD
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(kS+-4)))
	if bW == -1 {
		f = aD
		goto a
	}
	if bW <= c6 {
		f = aD
		goto a
	}
	a9 = bW - c6
	if g != 0 {
		goto gx
	}
	if l2 < a9+c {
		goto gy
	}
	nd = float64(0)
gz:
	af = nd
gA:
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
	ne = float64(0)
	if base.F64_gt(af, ne)|base.F64_lt(af, ne) != 0 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	sf = *(*float64)(unsafe.Add(a, uint32(l4)))
	sg = *(*float64)(unsafe.Add(a, uint32(l3)))
	if g != 0 {
		goto gB
	}
	kT = 0
gC:
	kU = c - kT
	ba = c6
	bb = kU
gD:
	kV = base.F64_eq(sg, float64(0))
	if kV != 0 {
		goto gE
	}
	qI = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<1)+4)))
	aQ = base.F64_convert_i32_u(qI)
gF:
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto aC
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto aC
	}
	aE = base.I32_trunc_sat_f64_s(aQ)
gG:
	if kV != 0 {
		goto gH
	}
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<1)+4)))
	aR = base.F64_convert_i32_u(qK)
gI:
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	aF = base.I32_trunc_sat_f64_s(aR)
gJ:
	e7 = 1
	k0 = base.F64_eq(sf, float64(0))
	if k0 == 0 {
		goto gK
	}
	x = aE
	bX = 1
p:
	if k0 != 0 {
		y = aF
		bY = e7
		goto q
	}
	if uint32(aF+-56320) < 4294966272 {
		y = aF
		bY = e7
		goto q
	}
	if l2 <= bb+1 {
		y = aF
		bY = e7
		goto q
	}
	k3 = 1
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<(uint(k3)%32)+6))))
	if k4&64512 != 56320 {
		y = aF
		bY = k3
		goto q
	}
	y = aF<<10 + k4 + -56613888
	bY = 2
q:
	if uint32(u) < 38 {
		lx = y
		ly = x
		goto gL
	}
	qM = m.G0
	e8 = qM - 16
	m.G0 = e8
	Fn1027(m, e8, v)
	a = m.M
	qN = base.B2i32(v == 2)
	if v == 2 {
		goto gM
	}
	k5 = 17000080
gN:
	qO = base.B2i32(v == 1)
	if v == 1 {
		goto gO
	}
	k6 = k5
gP:
	if v != 0 {
		goto gQ
	}
	k7 = 17000032
gR:
	sh = *(*float64)(unsafe.Add(a, uint32(k7)))
	k8 = base.I32_trunc_sat_f64_u(sh)
	if v == 2 {
		goto gS
	}
	k9 = 17000928
gT:
	if v == 1 {
		goto gU
	}
	la = k9
gV:
	if v != 0 {
		goto gW
	}
	lb = 17000916
gX:
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = lc + -1
	if ld < 1 {
		goto gY
	}
	qP = 0
	le = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = qP
	fa = ld
gZ:
	lf = 1
	fb = int32(uint32(fa+e9+lf) >> (uint(lf) % 32))
	fc = *(*int32)(unsafe.Add(a, uint32(le+k8+fb<<4)))
	qQ = base.B2i32(x < fc)
	if x < fc {
		goto g0
	}
	c7 = fb
g1:
	if x < fc {
		goto g2
	}
	fd = fa
g3:
	if c7 < fd {
		e9 = c7
		fa = fd
		goto gZ
	}
	lg = c7 << 4
	lh = le
g4:
	c8 = lh + k8 + lg
	li = *(*int32)(unsafe.Add(a, uint32(c8)))
	if x < li {
		bZ = x
		goto r
	}
	fe = x - li
	nf = base.F64_convert_i32_s(fe)
	qT = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ng = base.F64_convert_i32_s(ff)
	if fe < 1 {
		goto aE
	}
	if ff < 1 {
		goto aE
	}
	qU = base.I32_rem_u_s(fe, ff)
	nh = base.F64_convert_i32_u(qU)
g5:
	if base.F64_ne(nh, float64(0)) != 0 {
		bZ = x
		goto r
	}
	if base.F64_ge(base.F64_div(nf, ng), base.F64_convert_i32_s(qT)) != 0 {
		bZ = x
		goto r
	}
	qV = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bZ = qV + x
r:
	m.G0 = e8 + 16
	qW = m.G0
	fg = qW - 16
	m.G0 = fg
	Fn1027(m, fg, v)
	a = m.M
	qX = base.B2i32(v == 2)
	if v == 2 {
		goto g6
	}
	lj = 17000080
g7:
	qY = base.B2i32(v == 1)
	if v == 1 {
		goto g8
	}
	lk = lj
g9:
	if v != 0 {
		goto ha
	}
	ll = 17000032
hb:
	sj = *(*float64)(unsafe.Add(a, uint32(ll)))
	lm = base.I32_trunc_sat_f64_u(sj)
	if v == 2 {
		goto hc
	}
	ln = 17000928
hd:
	if v == 1 {
		goto he
	}
	lo = ln
hf:
	if v != 0 {
		goto hg
	}
	lp = 17000916
hh:
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = lq + -1
	if lr < 1 {
		goto hi
	}
	qZ = 0
	ls = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = qZ
	fi = lr
hj:
	lt = 1
	fj = int32(uint32(fi+fh+lt) >> (uint(lt) % 32))
	fk = *(*int32)(unsafe.Add(a, uint32(ls+lm+fj<<4)))
	q0 = base.B2i32(y < fk)
	if y < fk {
		goto hk
	}
	c9 = fj
hl:
	if y < fk {
		goto hm
	}
	fl = fi
hn:
	if c9 < fl {
		fh = c9
		fi = fl
		goto hj
	}
	lu = c9 << 4
	lv = ls
ho:
	da = lv + lm + lu
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if y < lw {
		b0 = y
		goto s
	}
	fm = y - lw
	ni = base.F64_convert_i32_s(fm)
	q3 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nj = base.F64_convert_i32_s(fn)
	if fm < 1 {
		goto aF
	}
	if fn < 1 {
		goto aF
	}
	q4 = base.I32_rem_u_s(fm, fn)
	nk = base.F64_convert_i32_u(q4)
hp:
	if base.F64_ne(nk, float64(0)) != 0 {
		b0 = y
		goto s
	}
	if base.F64_ge(base.F64_div(ni, nj), base.F64_convert_i32_s(q3)) != 0 {
		b0 = y
		goto s
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	b0 = q5 + y
s:
	m.G0 = fg + 16
	lx = b0
	ly = bZ
gL:
	if ly != lx {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	lz = bY + bb
	lA = bX + ba
	if lA < bW {
		ba = lA
		bb = lz
		goto gD
	}
	if lz != kU+a9 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto hq
	}
	c = a9 + c
	n = af
	k = 2
	f = aD
	g = 0
	goto a
au:
	switch u + -24 {
	case 0, 1, 12, 13:
		goto hr
	case 2:
		goto hs
	case 3:
		goto ht
	default:
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	case 5:
		goto hu
	case 6:
		goto hv
	case 7:
		goto hw
	}
fS:
	jZ = f + 3
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	switch eX {
	case 0, 18:
		e6 = c1
		aD = jZ
		goto aB
	default:
	}
	eZ = jZ + c1<<1
	if c1 == 0 {
		f = eZ
		goto a
	}
	j0 = c1
	e0 = j + 3
hx:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	j2 = X + j1<<3
	qj = *(*int32)(unsafe.Add(a, uint32(j2+-8)))
	if qj == -1 {
		goto aG
	}
	qk = *(*int32)(unsafe.Add(a, uint32(j2+-4)))
	if qk == -1 {
		goto aG
	}
	e6 = j1
	aD = eZ
	goto aB
fT:
	if u != 35 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r9, float64(0)) != 0 {
		goto hy
	}
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	H = base.F64_convert_i32_u(qh)
hz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = H
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	eY = base.I32_trunc_sat_f64_s(H)
hA:
	gp = 1
	switch eY + -10 {
	case 0, 3:
		dG = H
		goto o
	case 1, 2:
		h = d
		o = H
		l = gp
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if uint32(eY+-8232) < 2 {
		dG = H
		goto o
	}
	h = d
	o = H
	l = gp
	q = g
	p = e
	r = i
	goto b
hy:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	H = base.F64_convert_i32_u(qi)
	goto hz
aH:
	if base.F64_lt(H, float64(0)) != 0 {
		goto hB
	}
	jX = 2147483647
hC:
	if base.F64_ne(H, H) != 0 {
		goto hD
	}
	jY = jX
hE:
	eY = jY
	goto hA
hB:
	jX = -2147483648
	goto hC
hD:
	jY = 0
	goto hE
aG:
	j3 = j0 + -1
	if j3 == 0 {
		f = eZ
		goto a
	}
	j0 = j3
	e0 = e0 + 2
	goto hx
hw:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kN = e + 1
	qF = *(*int32)(unsafe.Add(a, _consts[39]))
	if kN*20 <= qF {
		goto hF
	}
	Fn1010(m, b+208, e)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto c
	}
hF:
	se = *(*float64)(unsafe.Add(a, _consts[40]))
	kO = e*20 + base.I32_trunc_sat_f64_u(se)
	kP = 2147483647
	if uint32(kO) < uint32(kP) {
		goto hG
	}
	kQ = kP
hH:
	bV = t + kQ
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = qE
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = c
	kR = 7
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = f + kR
	*(*int32)(unsafe.Add(a, uint32(bV))) = kR
	qH = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = qH
	e = kN
	goto a
hv:
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kM = qz << 2
	qA = *(*int32)(unsafe.Add(a, uint32(D+kM)))
	if c != qA {
		goto hI
	}
	qB = *(*int32)(unsafe.Add(a, uint32(Y+kM)))
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if qC < qB {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
hI:
	qD = *(*int32)(unsafe.Add(a, uint32(j)+5))
	f = qD
	goto a
hu:
	kG = *(*int32)(unsafe.Add(a, uint32(j)+1))
	if g != 0 {
		goto hJ
	}
	c5 = 0
	kH = c + 1
	if l2 <= kH {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	if kI&64512 != 55296 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(s+kH<<1)+4)))
	if uint32((kJ+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	if kJ+kI<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	c = c + 2
	f = f + 5
	g = 0
	goto a
ht:
	e2 = i + -1
	a8 = dP + e2*24
	kx = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if qv == 0 {
		goto hK
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if d <= e3 {
		kF = d
		goto hL
	}
	qw = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	sd = *(*float64)(unsafe.Add(a, _consts[42]))
	c3 = base.I32_trunc_sat_f64_u(sd) + d<<3 + -8
	kz = d
hM:
	kA = 2147483647
	if uint32(c3) < uint32(kA) {
		goto hN
	}
	kB = kA
hO:
	kC = c2 + kB
	e4 = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 65535 < c4 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(c2+br+c4<<2))) = e4
aI:
	kE = kz + -1
	if e3 < kE {
		c3 = c3 + -8
		kz = kE
		goto hM
	}
	kF = e3
hL:
	h = kF
	o = n
	l = k
	q = ky
	p = kx
	r = e2
	goto b
hs:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	qr = *(*int32)(unsafe.Add(a, uint32(j)+3))
	a7 = dP + i*24
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = qs
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = qr
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(a7))) = c
	kt = e + 1
	qt = *(*int32)(unsafe.Add(a, _consts[39]))
	if kt*20 <= qt {
		goto hQ
	}
	Fn1010(m, b+208, e)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto c
	}
hQ:
	sc = *(*float64)(unsafe.Add(a, _consts[40]))
	ku = e*20 + base.I32_trunc_sat_f64_u(sc)
	kv = 2147483647
	if uint32(ku) < uint32(kv) {
		goto hR
	}
	kw = kv
hS:
	e1 = t + kw
	*(*int32)(unsafe.Add(a, uint32(e1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e1))) = 3
	gq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gq
	if qq&255 != 0 {
		goto hT
	}
	dF = float64(0)
hU:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dF
	n = dF
	k = gq
	f = f + 7
	g = base.I32_trunc_sat_f64_s(dF)
	e = kt
	i = i + 1
	goto a
hr:
	na = float64(0)
	if c < 1 {
		cj = na
		goto t
	}
	sa = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(sa, float64(0)) != 0 {
		goto hV
	}
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	aK = base.F64_convert_i32_u(ql)
hW:
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto aJ
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto aJ
	}
	Q = base.I32_trunc_sat_f64_s(aK)
hX:
	if Q < 97 {
		goto hY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(Q) < 123 {
		goto hZ
	}
	fY = float64(0)
h0:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fY
	j7 = 0
	nb = fY
h1:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(Q) < 58 {
		goto h2
	}
	f1 = float64(0)
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f1
	aL = f1
	j8 = j7
	aM = nb
h4:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	kb = base.I32_trunc_sat_f64_s(aM)
h5:
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto aL
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto aL
	}
	ke = base.I32_trunc_sat_f64_s(aL)
h6:
	kf = kb | (j8 | base.B2i32(Q == 95)) | ke
	f2 = base.F64_convert_i32_s(kf)
	if dM == 0 {
		cj = f2
		goto t
	}
	if kf != 0 {
		cj = f2
		goto t
	}
	if uint32(u) < 36 {
		cj = f2
		goto t
	}
	cj = base.F64_convert_i32_u(base.B2i32(Q == 383) | base.B2i32(Q == 8490))
t:
	if l2 <= c {
		ck = na
		goto u
	}
	sb = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(sb, float64(0)) != 0 {
		goto h7
	}
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	aN = base.F64_convert_i32_u(qn)
h8:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	R = base.I32_trunc_sat_f64_s(aN)
h9:
	if R < 97 {
		goto ia
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(R) < 123 {
		goto ib
	}
	f3 = float64(0)
ic:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f3
	kj = 0
	nc = f3
id:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(R) < 58 {
		goto ie
	}
	f6 = float64(0)
ig:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f6
	kk = kj
	aO = f6
	aP = nc
ih:
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto aN
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto aN
	}
	kn = base.I32_trunc_sat_f64_s(aP)
ii:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	kq = base.I32_trunc_sat_f64_s(aO)
ij:
	kr = kn | (kk | base.B2i32(R == 95)) | kq
	f7 = base.F64_convert_i32_s(kr)
	if dM == 0 {
		ck = f7
		goto u
	}
	if kr != 0 {
		ck = f7
		goto u
	}
	if uint32(u) < 36 {
		ck = f7
		goto u
	}
	ck = base.F64_convert_i32_u(base.B2i32(R == 383) | base.B2i32(R == 8490))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ck
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	nw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	qp = Fn2607(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	if qp&-3 != 0 {
		goto ik
	}
	cl = float64(1)
il:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.B2i32(u == 24) | base.B2i32(u == 36))
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dK
	ny = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nz
	ks = Fn2607(m, b+112, b+96)
	a = m.M
	if ks != 2 {
		goto im
	}
	h = d
	o = cl
	l = 2
	q = g
	p = e
	r = i
	goto b
hV:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	aK = base.F64_convert_i32_u(qm)
	goto hW
aJ:
	if base.F64_lt(aK, float64(0)) != 0 {
		goto in
	}
	j4 = 2147483647
io:
	if base.F64_ne(aK, aK) != 0 {
		goto ip
	}
	j5 = j4
iq:
	Q = j5
	goto hX
in:
	j4 = -2147483648
	goto io
ip:
	j5 = 0
	goto iq
hY:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	fZ = float64(0)
	if 47 < Q {
		goto ir
	}
	f0 = fZ
is:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f0
	j6 = base.B2i32(uint32(Q+-65) < 26)
	if Q < 48 {
		aL = f0
		j8 = j6
		aM = fZ
		goto h4
	}
	j7 = j6
	nb = fZ
	goto h1
hZ:
	fY = float64(1)
	goto h0
ir:
	f0 = float64(1)
	goto is
h2:
	f1 = float64(1)
	goto h3
aK:
	if base.F64_lt(aM, float64(0)) != 0 {
		goto it
	}
	j9 = 2147483647
iu:
	if base.F64_ne(aM, aM) != 0 {
		goto iv
	}
	ka = j9
iw:
	kb = ka
	goto h5
it:
	j9 = -2147483648
	goto iu
iv:
	ka = 0
	goto iw
aL:
	if base.F64_lt(aL, float64(0)) != 0 {
		goto ix
	}
	kc = 2147483647
iy:
	if base.F64_ne(aL, aL) != 0 {
		goto iz
	}
	kd = kc
iA:
	ke = kd
	goto h6
ix:
	kc = -2147483648
	goto iy
iz:
	kd = 0
	goto iA
h7:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	aN = base.F64_convert_i32_u(qo)
	goto h8
aM:
	if base.F64_lt(aN, float64(0)) != 0 {
		goto iB
	}
	kg = 2147483647
iC:
	if base.F64_ne(aN, aN) != 0 {
		goto iD
	}
	kh = kg
iE:
	R = kh
	goto h9
iB:
	kg = -2147483648
	goto iC
iD:
	kh = 0
	goto iE
ia:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	f4 = float64(0)
	if 47 < R {
		goto iF
	}
	f5 = f4
iG:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f5
	ki = base.B2i32(uint32(R+-65) < 26)
	if R < 48 {
		kk = ki
		aO = f5
		aP = f4
		goto ih
	}
	kj = ki
	nc = f4
	goto id
ib:
	f3 = float64(1)
	goto ic
iF:
	f5 = float64(1)
	goto iG
ie:
	f6 = float64(1)
	goto ig
aN:
	if base.F64_lt(aP, float64(0)) != 0 {
		goto iH
	}
	kl = 2147483647
iI:
	if base.F64_ne(aP, aP) != 0 {
		goto iJ
	}
	km = kl
iK:
	kn = km
	goto ii
iH:
	kl = -2147483648
	goto iI
iJ:
	km = 0
	goto iK
aO:
	if base.F64_lt(aO, float64(0)) != 0 {
		goto iL
	}
	ko = 2147483647
iM:
	if base.F64_ne(aO, aO) != 0 {
		goto iN
	}
	kp = ko
iO:
	kq = kp
	goto ij
iL:
	ko = -2147483648
	goto iM
iN:
	kp = 0
	goto iO
ik:
	cl = float64(0)
	goto il
im:
	if ks == 0 {
		h = d
		o = cl
		l = 2
		q = g
		p = e
		r = i
		goto b
	}
	n = cl
	k = 2
	f = f + 1
	goto a
hR:
	kw = ku
	goto hS
hT:
	dF = float64(1)
	goto hU
hK:
	qx = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qy = *(*int32)(unsafe.Add(a, uint32(a8)))
	c = qy
	f = qx
	g = ky
	e = kx
	i = e2
	goto a
hN:
	kB = c3
	goto hO
hP:
	kD = c4 << 2
	if !(131071 < uint32(c4)) {
		*(*int32)(unsafe.Add(a, uint32(c2+dO+kD)+uint32(_consts[45]))) = e4
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c2+gy+kD)+uint32(_consts[46]))) = e4
	goto aI
hJ:
	e5 = c + -2
	if e5 < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(s+e5<<1)+4)))
	if kK&64512 != 55296 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	if uint32((kL+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if kL+kK<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	c = e5
	f = f + 5
	goto a
hG:
	kQ = kO
	goto hH
gx:
	af = base.F64_convert_i32_u(int32(uint32(c-a9) >> 31))
	goto gA
gy:
	nd = float64(1)
	goto gz
gB:
	kT = a9
	goto gC
gE:
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+ba)+4)))
	aQ = base.F64_convert_i32_u(qJ)
	goto gF
aC:
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto iP
	}
	kW = 2147483647
iQ:
	if base.F64_ne(aQ, aQ) != 0 {
		goto iR
	}
	kX = kW
iS:
	aE = kX
	goto gG
iP:
	kW = -2147483648
	goto iQ
iR:
	kX = 0
	goto iS
gH:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(s+bb)+4)))
	aR = base.F64_convert_i32_u(qL)
	goto gI
aD:
	if base.F64_lt(aR, float64(0)) != 0 {
		goto iT
	}
	kY = 2147483647
iU:
	if base.F64_ne(aR, aR) != 0 {
		goto iV
	}
	kZ = kY
iW:
	aF = kZ
	goto gJ
iT:
	kY = -2147483648
	goto iU
iV:
	kZ = 0
	goto iW
gK:
	if !(4294966272 <= uint32(aE+-56320)) {
		x = aE
		bX = 1
		goto p
	}
	if !(ba+1 < bW) {
		x = aE
		bX = 1
		goto p
	}
	k1 = 1
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<(uint(k1)%32)+6))))
	if k2&64512 != 56320 {
		x = aE
		bX = k1
		goto p
	}
	x = aE<<10 + k2 + -56613888
	bX = 2
	goto p
gM:
	k5 = 17000064
	goto gN
gO:
	k6 = 17000048
	goto gP
gQ:
	k7 = k6
	goto gR
gY:
	if lc == 0 {
		bZ = x
		goto r
	}
	qR = 0
	qS = *(*int32)(unsafe.Add(a, _consts[0]))
	lg = qR
	lh = qS
	goto g4
gS:
	k9 = 17000924
	goto gT
gU:
	la = 17000920
	goto gV
gW:
	lb = la
	goto gX
g0:
	c7 = e9
	goto g1
g2:
	fd = fb + -1
	goto g3
aE:
	si = Fn2648(m, nf, ng)
	a = m.M
	nh = si
	goto g5
g6:
	lj = 17000064
	goto g7
g8:
	lk = 17000048
	goto g9
ha:
	ll = lk
	goto hb
hi:
	if lq == 0 {
		b0 = y
		goto s
	}
	q1 = 0
	q2 = *(*int32)(unsafe.Add(a, _consts[0]))
	lu = q1
	lv = q2
	goto ho
hc:
	ln = 17000924
	goto hd
he:
	lo = 17000920
	goto hf
hg:
	lp = lo
	goto hh
hk:
	c9 = fh
	goto hl
hm:
	fl = fj + -1
	goto hn
aF:
	sk = Fn2648(m, ni, nj)
	a = m.M
	nk = sk
	goto hp
hq:
	c = c - a9
	n = af
	k = 2
	f = aD
	goto a
dm:
	lF = lD
	goto dn
do:
	dH = float64(4)
	goto dp
bR:
	if fq <= bH {
		c = df
		n = f9
		k = 1
		f = cR
		goto a
	}
	lH = e + 1
	q8 = *(*int32)(unsafe.Add(a, _consts[39]))
	if lH*20 <= q8 {
		goto iX
	}
	Fn1010(m, b+208, e)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto c
	}
iX:
	sm = *(*float64)(unsafe.Add(a, _consts[40]))
	lI = e*20 + base.I32_trunc_sat_f64_u(sm)
	lJ = 2147483647
	if uint32(lI) < uint32(lJ) {
		goto iY
	}
	lK = lJ
iZ:
	b2 = t + lK
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = lG
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cR
	nm = float64(0)
	if base.F64_ne(fW, nm) != 0 {
		goto i0
	}
	dI = nm
i1:
	*(*int32)(unsafe.Add(a, uint32(b2))) = ai + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
	gs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dI
	c = df
	n = dI
	k = gs
	f = cR
	e = lH
	goto a
iY:
	lK = lI
	goto iZ
i0:
	dI = float64(4)
	goto i1
bw:
	lL = 0
	lM = c - ah
	if lM < lL {
		goto aP
	}
	if l2 <= lM {
		goto aP
	}
	sn = *(*float64)(unsafe.Add(a, uint32(l4)))
	so = *(*float64)(unsafe.Add(a, uint32(l3)))
	fr = 1
	fs = -1
	if ah != 0 {
		goto i2
	}
	dh = fr
i3:
	lN = 0
	di = s + gA + (c<<(uint(fr)%32) - ah<<(uint(fr)%32))
	ap = lN
	aa = c
	bc = c
i4:
	if base.F64_eq(so, float64(0)) != 0 {
		goto i5
	}
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(di+-2))))
	z = base.F64_convert_i32_u(ra)
i6:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	b3 = base.I32_trunc_sat_f64_s(z)
i7:
	if u != 7 {
		goto i8
	}
	if b3 == ar {
		goto i9
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
bu:
	dg = 2147483647
	goto bv
aP:
	ab = lL
	ac = c
	W = dB
	ad = c
	goto e
i2:
	dh = fs
	goto i3
ja:
	ab = dg
	ac = b4
	W = z
	ad = b5
	goto e
i5:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(s-ah+aa+4))))
	z = base.F64_convert_i32_u(rb)
	goto i6
aQ:
	if base.F64_lt(z, float64(0)) != 0 {
		goto jb
	}
	lO = 2147483647
jc:
	if base.F64_ne(z, z) != 0 {
		goto jd
	}
	lP = lO
je:
	b3 = lP
	goto i7
jb:
	lO = -2147483648
	goto jc
jd:
	lP = 0
	goto je
I:
	b4 = aa + dh
	if bu+fs == ap {
		goto jf
	}
	b5 = bc
jg:
	if dg+fs == ap {
		goto ja
	}
	ft = ap + 1
	lQ = dh - ah + aa
	if lQ < 0 {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	if l2 <= lQ {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	di = di + dh<<1
	ap = ft
	aa = b4
	bc = b5
	goto i4
i8:
	if b3 <= 255 {
		goto jh
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
i9:
	if base.F64_eq(sn, float64(0))|base.B2i32(uint32(ar+-56320) < 4294966272)|base.B2i32(l2 <= lN-ah+aa+1) != 0 {
		goto I
	}
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if rc&64512 != 56320 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jh:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+b3>>3))))
	if int32(uint32(rd)>>(uint(b3&7)%32))&1 != 0 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jf:
	b5 = b4
	goto jg
br:
	gt = 1
	if fu <= bu {
		c = dj
		n = dJ
		k = gt
		f = cw
		goto a
	}
	lS = e + 1
	re = *(*int32)(unsafe.Add(a, _consts[39]))
	if lS*20 <= re {
		goto ji
	}
	Fn1010(m, b+208, e)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto c
	}
ji:
	sp = *(*float64)(unsafe.Add(a, _consts[40]))
	lT = e*20 + base.I32_trunc_sat_f64_u(sp)
	lU = 2147483647
	if uint32(lT) < uint32(lU) {
		goto jj
	}
	lV = lU
jk:
	b6 = t + lV
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = lR
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(b6))) = ah + 1
	c = dj
	n = dJ
	k = gt
	f = cw
	e = lS
	goto a
jj:
	lV = lT
	goto jk
bs:
	nn = *(*float64)(unsafe.Add(a, uint32(l3)))
	sq = *(*float64)(unsafe.Add(a, uint32(l4)))
	sr = *(*float64)(unsafe.Add(a, _consts[40]))
	bd = q
	be = r
	bf = p
aR:
	aq = bf + -1
	lW = aq*20 + base.I32_trunc_sat_f64_u(sr)
	lX = 2147483647
	if uint32(lW) < uint32(lX) {
		goto jl
	}
	lY = lX
jm:
	w = t + lY
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if dk != 0 {
		goto jn
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fv {
		me = h
		goto jo
	}
	ss = *(*float64)(unsafe.Add(a, _consts[42]))
	lZ = h
	dl = base.I32_trunc_sat_f64_u(ss) + h<<3 + -8
jp:
	l9 = 2147483647
	if uint32(dl) < uint32(l9) {
		goto jq
	}
	ma = l9
jr:
	mb = t + ma
	fw = *(*int32)(unsafe.Add(a, uint32(mb)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 65535 < dm {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(X+dm<<2))) = fw
aS:
	md = lZ + -1
	if fv < md {
		lZ = md
		dl = dl + -8
		goto jp
	}
	me = fv
jo:
	rg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = me
	c = rh
	n = o
	k = l
	f = rg
	g = bd
	e = aq
	i = be
	goto a
jn:
	fx = dk & 3
	if 1 < uint32(fx+-1) {
		goto jt
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bg == ae {
		goto aT
	}
	fy = 1
	mf = base.B2i32(fx == fy)
	if fx != fy {
		fG = fy
		fH = mf
		goto aU
	}
	fz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = gz + fz
ju:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if mg == 18 {
		goto jv
	}
	switch mg + -1 {
	case 0:
		goto jw
	case 1:
		goto jx
	default:
	}
	fG = -1
	fH = 1
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	F = bg + fG
	no = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = no
	if dk&4 == 0 {
		aG = F
		goto j
	}
	if base.F64_eq(nn, float64(0)) != 0 {
		aG = F
		goto j
	}
	if fH == 0 {
		goto jy
	}
	fI = F + -1
	if fI < 0 {
		aG = F
		goto j
	}
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(s+F<<1)+4)))
	if uint32((rn+8192)&65535) < 64512 {
		goto jz
	}
	mo = fI
jA:
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(s+fI<<1)+4)))
	if ro&64512 != 55296 {
		goto jB
	}
	mp = mo
jC:
	aG = mp
j:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aG
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fJ {
		my = h
		goto jD
	}
	su = *(*float64)(unsafe.Add(a, _consts[42]))
	ms = h
	dr = base.I32_trunc_sat_f64_u(su) + h<<3 + -8
jE:
	mt = 2147483647
	if uint32(dr) < uint32(mt) {
		goto jF
	}
	mu = mt
jG:
	mv = t + mu
	fK = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 65535 < ds {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(X+ds<<2))) = fK
aV:
	mx = ms + -1
	if fJ < mx {
		ms = mx
		dr = dr + -8
		goto jE
	}
	my = fJ
jD:
	rr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = my
	c = aG
	n = no
	k = 1
	f = rr
	g = bd
	e = bf
	i = be
	goto a
jl:
	lY = lW
	goto jm
jq:
	ma = dl
	goto jr
js:
	mc = dm << 2
	if !(131071 < uint32(dm)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mc)+uint32(_consts[45]))) = fw
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(D+mc)+uint32(_consts[46]))) = fw
	goto aS
aT:
	if aq != 0 {
		bf = aq
		goto aR
	}
	goto bt
jt:
	if dk != 3 {
		goto jI
	}
	fL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bj = dP + fL*24
	rs = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if rs == 0 {
		goto jJ
	}
	rt = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ru = *(*int32)(unsafe.Add(a, uint32(bj)))
	fM = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if h <= fM {
		mF = h
		goto jK
	}
	sv = *(*float64)(unsafe.Add(a, _consts[42]))
	mz = h
	dt = base.I32_trunc_sat_f64_u(sv) + h<<3 + -8
jL:
	mA = 2147483647
	if uint32(dt) < uint32(mA) {
		goto jM
	}
	mB = mA
jN:
	mC = t + mB
	fN = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	du = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 65535 < du {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(X+du<<2))) = fN
aW:
	mE = mz + -1
	if fM < mE {
		mz = mE
		dt = dt + -8
		goto jL
	}
	mF = fM
jK:
	rv = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	d = mF
	c = ru
	n = o
	k = l
	f = rv
	g = rt
	e = aq
	i = fL
	goto a
aX:
	if base.F64_eq(sq, float64(0)) != 0 {
		goto aY
	}
	if bh&64512 != 56320 {
		goto aY
	}
	fG = -1
	fH = mf
	goto aU
jx:
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(b7+1))))
	bh = rj
	goto aX
jw:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(b7+1))))
	bh = ri
	goto aX
jv:
	b7 = b7 + 4
	goto ju
aY:
	dn = bg + -1
	if base.F64_eq(nn, float64(0)) != 0 {
		goto jP
	}
	if dn < ae {
		S = dn
		goto i
	}
	fA = s + 2 + bg<<1
	fB = dn
jQ:
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	if bh == rk {
		S = fB
		goto i
	}
	fC = fB + -1
	if ae <= fC {
		fA = fA + -2
		fB = fC
		goto jQ
	}
	S = fC
i:
	if S < ae {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	fE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fE {
		d = h
		c = S
		n = o
		k = l
		f = fz
		g = bd
		e = bf
		i = be
		goto a
	}
	st = *(*float64)(unsafe.Add(a, _consts[42]))
	mi = h
	dp = base.I32_trunc_sat_f64_u(st) + h<<3 + -8
jR:
	mj = 2147483647
	if uint32(dp) < uint32(mj) {
		goto jS
	}
	mk = mj
jT:
	ml = t + mk
	fF = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 65535 < dq {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(X+dq<<2))) = fF
aZ:
	mn = mi + -1
	if fE < mn {
		mi = mn
		dp = dp + -8
		goto jR
	}
	d = fE
	c = S
	n = o
	k = l
	f = fz
	g = bd
	e = bf
	i = be
	goto a
jP:
	if !(uint32(bh) < 256) {
		S = ae + -1
		goto i
	}
	if bg+-4 < ae {
		b8 = dn
		goto a0
	}
	bi = bg
jV:
	rl = *(*int32)(unsafe.Add(a, uint32(s+bi)))
	mh = rl ^ bh*16843009
	if (mh^-1)&(mh+-16843009)&-2139062144 != 0 {
		goto jW
	}
	if ae <= bi+-8 {
		bi = bi + -4
		goto jV
	}
	b8 = bi + -5
a0:
	if b8 < ae {
		S = b8
		goto i
	}
	do = b8
jX:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(Z+do))))
	if bh == rm {
		S = do
		goto i
	}
	fD = do + -1
	if ae <= fD {
		do = fD
		goto jX
	}
	S = fD
	goto i
jW:
	b8 = bi + -1
	goto a0
jS:
	mk = dp
	goto jT
jU:
	mm = dq << 2
	if !(131071 < uint32(dq)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mm)+uint32(_consts[45]))) = fF
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(D+mm)+uint32(_consts[46]))) = fF
	goto aZ
jy:
	if l2 <= F {
		aG = F
		goto j
	}
	mq = s + F<<1
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(mq+2))))
	mr = 64512
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(mq)+4)))
	aG = F + base.B2i32(rp&mr == 55296)&base.B2i32(rq&mr == 56320)
	goto j
jz:
	mo = F
	goto jA
jB:
	mp = F
	goto jC
jF:
	mu = dr
	goto jG
jH:
	mw = ds << 2
	if !(131071 < uint32(ds)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mw)+uint32(_consts[45]))) = fK
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(D+mw)+uint32(_consts[46]))) = fK
	goto aV
jI:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if fO < h {
		goto jY
	}
	dx = h
jZ:
	mM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mO = dx + 1
	rx = *(*int32)(unsafe.Add(a, _consts[41]))
	if mO<<3 <= rx {
		goto j0
	}
	mP = b + 208
	fQ = dx << 3
	mQ = fQ + 8
	fR = *(*int32)(unsafe.Add(a, _consts[41]))
	if mQ <= fR {
		goto j1
	}
	if fR != 0 {
		goto j2
	}
	cn = float64(4096)
j3:
	if base.F64_gt(cn, float64(-2.147483649e+09)) == 0 {
		goto a1
	}
	if base.F64_lt(cn, float64(2.147483648e+09)) == 0 {
		goto a1
	}
	mR = base.I32_trunc_sat_f64_s(cn)
j4:
	aH = mR
j5:
	if aH < mQ {
		aH = aH << 1
		goto j5
	}
	if uint32(aH) < 8193 {
		goto j6
	}
	rz = Fn2503(m, aH, 0)
	a = m.M
	b9 = rz
J:
	mT = 2147483647
	if uint32(b9) < uint32(mT) {
		goto j7
	}
	fT = mT
j8:
	np = *(*float64)(unsafe.Add(a, _consts[42]))
	if base.F64_eq(np, float64(0)) != 0 {
		goto a2
	}
	if fQ == 0 {
		goto a2
	}
	mU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mU+fT, mU+base.I32_trunc_sat_f64_u(np), fQ)
a2:
	*(*int64)(unsafe.Add(a, _consts[43])) = 195
	rH = 0
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(fT)
	*(*int32)(unsafe.Add(a, _consts[41])) = aH
j1:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(mP)+8)) = gu
	*(*int64)(unsafe.Add(a, uint32(mP))) = gu
j0:
	sx = *(*float64)(unsafe.Add(a, _consts[42]))
	mV = dx<<3 + base.I32_trunc_sat_f64_u(sx)
	mW = 2147483647
	if uint32(mV) < uint32(mW) {
		goto j9
	}
	mX = mW
ka:
	mY = t + mX
	*(*int32)(unsafe.Add(a, uint32(mY))) = mM + 131072
	mZ = D + mM<<2
	rI = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY)+4)) = rI
	*(*int32)(unsafe.Add(a, uint32(mZ))) = mN
	rJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = mO
	c = mN
	n = o
	k = l
	f = rJ
	g = bd
	e = aq
	i = be
	goto a
jJ:
	rw = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if aq != 0 {
		bd = rw
		be = fL
		bf = aq
		goto aR
	}
	dz = -1
	goto w
jM:
	mB = dt
	goto jN
jO:
	mD = du << 2
	if !(131071 < uint32(du)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mD)+uint32(_consts[45]))) = fN
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(D+mD)+uint32(_consts[46]))) = fN
	goto aW
jY:
	sw = *(*float64)(unsafe.Add(a, _consts[42]))
	mG = h
	dv = base.I32_trunc_sat_f64_u(sw) + h<<3 + -8
kb:
	mH = 2147483647
	if uint32(dv) < uint32(mH) {
		goto kc
	}
	mI = mH
kd:
	mJ = t + mI
	fP = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 65535 < dw {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(X+dw<<2))) = fP
a3:
	mL = mG + -1
	if fO < mL {
		mG = mL
		dv = dv + -8
		goto kb
	}
	dx = fO
	goto jZ
kc:
	mI = dv
	goto kd
ke:
	mK = dw << 2
	if !(131071 < uint32(dw)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mK)+uint32(_consts[45]))) = fP
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D+mK)+uint32(_consts[46]))) = fP
	goto a3
a1:
	ry = Fn2490(m, cn)
	a = m.M
	mR = ry
	goto j4
j2:
	cn = base.F64_convert_i32_s(fR)
	goto j3
j6:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH+7)>>3))+uint32(_consts[44]))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(mS<<1)+uint32(_consts[13]))))
	fS = mS * 12
	bk = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[14])))
	rA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[15])))
	if uint32(rA) <= uint32(bk) {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[14]))) = bk + dy
	rB = 0
	rC = *(*int32)(unsafe.Add(a, _consts[16]))
	rD = 254
	*(*uint8)(unsafe.Add(a, uint32(rC+int32(uint32(bk)>>4)))) = uint8(rD)
	if dy == rB {
		b9 = bk
		goto J
	}
	rE = 0
	rF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, rF+bk, rE, dy)
	b9 = bk
	goto J
kf:
	rG = Fn2503(m, dy, 0)
	a = m.M
	b9 = rG
	goto J
j7:
	fT = b9
	goto j8
j9:
	mX = mV
	goto ka
}
func Fn2606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d int32
	var h, i, j, k, l, n, o, p int64
	e = m.G0
	b = e - 64
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	c = Fn2605(m, b+48, b+32)
	a = m.M
	if c != 3 {
		d = c
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	f = Fn999(m, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = f
a:
	m.G0 = b + 64
	return d
b:
	return 0
}
