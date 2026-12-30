package p7

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p6"
	"unsafe"
)

func Fn97(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, hf, b, A, d7, d, c, e, f, i, n, o, r, s, k, T int32
	var ap, aq, a1, a2, bb, bB, by, b5, cp, cq, cr, cs, ct, cu, cv, cK int32
	var cS, cT, cU, cV, dk, hg, hh, l, g, hi, hj, hk, w, hl, cW, hm int32
	var d8, hn, d9, ea, ho, hp, D, hq, E, eb, x, F, U, V, W, X int32
	var hr, dl, ec, ao, hs, ht, ed, dm, ee, ar, as, ef, hu, eg, dn, av int32
	var eh, hv, hw, hx, ei, do, b6, ej, hy, ek, dp, el, cf, em, en, hz int32
	var hA, hB, hC, eo, hD, ep, eq, hE, hF, hG, cX, hH, er, hI, es, et int32
	var hJ, hK, hL, hM, a7, a8, hN, eu, hO, cY, hP, ev, hQ, ew, ex, hR int32
	var hS, hT, hU, dq, bC, bD, hV, cw, hW, ey, cx, hX, hY, aE, ez, dr int32
	var hZ, h0, h1, eA, h2, h3, eB, eC, h4, h5, eD, ds, dt, cL, eE, h6 int32
	var h7, eF, h8, eG, h9, eH, eI, bE, bF, bG, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bH, bW, bX, bz, bY, eJ, ia, ib, ic int32
	var id, ie, ig, eK, du, eL, dv, ih, ii, ij, ik, il, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, a9, bm, bn, bo, bp, bq, br, a3, bs, a4 int32
	var aF, bt, b7, b8, im, cb, cc, in, io, ip, iq, ir, is, eM, eN, it int32
	var iu, eO, dw, dx, cM, eP, iv, iw, eQ, ix, eR, iy, eS, eT, az, aA int32
	var aB, aC, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, at, aQ, aR, aS int32
	var aT, aU, aV, aw, aW, ax, aX, au, dy, iz, eU, cZ, bZ, iA, iB, iC int32
	var iD, iE, dz, cg, cy, iF, iG, iH, eV, iI, iJ, iK, iL, b0, iM, iN int32
	var eW, iO, eX, eY, dA, c0, iP, iQ, iR, iS, c1, iT, iU, c2, eZ, e0 int32
	var e1, c3, iV, e2, iW, iX, cd, iY, cN, dB, e3, dC, iZ, i0, i1, dD int32
	var dE, dF, i2, i3, e4, e5, i4, i5, i6, i7, i8, i9, ch, ja, jb, jc int32
	var jd, je, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, G, ak int32
	var al, am, H, I, J, K, L, B, t, N, u, j, v, dG, cO, jf int32
	var c4, jg, e6, jh, e7, e8, ji, jj, dH, c5, jk, c6, jl, e9, jm, fa int32
	var fb, jn, jo, jp, fc, fd, fe, dI, c7, jq, jr, js, jt, cP, ju, ff int32
	var c8, fg, c9, bI, jv, jw, jx, jy, jz, dJ, ci, cz, jA, jB, jC, fh int32
	var jD, jE, jF, jG, b9, jH, jI, fi, jJ, jK, jL, jM, a6, jN, dK, fj int32
	var bx, fk, jO, jP, jQ, jR, dL, fl, ce, jS, fm, dM, fn, cA, da, fo int32
	var jT, jU, jV, dN, jW, jX, db, jY, fp, jZ, fq, fr, j0, j1, j2, j3 int32
	var fs, j4, ft, fu, j5, j6, fv, j7, j8, fw, fx, dO, fy, fz, j9, dP int32
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var kG int32
	var cQ, cB, cC, cD, dc, dd, h, kH, kI, kJ, y, kK, kL, kM, O, kN float64
	var z, P, kO, cj, fA, dQ, fB, fC, fD, fE, cE, fF, dR, fG, cF, fH float64
	var dS, fI, cG, fJ, dT, fK, cH, fL, dU, fM, kP, kQ, kR, kS, kT, kU float64
	var kV, kW, dV, fN, kX, kY, kZ, fO, dW, b1, b2, b3, b4, bA, k0, k1 float64
	var cI, fP, dX, fQ, ba, bu, bv, bw, a5, k2, k3, k4, k5, aD, aY, aZ float64
	var a0, ay, ca, k6, k7, k8, k9, la, lb, an, Q, R, S, p, fR, fS float64
	var lc, ld, le, fT, fU, lf, lg, lh, cR, li, fV, lj, fW, fX, lk, ck float64
	var fY, dY, fZ, f0, ll, cl, f1, dZ, f2, cJ, f3, d0, f4, d1, f5, lm float64
	var f6, f7, ln, lo, lp, lq, lr, ls float64
	var q, f8, f9, lt, lu, de, ga, lv, df, d2, lw, lx, gb, ly, lz, lA int64
	var gc, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, gd, ge, d3, lU, lV, lW, lX, lY, lZ, l4, l5, l6 int64
	var l7, l8, l9, ma, mb, d4, gf, mc, md, me, mf, mg, mh, gg, gh, mi int64
	var mj, gi, mk, gj, ml, mm, mn, gk, cm, gl, gm, mo, mp, mq, mr, ms int64
	var mt, mu, mv, gn, gp, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG int64
	var mH, gq, dg, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, gr int64
	var gs, mU, mV, mW, gt, gu, gv, gw, gx, mX, mY, mZ, m0, gy, gz, gA int64
	var m1, m2, m3, m4, m5, m6, gB, gC, m7, m8, m9, na, nb, nc, nd, ne int64
	var nf, ng, cn, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt int64
	var nu, nv, nw, nx, ny, gD, gE, nz, gF, nA, nB, nC, gG, gH, nD, nE int64
	var gI, gJ, nF, nG, gK, gL, nH, nI, nJ, gM, gN, nK, gO, nL, nM, nN int64
	var dh, nO, nP, nQ, nR, nS, nT, nU, nV, gP, nW, nX, nY, nZ, n0, n1 int64
	var gQ, n2, n3, n4, n5, n6, n7, n8, n9, d5, gR, oa, ob, oc, od, d6 int64
	var oe, gS, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, gT, co int64
	var or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG int64
	var oH, oI, gU, gV, oJ, gW, oK, oL, oM, oN, oO, gX, gY, di, oP, oQ int64
	var oR, oS, gZ, oT, oU, oV, oW, oX, g0, g1, oY, oZ, o0, o1, o2, o3 int64
	var o4, o5, o6, o7, o8, o9, g2, g3, pa, pb, pc, pd, pe, pf, g4, g5 int64
	var pg, ph, pi, pj, pk, g6, pl, pm, pn, po, g7, pp, pq, pr, ps, g8 int64
	var g9, ha, pt, pu, hb, pv, pw, px, py, pz, pA, hc, dj, hd, pB, pC int64
	var pD, he int64
	_, _, _, _, _, _, _, _, _, _, _, _ = h3, h5, h6, ii, ik, is, iu, iv, iA, i6, i8, jv
	C = 0
	cQ = float64(0)
	hf = m.G0
	b = hf - 5072
	m.G0 = b
	A = b + 2808
	d7 = -1
	d = C
	c = C
	e = C
	f = C
	i = C
	n = C
	o = C
	r = C
	s = C
	k = C
	T = C
	ap = C
	aq = C
	a1 = C
	a2 = C
	bb = C
	bB = C
	by = C
	b5 = C
	cp = C
	cq = C
	cB = cQ
	cr = C
	cs = C
	cC = cQ
	ct = C
	cu = C
	cv = C
	cD = cQ
	cK = C
	cS = C
	dc = cQ
	cT = C
	cU = C
	cV = C
	dd = cQ
	dk = C
Q:
	switch d7 + -1 {
	case 0:
		bE = T
		bF = ap
		bG = aq
		bJ = a1
		bK = a2
		bL = bb
		bM = bB
		bN = by
		bO = b5
		bP = cp
		bQ = cq
		b1 = cB
		bR = cr
		bS = cs
		b2 = cC
		bT = ct
		bU = cu
		bV = cv
		b3 = cD
		bH = cK
		bW = cS
		b4 = dc
		bX = cT
		bz = cU
		bY = cV
		bA = dd
		eJ = dk
		goto q
	case 1:
		az = n
		aA = o
		aB = r
		aC = s
		aG = k
		aH = T
		aI = ap
		aJ = aq
		aK = a1
		aL = a2
		aM = bb
		aN = bB
		aO = by
		aP = b5
		at = cp
		aQ = cq
		aD = cB
		aR = cr
		aS = cs
		aY = cC
		aT = ct
		aU = cu
		aV = cv
		aZ = cD
		aw = cK
		aW = cS
		a0 = dc
		ax = cT
		aX = cU
		au = cV
		ay = dd
		dy = dk
		goto r
	default:
	}
	if 33030144 <= uint32(b+2816) {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hg-(b+2816)) < 131073 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cB
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cu
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(cv)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(cS)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = dd
	Fn935(m, b+2816)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
s:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = q
	h = base.F64_convert_i32_u(l1)
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	g = l + l1
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	if hi != 1 {
		goto R
	}
	kH = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	if base.F64_eq(kH, float64(4)) != 0 {
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	if hj != 1 {
		goto f
	}
	kI = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	if base.F64_ne(kI, float64(3)) != 0 {
		goto f
	}
S:
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	f8 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = f8
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(kJ))+uint32(_consts[38]))) = uint8(hk)
	f9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = f9
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	y = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = f9
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	hl = 7
	*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(kK))+uint32(_consts[40]))) = uint8(hl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = base.I64_extend_i32_u(w) & 255
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(cp)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cB
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cu
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(cv)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	cW = base.I32_trunc_sat_f64_u(kL)
	hm = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[42]))
	if d8 == hm {
		goto t
	}
	if uint32(cW) < uint32(d8) {
		goto T
	}
	hn = *(*int32)(unsafe.Add(a, _consts[43]))
	d9 = int32(uint32(cW) >> 5)
	ea = hn + d9&134217472 + d9&224
	lt = *(*int64)(unsafe.Add(a, uint32(ea)))
	lu = *(*int64)(unsafe.Add(a, uint32(ea)+16))
	if lt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(cW)>>4)))%64))&(lu^-1) == 0 {
		goto t
	}
T:
	ho = *(*int32)(unsafe.Add(a, _consts[44]))
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(ho+int32(uint32(cW)>>9)))) = uint8(hp)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = de
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ga
	kM = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(cp)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cB
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cu
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(cv)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cD
	D = b + 2776
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ga
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = de
	Fn1724(m, b+2464, b+1448, b+1432)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	df = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = df
	O = *(*float64)(unsafe.Add(a, uint32(g)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = df
	kN = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = kN
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	d2 = 255
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = base.I64_extend_i32_u(eb) & d2
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = base.I64_extend_i32_u(E) & d2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = df
	z = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = base.I64_extend_i32_u(x)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))))
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = base.I64_extend_i32_u(F) & d2
	U = g + 4496
	V = g + 4488
	W = b + 2712
	X = b + 2744
	if x == 1 {
		cj = z
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = lx
	Fn1032(m, b+2448, b+1416)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	kO = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cj = kO
U:
	if base.F64_lt(base.F64_abs(cj), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	ec = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
	ao = b5
W:
	fC = float64(10256)
	if base.F64_ne(z, base.F64_convert_i32_u(ec&335544064)) != 0 {
		goto X
	}
	fD = float64(10262)
Y:
	if x != 1 {
		goto Z
	}
	fE = fD
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = fE
	gb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = gb
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lA
	Fn2643(m, b+2432, b+1400, 88008, 1243736)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gc
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lB
	if gc != 1 {
		goto ab
	}
	ed = b + 2800
ac:
	cE = *(*float64)(unsafe.Add(a, uint32(ed)))
	if base.F64_lt(base.F64_abs(cE), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	ee = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cE))
	ar = by
ae:
	as = b + 2696
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	ef = base.B2i32(lE == 1)
	if ef == 0 {
		goto af
	}
	eg = b + 2688
ag:
	cF = *(*float64)(unsafe.Add(a, uint32(eg)))
	if base.F64_lt(base.F64_abs(cF), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	av = bb
	eh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
ai:
	if eh&ee != 0 {
		em = a1
		en = a2
		goto aj
	}
	if eb&255 != 9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lI
	Fn1130(m, b+2384, b+1336)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lK
al:
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if lP != 1 {
		goto am
	}
	ei = b + 2768
an:
	cG = *(*float64)(unsafe.Add(a, uint32(ei)))
	if base.F64_lt(base.F64_abs(cG), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	b6 = a2
	ej = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
ap:
	if ef == 0 {
		goto aq
	}
	ek = b + 2688
ar:
	cH = *(*float64)(unsafe.Add(a, uint32(ek)))
	if base.F64_lt(base.F64_abs(cH), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	el = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
	cf = a1
at:
	if el&ej == 0 {
		goto au
	}
	em = cf
	en = b6
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = h
	gd = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	kP = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(kP))+uint32(_consts[38]))) = uint8(hz)
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gd
	a7 = em
	a8 = en
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mb
	Fn2643(m, b+2304, b+1240, 87720, 1244528)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d4
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 2
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	eu = base.B2i32(d4 == 1) & base.F64_eq(kU, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(eu)
	if eu != 1 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+3336)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	hO = 7
	*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(kV))+3344)) = uint8(hO)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	cY = base.I32_trunc_sat_f64_u(kW)
	hP = 0
	ev = *(*int32)(unsafe.Add(a, _consts[42]))
	if ev == hP {
		goto g
	}
	if uint32(cY) < uint32(ev) {
		goto aw
	}
	hQ = *(*int32)(unsafe.Add(a, _consts[43]))
	ew = int32(uint32(cY) >> 5)
	ex = hQ + ew&134217472 + ew&224
	mc = *(*int64)(unsafe.Add(a, uint32(ex)))
	md = *(*int64)(unsafe.Add(a, uint32(ex)+16))
	if mc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(cY)>>4)))%64))&(md^-1) == 0 {
		goto g
	}
aw:
	hR = *(*int32)(unsafe.Add(a, _consts[44]))
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(hR+int32(uint32(cY)>>9)))) = uint8(hS)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	me = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = mf
	Fn79(m, b+2288, b+1224)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mh
	Fn2643(m, b+2272, b+1208, 87856, 1244600)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = h
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+576)))
	dV = *(*float64)(unsafe.Add(a, uint32(g)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.I64_extend_i32_u(dq) & 255
	bC = g + 576
	bD = g + 568
	if 1 < uint32((dq+-1)&255) {
		goto ax
	}
	fN = float64(0)
	if base.F64_gt(dV, fN)|base.F64_lt(dV, fN) == 1 {
		goto u
	}
	bc = k
	bd = T
	be = bC
	bf = bD
	bg = a7
	bh = a8
	bi = av
	bj = as
	bk = ar
	bl = ao
	a9 = F
	bm = W
	ba = P
	bn = x
	bo = U
	bu = z
	bp = V
	bq = X
	br = E
	bv = O
	a3 = D
	bs = w
	bw = y
	a4 = A
	aF = g
	bt = l
	a5 = h
b:
	if a9&255 != 7 {
		goto ay
	}
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		Y = i
		Z = n
		aa = o
		ab = r
		ac = s
		ad = bc
		ae = bd
		af = be
		ag = bf
		ah = bg
		ai = bh
		aj = bi
		G = bj
		ak = bk
		al = bl
		am = a9
		H = bm
		an = ba
		I = bn
		J = bo
		Q = bu
		K = bp
		L = bq
		B = br
		R = bv
		t = a3
		N = bs
		S = bw
		u = a4
		j = aF
		v = bt
		p = a5
		goto v
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(a4))) = 37
	mR = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+2752)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = mR
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = a5
	k2 = *(*float64)(unsafe.Add(a, uint32(aF)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	b7 = aF + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b7
	b8 = aF + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a5
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mT
	Fn2643(m, b+2144, b+952, 67848, 1244960)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gr
	*(*int64)(unsafe.Add(a, uint32(a4))) = 37
	mU = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+672)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = mU
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = a5
	k3 = *(*float64)(unsafe.Add(a, uint32(aF)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	cb = aF + 672
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cb
	cc = aF + 664
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a5
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mW
	Fn2643(m, b+2128, b+936, 72416, 1245032)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = gt
	*(*int64)(unsafe.Add(a, uint32(a4))) = 37
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(cb))))
	*(*int64)(unsafe.Add(a, uint32(a3))) = gv
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = a5
	k4 = *(*float64)(unsafe.Add(a, uint32(cc)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k4
	if gv != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bl
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a5
	Fn2532(m, 42, 67560)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	kG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kG == 0 {
		goto aB
	}
	pC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pD
aC:
	m.G0 = b + 5072
	return
f:
	goto aA
a:
	j8 = int32(m.ExcTag)
	pB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if j8 == 0 {
		goto aD
	}
	m.ExcPending = 1
aE:
	return
v:
	d5 = 37
	*(*int64)(unsafe.Add(a, uint32(u))) = d5
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(dG) & 255
	*(*int64)(unsafe.Add(a, uint32(u))) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = p
	fR = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = fR
	fS = *(*float64)(unsafe.Add(a, uint32(j)+1656))
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = fS
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1664)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gR
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gR
	*(*int64)(unsafe.Add(a, uint32(u))) = d5
	*(*int64)(unsafe.Add(a, uint32(j)+1656)) = 0
	cO = v + base.I32_trunc_sat_f64_u(p)
	jf = 7
	*(*uint8)(unsafe.Add(a, uint32(cO)+1664)) = uint8(jf)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	lc = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	c4 = base.I32_trunc_sat_f64_u(lc)
	jg = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[42]))
	if e6 == jg {
		goto w
	}
	if uint32(c4) < uint32(e6) {
		goto aF
	}
	jh = *(*int32)(unsafe.Add(a, _consts[43]))
	e7 = int32(uint32(c4) >> 5)
	e8 = jh + e7&134217472 + e7&224
	oa = *(*int64)(unsafe.Add(a, uint32(e8)))
	ob = *(*int64)(unsafe.Add(a, uint32(e8)+16))
	if oa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c4)>>4)))%64))&(ob^-1) == 0 {
		goto w
	}
aF:
	ji = *(*int32)(unsafe.Add(a, _consts[44]))
	jj = 1
	*(*uint8)(unsafe.Add(a, uint32(ji+int32(uint32(c4)>>9)))) = uint8(jj)
w:
	dH = base.I32_trunc_sat_f64_u(fR)
	c5 = dG & 255
	if c5 != 7 {
		goto aG
	}
	if dH == 0 {
		a6 = f
		goto h
	}
aG:
	*(*int64)(unsafe.Add(a, uint32(u))) = 37
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = p
	jk = 7
	*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[53]))) = uint8(jk)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	ld = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	c6 = base.I32_trunc_sat_f64_u(ld)
	jl = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[42]))
	if e9 == jl {
		goto x
	}
	if uint32(c6) < uint32(e9) {
		goto aH
	}
	jm = *(*int32)(unsafe.Add(a, _consts[43]))
	fa = int32(uint32(c6) >> 5)
	fb = jm + fa&134217472 + fa&224
	oc = *(*int64)(unsafe.Add(a, uint32(fb)))
	od = *(*int64)(unsafe.Add(a, uint32(fb)+16))
	if oc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c6)>>4)))%64))&(od^-1) == 0 {
		goto x
	}
aH:
	jn = *(*int32)(unsafe.Add(a, _consts[44]))
	jo = 1
	*(*uint8)(unsafe.Add(a, uint32(jn+int32(uint32(c6)>>9)))) = uint8(jo)
x:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if jp == 7 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 0
y:
	if N&255 != 7 {
		goto aJ
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		a6 = f
		goto h
	}
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 0
	gS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gS
	lf = *(*float64)(unsafe.Add(a, uint32(b)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gS
	c9 = v + dH
	bI = f
aK:
	of = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = og
	jv = base.B2i32(c5 != 72)
	if c5 != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	jw = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(jw)
aM:
	ol = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if ol != 1 {
		goto z
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if om != 1 {
		goto z
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	lh = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.F64_lt(lg, lh) != 0 {
		goto A
	}
	a6 = bI
h:
	*(*int64)(unsafe.Add(a, uint32(u))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = p
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*int64)(unsafe.Add(a, uint32(t))) = g3
	fX = *(*float64)(unsafe.Add(a, uint32(K)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = fX
	if g3 == 1 {
		ck = fX
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	pa = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pb
	Fn1032(m, b+1616, b+152)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ck = lk
aN:
	if base.F64_lt(base.F64_abs(ck), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	fj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ck))
	bx = e
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 2
	fk = fj & 3
	if fk != 0 {
		goto aQ
	}
	f0 = float64(0)
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = f0
	if fk == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	Fn96(m, b+1600, l1)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	pc = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pd
	Fn720(m, b+1584, l1, b+136)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	pe = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pf
	Fn2643(m, b+1568, b+120, 87720, 1245680)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g4
	if I&255 == 1 {
		cl = Q
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	pg = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ph
	Fn1032(m, b+1552, b+104)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	ll = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	cl = ll
aT:
	if base.F64_lt(base.F64_abs(cl), float64(9.223372036854776e+18)) == 0 {
		goto aU
	}
	fl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
	ce = d
aV:
	if fl&261930 == 0 {
		dN = c
		goto B
	}
	pi = *(*int64)(unsafe.Add(a, uint32(G)))
	if pi != 1 {
		goto aW
	}
	fm = b + 2688
aX:
	cJ = *(*float64)(unsafe.Add(a, uint32(fm)))
	if base.F64_lt(base.F64_abs(cJ), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	fn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cJ))
	cA = c
aZ:
	if fn&42 == 0 {
		dN = cA
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = p
	d1 = *(*float64)(unsafe.Add(a, uint32(j)+1736))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1744)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.I64_extend_i32_u(da)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d1
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if g6 != 1 {
		goto a0
	}
	if da != 1 {
		goto c
	}
	if base.F64_ne(f5, d1) != 0 {
		goto c
	}
C:
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1728)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g7
	lm = *(*float64)(unsafe.Add(a, uint32(j)+1720))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = lm
	if g7 != 1 {
		goto a1
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = pq
a2:
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+1728)) = uint8(jV)
	f7 = base.F64_add(f6, float64(1))
	*(*float64)(unsafe.Add(a, uint32(j)+1720)) = f7
	g8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g8
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = f6
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f7
a3:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = pA
	fv = cA
a4:
	hc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hc
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dj
	hd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hd
	Fn99(m, b+1472, l1, b+24, b+8)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto f
r:
	if dy != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = m6
	Fn2643(m, b+2048, b+856, 99488, 1245248)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gC
	eU = base.I32_trunc_sat_f64_u(aD)
	cZ = au + eU
	bZ = i
	ca = float64(0)
a6:
	*(*int64)(unsafe.Add(a, uint32(ax))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ca
	iA = base.B2i32(at&255 != 72)
	if at&255 != 72 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(aw))) = 1
	iB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(iB)
a8:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if nb != 1 {
		goto D
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if nc != 1 {
		goto D
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.F64_lt(k6, k7) != 0 {
		goto E
	}
a9:
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = i9 + -1
	ch = bZ
ba:
	*(*int64)(unsafe.Add(a, uint32(ax))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ay
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*int64)(unsafe.Add(a, uint32(aw))) = gP
	la = *(*float64)(unsafe.Add(a, uint32(aC)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = la
	if gP != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	Fn2532(m, 42, 67560)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto d
q:
	if eJ != 0 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(bH))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = bA
	mt = int64(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*int64)(unsafe.Add(a, uint32(bE))) = mt
	k0 = *(*float64)(unsafe.Add(a, uint32(bG)))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bH
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bA
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mv
	Fn2643(m, b+2224, b+1128, 99464, 1244744)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	mw = int64(*(*uint8)(unsafe.Add(a, uint32(bz)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mw
	k1 = *(*float64)(unsafe.Add(a, uint32(bz)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = k1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bH
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bA
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = my
	Fn2643(m, b+2592, b+1112, 69792, 1244816)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if ic != 9 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bH
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bA
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mA
	Fn1130(m, b+2576, b+1080)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
be:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if mF != 1 {
		goto bf
	}
	eK = b + 2576
bg:
	cI = *(*float64)(unsafe.Add(a, uint32(eK)))
	if base.F64_lt(base.F64_abs(cI), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	eL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cI))
	dv = k
bi:
	gq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gq
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(int32(uint32(eL)>>7) & 1)
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bH
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bA
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gq
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mQ
	Fn2471(m, b+2160, b+1048, b+1032, b+1016, b+1000, b+984, b+968)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = 0
	ij = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = ij + -1
	bc = dv
	bd = bE
	be = bF
	bf = bG
	bg = bJ
	bh = bK
	bi = bL
	bj = bM
	bk = bN
	bl = bO
	a9 = bP
	bm = bQ
	ba = b1
	bn = bR
	bo = bS
	bu = b2
	bp = bT
	bq = bU
	br = bV
	bv = b3
	a3 = bH
	bs = bW
	bw = b4
	a4 = bX
	aF = bz
	bt = bY
	a5 = bA
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(cj)&9223372036854775807 {
		dl = 0
		goto bj
	}
	fA = float64(4.294967296e+09)
	dQ = base.F64_copysign(base.F64_sub(cj, base.F64_mul(base.F64_trunc(base.F64_mul(cj, float64(2.3283064365386963e-10))), fA)), cj)
	if base.F64_lt(dQ, float64(0)) != 0 {
		goto bk
	}
	fB = dQ
bl:
	dl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fB))
bj:
	ec = dl
	ao = dl
	goto W
bk:
	fB = base.F64_add(dQ, fA)
	goto bl
X:
	fD = fC
	goto Y
Z:
	fE = fC
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lD
	Fn1032(m, b+2416, b+1384)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	ed = b + 2416
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(cE)&9223372036854775807 {
		dm = 0
		goto bm
	}
	fF = float64(4.294967296e+09)
	dR = base.F64_copysign(base.F64_sub(cE, base.F64_mul(base.F64_trunc(base.F64_mul(cE, float64(2.3283064365386963e-10))), fF)), cE)
	if base.F64_lt(dR, float64(0)) != 0 {
		goto bn
	}
	fG = dR
bo:
	dm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fG))
bm:
	ee = dm
	ar = dm
	goto ae
bn:
	fG = base.F64_add(dR, fF)
	goto bo
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lG
	Fn1032(m, b+2400, b+1368)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	eg = b + 2400
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(cF)&9223372036854775807 {
		dn = 0
		goto bp
	}
	fH = float64(4.294967296e+09)
	dS = base.F64_copysign(base.F64_sub(cF, base.F64_mul(base.F64_trunc(base.F64_mul(cF, float64(2.3283064365386963e-10))), fH)), cF)
	if base.F64_lt(dS, float64(0)) != 0 {
		goto bq
	}
	fI = dS
br:
	dn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fI))
bp:
	av = dn
	eh = dn
	goto ai
bq:
	fI = base.F64_add(dS, fH)
	goto br
au:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = h
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = ge
	d3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d3
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	hA = 1
	*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(kQ))+uint32(_consts[38]))) = uint8(hA)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+1624)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d3
	hB = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+1632)) = uint8(hB)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	hC = 0
	eo = *(*int32)(unsafe.Add(a, _consts[42]))
	if eo == hC {
		goto F
	}
	if uint32(l1) < uint32(eo) {
		goto bs
	}
	hD = *(*int32)(unsafe.Add(a, _consts[43]))
	ep = int32(uint32(l1) >> 5)
	eq = hD + ep&134217472 + ep&224
	lU = *(*int64)(unsafe.Add(a, uint32(eq)))
	lV = *(*int64)(unsafe.Add(a, uint32(eq)+16))
	if lU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(lV^-1) == 0 {
		goto F
	}
bs:
	hE = *(*int32)(unsafe.Add(a, _consts[44]))
	hF = 1
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(l1)>>9)))) = uint8(hF)
F:
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(kR))+uint32(_consts[46]))) = 0
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	hG = 7
	*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(kS))+uint32(_consts[45]))) = uint8(hG)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cf
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	cX = base.I32_trunc_sat_f64_u(kT)
	hH = 0
	er = *(*int32)(unsafe.Add(a, _consts[42]))
	if er == hH {
		goto G
	}
	if uint32(cX) < uint32(er) {
		goto bt
	}
	hI = *(*int32)(unsafe.Add(a, _consts[43]))
	es = int32(uint32(cX) >> 5)
	et = hI + es&134217472 + es&224
	lW = *(*int64)(unsafe.Add(a, uint32(et)))
	lX = *(*int64)(unsafe.Add(a, uint32(et)+16))
	if lW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(cX)>>4)))%64))&(lX^-1) == 0 {
		goto G
	}
bt:
	hJ = *(*int32)(unsafe.Add(a, _consts[44]))
	hK = 1
	*(*uint8)(unsafe.Add(a, uint32(hJ+int32(uint32(cX)>>9)))) = uint8(hK)
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lZ
	Fn2643(m, b+2624, b+1288, 87720, 1244456)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = l7
	Fn98(m, b+2320, l1, b+1272, b+1256)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = l9
	a7 = cf
	a8 = b6
	goto av
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lM
	Fn2643(m, b+2368, b+1352, 32800, 1243808)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lO
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lR
	Fn1032(m, b+2352, b+1320)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	ei = b + 2352
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(cG)&9223372036854775807 {
		do = 0
		goto bu
	}
	fJ = float64(4.294967296e+09)
	dT = base.F64_copysign(base.F64_sub(cG, base.F64_mul(base.F64_trunc(base.F64_mul(cG, float64(2.3283064365386963e-10))), fJ)), cG)
	if base.F64_lt(dT, float64(0)) != 0 {
		goto bv
	}
	fK = dT
bw:
	do = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fK))
bu:
	b6 = do
	ej = do
	goto ap
bv:
	fK = base.F64_add(dT, fJ)
	goto bw
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lT
	Fn1032(m, b+2336, b+1304)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	ek = b + 2336
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(cH)&9223372036854775807 {
		dp = 0
		goto bx
	}
	fL = float64(4.294967296e+09)
	dU = base.F64_copysign(base.F64_sub(cH, base.F64_mul(base.F64_trunc(base.F64_mul(cH, float64(2.3283064365386963e-10))), fL)), cH)
	if base.F64_lt(dU, float64(0)) != 0 {
		goto by
	}
	fM = dU
bz:
	dp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fM))
bx:
	el = dp
	cf = dp
	goto at
by:
	fM = base.F64_add(dU, fL)
	goto bz
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = h
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gi
	kX = *(*float64)(unsafe.Add(a, uint32(bD)))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	cw = b + 2680
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gi
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mk
	Fn2643(m, b+2256, b+1176, 99464, 1244672)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gj
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ml
	ey = base.I32_wrap_i64(gj)
	if ey != 33 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = mn
	cx = b + 2240
	hX = 0
	hY = m.G0
	aE = hY - 48
	m.G0 = aE
	ez = *(*int32)(unsafe.Add(a, _consts[37]))
	kY = *(*float64)(unsafe.Add(a, uint32(b+1160)))
	dr = ez + base.I32_trunc_sat_f64_u(kY)
	hZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if hZ == hX {
		goto bB
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if h0 != 0 {
		goto bC
	}
bB:
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+40)) = gk
	*(*int64)(unsafe.Add(a, uint32(aE)+32)) = gk
e:
	gm = *(*int64)(unsafe.Add(a, uint32(aE)+40))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = gm
	mo = *(*int64)(unsafe.Add(a, uint32(aE)+32))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = mo
	eA = base.I32_wrap_i64(gm)
	if eA == 33 {
		goto bD
	}
	if eA != 6 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(cx))) = 4665034322607079424
H:
	m.G0 = aE + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ms
	h2 = Fn2624(m, b+1144, 7560, 8)
	a = m.M
	dW = base.F64_convert_i32_s(h2)
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = dW
	if base.F64_ne(dW, float64(0)) != 0 {
		goto bG
	}
	bc = k
	bd = cw
	be = bC
	bf = bD
	bg = a7
	bh = a8
	bi = av
	bj = as
	bk = ar
	bl = ao
	a9 = F
	bm = W
	ba = P
	bn = x
	bo = U
	bu = z
	bp = V
	bq = X
	br = E
	bv = O
	a3 = D
	bs = w
	bw = y
	a4 = A
	aF = g
	bt = l
	a5 = h
	goto b
ax:
	if dq&255 == 0 {
		bc = k
		bd = T
		be = bC
		bf = bD
		bg = a7
		bh = a8
		bi = av
		bj = as
		bk = ar
		bl = ao
		a9 = F
		bm = W
		ba = P
		bn = x
		bo = U
		bu = z
		bp = V
		bq = X
		br = E
		bv = O
		a3 = D
		bs = w
		bw = y
		a4 = A
		aF = g
		bt = l
		a5 = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mj
	hV = Fn2518(m, b+1192)
	a = m.M
	if hV != 0 {
		goto u
	}
	bc = k
	bd = T
	be = bC
	bf = bD
	bg = a7
	bh = a8
	bi = av
	bj = as
	bk = ar
	bl = ao
	a9 = F
	bm = W
	ba = P
	bn = x
	bo = U
	bu = z
	bp = V
	bq = X
	br = E
	bv = O
	a3 = D
	bs = w
	bw = y
	a4 = A
	aF = g
	bt = l
	a5 = h
	goto b
bA:
	if ey == 6 {
		goto bH
	}
	fO = float64(0)
bI:
	dW = fO
	goto bF
bC:
	h1 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	cm = *(*int64)(unsafe.Add(a, uint32(ez+h1)))
	if cm == 0 {
		gl = 0
		*(*int64)(unsafe.Add(a, uint32(aE)+40)) = gl
		*(*int64)(unsafe.Add(a, uint32(aE)+32)) = gl
		goto e
	}
	if !(18444492273895866367 < uint64(cm)) {
		*(*int64)(unsafe.Add(a, uint32(aE)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(aE)+32)) = cm
		goto e
	}
	if cm&4398046511104 != 0 {
		Fn2513(m, aE+32, cm)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+40)) = int64(uint64(cm)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(aE)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(cm))
	goto e
bE:
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(cx))) = 4665051914793123840
	goto H
bD:
	mp = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	*(*int64)(unsafe.Add(a, uint32(aE))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(aE)+24))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = mq
	Fn1314(m, aE+32, aE)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 195
	kZ = *(*float64)(unsafe.Add(a, uint32(aE)+32))
	*(*float64)(unsafe.Add(a, uint32(cx))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kZ))
	goto H
bH:
	fO = float64(1)
	goto bI
bG:
	h3 = 0
	eB = *(*int32)(unsafe.Add(a, _consts[57]))
	eC = eB + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = eC
	h4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if eB < h4 {
		eG = eC
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h
	h5 = 0
	eD = *(*int32)(unsafe.Add(a, _consts[57]))
	ds = *(*int32)(unsafe.Add(a, _consts[58]))
	if eD <= ds {
		eE = ds
		goto bJ
	}
	dt = ds
bK:
	if dt != 0 {
		goto bL
	}
	cL = 8
bM:
	if cL < eD {
		dt = cL
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cL
	eE = cL
bJ:
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[59]))
	eF = Fn931(m, h7, eE*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = eF
	if eF != 0 {
		goto bN
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	h9 = *(*int32)(unsafe.Add(a, _consts[59]))
	eH = h9 + eG*164 + -164
	eI = b + 1468
	if eI == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	bE = cw
	bF = bC
	bG = bD
	bJ = a7
	bK = a8
	bL = av
	bM = as
	bN = ar
	bO = ao
	bP = F
	bQ = W
	b1 = P
	bR = x
	bS = U
	b2 = z
	bT = V
	bU = X
	bV = E
	b3 = O
	bH = D
	bW = w
	b4 = y
	bX = A
	bz = g
	bY = l
	bA = h
	eJ = 0
	goto q
bN:
	h8 = *(*int32)(unsafe.Add(a, _consts[57]))
	eG = h8
	goto I
bL:
	cL = dt << 1
	goto bM
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = il + -1
	bc = k
	bd = bE
	be = bF
	bf = bG
	bg = bJ
	bh = bK
	bi = bL
	bj = bM
	bk = bN
	bl = bO
	a9 = bP
	bm = bQ
	ba = b1
	bn = bR
	bo = bS
	bu = b2
	bp = bT
	bq = bU
	br = bV
	bv = b3
	a3 = bH
	bs = bW
	bw = b4
	a4 = bX
	aF = bz
	bt = bY
	a5 = bA
	goto b
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bH
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mC
	Fn2643(m, b+2208, b+1096, 32800, 1244888)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mE
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bH
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bA
	mG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mH
	Fn1032(m, b+2192, b+1064)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	eK = b + 2192
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bH
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bA
	if 9218868437227405311 < base.I64_reinterpret_f64(cI)&9223372036854775807 {
		du = 0
		goto bP
	}
	fP = float64(4.294967296e+09)
	dX = base.F64_copysign(base.F64_sub(cI, base.F64_mul(base.F64_trunc(base.F64_mul(cI, float64(2.3283064365386963e-10))), fP)), cI)
	if base.F64_lt(dX, float64(0)) != 0 {
		goto bQ
	}
	fQ = dX
bR:
	du = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fQ))
bP:
	eL = du
	dv = du
	goto bi
bQ:
	fQ = base.F64_add(dX, fP)
	goto bR
az:
	gw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gw
	gx = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a5
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gw
	Fn1562(m, b+2112, b+920, 72416, b+904, 1245104, 1)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = m0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 37
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*int64)(unsafe.Add(a, uint32(a3))) = gy
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = a5
	k5 = *(*float64)(unsafe.Add(a, uint32(b8)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k5
	if gy != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bl
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a5
	Fn2532(m, 42, 67560)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto d
bS:
	gz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gz
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a5
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gz
	Fn1562(m, b+2080, b+888, 67848, b+872, 1245176, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	is = 0
	eM = *(*int32)(unsafe.Add(a, _consts[57]))
	eN = eM + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = eN
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = m4
	it = *(*int32)(unsafe.Add(a, _consts[58]))
	if eM < it {
		eR = eN
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bl
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a5
	iu = 0
	eO = *(*int32)(unsafe.Add(a, _consts[57]))
	dw = *(*int32)(unsafe.Add(a, _consts[58]))
	if eO <= dw {
		eP = dw
		goto bT
	}
	dx = dw
bU:
	if dx != 0 {
		goto bV
	}
	cM = 8
bW:
	if cM < eO {
		dx = cM
		goto bU
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cM
	eP = cM
bT:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[59]))
	eQ = Fn931(m, iw, eP*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = eQ
	if eQ != 0 {
		goto bX
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	iy = *(*int32)(unsafe.Add(a, _consts[59]))
	eS = iy + eR*164 + -164
	eT = b + 1468
	if eT == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	az = cb
	aA = cc
	aB = b7
	aC = b8
	aG = bc
	aH = bd
	aI = be
	aJ = bf
	aK = bg
	aL = bh
	aM = bi
	aN = bj
	aO = bk
	aP = bl
	at = a9
	aQ = bm
	aD = ba
	aR = bn
	aS = bo
	aY = bu
	aT = bp
	aU = bq
	aV = br
	aZ = bv
	aw = a3
	aW = bs
	a0 = bw
	ax = a4
	aX = aF
	au = bt
	ay = a5
	dy = 0
	goto r
bX:
	ix = *(*int32)(unsafe.Add(a, _consts[57]))
	eR = ix
	goto J
bV:
	cM = dx << 1
	goto bW
bY:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = i7 + -1
	nU = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nU
	nV = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = nV
	ch = i
	goto ba
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = m8
	Fn1721(m, b+2032, b+840)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = na
	goto a8
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ca
	if at&255 != 72 {
		goto bZ
	}
	if base.F64_gt(ca, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(ca, float64(4.294967296e+09)) == 0 {
		goto K
	}
	cg = base.I32_trunc_sat_f64_u(ca)
	cy = bZ
b0:
	if 2147483646 < uint32(cg) {
		goto L
	}
	if base.F64_ne(ca, base.F64_convert_i32_u(cg)) != 0 {
		goto L
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if uint32(iF) <= uint32(cg) {
		goto i
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if uint32(iG) <= uint32(cg) {
		goto i
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	cn = *(*int64)(unsafe.Add(a, uint32(au+iH+cg<<3)))
	if cn == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(cn) {
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cn
j:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gE
	nz = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = nz
	if base.I32_wrap_i64(gE) != 0 {
		goto b2
	}
	gF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gF
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(eU)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gF
	nA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nA
	Fn1614(m, b+2640, b+616, cg)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
b2:
	nB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = nC
	b0 = cy
k:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gH
	nD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = nE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gH
	Fn2643(m, b+1936, b+600, 4392, 1245320)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	nF = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nG
	Fn2643(m, b+1920, b+584, 90864, 1245392)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	eW = b + 1904
	iO = 2
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<1)+uint32(_consts[63]))))
	dA = eX * 12
	c0 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[64])))
	iP = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[65])))
	if uint32(iP) <= uint32(c0) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[64]))) = c0 + eY
	iQ = *(*int32)(unsafe.Add(a, _consts[66]))
	iR = 7
	*(*uint8)(unsafe.Add(a, uint32(iQ+int32(uint32(c0)>>4)))) = uint8(iR)
	c1 = c0
b4:
	*(*int64)(unsafe.Add(a, uint32(eW)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(eW))) = base.F64_convert_i32_u(c1)
	iT = 0
	iU = *(*int32)(unsafe.Add(a, _consts[37]))
	c2 = iU + c1
	*(*uint16)(unsafe.Add(a, uint32(c2)+2)) = uint16(iO)
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(iT)
	*(*int64)(unsafe.Add(a, uint32(c2)+4)) = 65536
	eZ = c1 + 16
	e0 = 2147483647
	if uint32(eZ) < uint32(e0) {
		goto b5
	}
	e1 = e0
b6:
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = e1
	nH = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = nI
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	c3 = au + base.I32_trunc_sat_f64_u(k8)
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	*(*float64)(unsafe.Add(a, uint32(c3)+24)) = k9
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*uint8)(unsafe.Add(a, uint32(c3)+16)) = uint8(nJ)
	iV = 1
	*(*uint16)(unsafe.Add(a, uint32(c3))) = uint16(iV)
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[67])))
	if e2 != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	iW = 0
	iX = m.G0
	cd = iX - 32
	m.G0 = cd
	iY = *(*int32)(unsafe.Add(a, _consts[37]))
	cN = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[68])))
	dB = Fn2603(m, cN, cN)
	a = m.M
	e3 = cN << 3
	if e3 == iW {
		goto b8
	}
	dC = *(*int32)(unsafe.Add(a, _consts[37]))
	iZ = *(*int32)(unsafe.Add(a, uint32(dC+dB)+4))
	base.MemoryCopy(m, dC+iZ, dC+99528, e3)
b8:
	if cN < 1 {
		goto b9
	}
	i0 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[37]))
	dD = 99528
	dE = i0
	dF = i1
ca:
	gM = *(*int64)(unsafe.Add(a, uint32(dF+dD)))
	if gM&-8796093022208 != -1618481116086272 {
		e4 = dF
		goto cb
	}
	i2 = Fn2612(m, base.I32_wrap_i64(gM))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(cd)+16)) = base.F64_convert_i32_u(i2)
	gN = 72
	*(*int64)(unsafe.Add(a, uint32(cd)+24)) = gN
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = gN
	nK = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	*(*int64)(unsafe.Add(a, uint32(cd))) = nK
	Fn2609(m, dB, dE, cd)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, _consts[37]))
	e4 = i3
cb:
	e5 = dE + 1
	if cN != e5 {
		dD = dD + 8
		dE = e5
		dF = e4
		goto ca
	}
b9:
	m.G0 = cd + 32
	gO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gO
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dB)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	nL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nN
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gO
	Fn1487(m, b+1872, b+568, 1063592, b+552)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
cc:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	nO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dh
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nT
	Fn1720(m, b+1840, b+536, b+520, b+504, b+488)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bZ = b0
	ca = base.F64_add(ca, float64(1))
	goto a6
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	nd = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ng
	iD = Fn2637(m, b+824, b+808)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if iD != -1 {
		goto a9
	}
	goto E
i:
	gD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gD
	goto j
bZ:
	if at&127 != 67 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	nn = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nq
	Fn1117(m, b+1968, b+680, b+664)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ns
	b0 = bZ
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	if base.F64_gt(ca, float64(0)) != 0 {
		goto ce
	}
	dz = 0
cf:
	cg = dz
	cy = dz
	goto b0
ce:
	dz = -1
	goto cf
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	nh = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nk
	Fn1714(m, b+1984, b+648, b+632)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = nm
	b0 = cy
	goto k
b1:
	if cn&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cy
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
		eV = b + 2016
		*(*int64)(unsafe.Add(a, uint32(eV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(cn)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = int64(uint64(cn)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(cn))
	goto j
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	nt = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nw
	Fn1714(m, b+1952, b+712, b+696)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ny
	b0 = bZ
	goto k
b3:
	iS = Fn2534(m, eY, 7)
	a = m.M
	c1 = iS
	goto b4
b5:
	e1 = eZ
	goto b6
b7:
	*(*uint16)(unsafe.Add(a, uint32(c3)+6)) = uint16(e2)
	goto cc
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	nW = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nZ
	Fn1562(m, b+1824, b+792, 67848, b+776, 1245464, 1)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = ay
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gQ
	lb = *(*float64)(unsafe.Add(a, uint32(aA)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = lb
	if gQ != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	Fn2532(m, 42, 67560)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto d
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n5
	Fn1562(m, b+1808, b+760, 72416, b+744, 1245536, 1)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = n7
	if dy == 0 {
		Y = ch
		Z = az
		aa = aA
		ab = aB
		ac = aC
		ad = aG
		ae = aH
		af = aI
		ag = aJ
		ah = aK
		ai = aL
		aj = aM
		G = aN
		ak = aO
		al = aP
		am = at
		H = aQ
		an = aD
		I = aR
		J = aS
		Q = aY
		K = aT
		L = aU
		B = aV
		R = aZ
		t = aw
		N = aW
		S = a0
		u = ax
		j = aX
		v = au
		p = ay
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ay
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n9
	Fn2530(m, b+728)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto d
aI:
	le = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(t))) = 2
	fc = base.I32_trunc_sat_f64_u(le)
	if fc != 0 {
		goto ch
	}
	fT = float64(1)
ci:
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = fT
	if fc != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(fd<<1)+uint32(_consts[63]))))
	dI = fd * 12
	c7 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[64])))
	jq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[65])))
	if uint32(jq) <= uint32(c7) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[64]))) = c7 + fe
	jr = *(*int32)(unsafe.Add(a, _consts[66]))
	js = 72
	*(*uint8)(unsafe.Add(a, uint32(jr+int32(uint32(c7)>>4)))) = uint8(js)
	cP = c7
ck:
	ju = 0
	ff = *(*int32)(unsafe.Add(a, _consts[37]))
	c8 = ff + cP
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = ju
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = 4
	fg = cP + 16
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	base.MemoryFill(m, ff+fg, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(v+cP))) = 0
	fU = base.F64_convert_i32_u(cP)
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = fU
	d6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d6
	oe = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d6
	goto y
ch:
	fT = float64(0)
	goto ci
cj:
	jt = Fn2534(m, fe, 72)
	a = m.M
	cP = jt
	goto ck
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	oh = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = oi
	Fn1721(m, b+1776, b+472)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ok
	goto aM
A:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if c5 != 72 {
		goto cl
	}
	if gT != 1 {
		goto l
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.F64_gt(cR, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(cR, float64(4.294967296e+09)) == 0 {
		goto M
	}
	ci = base.I32_trunc_sat_f64_u(cR)
	cz = bI
cm:
	if 2147483646 < uint32(ci) {
		goto N
	}
	if base.F64_ne(cR, base.F64_convert_i32_u(ci)) != 0 {
		goto N
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c9)))
	if uint32(jA) <= uint32(ci) {
		goto m
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if uint32(jB) <= uint32(ci) {
		goto m
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	co = *(*int64)(unsafe.Add(a, uint32(v+jC+ci<<3)))
	if co == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(co) {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = co
n:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gV
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = oJ
	if base.I32_wrap_i64(gV) != 0 {
		goto co
	}
	gW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gW
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(dH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gW
	oK = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = oK
	Fn1614(m, b+1744, b+328, ci)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = oM
co:
	oN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = oO
	b9 = cz
o:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gY
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = di
	oP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oQ
	Fn1713(m, b+2736, b+312, b+296, b+280)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	jI = *(*int32)(unsafe.Add(a, uint32(L)))
	if jI == 0 {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4607182418800017408
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	oR = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oS
	Fn2643(m, b+1648, b+264, 99536, 1245608)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gZ
	oT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = oT
	if base.I32_wrap_i64(gZ) != 32 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	oU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oX
	Fn1318(m, b+2608, b+184, b+168)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
cs:
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = o7
ct:
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = o9
	lj = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	fW = base.F64_add(lj, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = fW
	g2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g2
	bI = b9
	goto aK
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	on = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = oq
	jy = Fn2637(m, b+456, b+440)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy != -1 {
		a6 = bI
		goto h
	}
	goto A
m:
	gU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gU
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	oD = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oG
	Fn1714(m, b+1680, b+392, b+376)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = oI
	b9 = bI
	goto o
cl:
	if dG&127 != 67 {
		goto l
	}
	if gT != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	ox = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = oA
	Fn1117(m, b+1696, b+424, b+408)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = oC
	b9 = bI
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	if base.F64_gt(cR, float64(0)) != 0 {
		goto cu
	}
	dJ = 0
cv:
	ci = dJ
	cz = dJ
	goto cm
cu:
	dJ = -1
	goto cv
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	or = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ou
	Fn1714(m, b+1712, b+360, b+344)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ow
	b9 = cz
	goto o
cn:
	if co&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cz
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
		fh = b + 1760
		*(*int64)(unsafe.Add(a, uint32(fh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(co)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(co)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(co))
	goto n
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	li = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	fi = base.I32_trunc_sat_f64_u(li)
	if fi != 0 {
		goto cw
	}
	fV = float64(0)
cx:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = fV
	if fi == 0 {
		goto ct
	}
	goto cq
cw:
	fV = float64(1)
	goto cx
cr:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g1
	Fn2643(m, b+2496, b+248, 42544, 1474640)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	oY = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o3
	Fn1713(m, b+1632, b+232, b+216, b+200)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = o5
	goto cs
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	if 9218868437227405311 < base.I64_reinterpret_f64(ck)&9223372036854775807 {
		dK = 0
		goto cy
	}
	fY = float64(4.294967296e+09)
	dY = base.F64_copysign(base.F64_sub(ck, base.F64_mul(base.F64_trunc(base.F64_mul(ck, float64(2.3283064365386963e-10))), fY)), ck)
	if base.F64_lt(dY, float64(0)) != 0 {
		goto cz
	}
	fZ = dY
cA:
	dK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fZ))
cy:
	fj = dK
	bx = dK
	goto aP
cz:
	fZ = base.F64_add(dY, fY)
	goto cA
aQ:
	f0 = float64(1)
	goto aR
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	if 9218868437227405311 < base.I64_reinterpret_f64(cl)&9223372036854775807 {
		dL = 0
		goto cB
	}
	f1 = float64(4.294967296e+09)
	dZ = base.F64_copysign(base.F64_sub(cl, base.F64_mul(base.F64_trunc(base.F64_mul(cl, float64(2.3283064365386963e-10))), f1)), cl)
	if base.F64_lt(dZ, float64(0)) != 0 {
		goto cC
	}
	f2 = dZ
cD:
	dL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f2))
cB:
	fl = dL
	ce = dL
	goto aV
cC:
	f2 = base.F64_add(dZ, f1)
	goto cD
c:
	*(*int64)(unsafe.Add(a, uint32(j)+1720)) = 0
	hb = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hb
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = p
	j2 = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+1728)) = uint8(j2)
	*(*uint8)(unsafe.Add(a, uint32(j)+1744)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(j)+1736)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hb
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = p
	if uint32(B&255) < 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	j3 = 0
	fs = *(*int32)(unsafe.Add(a, _consts[42]))
	if fs == j3 {
		goto p
	}
	if uint32(l1) < uint32(fs) {
		goto cE
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[43]))
	ft = int32(uint32(l1) >> 5)
	fu = j4 + ft&134217472 + ft&224
	pv = *(*int64)(unsafe.Add(a, uint32(fu)))
	pw = *(*int64)(unsafe.Add(a, uint32(fu)+16))
	if pv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(pw^-1) == 0 {
		goto p
	}
cE:
	j5 = *(*int32)(unsafe.Add(a, _consts[44]))
	j6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j5+int32(uint32(l1)>>9)))) = uint8(j6)
p:
	px = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = py
	goto a3
B:
	g9 = 37
	*(*int64)(unsafe.Add(a, uint32(t))) = g9
	ha = 0
	*(*int64)(unsafe.Add(a, uint32(j)+1720)) = ha
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = p
	jW = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+1728)) = uint8(jW)
	*(*int64)(unsafe.Add(a, uint32(j)+1736)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g9
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = p
	jX = 7
	*(*uint8)(unsafe.Add(a, uint32(cO)+1744)) = uint8(jX)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	ln = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	db = base.I32_trunc_sat_f64_u(ln)
	jY = 0
	fp = *(*int32)(unsafe.Add(a, _consts[42]))
	if fp == jY {
		goto O
	}
	if uint32(db) < uint32(fp) {
		goto cF
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[43]))
	fq = int32(uint32(db) >> 5)
	fr = jZ + fq&134217472 + fq&224
	pt = *(*int64)(unsafe.Add(a, uint32(fr)))
	pu = *(*int64)(unsafe.Add(a, uint32(fr)+16))
	if pt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(db)>>4)))%64))&(pu^-1) == 0 {
		goto O
	}
cF:
	j0 = *(*int32)(unsafe.Add(a, _consts[44]))
	j1 = 1
	*(*uint8)(unsafe.Add(a, uint32(j0+int32(uint32(db)>>9)))) = uint8(j1)
O:
	*(*int64)(unsafe.Add(a, uint32(u))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 0
	fv = dN
	goto a4
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	pj = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pk
	Fn1032(m, b+1536, b+88)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	fm = b + 1536
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	if 9218868437227405311 < base.I64_reinterpret_f64(cJ)&9223372036854775807 {
		dM = 0
		goto cG
	}
	f3 = float64(4.294967296e+09)
	d0 = base.F64_copysign(base.F64_sub(cJ, base.F64_mul(base.F64_trunc(base.F64_mul(cJ, float64(2.3283064365386963e-10))), f3)), cJ)
	if base.F64_lt(d0, float64(0)) != 0 {
		goto cH
	}
	f4 = d0
cI:
	dM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f4))
cG:
	fn = dM
	cA = dM
	goto aZ
cH:
	f4 = base.F64_add(d0, f3)
	goto cI
a0:
	fo = base.I32_wrap_i64(g6)
	if fo&-129 != 67 {
		goto cJ
	}
	if da&127 == 67 {
		goto cK
	}
cJ:
	if fo != da {
		goto c
	}
	if base.I32_trunc_sat_f64_u(f5) == base.I32_trunc_sat_f64_u(d1) {
		goto C
	}
	goto c
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	pl = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = po
	jT = Fn2625(m, b+72, b+56)
	a = m.M
	if jT == 0 {
		goto c
	}
	goto C
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = p
	pr = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ps
	Fn1020(m, b+1520, b+40)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto a2
aD:
	fw = int32(pB)
	m.G0 = b
	fx = *(*int32)(unsafe.Add(a, uint32(fw+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = b + 1468
	fz = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if fz == 0 {
		goto P
	}
	if fy == 0 {
		goto P
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if j9 == fy {
		goto cL
	}
	dP = 0
cM:
	if dP != 0 {
		lo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		ka = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		kb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		kc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		lp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))))
		ke = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		lq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))))
		kg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		kh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		lr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		ki = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
		ls = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		kk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
		kl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		km = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		kn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		kq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		ks = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		kt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		ku = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		kv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		kw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		kx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		ky = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		kz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		kB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		kC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		kD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		kE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		d7 = dP
		d = kD
		c = kE
		e = kC
		f = kB
		i = kA
		n = kz
		o = ky
		r = kx
		s = kw
		k = kv
		T = ku
		ap = kt
		aq = ks
		a1 = kr
		a2 = kq
		bb = kp
		bB = ko
		by = kn
		b5 = km
		cp = kk
		cq = kl
		cB = ls
		cr = kj
		cs = ki
		cC = lr
		ct = kh
		cu = kg
		cv = kf
		cD = lq
		cK = ke
		cS = kd
		dc = lp
		cT = kc
		cU = kb
		cV = ka
		dd = lo
		dk = fx
		goto Q
	}
	Fn21(m, dO, fx)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	dP = fz
	goto cM
aB:
	he = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
	*(*int64)(unsafe.Add(a, uint32(l0))) = he
	goto aC
}
func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var j, ah, b, E, n, o, t, u, v, w, F, ai, aj, ak, c, p int32
	var k, l, al, am, an, x, y, ao, ap, G, H, aq, ar, I, z, A int32
	var q, J, as, at, K, au, L, av, N, O, d, e, f, h, i, g int32
	var B, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, P, Q int32
	var C, R, S, aJ, D, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var r, T, aS, aT, aU, U, V, W, aV, aW, aX, aY, X, aZ, Y, Z int64
	var aa, ab, ac, a0, a1, a2, a3, s, ad, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, ae, bf, bg, bh, bi, bj, bk, af, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, ag int64
	var bu, bv, bw, bx, by, bz, bA float64
	_, _, _, _, _ = ap, ar, as, az, aB
	j = 0
	ah = m.G0
	b = ah - 2608
	m.G0 = b
	E = -1
	n = j
	o = j
	t = j
	u = j
	v = j
	w = j
	F = j
h:
	if E == 1 {
		d = n
		e = o
		f = t
		h = u
		i = v
		g = w
		B = F
		goto c
	}
	if 33030144 <= uint32(b+528) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+528)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = w
	Fn935(m, b+528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	ak = *(*int32)(unsafe.Add(a, _consts[37]))
	c = ak + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	bu = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	p = b + 504
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	k = c + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	l = c + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn2643(m, b+480, b+264, 67848, 1181024)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	U = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	bv = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	if U != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	Fn2532(m, 42, 67560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aR == 0 {
		goto k
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
l:
	m.G0 = b + 2608
	return
a:
	aI = int32(m.ExcTag)
	br = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aI == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
c:
	if B != 0 {
		goto o
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	bx = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bx
	if aa != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	Fn2532(m, 42, 67560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
i:
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn1562(m, b+416, b+248, 67848, b+232, 1181096, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	bw = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	x = c + 672
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = x
	y = c + 664
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn2643(m, b+384, b+216, 72416, 1181168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	G = *(*int32)(unsafe.Add(a, _consts[57]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = H
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	aq = *(*int32)(unsafe.Add(a, _consts[58]))
	if G < aq {
		L = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = c
	ar = 0
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	if I <= z {
		J = z
		goto q
	}
	A = z
r:
	if A != 0 {
		goto s
	}
	q = 8
t:
	if q < I {
		A = q
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = q
	J = q
q:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	K = Fn931(m, at, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = K
	if K != 0 {
		goto u
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = *(*int32)(unsafe.Add(a, _consts[59]))
	N = av + L*164 + -164
	O = b + 284
	if O == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	d = y
	e = x
	f = p
	h = k
	i = l
	g = c
	B = 0
	goto c
u:
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	L = au
	goto e
s:
	q = A << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(f))) = ae
	bz = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bz
	if ae != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	Fn2532(m, 42, 67560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
o:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = aC + -1
	bd = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	goto f
p:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn1562(m, b+368, b+200, 72416, b+184, 1181240, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	by = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn2471(m, b+320, b+168, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = aA + -1
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	bf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	Fn1562(m, b+304, b+72, 72416, b+56, 1181312, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	af = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	bA = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bA
	if af != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	Fn2532(m, 42, 67560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	Fn1562(m, b+288, b+40, 67848, b+24, 1181384, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2588)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2604)) = g
	bp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn2530(m, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
m:
	P = int32(br)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 284
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if S == 0 {
		goto g
	}
	if R == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == R {
		goto y
	}
	D = 0
z:
	if D != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(b)+2604))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+2600))
		aM = *(*int32)(unsafe.Add(a, uint32(b)+2596))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+2592))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+2588))
		aP = *(*int32)(unsafe.Add(a, uint32(b)+2584))
		E = D
		n = aO
		o = aP
		t = aN
		u = aM
		v = aL
		w = aK
		F = Q
		goto h
	}
	Fn21(m, C, Q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	D = S
	goto z
k:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto l
}
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, ej, b, bR, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bS, ek, el, bT, aI, bU, em, en, bV, bp, bW, bX, v, w, x int32
	var y, z, s, A, k, t, g, l, B, n, C, D, E, F, G, H int32
	var I, J, i, o, p, u, bY, bq, h, d, c, K, bZ, eo, ep, eq int32
	var er, am, es, az, ao, et, ab, b0, b1, eu, aJ, aA, ap, ev, ac, b2 int32
	var b3, ew, aK, aB, aq, ex, ad, b4, b5, ey, aL, aC, ar, ez, ae, b6 int32
	var b7, eA, aM, aD, as, eB, af, b8, b9, eC, aN, ca, eD, cb, cc, eE int32
	var cd, br, ce, ag, eF, eG, eH, eI, eJ, cf, cg, eK, eL, ch, bs, bt int32
	var aE, ci, eM, eN, cj, eO, ck, eP, cl, cm, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, cn, e3, co, bu, cp, U, e4, e5, e6 int32
	var e7, e8, cq, e9, cr, fa, fb, fc, fd, fe, ff, cs, fg, ct, fh, fi int32
	var fj, fk, aF, at, fl, ah, cu, cv, fm, aO, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, cw, cx, bv, aP, fw, fx, fy, fz, aG, fA, cy, aQ, cz int32
	var fB, fC, fD, bw, cA, an, R, S, T, cB, cC, cD, bx, aR, fE, fF int32
	var fG, aH, aS, cE, fH, cF, fI, by, cG, cH, fJ, fK, cI, fL, fM, fN int32
	var fO, W, X, Y, fP, fQ, fR, fS, fT, fU, cJ, fV, cK, cL, fW, fX int32
	var fY, fZ, f0, cM, f1, cN, cO, f2, f3, cP, N, f4, cQ, cR, bz, cS int32
	var cT, f5, bA, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int32
	var bB, bC, bD, bE, P, cU, gA, cV, cW, cX, j, q, e, gB, gC, gD int64
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var gU, Z, cY, cZ, gV, gW, gX, c0, gY, gZ, g0, g1, g2, c1, c2, g3 int64
	var g4, g5, c3, g6, g7, g8, g9, ha, c4, c5, hb, hc, hd, c6, he, hf int64
	var hg, hh, hi, c7, c8, hj, hk, hl, c9, hm, hn, ho, hp, hq, da, db int64
	var hr, hs, ht, dc, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, bF int64
	var hF, hG, dd, de, hH, hI, df, dg, hJ, hK, dh, di, hL, hM, dj, dk int64
	var hN, hO, dl, dm, dn, do, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, dp, dq, h7, h8, h9, ia, ib, ic int64
	var id, ie, ig, dr, ds, bG, bH, dt, du, bI, dv, dw, dx, ai, ih, ii int64
	var ij, ik, il, im, in, io, ip, iq, ir, is, dy, aj, it, iu, iv, iw int64
	var dz, ix, iy, dA, iz, iA, dB, iB, iC, iD, dC, iE, iF, iG, iH, iI int64
	var iJ, iK, dD, iL, iM, iN, iO, dE, dF, iP, iQ, dG, dH, iR, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, dI, jc, jd, je, jf, jg, jh, ji, jj, jk, dJ, dK, dL, dM int64
	var dN, dO, dP, aT, dQ, dR, dS, dT, ak, jl, dU, dV, V, jm, jn, dW int64
	var jo, jp, jq, au, aU, aV, jr, js, dX, dY, bJ, jt, ju, jv, jw, jx int64
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, jP, dZ int64
	var bK, bL, bM, bN, d0, jQ, d1, r, d2, f, L, al, jR, jS, jT, jU float64
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka float64
	var av, aw, d3, bO, d4, kb, kc, ax, d5, bP, d6, d7, d8, d9, ea, eb float64
	var kd, ke, kf, kg, ec, ed, ee, ef, bQ, eg, aa, ay, eh, kh, ei, O float64
	var ki, kj float64
	_, _, _, _, _, _, _ = es, eJ, eL, eM, eX, eZ, e7
	Q = 0
	bB = 0
	bK = float64(0)
	ej = m.G0
	b = ej - 4704
	m.G0 = b
	bR = -1
	aW = Q
	aX = Q
	aY = Q
	bC = bB
	bD = bB
	bL = bK
	bE = bB
	aZ = Q
	a0 = Q
	a1 = Q
	a2 = Q
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	a7 = Q
	a8 = Q
	a9 = Q
	ba = Q
	bb = Q
	bc = Q
	bd = Q
	be = Q
	bf = Q
	bg = Q
	bh = Q
	bi = Q
	bj = Q
	bk = Q
	bl = Q
	bm = Q
	bn = Q
	bM = bK
	bN = bK
	bo = Q
	bS = Q
C:
	if bR == 1 {
		goto D
	}
	if 33030144 <= uint32(b+2496) {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ek-(b+2496)) < 131073 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bM
	Fn935(m, b+2496)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		O = bN
		N = bo
		goto a
	}
p:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = P
	bT = *(*int32)(unsafe.Add(a, _consts[37]))
	aI = bT + l1
	d0 = *(*float64)(unsafe.Add(a, uint32(aI)+3944))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+3952)))
	if bU != 7 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		goto c
	}
E:
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[104]))
	bV = b + 2440
	bp = b + 2408
	bW = b + 2472
	cU = 0
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bX = em
	cV = cU
	cW = cU
	d1 = jQ
	cX = gA
	v = bV
	w = bp
	x = bp
	y = bW
	z = b + 2392
	s = b + 2456
	A = b + 1752
	k = bV
	t = en + 772
	g = b + 2312
	l = b + 2424
	B = b + 1656
	n = bp
	C = b + 2216
	D = b + 1736
	E = b + 2072
	F = b + 2088
	G = b + 2104
	H = b + 2120
	I = b + 2136
	J = b + 2488
	i = bW
	o = aI + 3952
	p = aI + 3944
	u = bT
	r = base.F64_convert_i32_u(l1)
	d2 = d0
	bY = bU
F:
	bq = bX
	h = aW
	d = aX
	c = aY
	j = cV
	q = cW
	f = d1
	e = cX
	L = d2
	K = bY
	bZ = bS
q:
	switch bq {
	case 0:
		goto G
	default:
	}
	if bZ != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hM
	Fn2643(m, b+1984, b+1320, 68448, 1341800)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		O = L
		N = K
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dk
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hO
	Fn383(m, b+2368, l1, b+1304, b+1288)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		O = L
		N = K
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	Fn2643(m, b+2352, b+1272, 107944, 1341872)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		O = L
		N = K
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = do
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hU
	Fn1720(m, b+1968, b+1256, b+1240, b+1224, b+1208)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		O = L
		N = K
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hW
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if eU != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = f
	*(*int64)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	Fn2532(m, 42, 67560)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		O = L
		N = K
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = dZ
	m.G0 = b + 4704
	return
c:
	goto J
a:
	f4 = int32(m.ExcTag)
	jM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if f4 == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	return
D:
	bX = 1
	cV = bC
	cW = bD
	d1 = bL
	cX = bE
	v = aZ
	w = a0
	x = a1
	y = a2
	z = a3
	s = a4
	A = a5
	k = a6
	t = a7
	g = a8
	l = a9
	B = ba
	n = bb
	C = bc
	D = bd
	E = be
	F = bf
	G = bg
	H = bh
	I = bi
	J = bj
	i = bk
	o = bl
	p = bm
	u = bn
	r = bM
	d2 = bN
	bY = bo
	goto F
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = js
	Fn2643(m, b+1456, b+1160, 87808, 1343384)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		O = L
		N = K
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dY
	eh = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	if bJ != 7 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(eh) == 0 {
		goto N
	}
M:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ay
	*(*int64)(unsafe.Add(a, uint32(g))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ju
	Fn2643(m, b+1440, b+1144, 4488, 1343456)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		O = L
		N = K
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jw
	fR = *(*int32)(unsafe.Add(a, uint32(i)))
	if fR != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	Fn2532(m, 42, 67560)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		O = L
		N = K
		goto a
	}
	goto d
P:
	*(*int64)(unsafe.Add(a, uint32(A))) = 195
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jq
	Fn1562(m, b+2272, b+88, 92872, b+72, 1342880, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		O = L
		N = K
		goto a
	}
	W = U
	X = d
	Y = c
	au = e
	ay = f
	aU = j
	aV = q
	goto e
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = f
	*(*int64)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	cB = 72
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[63]))))
	bx = cC * 12
	aR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[64])))
	fE = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[65])))
	if uint32(fE) <= uint32(aR) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[64]))) = aR + cD
	fF = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*uint8)(unsafe.Add(a, uint32(fF+int32(uint32(aR)>>4)))) = uint8(cB)
	aH = aR
S:
	aS = u + aH
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aH + 16
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 2
	dJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dJ
	dK = 4639939069214720000
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dK
	cE = b + 504
	aa = *(*float64)(unsafe.Add(a, uint32(cE)))
	dL = *(*int64)(unsafe.Add(a, uint32(cE)+8))
	dM = dL + -1
	if 3 < uint64(dM) {
		goto f
	}
	switch base.I32_wrap_i64(dM) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto T
	}
	dN = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(dN) {
		goto U
	}
	dO = dN
V:
	aT = dO
r:
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[37]))
	cI = fK + aH
	*(*int32)(unsafe.Add(a, uint32(cI))) = 1
	if aT == 0 {
		goto W
	}
	dQ = aT
X:
	*(*int64)(unsafe.Add(a, uint32(cI+fJ)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(aS))) = 1
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dR
	dS = 4639939069214720000
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dS
	dT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dT
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dR
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dT
	Fn798(m, b+1600, b+488, b+472, b+456, b+440)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		O = L
		N = K
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dV
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	Fn1015(m, b+1520, b+424, b+408, b+392, b+376)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		O = L
		N = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jn
	Fn2530(m, b+360)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		O = L
		N = K
		goto a
	}
	goto d
b:
	W = R
	X = S
	Y = T
	au = e
	ay = f
	aU = j
	aV = q
	goto e
s:
	if cA&1024 != 0 {
		goto Q
	}
	R = h
	S = an
	T = c
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	if 9218868437227405311 < base.I64_reinterpret_f64(av)&9223372036854775807 {
		bw = 0
		goto Z
	}
	ef = float64(4.294967296e+09)
	bQ = base.F64_copysign(base.F64_sub(av, base.F64_mul(base.F64_trunc(base.F64_mul(av, float64(2.3283064365386963e-10))), ef)), av)
	if base.F64_lt(bQ, float64(0)) != 0 {
		goto aa
	}
	eg = bQ
ab:
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eg))
Z:
	cA = bw
	an = bw
	goto s
ac:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iy
	dA = *(*int64)(unsafe.Add(a, uint32(x)))
	if 1 < uint64(dA+-1) {
		goto ad
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) == 1 {
		goto t
	}
g:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iK
	dD = *(*int64)(unsafe.Add(a, uint32(w)))
	if 1 < uint64(dD+-1) {
		goto ae
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) != 1 {
		R = h
		S = d
		T = c
		goto b
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iO
	Fn2643(m, b+1712, b+792, 87976, 1342952)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		O = L
		N = K
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iQ
	Fn2643(m, b+1696, b+776, 87856, 1343024)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		O = L
		N = K
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dG
	Fn807(m, b+1680, l1, b+760, b+744)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		O = L
		N = K
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iW
	Fn2643(m, b+2256, b+728, 87976, 1343096)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		O = L
		N = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iY
	Fn2643(m, b+2240, b+712, 30496, 1343168)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		O = L
		N = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i0
	Fn2643(m, b+2224, b+696, 98528, 1343240)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		O = L
		N = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i4
	Fn872(m, b+2416, l1, b+680, b+664)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		O = L
		N = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i6
	fv = Fn2624(m, b+648, 98440, 4)
	a = m.M
	if fv != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	i7 = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[63]))))
	bv = cw * 12
	aP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[64])))
	fw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[65])))
	if uint32(fw) <= uint32(aP) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[64]))) = aP + cx
	fx = *(*int32)(unsafe.Add(a, _consts[66]))
	fy = 72
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(aP)>>4)))) = uint8(fy)
	aG = aP
ah:
	fA = 0
	cy = *(*int32)(unsafe.Add(a, _consts[37]))
	aQ = cy + aG
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = fA
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 4
	cz = aG + 16
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	base.MemoryFill(m, cy+cz, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(C))) = 72
	*(*int32)(unsafe.Add(a, uint32(u+aG))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(aG)
	if i7 != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = f
	*(*int64)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	Fn2532(m, 42, 67560)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		O = L
		N = K
		goto a
	}
	goto d
u:
	ib = *(*int64)(unsafe.Add(a, uint32(l)))
	if ib == 1 {
		co = b + 2416
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	cn = b + 1904
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = id
	Fn1032(m, cn, b+344)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		O = L
		N = K
		goto a
	}
	co = cn
aj:
	ax = *(*float64)(unsafe.Add(a, uint32(co)))
	if base.F64_lt(base.F64_abs(ax), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
	U = h
al:
	if cp&1024 == 0 {
		R = U
		S = d
		T = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ig
	Fn2643(m, b+1888, b+328, 87856, 1342088)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		O = L
		N = K
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	Fn2643(m, b+1872, b+312, 72688, 1342160)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		O = L
		N = K
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	Fn2643(m, b+1856, b+296, 72672, 1342232)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		O = L
		N = K
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = du
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bI = *(*int64)(unsafe.Add(a, uint32(s)))
	e7 = base.B2i32(bI != 1)
	if bI != 1 {
		goto v
	}
	if base.F64_ne(d7, float64(9)) != 0 {
		goto v
	}
	if q == 6 {
		dw = e
		d8 = f
		dx = j
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	e8 = 0
	cq = Fn2512(m, e8, 6)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[37]))
	cr = cq + e9
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(cr))) = t
	dv = 6
	dw = dv
	d8 = base.F64_convert_i32_u(cq)
	dx = dv
am:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ik
	Fn887(m, b+1808, b+280, l1, b+264, b+248, b+232)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		O = L
		N = K
		goto a
	}
	W = U
	X = d
	Y = c
	au = dw
	ay = d8
	aU = dx
	aV = 6
	goto e
G:
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gE
	Fn2643(m, b+2464, b+1080, 87824, 1341368)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		O = L
		N = K
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gG
	if K != 9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gI
	Fn1130(m, b+2176, b+1048)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		O = L
		N = K
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gK
ao:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gS
	Fn2643(m, b+2144, b+1032, 87784, 1341512)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		O = L
		N = K
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gU
	al = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	Z = *(*int64)(unsafe.Add(a, uint32(y)))
	if Z != 1 {
		goto ap
	}
	if base.F64_eq(al, float64(0)) != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	if base.F64_eq(al, float64(11)) != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	if base.F64_eq(al, float64(15)) != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	if base.F64_eq(al, float64(1)) != 0 {
		goto w
	}
	if base.F64_eq(al, float64(3)) != 0 {
		goto u
	}
	if base.F64_eq(al, float64(5)) != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	if base.F64_ne(al, float64(26)) != 0 {
		goto h
	}
	R = h
	S = d
	T = c
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gM
	Fn2643(m, b+2160, b+1064, 32800, 1341440)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		O = L
		N = K
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gO
	goto ao
w:
	hC = *(*int64)(unsafe.Add(a, uint32(l)))
	if hC == 1 {
		cd = b + 2416
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	cc = b + 2048
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hE
	Fn1032(m, cc, b+56)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		O = L
		N = K
		goto a
	}
	cd = cc
aq:
	aw = *(*float64)(unsafe.Add(a, uint32(cd)))
	if base.F64_lt(base.F64_abs(aw), float64(9.223372036854776e+18)) == 0 {
		goto ar
	}
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
	ag = c
as:
	if ce&1024 == 0 {
		R = h
		S = d
		T = ag
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)))
	if eF != 7 {
		goto at
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.I32_trunc_sat_f64_u(kb) == 0 {
		R = h
		S = d
		T = ag
		goto b
	}
at:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bF
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = kc
	*(*int64)(unsafe.Add(a, uint32(s))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hG
	Fn2643(m, b+2032, b+40, 87976, 1341584)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		O = L
		N = K
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hI
	Fn2643(m, b+2016, b+24, 87936, 1341656)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		O = L
		N = K
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hK
	Fn2643(m, b+2000, b+8, 87856, 1341728)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		O = L
		N = K
		goto a
	}
	eJ = 0
	cf = *(*int32)(unsafe.Add(a, _consts[57]))
	cg = cf + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = cg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dh
	eK = *(*int32)(unsafe.Add(a, _consts[58]))
	if cf < eK {
		ck = cg
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	eL = 0
	ch = *(*int32)(unsafe.Add(a, _consts[57]))
	bs = *(*int32)(unsafe.Add(a, _consts[58]))
	if ch <= bs {
		ci = bs
		goto au
	}
	bt = bs
av:
	if bt != 0 {
		goto aw
	}
	aE = 8
ax:
	if aE < ch {
		bt = aE
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = aE
	ci = aE
au:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[59]))
	cj = Fn931(m, eN, ci*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = cj
	if cj != 0 {
		goto ay
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = cY
	cZ = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cZ
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gX
	az = b + 1016
	ao = b + 1000
	et = m.G0
	ab = et - 32
	m.G0 = ab
	c0 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if c0 != cY {
		goto az
	}
	gY = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	jR = *(*float64)(unsafe.Add(a, uint32(az)))
	jS = *(*float64)(unsafe.Add(a, uint32(ao)))
	aJ = base.B2i32(gY == 1) & base.F64_eq(jR, jS)
i:
	m.G0 = ab + 32
	if aJ != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	c1 = 1
	*(*int64)(unsafe.Add(a, uint32(H))) = c1
	c2 = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c2
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g5
	aA = b + 984
	ap = b + 968
	ev = m.G0
	ac = ev - 32
	m.G0 = ac
	c3 = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if c3 != c1 {
		goto aA
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	jV = *(*float64)(unsafe.Add(a, uint32(aA)))
	jW = *(*float64)(unsafe.Add(a, uint32(ap)))
	aK = base.B2i32(g6 == 1) & base.F64_eq(jV, jW)
j:
	m.G0 = ac + 32
	if aK != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(G))) = c4
	c5 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c5
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hd
	aB = b + 952
	aq = b + 936
	ex = m.G0
	ad = ex - 32
	m.G0 = ad
	c6 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if c6 != c4 {
		goto aB
	}
	he = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	jZ = *(*float64)(unsafe.Add(a, uint32(aB)))
	j0 = *(*float64)(unsafe.Add(a, uint32(aq)))
	aL = base.B2i32(he == 1) & base.F64_eq(jZ, j0)
k:
	m.G0 = ad + 32
	if aL != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	c7 = 1
	*(*int64)(unsafe.Add(a, uint32(F))) = c7
	c8 = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c8
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hl
	aC = b + 920
	ar = b + 904
	ez = m.G0
	ae = ez - 32
	m.G0 = ae
	c9 = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if c9 != c7 {
		goto aC
	}
	hm = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	j3 = *(*float64)(unsafe.Add(a, uint32(aC)))
	j4 = *(*float64)(unsafe.Add(a, uint32(ar)))
	aM = base.B2i32(hm == 1) & base.F64_eq(j3, j4)
l:
	m.G0 = ae + 32
	if aM != 0 {
		R = h
		S = d
		T = c
		goto b
	}
	da = 1
	*(*int64)(unsafe.Add(a, uint32(E))) = da
	db = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = db
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ht
	aD = b + 888
	as = b + 872
	eB = m.G0
	af = eB - 32
	m.G0 = af
	dc = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if dc != da {
		goto aD
	}
	hu = *(*int64)(unsafe.Add(a, uint32(as)+8))
	j7 = *(*float64)(unsafe.Add(a, uint32(aD)))
	j8 = *(*float64)(unsafe.Add(a, uint32(as)))
	aN = base.B2i32(hu == 1) & base.F64_eq(j7, j8)
m:
	m.G0 = af + 32
	if aN != 0 {
		goto ac
	}
	hz = *(*int64)(unsafe.Add(a, uint32(l)))
	if hz == 1 {
		cb = b + 2416
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	ca = b + 1632
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hB
	Fn1032(m, ca, b+520)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		O = L
		N = K
		goto a
	}
	cb = ca
aE:
	av = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_lt(base.F64_abs(av), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
	an = d
	goto s
ap:
	am = base.I32_trunc_sat_f64_u(al)
	es = base.B2i32(base.I32_wrap_i64(Z) != 1)
	if base.I32_wrap_i64(Z) != 1 {
		goto aF
	}
	if am == 0 {
		R = h
		S = d
		T = c
		goto b
	}
aF:
	if base.I32_wrap_i64(Z) != 1 {
		goto aG
	}
	if am == 11 {
		R = h
		S = d
		T = c
		goto b
	}
aG:
	if base.I32_wrap_i64(Z) != 1 {
		goto aH
	}
	if am == 15 {
		R = h
		S = d
		T = c
		goto b
	}
aH:
	if base.I32_wrap_i64(Z) != 1 {
		goto aI
	}
	if am == 1 {
		goto w
	}
aI:
	if base.I32_wrap_i64(Z) != 1 {
		goto aJ
	}
	if am == 3 {
		goto u
	}
aJ:
	if base.I32_wrap_i64(Z) != 1 {
		goto aK
	}
	if am == 5 {
		R = h
		S = d
		T = c
		goto b
	}
aK:
	if base.I32_wrap_i64(Z) != 1 {
		goto h
	}
	if am == 26 {
		R = h
		S = d
		T = c
		goto b
	}
	goto h
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	b1 = base.I32_wrap_i64(c0)
	if b1&-129 != 67 {
		goto aL
	}
	if b0&-129 == 67 {
		gZ = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(ab)+24)) = gZ
		g0 = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(ab)+16)) = g0
		g1 = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(ab))) = g1
		g2 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = g2
		eu = Fn2625(m, ab+16, ab)
		a = m.M
		aJ = eu
		goto i
	}
aL:
	if b1 != b0 {
		aJ = 0
		goto i
	}
	jT = *(*float64)(unsafe.Add(a, uint32(az)))
	jU = *(*float64)(unsafe.Add(a, uint32(ao)))
	aJ = base.B2i32(base.I32_trunc_sat_f64_u(jT) == base.I32_trunc_sat_f64_u(jU))
	goto i
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	b3 = base.I32_wrap_i64(c3)
	if b3&-129 != 67 {
		goto aM
	}
	if b2&-129 == 67 {
		g7 = *(*int64)(unsafe.Add(a, uint32(aA)+8))
		*(*int64)(unsafe.Add(a, uint32(ac)+24)) = g7
		g8 = *(*int64)(unsafe.Add(a, uint32(aA)))
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = g8
		g9 = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(ac))) = g9
		ha = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = ha
		ew = Fn2625(m, ac+16, ac)
		a = m.M
		aK = ew
		goto j
	}
aM:
	if b3 != b2 {
		aK = 0
		goto j
	}
	jX = *(*float64)(unsafe.Add(a, uint32(aA)))
	jY = *(*float64)(unsafe.Add(a, uint32(ap)))
	aK = base.B2i32(base.I32_trunc_sat_f64_u(jX) == base.I32_trunc_sat_f64_u(jY))
	goto j
aB:
	b4 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	b5 = base.I32_wrap_i64(c6)
	if b5&-129 != 67 {
		goto aN
	}
	if b4&-129 == 67 {
		hf = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(ad)+24)) = hf
		hg = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(ad)+16)) = hg
		hh = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(ad))) = hh
		hi = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = hi
		ey = Fn2625(m, ad+16, ad)
		a = m.M
		aL = ey
		goto k
	}
aN:
	if b5 != b4 {
		aL = 0
		goto k
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(aB)))
	j2 = *(*float64)(unsafe.Add(a, uint32(aq)))
	aL = base.B2i32(base.I32_trunc_sat_f64_u(j1) == base.I32_trunc_sat_f64_u(j2))
	goto k
aC:
	b6 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	b7 = base.I32_wrap_i64(c9)
	if b7&-129 != 67 {
		goto aO
	}
	if b6&-129 == 67 {
		hn = *(*int64)(unsafe.Add(a, uint32(aC)+8))
		*(*int64)(unsafe.Add(a, uint32(ae)+24)) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(aC)))
		*(*int64)(unsafe.Add(a, uint32(ae)+16)) = ho
		hp = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(ae))) = hp
		hq = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = hq
		eA = Fn2625(m, ae+16, ae)
		a = m.M
		aM = eA
		goto l
	}
aO:
	if b7 != b6 {
		aM = 0
		goto l
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(aC)))
	j6 = *(*float64)(unsafe.Add(a, uint32(ar)))
	aM = base.B2i32(base.I32_trunc_sat_f64_u(j5) == base.I32_trunc_sat_f64_u(j6))
	goto l
aD:
	b8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	b9 = base.I32_wrap_i64(dc)
	if b9&-129 != 67 {
		goto aP
	}
	if b8&-129 == 67 {
		hv = *(*int64)(unsafe.Add(a, uint32(aD)+8))
		*(*int64)(unsafe.Add(a, uint32(af)+24)) = hv
		hw = *(*int64)(unsafe.Add(a, uint32(aD)))
		*(*int64)(unsafe.Add(a, uint32(af)+16)) = hw
		hx = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(af))) = hx
		hy = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = hy
		eC = Fn2625(m, af+16, af)
		a = m.M
		aN = eC
		goto m
	}
aP:
	if b9 != b8 {
		aN = 0
		goto m
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(aD)))
	ka = *(*float64)(unsafe.Add(a, uint32(as)))
	aN = base.B2i32(base.I32_trunc_sat_f64_u(j9) == base.I32_trunc_sat_f64_u(ka))
	goto m
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	if 9218868437227405311 < base.I64_reinterpret_f64(aw)&9223372036854775807 {
		br = 0
		goto aQ
	}
	d3 = float64(4.294967296e+09)
	bO = base.F64_copysign(base.F64_sub(aw, base.F64_mul(base.F64_trunc(base.F64_mul(aw, float64(2.3283064365386963e-10))), d3)), aw)
	if base.F64_lt(bO, float64(0)) != 0 {
		goto aR
	}
	d4 = bO
aS:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d4))
aQ:
	ce = br
	ag = br
	goto as
aR:
	d4 = base.F64_add(bO, d3)
	goto aS
x:
	eP = *(*int32)(unsafe.Add(a, _consts[59]))
	cl = eP + ck*164 + -164
	cm = b + 1404
	if cm == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	bq = 1
	c = ag
	bZ = 0
	goto q
ay:
	eO = *(*int32)(unsafe.Add(a, _consts[57]))
	ck = eO
	goto x
aw:
	aE = bt << 1
	goto ax
aT:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = e0 + -1
	h3 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h3
	h4 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h6
	Fn2643(m, b+1936, b+1384, 4488, 1342016)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		O = L
		N = K
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dp
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ia
	Fn731(m, b+1920, l1, b+1368, b+1352, b+1336)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		O = L
		N = K
		goto a
	}
	R = h
	S = d
	T = c
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h0
	Fn1562(m, b+1952, b+1192, 99056, b+1176, 1341944, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		O = L
		N = K
		goto a
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = eY + -1
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h2
	R = h
	S = d
	T = c
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	if 9218868437227405311 < base.I64_reinterpret_f64(ax)&9223372036854775807 {
		bu = 0
		goto aU
	}
	d5 = float64(4.294967296e+09)
	bP = base.F64_copysign(base.F64_sub(ax, base.F64_mul(base.F64_trunc(base.F64_mul(ax, float64(2.3283064365386963e-10))), d5)), ax)
	if base.F64_lt(bP, float64(0)) != 0 {
		goto aV
	}
	d6 = bP
aW:
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d6))
aU:
	cp = bu
	U = bu
	goto al
aV:
	d6 = base.F64_add(bP, d5)
	goto aW
v:
	if bI != 1 {
		R = U
		S = d
		T = c
		goto b
	}
	if base.F64_ne(d7, float64(1)) != 0 {
		R = U
		S = d
		T = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	il = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = im
	Fn2643(m, b+2288, b+216, 94288, 1342808)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		O = L
		N = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	in = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = io
	fc = Fn2624(m, b+200, 107976, 4)
	a = m.M
	if fc != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iq
	fd = Fn2624(m, b+184, 97000, 4)
	a = m.M
	if fd != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = is
	fe = Fn2624(m, b+168, 107984, 4)
	a = m.M
	if fe == 0 {
		goto aX
	}
y:
	if j == 6 {
		dy = e
		d9 = f
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	ff = 0
	cs = Fn2512(m, ff, 6)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, _consts[37]))
	ct = cs + fg
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ct))) = t
	dy = 6
	d9 = base.F64_convert_i32_u(cs)
aY:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	it = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iw
	Fn887(m, b+1760, b+152, l1, b+136, b+120, b+104)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		O = L
		N = K
		goto a
	}
	dz = 6
	W = U
	X = d
	Y = c
	au = dy
	ay = d9
	aU = dz
	aV = dz
	goto e
aX:
	fi = *(*int32)(unsafe.Add(a, uint32(k)))
	if fi != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = f
	*(*int64)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	Fn2532(m, 42, 67560)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		O = L
		N = K
		goto a
	}
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(D))) = 7
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iD
	aF = b + 840
	at = b + 824
	fl = m.G0
	ah = fl - 32
	m.G0 = ah
	dC = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if dC != 1 {
		goto aZ
	}
	iE = *(*int64)(unsafe.Add(a, uint32(at)+8))
	kd = *(*float64)(unsafe.Add(a, uint32(aF)))
	ke = *(*float64)(unsafe.Add(a, uint32(at)))
	aO = base.B2i32(iE == 1) & base.F64_eq(kd, ke)
n:
	m.G0 = ah + 32
	*(*int64)(unsafe.Add(a, uint32(n))) = 2
	if aO != 0 {
		goto a0
	}
	ec = float64(1)
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = ec
	goto g
ad:
	if dA == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iA
	fk = Fn2518(m, b+856)
	a = m.M
	if fk == 0 {
		goto g
	}
	goto t
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(at)+8))
	cv = base.I32_wrap_i64(dC)
	if cv&-129 != 67 {
		goto a2
	}
	if cu&-129 == 67 {
		iF = *(*int64)(unsafe.Add(a, uint32(aF)+8))
		*(*int64)(unsafe.Add(a, uint32(ah)+24)) = iF
		iG = *(*int64)(unsafe.Add(a, uint32(aF)))
		*(*int64)(unsafe.Add(a, uint32(ah)+16)) = iG
		iH = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(ah))) = iH
		iI = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = iI
		fm = Fn2625(m, ah+16, ah)
		a = m.M
		aO = fm
		goto n
	}
a2:
	if cv != cu {
		aO = 0
		goto n
	}
	kf = *(*float64)(unsafe.Add(a, uint32(aF)))
	kg = *(*float64)(unsafe.Add(a, uint32(at)))
	aO = base.B2i32(base.I32_trunc_sat_f64_u(kf) == base.I32_trunc_sat_f64_u(kg))
	goto n
a0:
	ec = float64(0)
	goto a1
ae:
	if dD == 0 {
		R = h
		S = d
		T = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iM
	fn = Fn2518(m, b+808)
	a = m.M
	if fn == 0 {
		R = h
		S = d
		T = c
		goto b
	}
	goto af
ag:
	fz = Fn2534(m, cx, 72)
	a = m.M
	aG = fz
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jb
	Fn1562(m, b+2192, b+632, 87936, b+616, 1343312, 1)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		O = L
		N = K
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 2
	dI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	Fn875(m, b+1664, l1, b+600, b+584, b+568, b+552, b+536)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		O = L
		N = K
		goto a
	}
	R = h
	S = d
	T = c
	goto b
aa:
	eg = base.F64_add(bQ, ef)
	goto ab
R:
	fG = Fn2534(m, cD, cB)
	a = m.M
	aH = fG
	goto S
f:
	aT = dL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto r
T:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto f
	}
a3:
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	cH = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
a4:
	aT = base.I64_extend_i32_u(cH) | -2212217395085312
	goto r
U:
	dO = 9221120237041090560
	goto V
z:
	fH = 0
	cF = Fn2512(m, fH, 4)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, _consts[37]))
	by = cF + fI
	dP = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(by))) = base.F64_lt(aa, float64(0))
	if uint64(dP) < 4294967296 {
		goto a5
	}
	cG = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cG
	cH = cF
	goto a4
a5:
	cG = 1
	goto a6
W:
	dQ = -2243003720663040
	goto X
N:
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jG
	Fn2643(m, b+1408, b+1096, 4488, 1343600)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		O = L
		N = K
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jI
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(p))) = kh
	jJ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(jJ)
	fZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(fZ) < 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	f0 = 0
	cM = *(*int32)(unsafe.Add(a, _consts[42]))
	if cM == f0 {
		goto o
	}
	if uint32(l1) < uint32(cM) {
		goto a7
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[43]))
	cN = int32(uint32(l1) >> 5)
	cO = f1 + cN&134217472 + cN&224
	jK = *(*int64)(unsafe.Add(a, uint32(cO)))
	jL = *(*int64)(unsafe.Add(a, uint32(cO)+16))
	if jK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(jL^-1) == 0 {
		goto o
	}
a7:
	f2 = *(*int32)(unsafe.Add(a, _consts[44]))
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(f2+int32(uint32(l1)>>9)))) = uint8(f3)
o:
	ei = *(*float64)(unsafe.Add(a, uint32(p)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if cP != 7 {
		goto a8
	}
	if base.I32_trunc_sat_f64_u(ei) == 0 {
		goto a9
	}
a8:
	bq = 0
	h = W
	d = X
	c = Y
	j = aU
	q = aV
	f = ay
	e = au
	L = ei
	K = cP
	goto q
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jA
	Fn1562(m, b+1424, b+1128, 4488, b+1112, 1343528, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		O = L
		N = K
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jC
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = r
	*(*float64)(unsafe.Add(a, uint32(p))) = eh
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bJ)
	if uint32(base.I32_wrap_i64(bJ)) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = r
	fU = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[42]))
	if cJ == fU {
		goto A
	}
	if uint32(l1) < uint32(cJ) {
		goto ba
	}
	fV = *(*int32)(unsafe.Add(a, _consts[43]))
	cK = int32(uint32(l1) >> 5)
	cL = fV + cK&134217472 + cK&224
	jD = *(*int64)(unsafe.Add(a, uint32(cL)))
	jE = *(*int64)(unsafe.Add(a, uint32(cL)+16))
	if jD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(jE^-1) == 0 {
		goto A
	}
ba:
	fW = *(*int32)(unsafe.Add(a, _consts[44]))
	fX = 1
	*(*uint8)(unsafe.Add(a, uint32(fW+int32(uint32(l1)>>9)))) = uint8(fX)
A:
	goto c
a9:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ay
	*(*int64)(unsafe.Add(a, uint32(g))) = au
	goto c
K:
	cQ = int32(jM)
	m.G0 = b
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = b + 1404
	cT = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if cT == 0 {
		goto B
	}
	if cS == 0 {
		goto B
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if f5 == cS {
		goto bb
	}
	bA = 0
bc:
	if bA != 0 {
		ki = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		f6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
		f7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
		f8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
		f9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
		ga = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
		gb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
		gc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
		gd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
		ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
		gf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
		gg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
		gh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
		gi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
		gj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
		gk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
		gl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
		gm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
		gn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
		gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
		gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
		gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
		gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
		gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
		gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
		gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
		jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
		kj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
		jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
		jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
		gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
		gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
		gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
		bR = bA
		aW = gx
		aX = gy
		aY = gw
		bC = jP
		bD = jO
		bL = kj
		bE = jN
		aZ = gv
		a0 = gu
		a1 = gt
		a2 = gs
		a3 = gr
		a4 = gq
		a5 = gp
		a6 = gn
		a7 = gm
		a8 = gl
		a9 = gk
		ba = gj
		bb = gh
		bc = gi
		bd = gg
		be = gf
		bf = ge
		bg = gd
		bh = gc
		bi = gb
		bj = ga
		bk = f9
		bl = f8
		bm = f7
		bn = f6
		bM = ki
		bN = O
		bo = N
		bS = cR
		goto C
	}
	Fn21(m, bz, cR)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = cT
	goto bc
}
func Fn1334(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2486(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
