package p16

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p15"
	"unsafe"
)

func Fn151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) {
	a := m.M
	var mt, b, mu, mv, mw, mx, my, mz, cL, cM, cN, aW, mA, cO, cP, cQ int32
	var mB, cR, cS, cT, cU, mC, mD, am, cV, cW, aX, av, mE, mF, mG, mH int32
	var as, mI, cX, aw, cY, e, mJ, cZ, mK, c0, c1, aY, ax, mL, mM, mN int32
	var mO, ay, mP, mQ, az, c2, c3, c4, g, mR, mS, mT, c5, mU, mV, al int32
	var mW, at, aZ, c6, a0, mX, mY, mZ, a1, a2, a3, m0, m1, c7, c8, m2 int32
	var m3, m4, c9, m5, da, db, m6, m7, m8, m9, na, nb, a4, nc, dc, nd int32
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, dd, de, df, a5, aA int32
	var np, nq, nr, aB, a6, ns, nt, nu, nv, nw, dg, dh, nx, ny, nz, di int32
	var nA, dj, dk, nB, nC, nD, dl, nE, nF, dm, nG, dn, do, nH, nI, nJ int32
	var nK, nL, dp, nM, a7, dq, dr, nN, ds, nO, a8, dt, du, nP, dv, nQ int32
	var a9, dw, dx, nR, dy, nS, ba, dz, dA, nT, dB, nU, bb, dC, dD, nV int32
	var dE, nW, bc, dF, dG, nX, dH, nY, bd, dI, dJ, nZ, dK, n0, be, dL int32
	var dM, n1, dN, n2, bf, dO, dP, n3, dQ, n4, bg, dR, dS, n5, dT, n6 int32
	var bh, dU, dV, n7, dW, n8, bi, dX, dY, n9, dZ, oa, bj, d0, d1, ob int32
	var d2, oc, bk, d3, d4, od, oe, of, d5, og, bl, d6, d7, oh, d8, oi int32
	var bm, d9, ea, oj, eb, ok, bn, ec, ed, ol, ee, om, bo, ef, eg, on int32
	var eh, oo, bp, ei, ej, op, ek, oq, bq, el, em, or, en, os, br, eo int32
	var ep, ot, eq, ou, bs, er, es, ov, et, ow, bt, eu, ev, ox, ew, oy int32
	var bu, ex, ey, oz, ez, oA, bv, eA, eB, oB, eC, oC, bw, eD, eE, oD int32
	var eF, oE, bx, eG, eH, oF, eI, oG, by, eJ, eK, oH, eL, eM, eN, bz int32
	var aC, oI, oJ, oK, f, ao, eO, oL, eP, oM, bA, eQ, eR, oN, oO, eS int32
	var eT, oP, eU, oQ, bB, eV, eW, oR, eX, eY, oS, eZ, oT, bC, e0, e1 int32
	var oU, e2, e3, oV, e4, oW, bD, e5, e6, oX, e7, e8, oY, e9, oZ, bE int32
	var fa, fb, o0, fc, fd, o1, fe, o2, bF, ff, fg, o3, fh, fi, o4, fj int32
	var o5, bG, fk, fl, o6, fm, fn, o7, fo, o8, bH, fp, fq, o9, fr, fs int32
	var pa, ft, pb, bI, fu, fv, pc, fw, fx, pd, fy, pe, bJ, fz, fA, pf int32
	var fB, fC, pg, fD, ph, bK, fE, fF, pi, fG, fH, pj, fI, pk, bL, fJ int32
	var fK, pl, fL, fM, pm, fN, pn, bM, fO, fP, po, fQ, fR, pp, fS, pq int32
	var bN, fT, fU, pr, fV, ps, pt, pu, fW, pv, pw, bO, px, py, pz, fX int32
	var fY, pA, fZ, pB, bP, f0, f1, pC, f2, pD, bQ, f3, f4, pE, f5, pF int32
	var bR, f6, f7, pG, f8, pH, bS, f9, ga, pI, gb, pJ, bT, gc, gd, pK int32
	var ge, pL, bU, gf, gg, pM, gh, pN, bV, gi, gj, pO, gk, pP, bW, gl int32
	var gm, pQ, gn, pR, bX, gp, gq, pS, gr, pT, bY, gs, gt, pU, gu, pV int32
	var bZ, gv, gw, pW, gx, pX, b0, gy, gz, pY, pZ int32
	var d, p0, p1, gA, gB, p2, p3, p4, p5, p6, p7, h, p8, p9, gC, qa int64
	var qb, qc, qd, au, gD, gE, qe, gF, qf, qg, qh, qi, qj, qk, ql, qm int64
	var qn, qo, qp, qq, qr, qs, qt, qu, qv, gG, qw, qx, qy, qz, gH, gI int64
	var aD, gJ, qA, qB, qC, qD, qE, qF, gK, gL, gM, qG, gN, gO, qH, qI int64
	var gP, qJ, qK, gQ, qL, qM, gR, gS, qN, qO, qP, qQ, qR, qS, qT, qU int64
	var qV, qW, qX, qY, qZ, q0, q1, q2, gT, q3, q4, q5, q6, q7, q8, q9 int64
	var ra, rb, rc, rd, re, rf, gU, rg, rh, ri, gV, gW, rj, rk, gX, gY int64
	var rl, rm, gZ, g0, rn, ro, rp, rq, g1, g2, g3, aE, rr, rs, rt, ru int64
	var rv, rw, rx, ry, rz, rA, g4, g5, g6, aF, rB, rC, rD, rE, rF, rG int64
	var g7, rH, rI, rJ, g8, rK, rL, rM, rN, rO, rP, rQ, g9, rR, rS, ha int64
	var rT, rU, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, b1, hl, hm, hn int64
	var ho, hp, b2, hq, hr, hs, ht, b3, hu, hv, hw, hx, hy, b4, hz, hA int64
	var hB, hC, hD, b5, hE, hF, hG, hH, hI, b6, hJ, hK, hL, hM, hN, b7 int64
	var hO, hP, hQ, hR, hS, b8, hT, hU, hV, hW, hX, b9, hY, hZ, h0, h1 int64
	var h2, ca, h3, h4, h5, h6, h7, cb, h8, h9, ia, ib, ic, cc, id, ie int64
	var ig, ih, ii, cd, ij, ik, il, im, in, ce, rV, rW, rX, rY, rZ, r0 int64
	var r1, r2, r3, r4, r5, r6, io, ip, iq, ir, is, it, cf, iu, iv, iw int64
	var ix, iy, cg, iz, iA, iB, iC, ch, iD, iE, iF, iG, iH, ci, iI, iJ int64
	var iK, iL, iM, cj, iN, iO, iP, iQ, iR, ck, iS, iT, iU, iV, iW, cl int64
	var iX, iY, iZ, i0, i1, cm, i2, i3, i4, i5, i6, cn, i7, i8, i9, ja int64
	var jb, co, jc, jd, je, jf, jg, cp, jh, ji, jj, jk, jl, cq, jm, jn int64
	var jo, jp, jq, cr, jr, js, jt, ju, jv, cs, r7, r8, r9, sa, sb, sc int64
	var sd, se, sf, sg, jw, jx, jy, jz, jA, aG, jB, sh, si, jC, jD, jE int64
	var jF, jG, aH, jH, sj, sk, jI, jJ, jK, jL, jM, aI, jN, sl, sm, jO int64
	var jP, jQ, jR, jS, aJ, jT, sn, so, jU, jV, jW, jX, jY, aK, jZ, sp int64
	var sq, j0, j1, j2, j3, j4, aL, j5, sr, ss, j6, j7, j8, j9, ka, aM int64
	var kb, st, su, kc, kd, ke, kf, kg, aN, kh, sv, sw, ki, kj, kk, kl int64
	var km, aO, kn, sx, sy, ko, kp, kq, kr, ks, aP, kt, sz, sA, ku, kv int64
	var kw, kx, ky, aQ, kz, sB, sC, kA, kB, kC, kD, kE, aR, kF, sD, sE int64
	var kG, kH, kI, kJ, kK, aS, kL, sF, sG, kM, kN, kO, kP, kQ, aT, kR int64
	var kS, kT, kU, sH, sI, sJ, sK, sL, sM, sN, aU, sO, sP, sQ, sR, sS int64
	var sT, sU, sV, sW, sX, sY, sZ, s0, s1, kV, s2, s3, kW, s4, s5, s6 int64
	var s7, s8, s9, ta, tb, tc, kX, aV, td, kY, kZ, k0, k1, k2, ct, k3 int64
	var k4, k5, k6, k7, cu, k8, k9, la, lb, cv, lc, ld, le, lf, lg, cw int64
	var lh, li, lj, lk, ll, cx, lm, ln, lo, lp, lq, cy, lr, ls, lt, lu int64
	var lv, cz, lw, lx, ly, lz, lA, cA, lB, lC, lD, lE, lF, cB, lG, lH int64
	var lI, lJ, lK, cC, lL, lM, lN, lO, lP, cD, lQ, lR, lS, lT, lU, cE int64
	var te, tf, tg, th, ti, tj, tk, tl, lV int64
	var ap, lW, cF, lX, c, aq, lY, cG, lZ, ar, ma, cH, mb, i, mc, tm float64
	var tn, to, tp, tq, tr, ts, md, me, tt, j, mf, cI, mg, mh, tu, tv float64
	var mi, tw, tx, an, mj, cJ, mk, ml, ty, tz, mm, tA, mn, cK, tB, tC float64
	var mo, mp, k, l, n, o, p, q, r, s, t, u, v, w, x, y float64
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P float64
	var Q, R, S, T, U, V, W, X, Y, Z, mq, mr, ms, tD, aa, ab float64
	var ac, ad, ae, af, ag, ah, ai, aj, ak float64
	mt = m.G0
	b = mt - 4464
	m.G0 = b
	if 33030144 <= uint32(b+2416) {
		goto ai
	}
	mu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(mu-(b+2416)) < 131073 {
		goto ai
	}
	Fn937(m, b+2416)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
ai:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	p0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = p1
	mw = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if mw == 0 {
		goto ce
	}
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gA
	gB = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gB
	p2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gA
	Fn1565(m, b+2384, b+1504, 90344, b+1488, 1320200, 1)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = p5
	Fn2649(m, b+2400, b+1472, 87808, 1320272)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = p7
	h = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if h == 1 {
		cL = l9
		goto cf
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = p9
	Fn1035(m, b+2112, b+1456)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	cL = b + 2112
cf:
	ap = *(*float64)(unsafe.Add(a, uint32(cL)))
	if base.F64_lt(base.F64_abs(ap), float64(9.223372036854776e+18)) == 0 {
		goto cg
	}
	cN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 2
	c = *(*float64)(unsafe.Add(a, uint32(l9)))
	aW = base.B2i32(h == 1) & base.F64_eq(c, base.F64_convert_i32_u(cN&335544064))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aW)
	*(*int64)(unsafe.Add(a, uint32(l15)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l15))) = 0
	if aW != 0 {
		goto c
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if gC == 1 {
		cO = b + 2368
		goto ci
	}
	qa = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = qb
	Fn1035(m, b+2112, b+1440)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	cO = b + 2112
ci:
	aq = *(*float64)(unsafe.Add(a, uint32(cO)))
	if base.F64_lt(base.F64_abs(aq), float64(9.223372036854776e+18)) == 0 {
		goto cj
	}
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
ck:
	if cQ&8192 != 0 {
		goto c
	}
	if gC == 1 {
		cR = b + 2368
		goto cl
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = qd
	Fn1035(m, b+2112, b+1424)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	cR = b + 2112
cl:
	ar = *(*float64)(unsafe.Add(a, uint32(cR)))
	if base.F64_lt(base.F64_abs(ar), float64(9.223372036854776e+18)) == 0 {
		goto cm
	}
	cT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
cn:
	cU = 16785408
	if cT&cU == cU {
		goto c
	}
	mC = *(*int32)(unsafe.Add(a, _consts[1]))
	ms = base.F64_convert_i32_u(l1)
	fX = mC
co:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = ms
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aV
	fY = fX + l1
	td = int64(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = td
	tD = *(*float64)(unsafe.Add(a, uint32(fY)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = tD
	aa = *(*float64)(unsafe.Add(a, uint32(l4)))
	kY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kZ = kY + -1
	if 3 < uint64(kZ) {
		goto d
	}
	switch base.I32_wrap_i64(kZ) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto cp
	}
	k0 = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(k0) {
		goto cq
	}
	k1 = k0
cr:
	ct = k1
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ct
	ab = *(*float64)(unsafe.Add(a, uint32(l5)))
	k3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	k4 = k3 + -1
	if 3 < uint64(k4) {
		goto e
	}
	switch base.I32_wrap_i64(k4) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto cs
	}
	k5 = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(k5) {
		goto ct
	}
	k6 = k5
cu:
	cu = k6
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cu
	k8 = h + -1
	if 3 < uint64(k8) {
		goto f
	}
	switch base.I32_wrap_i64(k8) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto cv
	}
	k9 = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(k9) {
		goto cw
	}
	la = k9
cx:
	cv = la
al:
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cv
	ac = *(*float64)(unsafe.Add(a, uint32(l6)))
	lc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ld = lc + -1
	if 3 < uint64(ld) {
		goto g
	}
	switch base.I32_wrap_i64(ld) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto cy
	}
	le = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(le) {
		goto cz
	}
	lf = le
cA:
	cw = lf
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cw
	ad = *(*float64)(unsafe.Add(a, uint32(l7)))
	lh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	li = lh + -1
	if 3 < uint64(li) {
		goto h
	}
	switch base.I32_wrap_i64(li) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto cB
	}
	lj = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(lj) {
		goto cC
	}
	lk = lj
cD:
	cx = lk
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cx
	ae = *(*float64)(unsafe.Add(a, uint32(l8)))
	lm = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	ln = lm + -1
	if 3 < uint64(ln) {
		goto i
	}
	switch base.I32_wrap_i64(ln) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto cE
	}
	lo = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(lo) {
		goto cF
	}
	lp = lo
cG:
	cy = lp
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cy
	af = *(*float64)(unsafe.Add(a, uint32(l10)))
	lr = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	ls = lr + -1
	if 3 < uint64(ls) {
		goto j
	}
	switch base.I32_wrap_i64(ls) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto cH
	}
	lt = base.I64_reinterpret_f64(af)
	if 18444492273895866367 < uint64(lt) {
		goto cI
	}
	lu = lt
cJ:
	cz = lu
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cz
	ag = *(*float64)(unsafe.Add(a, uint32(l11)))
	lw = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	lx = lw + -1
	if 3 < uint64(lx) {
		goto k
	}
	switch base.I32_wrap_i64(lx) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto cK
	}
	ly = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(ly) {
		goto cL
	}
	lz = ly
cM:
	cA = lz
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cA
	ah = *(*float64)(unsafe.Add(a, uint32(l12)))
	lB = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	lC = lB + -1
	if 3 < uint64(lC) {
		goto l
	}
	switch base.I32_wrap_i64(lC) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto cN
	}
	lD = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(lD) {
		goto cO
	}
	lE = lD
cP:
	cB = lE
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cB
	ai = *(*float64)(unsafe.Add(a, uint32(l13)))
	lG = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	lH = lG + -1
	if 3 < uint64(lH) {
		goto m
	}
	switch base.I32_wrap_i64(lH) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto cQ
	}
	lI = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(lI) {
		goto cR
	}
	lJ = lI
cS:
	cC = lJ
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cC
	aj = *(*float64)(unsafe.Add(a, uint32(l14)))
	lL = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	lM = lL + -1
	if 3 < uint64(lM) {
		goto n
	}
	switch base.I32_wrap_i64(lM) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto cT
	}
	lN = base.I64_reinterpret_f64(aj)
	if 18444492273895866367 < uint64(lN) {
		goto cU
	}
	lO = lN
cV:
	cD = lO
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cD
	ak = *(*float64)(unsafe.Add(a, uint32(l15)))
	lQ = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	lR = lQ + -1
	if 3 < uint64(lR) {
		goto o
	}
	switch base.I32_wrap_i64(lR) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cW
	}
	lS = base.I64_reinterpret_f64(ak)
	if 18444492273895866367 < uint64(lS) {
		goto cX
	}
	lT = lS
cY:
	cE = lT
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cE
	te = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b))) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = tj
	Fn1752(m, b+2112, b+32, b+16, b, 12, b+1520)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pZ == 0 {
		goto cZ
	}
	tk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tl
p:
	m.G0 = b + 4464
	return
a:
	return
b:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto c0
	}
	dh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
c1:
	if h != 1 {
		goto av
	}
	if base.F64_ne(c, base.F64_convert_i32_u(dh&62914560)) != 0 {
		goto av
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = i
	g1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g1
	mh = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	g2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g1
	tu = *(*float64)(unsafe.Add(a, uint32(e)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = tu
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g2
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = mh
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g3
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g3
	rr = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = rr
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aE
	Fn1727(m, b+2112, b+800, b+784)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = rt
	if g2 == 1 {
		mi = mh
		goto c2
	}
	ru = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rv
	Fn1035(m, b+2112, b+768)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	tv = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	mi = tv
c2:
	rw = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if rw == 1 {
		di = b + 2256
		goto c3
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ry
	Fn1035(m, b+2016, b+752)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	di = b + 2016
c3:
	tw = *(*float64)(unsafe.Add(a, uint32(di)))
	cK = base.F64_sub(mi, tw)
aw:
	g7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g7
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cK
	rH = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rJ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g7
	Fn152(m, b+2112, l1, b+656, b+640)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g8
	rK = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = rK
	if base.I32_wrap_i64(g8) != 7 {
		goto c4
	}
	tB = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(tB) == 0 {
		ms = i
		fX = am
		goto co
	}
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = c
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto q
	}
	nF = 0
	dm = *(*int32)(unsafe.Add(a, _consts[8]))
	if dm == nF {
		goto q
	}
	if uint32(l1) < uint32(dm) {
		goto c5
	}
	nG = *(*int32)(unsafe.Add(a, _consts[9]))
	dn = int32(uint32(l1) >> 5)
	do = nG + dn&134217472 + dn&224
	rL = *(*int64)(unsafe.Add(a, uint32(do)))
	rM = *(*int64)(unsafe.Add(a, uint32(do)+16))
	if rL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(rM^-1) == 0 {
		goto q
	}
c5:
	nH = *(*int32)(unsafe.Add(a, _consts[10]))
	nI = 1
	*(*uint8)(unsafe.Add(a, uint32(nH+int32(uint32(l1)>>9)))) = uint8(nI)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	rN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = rQ
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g9
	tC = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = tC
	if g9 != 6 {
		goto c6
	}
	rR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = rS
	Fn1541(m, b+1984, b+560)
	a = m.M
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(ha+-1) {
		goto c7
	}
	mo = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	mp = float64(0)
	if base.F64_gt(mo, mp)|base.F64_lt(mo, mp) == 1 {
		goto ax
	}
ay:
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	eM = 72
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(eL<<1)+uint32(_consts[12]))))
	bz = eL * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[13])))
	oI = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[14])))
	if uint32(oI) <= uint32(aC) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[13]))) = aC + eN
	oJ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(oJ+int32(uint32(aC)>>4)))) = uint8(eM)
	f = aC
c9:
	ao = am + f
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 15
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	sf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sg
	eO = b + 464
	L = *(*float64)(unsafe.Add(a, uint32(eO)))
	jw = *(*int64)(unsafe.Add(a, uint32(eO)+8))
	jx = jw + -1
	if 3 < uint64(jx) {
		goto r
	}
	switch base.I32_wrap_i64(jx) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto da
	}
	jy = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(jy) {
		goto db
	}
	jz = jy
dc:
	aG = jz
az:
	oN = 0
	oO = *(*int32)(unsafe.Add(a, _consts[1]))
	eS = oO + f
	*(*int32)(unsafe.Add(a, uint32(eS))) = 1
	if aG == 0 {
		goto dd
	}
	jB = aG
de:
	*(*int64)(unsafe.Add(a, uint32(eS+oN)+16)) = jB
	sh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = si
	eT = b + 448
	N = *(*float64)(unsafe.Add(a, uint32(eT)))
	jC = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	jD = jC + -1
	if 3 < uint64(jD) {
		goto s
	}
	switch base.I32_wrap_i64(jD) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto df
	}
	jE = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(jE) {
		goto dg
	}
	jF = jE
dh:
	aH = jF
aA:
	oR = *(*int32)(unsafe.Add(a, _consts[1]))
	eX = oR + f
	*(*int32)(unsafe.Add(a, uint32(eX))) = 2
	if aH == 0 {
		goto di
	}
	jH = aH
dj:
	*(*int64)(unsafe.Add(a, uint32(eX+8)+16)) = jH
	sj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = sk
	eY = b + 432
	O = *(*float64)(unsafe.Add(a, uint32(eY)))
	jI = *(*int64)(unsafe.Add(a, uint32(eY)+8))
	jJ = jI + -1
	if 3 < uint64(jJ) {
		goto t
	}
	switch base.I32_wrap_i64(jJ) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto dk
	}
	jK = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(jK) {
		goto dl
	}
	jL = jK
dm:
	aI = jL
aB:
	oU = *(*int32)(unsafe.Add(a, _consts[1]))
	e2 = oU + f
	*(*int32)(unsafe.Add(a, uint32(e2))) = 3
	if aI == 0 {
		goto dn
	}
	jN = aI
do:
	*(*int64)(unsafe.Add(a, uint32(e2+16)+16)) = jN
	sl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sm
	e3 = b + 416
	P = *(*float64)(unsafe.Add(a, uint32(e3)))
	jO = *(*int64)(unsafe.Add(a, uint32(e3)+8))
	jP = jO + -1
	if 3 < uint64(jP) {
		goto u
	}
	switch base.I32_wrap_i64(jP) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto dp
	}
	jQ = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(jQ) {
		goto dq
	}
	jR = jQ
dr:
	aJ = jR
aC:
	oX = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = oX + f
	*(*int32)(unsafe.Add(a, uint32(e7))) = 4
	if aJ == 0 {
		goto ds
	}
	jT = aJ
dt:
	*(*int64)(unsafe.Add(a, uint32(e7+24)+16)) = jT
	sn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = so
	e8 = b + 400
	Q = *(*float64)(unsafe.Add(a, uint32(e8)))
	jU = *(*int64)(unsafe.Add(a, uint32(e8)+8))
	jV = jU + -1
	if 3 < uint64(jV) {
		goto v
	}
	switch base.I32_wrap_i64(jV) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto du
	}
	jW = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(jW) {
		goto dv
	}
	jX = jW
dw:
	aK = jX
aD:
	o0 = *(*int32)(unsafe.Add(a, _consts[1]))
	fc = o0 + f
	*(*int32)(unsafe.Add(a, uint32(fc))) = 5
	if aK == 0 {
		goto dx
	}
	jZ = aK
dy:
	*(*int64)(unsafe.Add(a, uint32(fc+32)+16)) = jZ
	sp = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sq
	fd = b + 384
	R = *(*float64)(unsafe.Add(a, uint32(fd)))
	j0 = *(*int64)(unsafe.Add(a, uint32(fd)+8))
	j1 = j0 + -1
	if 3 < uint64(j1) {
		goto w
	}
	switch base.I32_wrap_i64(j1) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto dz
	}
	j2 = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(j2) {
		goto dA
	}
	j3 = j2
dB:
	aL = j3
aE:
	o3 = *(*int32)(unsafe.Add(a, _consts[1]))
	fh = o3 + f
	*(*int32)(unsafe.Add(a, uint32(fh))) = 6
	if aL == 0 {
		goto dC
	}
	j5 = aL
dD:
	*(*int64)(unsafe.Add(a, uint32(fh+40)+16)) = j5
	sr = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ss
	fi = b + 368
	S = *(*float64)(unsafe.Add(a, uint32(fi)))
	j6 = *(*int64)(unsafe.Add(a, uint32(fi)+8))
	j7 = j6 + -1
	if 3 < uint64(j7) {
		goto x
	}
	switch base.I32_wrap_i64(j7) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto dE
	}
	j8 = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(j8) {
		goto dF
	}
	j9 = j8
dG:
	aM = j9
aF:
	o6 = *(*int32)(unsafe.Add(a, _consts[1]))
	fm = o6 + f
	*(*int32)(unsafe.Add(a, uint32(fm))) = 7
	if aM == 0 {
		goto dH
	}
	kb = aM
dI:
	*(*int64)(unsafe.Add(a, uint32(fm+48)+16)) = kb
	st = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = st
	su = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = su
	fn = b + 352
	T = *(*float64)(unsafe.Add(a, uint32(fn)))
	kc = *(*int64)(unsafe.Add(a, uint32(fn)+8))
	kd = kc + -1
	if 3 < uint64(kd) {
		goto y
	}
	switch base.I32_wrap_i64(kd) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto dJ
	}
	ke = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(ke) {
		goto dK
	}
	kf = ke
dL:
	aN = kf
aG:
	o9 = *(*int32)(unsafe.Add(a, _consts[1]))
	fr = o9 + f
	*(*int32)(unsafe.Add(a, uint32(fr))) = 8
	if aN == 0 {
		goto dM
	}
	kh = aN
dN:
	*(*int64)(unsafe.Add(a, uint32(fr+56)+16)) = kh
	sv = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sw
	fs = b + 336
	U = *(*float64)(unsafe.Add(a, uint32(fs)))
	ki = *(*int64)(unsafe.Add(a, uint32(fs)+8))
	kj = ki + -1
	if 3 < uint64(kj) {
		goto z
	}
	switch base.I32_wrap_i64(kj) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto dO
	}
	kk = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(kk) {
		goto dP
	}
	kl = kk
dQ:
	aO = kl
aH:
	pc = *(*int32)(unsafe.Add(a, _consts[1]))
	fw = pc + f
	*(*int32)(unsafe.Add(a, uint32(fw))) = 9
	if aO == 0 {
		goto dR
	}
	kn = aO
dS:
	*(*int64)(unsafe.Add(a, uint32(fw+64)+16)) = kn
	sx = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sy
	fx = b + 320
	V = *(*float64)(unsafe.Add(a, uint32(fx)))
	ko = *(*int64)(unsafe.Add(a, uint32(fx)+8))
	kp = ko + -1
	if 3 < uint64(kp) {
		goto A
	}
	switch base.I32_wrap_i64(kp) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto dT
	}
	kq = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(kq) {
		goto dU
	}
	kr = kq
dV:
	aP = kr
aI:
	pf = *(*int32)(unsafe.Add(a, _consts[1]))
	fB = pf + f
	*(*int32)(unsafe.Add(a, uint32(fB))) = 10
	if aP == 0 {
		goto dW
	}
	kt = aP
dX:
	*(*int64)(unsafe.Add(a, uint32(fB+72)+16)) = kt
	sz = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sA
	fC = b + 304
	W = *(*float64)(unsafe.Add(a, uint32(fC)))
	ku = *(*int64)(unsafe.Add(a, uint32(fC)+8))
	kv = ku + -1
	if 3 < uint64(kv) {
		goto B
	}
	switch base.I32_wrap_i64(kv) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto dY
	}
	kw = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(kw) {
		goto dZ
	}
	kx = kw
d0:
	aQ = kx
aJ:
	pi = *(*int32)(unsafe.Add(a, _consts[1]))
	fG = pi + f
	*(*int32)(unsafe.Add(a, uint32(fG))) = 11
	if aQ == 0 {
		goto d1
	}
	kz = aQ
d2:
	*(*int64)(unsafe.Add(a, uint32(fG+80)+16)) = kz
	sB = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sC
	fH = b + 288
	X = *(*float64)(unsafe.Add(a, uint32(fH)))
	kA = *(*int64)(unsafe.Add(a, uint32(fH)+8))
	kB = kA + -1
	if 3 < uint64(kB) {
		goto C
	}
	switch base.I32_wrap_i64(kB) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto d3
	}
	kC = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(kC) {
		goto d4
	}
	kD = kC
d5:
	aR = kD
aK:
	pl = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = pl + f
	*(*int32)(unsafe.Add(a, uint32(fL))) = 12
	if aR == 0 {
		goto d6
	}
	kF = aR
d7:
	*(*int64)(unsafe.Add(a, uint32(fL+88)+16)) = kF
	*(*int32)(unsafe.Add(a, uint32(ao))) = 13
	*(*int64)(unsafe.Add(a, uint32(ao)+112)) = -2190227162529792
	sD = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l16)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sE
	fM = b + 272
	Y = *(*float64)(unsafe.Add(a, uint32(fM)))
	kG = *(*int64)(unsafe.Add(a, uint32(fM)+8))
	kH = kG + -1
	if 3 < uint64(kH) {
		goto D
	}
	switch base.I32_wrap_i64(kH) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto d8
	}
	kI = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(kI) {
		goto d9
	}
	kJ = kI
ea:
	aS = kJ
aL:
	po = *(*int32)(unsafe.Add(a, _consts[1]))
	fQ = po + f
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 14
	if aS == 0 {
		goto eb
	}
	kL = aS
ec:
	*(*int64)(unsafe.Add(a, uint32(fQ+104)+16)) = kL
	sF = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(l17)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sG
	fR = b + 256
	Z = *(*float64)(unsafe.Add(a, uint32(fR)))
	kM = *(*int64)(unsafe.Add(a, uint32(fR)+8))
	kN = kM + -1
	if 3 < uint64(kN) {
		goto E
	}
	switch base.I32_wrap_i64(kN) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto ed
	}
	kO = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(kO) {
		goto ee
	}
	kP = kO
ef:
	aT = kP
aM:
	pr = *(*int32)(unsafe.Add(a, _consts[1]))
	fV = pr + f
	*(*int32)(unsafe.Add(a, uint32(fV))) = 15
	if aT == 0 {
		goto eg
	}
	kR = aT
eh:
	*(*int64)(unsafe.Add(a, uint32(fV+112)+16)) = kR
	*(*int32)(unsafe.Add(a, uint32(ao))) = 15
	kS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kS
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(f)
	kT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = kT
	kU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kU
	sH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sI
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kS
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sJ
	Fn1172(m, b+2112, b+240, b+224, b+208)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	sK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = sL
ei:
	sM = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = sN
ej:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aU
	sO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sR
	Fn1716(m, b+2112, b+192, b+176, b+160)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	sS = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = sT
	pu = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if pu == 0 {
		goto ek
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sX
	fW = 1
	Fn1565(m, b+2224, b+144, 90320, b+128, 1359584, fW)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	sY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = s1
	kV = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if 1 < uint64(kV+-1) {
		goto el
	}
	mq = *(*float64)(unsafe.Add(a, uint32(l13)))
	mr = float64(0)
	bO = base.F64_gt(mq, mr) | base.F64_lt(mq, mr) ^ 1
aN:
	kW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kW
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(bO)
	s4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	s9 = *(*int64)(unsafe.Add(a, uint32(l10)))
	ta = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ta
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s8
	Fn153(m, b+2112, l1, b+96, b+80, b+64, b+48)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	py = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if py == 0 {
		goto em
	}
	tb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tc
	goto p
aO:
	j = c
	goto b
aP:
	rc = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = rf
	Fn2649(m, b+2112, b+944, 99336, 1328336)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gU
	rg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = rg
	if base.I32_wrap_i64(gU) != 32 {
		goto en
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ri
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gW
	Fn1455(m, b+2176, b+848, b+832, b+816)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
eo:
	rp = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = rq
	goto aO
aQ:
	ra = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = rb
	goto aP
F:
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	de = 72
	df = int32(*(*uint16)(unsafe.Add(a, uint32(dd<<1)+uint32(_consts[12]))))
	a5 = dd * 12
	aA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13])))
	np = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14])))
	if uint32(np) <= uint32(aA) {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13]))) = aA + df
	nq = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(nq+int32(uint32(aA)>>4)))) = uint8(de)
	aB = aA
eq:
	a6 = am + aB
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aB + 16
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(aB)
	gT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gT
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q7
	Fn1172(m, b+2112, b+992, b+976, b+960)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = q9
	goto aQ
ce:
	Fn2538(m, 42, 67144)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	if 9218868437227405311 < base.I64_reinterpret_f64(ap)&9223372036854775807 {
		cM = 0
		goto er
	}
	lW = float64(4.294967296e+09)
	cF = base.F64_copysign(base.F64_sub(ap, base.F64_mul(base.F64_trunc(base.F64_mul(ap, float64(2.3283064365386963e-10))), lW)), ap)
	if base.F64_lt(cF, float64(0)) != 0 {
		goto es
	}
	lX = cF
et:
	cM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lX))
er:
	cN = cM
	goto ch
es:
	lX = base.F64_add(cF, lW)
	goto et
c:
	mD = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV<<1)+uint32(_consts[12]))))
	aX = cV * 12
	av = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[13])))
	mE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[14])))
	if uint32(mE) <= uint32(av) {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[13]))) = av + cW
	mF = *(*int32)(unsafe.Add(a, _consts[15]))
	mG = 72
	*(*uint8)(unsafe.Add(a, uint32(mF+int32(uint32(av)>>4)))) = uint8(mG)
	as = av
ev:
	mI = 0
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cX + as
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = mI
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 4
	cY = as + 16
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(aw))) = mD
	base.MemoryFill(m, cX+cY, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(am+as))) = 0
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = i
	mc = base.F64_convert_i32_u(as)
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 72
	e = am + l1
	tm = *(*float64)(unsafe.Add(a, uint32(e)+1976))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1984)))
	cZ = b + 2336
	mK = 8
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<1)+uint32(_consts[12]))))
	aY = c0 * 12
	ax = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[13])))
	mL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	if uint32(mL) <= uint32(ax) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[13]))) = ax + c1
	mM = *(*int32)(unsafe.Add(a, _consts[15]))
	mN = 7
	*(*uint8)(unsafe.Add(a, uint32(mM+int32(uint32(ax)>>4)))) = uint8(mN)
	ay = ax
ex:
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cZ))) = base.F64_convert_i32_u(ay)
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[1]))
	az = mQ + ay
	*(*uint16)(unsafe.Add(a, uint32(az)+2)) = uint16(mK)
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(mP)
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = 65536
	c2 = ay + 16
	c3 = 2147483647
	if uint32(c2) < uint32(c3) {
		goto ey
	}
	c4 = c3
ez:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = c4
	tn = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	g = am + base.I32_trunc_sat_f64_u(tn)
	mR = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(mR)
	mS = 257
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(mS)
	*(*int32)(unsafe.Add(a, uint32(g)+19)) = 33703937
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(mJ)
	au = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = au
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = mc
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = au
	*(*float64)(unsafe.Add(a, uint32(g)+80)) = tm
	mT = 8
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(mT)
	c5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	if c5 != 0 {
		goto eA
	}
	mU = 0
	mV = m.G0
	al = mV - 32
	m.G0 = al
	mW = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[20])))
	aZ = Fn2609(m, at, at)
	a = m.M
	c6 = at << 3
	if c6 == mU {
		goto eB
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	mX = *(*int32)(unsafe.Add(a, uint32(a0+aZ)+4))
	base.MemoryCopy(m, a0+mX, a0+107096, c6)
eB:
	if at < 1 {
		goto eC
	}
	mY = 0
	mZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = 107096
	a2 = mY
	a3 = mZ
eD:
	gD = *(*int64)(unsafe.Add(a, uint32(a3+a1)))
	if gD&-8796093022208 != -1618481116086272 {
		c7 = a3
		goto eE
	}
	m0 = Fn2618(m, base.I32_wrap_i64(gD))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(al)+16)) = base.F64_convert_i32_u(m0)
	gE = 72
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = gE
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = gE
	qe = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(al))) = qe
	Fn2615(m, aZ, a2, al)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = m1
eE:
	c8 = a2 + 1
	if at != c8 {
		a1 = a1 + 8
		a2 = c8
		a3 = c7
		goto eD
	}
eC:
	m.G0 = al + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aZ)
	gF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gF
	qf = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = qh
	Fn1490(m, b+2112, b+1408, 1069568, b+1392)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
eF:
	qi = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(l15)+8)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(l15))) = qj
	m3 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+3744)) = uint8(m3)
	*(*int64)(unsafe.Add(a, uint32(e)+3736)) = 0
	m4 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if c9 == m4 {
		goto aR
	}
	if uint32(l1) < uint32(c9) {
		goto eG
	}
	m5 = *(*int32)(unsafe.Add(a, _consts[9]))
	da = int32(uint32(l1) >> 5)
	db = m5 + da&134217472 + da&224
	qk = *(*int64)(unsafe.Add(a, uint32(db)))
	ql = *(*int64)(unsafe.Add(a, uint32(db)+16))
	if qk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ql^-1) == 0 {
		goto aR
	}
eG:
	m6 = *(*int32)(unsafe.Add(a, _consts[10]))
	m7 = 1
	*(*uint8)(unsafe.Add(a, uint32(m6+int32(uint32(l1)>>9)))) = uint8(m7)
aR:
	qm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = qr
	Fn174(m, b+2112, l1, b+1376, b+1360, b+1344)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if aW == 0 {
		goto eH
	}
	qs = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = qv
	Fn2649(m, b+2112, b+1312, 72488, 1327976)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	to = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = to
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gG
	qw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qw
	Fn2649(m, b+2320, b+1296, 72472, 1328048)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if qx != 1 {
		goto eI
	}
	tp = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.F64_eq(tp, float64(9)) != 0 {
		a4 = b + 2352
		goto eJ
	}
eI:
	qy = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qz
	Fn2649(m, b+2288, b+1280, 94616, 1328120)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	a4 = b + 2288
eJ:
	gH = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gH
	Fn2649(m, b+2112, b+1264, 107288, 1328192)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aD
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gJ
	if aD != 0 {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	j = c
	goto b
cj:
	if 9218868437227405311 < base.I64_reinterpret_f64(aq)&9223372036854775807 {
		cP = 0
		goto eL
	}
	lY = float64(4.294967296e+09)
	cG = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), lY)), aq)
	if base.F64_lt(cG, float64(0)) != 0 {
		goto eM
	}
	lZ = cG
eN:
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(lZ))
eL:
	cQ = cP
	goto ck
eM:
	lZ = base.F64_add(cG, lY)
	goto eN
cm:
	if 9218868437227405311 < base.I64_reinterpret_f64(ar)&9223372036854775807 {
		cS = 0
		goto eO
	}
	ma = float64(4.294967296e+09)
	cH = base.F64_copysign(base.F64_sub(ar, base.F64_mul(base.F64_trunc(base.F64_mul(ar, float64(2.3283064365386963e-10))), ma)), ar)
	if base.F64_lt(cH, float64(0)) != 0 {
		goto eP
	}
	mb = cH
eQ:
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mb))
eO:
	cT = cS
	goto cn
eP:
	mb = base.F64_add(cH, ma)
	goto eQ
eu:
	mH = Fn2540(m, cW, 72)
	a = m.M
	as = mH
	goto ev
ew:
	mO = Fn2540(m, c1, 7)
	a = m.M
	ay = mO
	goto ex
ey:
	c4 = c2
	goto ez
eA:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(c5)
	goto eF
eH:
	if h == 1 {
		j = c
		goto b
	}
	q1 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = q2
	Fn1035(m, b+2112, b+1328)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	tt = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	j = tt
	goto b
eK:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	tq = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dc = base.B2i32(aD != 7) | base.B2i32(base.I32_trunc_sat_f64_u(tq) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(dc)
	if dc != 1 {
		goto aO
	}
	qA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = qB
	Fn2649(m, b+2256, b+1248, 70032, 1069640)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if ne != 1 {
		goto eR
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = qD
eS:
	tr = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_add(tr, float64(1))
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gL
	gM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gM
	qG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = qG
	Fn1565(m, b+2112, b+1216, 70032, b+1200, 1069712, 1)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	gN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gN
	gO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gO
	qH = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = qI
	Fn1565(m, b+2112, b+1184, 107032, b+1168, 1069784, 1)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = i
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gP
	ts = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = ts
	if gP != 6 {
		goto eT
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qK
	Fn1541(m, b+2064, b+1088)
	a = m.M
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(gQ+-1) {
		goto eU
	}
	md = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	me = float64(0)
	if base.F64_gt(md, me)|base.F64_lt(md, me) == 1 {
		goto aS
	}
	goto F
eR:
	qE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = qF
	Fn1023(m, b+2112, b+1232)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto eS
eT:
	qT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = qU
	Fn2649(m, b+2144, b+1152, 70448, 1479104)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	qV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = q0
	Fn1716(m, b+2208, b+1136, b+1120, b+1104)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto aP
aS:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gR
	Fn2649(m, b+2160, b+1056, 70448, 1328264)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qS
	Fn1716(m, b+2192, b+1040, b+1024, b+1008)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto aQ
eU:
	if gQ == 0 {
		goto F
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qM
	ni = Fn2524(m, b+1072)
	a = m.M
	if ni == 0 {
		goto F
	}
	goto aS
ep:
	nr = Fn2540(m, df, de)
	a = m.M
	aB = nr
	goto eq
en:
	rj = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = rk
	Fn2649(m, b+2112, b+928, 31320, 1479176)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gX
	rl = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = rm
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g0
	Fn1723(m, b+2112, b+912, b+896, b+880, b+864)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ro
	goto eo
c0:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		dg = 0
		goto eV
	}
	mf = float64(4.294967296e+09)
	cI = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), mf)), j)
	if base.F64_lt(cI, float64(0)) != 0 {
		goto eW
	}
	mg = cI
eX:
	dg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mg))
eV:
	dh = dg
	goto c1
eW:
	mg = base.F64_add(cI, mf)
	goto eX
av:
	if h == 1 {
		an = c
		goto eY
	}
	rz = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rA
	Fn1035(m, b+2112, b+736)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	tx = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	an = tx
eY:
	if base.F64_lt(base.F64_abs(an), float64(9.223372036854776e+18)) == 0 {
		goto eZ
	}
	dk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
e0:
	if h != 1 {
		goto aT
	}
	if base.F64_ne(c, base.F64_convert_i32_u(dk&4194048)) != 0 {
		goto aT
	}
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2320)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g4
	ml = *(*float64)(unsafe.Add(a, uint32(e)+2312))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ml
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2336)))
	ty = *(*float64)(unsafe.Add(a, uint32(e)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = ty
	g6 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g6
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g6
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g5
	rB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	Fn1727(m, b+2240, b+720, b+704)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if g4 == 1 {
		mm = ml
		goto e1
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rD
	Fn1035(m, b+2112, b+688)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	tz = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	mm = tz
e1:
	rE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if rE == 1 {
		dl = b + 2240
		goto e2
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rG
	Fn1035(m, b+2016, b+672)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	dl = b + 2016
e2:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	tA = *(*float64)(unsafe.Add(a, uint32(dl)))
	mn = base.F64_sub(mm, tA)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = mn
	cK = mn
	goto aw
eZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(an)&9223372036854775807 {
		dj = 0
		goto e3
	}
	mj = float64(4.294967296e+09)
	cJ = base.F64_copysign(base.F64_sub(an, base.F64_mul(base.F64_trunc(base.F64_mul(an, float64(2.3283064365386963e-10))), mj)), an)
	if base.F64_lt(cJ, float64(0)) != 0 {
		goto e4
	}
	mk = cJ
e5:
	dj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(mk))
e3:
	dk = dj
	goto e0
e4:
	mk = base.F64_add(cJ, mj)
	goto e5
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	cK = float64(0)
	goto aw
c6:
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r4
	Fn2649(m, b+2112, b+624, 70448, 1480400)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = r6
	io = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = -2190227162529792
	y = *(*float64)(unsafe.Add(a, uint32(l4)))
	ip = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iq = ip + -1
	if 3 < uint64(iq) {
		goto G
	}
	switch base.I32_wrap_i64(iq) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto e6
	}
	ir = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(ir) {
		goto e7
	}
	is = ir
e8:
	cf = is
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cf
	z = *(*float64)(unsafe.Add(a, uint32(l5)))
	iu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	iv = iu + -1
	if 3 < uint64(iv) {
		goto H
	}
	switch base.I32_wrap_i64(iv) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto e9
	}
	iw = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(iw) {
		goto fa
	}
	ix = iw
fb:
	cg = ix
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cg
	iz = h + -1
	if 3 < uint64(iz) {
		goto I
	}
	switch base.I32_wrap_i64(iz) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto fc
	}
	iA = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(iA) {
		goto fd
	}
	iB = iA
fe:
	ch = iB
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ch
	A = *(*float64)(unsafe.Add(a, uint32(l6)))
	iD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	iE = iD + -1
	if 3 < uint64(iE) {
		goto J
	}
	switch base.I32_wrap_i64(iE) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto ff
	}
	iF = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(iF) {
		goto fg
	}
	iG = iF
fh:
	ci = iG
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ci
	B = *(*float64)(unsafe.Add(a, uint32(l7)))
	iI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	iJ = iI + -1
	if 3 < uint64(iJ) {
		goto K
	}
	switch base.I32_wrap_i64(iJ) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto fi
	}
	iK = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(iK) {
		goto fj
	}
	iL = iK
fk:
	cj = iL
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cj
	C = *(*float64)(unsafe.Add(a, uint32(l8)))
	iN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	iO = iN + -1
	if 3 < uint64(iO) {
		goto L
	}
	switch base.I32_wrap_i64(iO) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto fl
	}
	iP = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(iP) {
		goto fm
	}
	iQ = iP
fn:
	ck = iQ
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ck
	D = *(*float64)(unsafe.Add(a, uint32(l10)))
	iS = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	iT = iS + -1
	if 3 < uint64(iT) {
		goto M
	}
	switch base.I32_wrap_i64(iT) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto fo
	}
	iU = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(iU) {
		goto fp
	}
	iV = iU
fq:
	cl = iV
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cl
	E = *(*float64)(unsafe.Add(a, uint32(l11)))
	iX = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	iY = iX + -1
	if 3 < uint64(iY) {
		goto N
	}
	switch base.I32_wrap_i64(iY) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto fr
	}
	iZ = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(iZ) {
		goto fs
	}
	i0 = iZ
ft:
	cm = i0
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cm
	F = *(*float64)(unsafe.Add(a, uint32(l12)))
	i2 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	i3 = i2 + -1
	if 3 < uint64(i3) {
		goto O
	}
	switch base.I32_wrap_i64(i3) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto fu
	}
	i4 = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(i4) {
		goto fv
	}
	i5 = i4
fw:
	cn = i5
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cn
	G = *(*float64)(unsafe.Add(a, uint32(l13)))
	i7 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	i8 = i7 + -1
	if 3 < uint64(i8) {
		goto P
	}
	switch base.I32_wrap_i64(i8) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto fx
	}
	i9 = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(i9) {
		goto fy
	}
	ja = i9
fz:
	co = ja
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = co
	H = *(*float64)(unsafe.Add(a, uint32(l14)))
	jc = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	jd = jc + -1
	if 3 < uint64(jd) {
		goto Q
	}
	switch base.I32_wrap_i64(jd) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto fA
	}
	je = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(je) {
		goto fB
	}
	jf = je
fC:
	cp = jf
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cp
	I = *(*float64)(unsafe.Add(a, uint32(l15)))
	jh = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	ji = jh + -1
	if 3 < uint64(ji) {
		goto R
	}
	switch base.I32_wrap_i64(ji) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto fD
	}
	jj = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(jj) {
		goto fE
	}
	jk = jj
fF:
	cq = jk
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cq
	J = *(*float64)(unsafe.Add(a, uint32(l16)))
	jm = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	jn = jm + -1
	if 3 < uint64(jn) {
		goto S
	}
	switch base.I32_wrap_i64(jn) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto fG
	}
	jo = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(jo) {
		goto fH
	}
	jp = jo
fI:
	cr = jp
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cr
	K = *(*float64)(unsafe.Add(a, uint32(l17)))
	jr = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	js = jr + -1
	if 3 < uint64(js) {
		goto T
	}
	switch base.I32_wrap_i64(js) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto fJ
	}
	jt = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(jt) {
		goto fK
	}
	ju = jt
fL:
	cs = ju
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cs
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sc
	Fn1752(m, b+2112, b+608, b+592, b+576, 16, b+1664)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = se
	goto ej
ax:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hb
	Fn2649(m, b+2112, b+528, 70448, 1359512)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hd
	hf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = -2190227162529792
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	hg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hh = hg + -1
	if 3 < uint64(hh) {
		goto U
	}
	switch base.I32_wrap_i64(hh) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto fM
	}
	hi = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(hi) {
		goto fN
	}
	hj = hi
fO:
	b1 = hj
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b1
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	hl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hm = hl + -1
	if 3 < uint64(hm) {
		goto V
	}
	switch base.I32_wrap_i64(hm) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto fP
	}
	hn = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(hn) {
		goto fQ
	}
	ho = hn
fR:
	b2 = ho
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b2
	hq = h + -1
	if 3 < uint64(hq) {
		goto W
	}
	switch base.I32_wrap_i64(hq) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto fS
	}
	hr = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(hr) {
		goto fT
	}
	hs = hr
fU:
	b3 = hs
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b3
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	hu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hv = hu + -1
	if 3 < uint64(hv) {
		goto X
	}
	switch base.I32_wrap_i64(hv) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto fV
	}
	hw = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(hw) {
		goto fW
	}
	hx = hw
fX:
	b4 = hx
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b4
	o = *(*float64)(unsafe.Add(a, uint32(l7)))
	hz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	hA = hz + -1
	if 3 < uint64(hA) {
		goto Y
	}
	switch base.I32_wrap_i64(hA) {
	default:
	case 1, 2:
		goto Y
	case 3:
		goto fY
	}
	hB = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(hB) {
		goto fZ
	}
	hC = hB
f0:
	b5 = hC
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b5
	p = *(*float64)(unsafe.Add(a, uint32(l8)))
	hE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	hF = hE + -1
	if 3 < uint64(hF) {
		goto Z
	}
	switch base.I32_wrap_i64(hF) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto f1
	}
	hG = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(hG) {
		goto f2
	}
	hH = hG
f3:
	b6 = hH
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = b6
	q = *(*float64)(unsafe.Add(a, uint32(l10)))
	hJ = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	hK = hJ + -1
	if 3 < uint64(hK) {
		goto aa
	}
	switch base.I32_wrap_i64(hK) {
	default:
	case 1, 2:
		goto aa
	case 3:
		goto f4
	}
	hL = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(hL) {
		goto f5
	}
	hM = hL
f6:
	b7 = hM
be:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b7
	r = *(*float64)(unsafe.Add(a, uint32(l11)))
	hO = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	hP = hO + -1
	if 3 < uint64(hP) {
		goto ab
	}
	switch base.I32_wrap_i64(hP) {
	default:
	case 1, 2:
		goto ab
	case 3:
		goto f7
	}
	hQ = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(hQ) {
		goto f8
	}
	hR = hQ
f9:
	b8 = hR
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b8
	s = *(*float64)(unsafe.Add(a, uint32(l12)))
	hT = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	hU = hT + -1
	if 3 < uint64(hU) {
		goto ac
	}
	switch base.I32_wrap_i64(hU) {
	default:
	case 1, 2:
		goto ac
	case 3:
		goto ga
	}
	hV = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(hV) {
		goto gb
	}
	hW = hV
gc:
	b9 = hW
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b9
	t = *(*float64)(unsafe.Add(a, uint32(l13)))
	hY = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	hZ = hY + -1
	if 3 < uint64(hZ) {
		goto ad
	}
	switch base.I32_wrap_i64(hZ) {
	default:
	case 1, 2:
		goto ad
	case 3:
		goto gd
	}
	h0 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(h0) {
		goto ge
	}
	h1 = h0
gf:
	ca = h1
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ca
	u = *(*float64)(unsafe.Add(a, uint32(l14)))
	h3 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	h4 = h3 + -1
	if 3 < uint64(h4) {
		goto ae
	}
	switch base.I32_wrap_i64(h4) {
	default:
	case 1, 2:
		goto ae
	case 3:
		goto gg
	}
	h5 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(h5) {
		goto gh
	}
	h6 = h5
gi:
	cb = h6
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cb
	v = *(*float64)(unsafe.Add(a, uint32(l15)))
	h8 = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	h9 = h8 + -1
	if 3 < uint64(h9) {
		goto af
	}
	switch base.I32_wrap_i64(h9) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto gj
	}
	ia = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(ia) {
		goto gk
	}
	ib = ia
gl:
	cc = ib
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cc
	w = *(*float64)(unsafe.Add(a, uint32(l16)))
	id = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	ie = id + -1
	if 3 < uint64(ie) {
		goto ag
	}
	switch base.I32_wrap_i64(ie) {
	default:
	case 1, 2:
		goto ag
	case 3:
		goto gm
	}
	ig = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(ig) {
		goto gn
	}
	ih = ig
gp:
	cd = ih
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cd
	x = *(*float64)(unsafe.Add(a, uint32(l17)))
	ij = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	ik = ij + -1
	if 3 < uint64(ik) {
		goto ah
	}
	switch base.I32_wrap_i64(ik) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto gq
	}
	il = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(il) {
		goto gr
	}
	im = il
gs:
	ce = im
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ce
	rV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r0
	Fn1752(m, b+2112, b+512, b+496, b+480, 16, b+1840)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = r2
	goto ei
c7:
	if ha == 0 {
		goto ay
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rU
	nJ = Fn2524(m, b+544)
	a = m.M
	if nJ == 0 {
		goto ay
	}
	goto ax
U:
	b1 = hg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto a8
fM:
	if base.F64_ge(k, float64(0)) == 0 {
		goto gt
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto U
	}
gt:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto bm
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto bm
	}
	dr = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
gu:
	b1 = base.I64_extend_i32_u(dr) | -2212217395085312
	goto a8
fN:
	hj = 9221120237041090560
	goto fO
bm:
	nL = 0
	dp = Fn2518(m, nL, 4)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = dp + nM
	hk = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(a7))) = base.F64_lt(k, float64(0))
	if uint64(hk) < 4294967296 {
		goto gv
	}
	dq = 2
gw:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = dq
	dr = dp
	goto gu
gv:
	dq = 1
	goto gw
V:
	b2 = hl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto a9
fP:
	if base.F64_ge(l, float64(0)) == 0 {
		goto gx
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto V
	}
gx:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto bn
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto bn
	}
	du = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
gy:
	b2 = base.I64_extend_i32_u(du) | -2212217395085312
	goto a9
fQ:
	ho = 9221120237041090560
	goto fR
bn:
	nN = 0
	ds = Fn2518(m, nN, 4)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = ds + nO
	hp = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = hp
	*(*int32)(unsafe.Add(a, uint32(a8))) = base.F64_lt(l, float64(0))
	if uint64(hp) < 4294967296 {
		goto gz
	}
	dt = 2
gA:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = dt
	du = ds
	goto gy
gz:
	dt = 1
	goto gA
W:
	b3 = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto ba
fS:
	if base.F64_ge(c, float64(0)) == 0 {
		goto gB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto W
	}
gB:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto bo
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto bo
	}
	dx = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
gC:
	b3 = base.I64_extend_i32_u(dx) | -2212217395085312
	goto ba
fT:
	hs = 9221120237041090560
	goto fU
bo:
	nP = 0
	dv = Fn2518(m, nP, 4)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = dv + nQ
	ht = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(c, float64(0))
	if uint64(ht) < 4294967296 {
		goto gD
	}
	dw = 2
gE:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dw
	dx = dv
	goto gC
gD:
	dw = 1
	goto gE
X:
	b4 = hu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto bb
fV:
	if base.F64_ge(n, float64(0)) == 0 {
		goto gF
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto X
	}
gF:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto bp
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto bp
	}
	dA = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
gG:
	b4 = base.I64_extend_i32_u(dA) | -2212217395085312
	goto bb
fW:
	hx = 9221120237041090560
	goto fX
bp:
	nR = 0
	dy = Fn2518(m, nR, 4)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = dy + nS
	hy = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = hy
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.F64_lt(n, float64(0))
	if uint64(hy) < 4294967296 {
		goto gH
	}
	dz = 2
gI:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = dz
	dA = dy
	goto gG
gH:
	dz = 1
	goto gI
Y:
	b5 = hz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto bc
fY:
	if base.F64_ge(o, float64(0)) == 0 {
		goto gJ
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto Y
	}
gJ:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto bq
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto bq
	}
	dD = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
gK:
	b5 = base.I64_extend_i32_u(dD) | -2212217395085312
	goto bc
fZ:
	hC = 9221120237041090560
	goto f0
bq:
	nT = 0
	dB = Fn2518(m, nT, 4)
	a = m.M
	nU = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = dB + nU
	hD = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = hD
	*(*int32)(unsafe.Add(a, uint32(bb))) = base.F64_lt(o, float64(0))
	if uint64(hD) < 4294967296 {
		goto gL
	}
	dC = 2
gM:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = dC
	dD = dB
	goto gK
gL:
	dC = 1
	goto gM
Z:
	b6 = hE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto bd
f1:
	if base.F64_ge(p, float64(0)) == 0 {
		goto gN
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto Z
	}
gN:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto br
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto br
	}
	dG = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
gO:
	b6 = base.I64_extend_i32_u(dG) | -2212217395085312
	goto bd
f2:
	hH = 9221120237041090560
	goto f3
br:
	nV = 0
	dE = Fn2518(m, nV, 4)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = dE + nW
	hI = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = hI
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(p, float64(0))
	if uint64(hI) < 4294967296 {
		goto gP
	}
	dF = 2
gQ:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = dF
	dG = dE
	goto gO
gP:
	dF = 1
	goto gQ
aa:
	b7 = hJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto be
f4:
	if base.F64_ge(q, float64(0)) == 0 {
		goto gR
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto aa
	}
gR:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto bs
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto bs
	}
	dJ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
gS:
	b7 = base.I64_extend_i32_u(dJ) | -2212217395085312
	goto be
f5:
	hM = 9221120237041090560
	goto f6
bs:
	nX = 0
	dH = Fn2518(m, nX, 4)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = dH + nY
	hN = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = hN
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(q, float64(0))
	if uint64(hN) < 4294967296 {
		goto gT
	}
	dI = 2
gU:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = dI
	dJ = dH
	goto gS
gT:
	dI = 1
	goto gU
ab:
	b8 = hO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto bf
f7:
	if base.F64_ge(r, float64(0)) == 0 {
		goto gV
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto ab
	}
gV:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto bt
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto bt
	}
	dM = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
gW:
	b8 = base.I64_extend_i32_u(dM) | -2212217395085312
	goto bf
f8:
	hR = 9221120237041090560
	goto f9
bt:
	nZ = 0
	dK = Fn2518(m, nZ, 4)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, _consts[1]))
	be = dK + n0
	hS = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = hS
	*(*int32)(unsafe.Add(a, uint32(be))) = base.F64_lt(r, float64(0))
	if uint64(hS) < 4294967296 {
		goto gX
	}
	dL = 2
gY:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = dL
	dM = dK
	goto gW
gX:
	dL = 1
	goto gY
ac:
	b9 = hT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto bg
ga:
	if base.F64_ge(s, float64(0)) == 0 {
		goto gZ
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto ac
	}
gZ:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto bu
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto bu
	}
	dP = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
g0:
	b9 = base.I64_extend_i32_u(dP) | -2212217395085312
	goto bg
gb:
	hW = 9221120237041090560
	goto gc
bu:
	n1 = 0
	dN = Fn2518(m, n1, 4)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = dN + n2
	hX = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = hX
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(s, float64(0))
	if uint64(hX) < 4294967296 {
		goto g1
	}
	dO = 2
g2:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dO
	dP = dN
	goto g0
g1:
	dO = 1
	goto g2
ad:
	ca = hY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto bh
gd:
	if base.F64_ge(t, float64(0)) == 0 {
		goto g3
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto ad
	}
g3:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto bv
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto bv
	}
	dS = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
g4:
	ca = base.I64_extend_i32_u(dS) | -2212217395085312
	goto bh
ge:
	h1 = 9221120237041090560
	goto gf
bv:
	n3 = 0
	dQ = Fn2518(m, n3, 4)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = dQ + n4
	h2 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.F64_lt(t, float64(0))
	if uint64(h2) < 4294967296 {
		goto g5
	}
	dR = 2
g6:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dR
	dS = dQ
	goto g4
g5:
	dR = 1
	goto g6
ae:
	cb = h3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto bi
gg:
	if base.F64_ge(u, float64(0)) == 0 {
		goto g7
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto ae
	}
g7:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto bw
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto bw
	}
	dV = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
g8:
	cb = base.I64_extend_i32_u(dV) | -2212217395085312
	goto bi
gh:
	h6 = 9221120237041090560
	goto gi
bw:
	n5 = 0
	dT = Fn2518(m, n5, 4)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = dT + n6
	h7 = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = h7
	*(*int32)(unsafe.Add(a, uint32(bh))) = base.F64_lt(u, float64(0))
	if uint64(h7) < 4294967296 {
		goto g9
	}
	dU = 2
ha:
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = dU
	dV = dT
	goto g8
g9:
	dU = 1
	goto ha
af:
	cc = h8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto bj
gj:
	if base.F64_ge(v, float64(0)) == 0 {
		goto hb
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto af
	}
hb:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto bx
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto bx
	}
	dY = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
hc:
	cc = base.I64_extend_i32_u(dY) | -2212217395085312
	goto bj
gk:
	ib = 9221120237041090560
	goto gl
bx:
	n7 = 0
	dW = Fn2518(m, n7, 4)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = dW + n8
	ic = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = ic
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.F64_lt(v, float64(0))
	if uint64(ic) < 4294967296 {
		goto hd
	}
	dX = 2
he:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dX
	dY = dW
	goto hc
hd:
	dX = 1
	goto he
ag:
	cd = id<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto bk
gm:
	if base.F64_ge(w, float64(0)) == 0 {
		goto hf
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto ag
	}
hf:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto by
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto by
	}
	d1 = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
hg:
	cd = base.I64_extend_i32_u(d1) | -2212217395085312
	goto bk
gn:
	ih = 9221120237041090560
	goto gp
by:
	n9 = 0
	dZ = Fn2518(m, n9, 4)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dZ + oa
	ii = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = ii
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(w, float64(0))
	if uint64(ii) < 4294967296 {
		goto hh
	}
	d0 = 2
hi:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d0
	d1 = dZ
	goto hg
hh:
	d0 = 1
	goto hi
ah:
	ce = ij<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto bl
gq:
	if base.F64_ge(x, float64(0)) == 0 {
		goto hj
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto ah
	}
hj:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto bz
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto bz
	}
	d4 = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
hk:
	ce = base.I64_extend_i32_u(d4) | -2212217395085312
	goto bl
gr:
	im = 9221120237041090560
	goto gs
bz:
	ob = 0
	d2 = Fn2518(m, ob, 4)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = d2 + oc
	in = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = in
	*(*int32)(unsafe.Add(a, uint32(bk))) = base.F64_lt(x, float64(0))
	if uint64(in) < 4294967296 {
		goto hl
	}
	d3 = 2
hm:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = d3
	d4 = d2
	goto hk
hl:
	d3 = 1
	goto hm
G:
	cf = ip<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto aU
e6:
	if base.F64_ge(y, float64(0)) == 0 {
		goto hn
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto G
	}
hn:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto bA
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto bA
	}
	d7 = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
ho:
	cf = base.I64_extend_i32_u(d7) | -2212217395085312
	goto aU
e7:
	is = 9221120237041090560
	goto e8
bA:
	of = 0
	d5 = Fn2518(m, of, 4)
	a = m.M
	og = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = d5 + og
	it = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = it
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.F64_lt(y, float64(0))
	if uint64(it) < 4294967296 {
		goto hp
	}
	d6 = 2
hq:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = d6
	d7 = d5
	goto ho
hp:
	d6 = 1
	goto hq
H:
	cg = iu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto aV
e9:
	if base.F64_ge(z, float64(0)) == 0 {
		goto hr
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto H
	}
hr:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto bB
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto bB
	}
	ea = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
hs:
	cg = base.I64_extend_i32_u(ea) | -2212217395085312
	goto aV
fa:
	ix = 9221120237041090560
	goto fb
bB:
	oh = 0
	d8 = Fn2518(m, oh, 4)
	a = m.M
	oi = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = d8 + oi
	iy = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = iy
	*(*int32)(unsafe.Add(a, uint32(bm))) = base.F64_lt(z, float64(0))
	if uint64(iy) < 4294967296 {
		goto ht
	}
	d9 = 2
hu:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = d9
	ea = d8
	goto hs
ht:
	d9 = 1
	goto hu
I:
	ch = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto aW
fc:
	if base.F64_ge(c, float64(0)) == 0 {
		goto hv
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto I
	}
hv:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto bC
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto bC
	}
	ed = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
hw:
	ch = base.I64_extend_i32_u(ed) | -2212217395085312
	goto aW
fd:
	iB = 9221120237041090560
	goto fe
bC:
	oj = 0
	eb = Fn2518(m, oj, 4)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = eb + ok
	iC = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(bn))) = base.F64_lt(c, float64(0))
	if uint64(iC) < 4294967296 {
		goto hx
	}
	ec = 2
hy:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ec
	ed = eb
	goto hw
hx:
	ec = 1
	goto hy
J:
	ci = iD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto aX
ff:
	if base.F64_ge(A, float64(0)) == 0 {
		goto hz
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto J
	}
hz:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto bD
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto bD
	}
	eg = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
hA:
	ci = base.I64_extend_i32_u(eg) | -2212217395085312
	goto aX
fg:
	iG = 9221120237041090560
	goto fh
bD:
	ol = 0
	ee = Fn2518(m, ol, 4)
	a = m.M
	om = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = ee + om
	iH = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = iH
	*(*int32)(unsafe.Add(a, uint32(bo))) = base.F64_lt(A, float64(0))
	if uint64(iH) < 4294967296 {
		goto hB
	}
	ef = 2
hC:
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ef
	eg = ee
	goto hA
hB:
	ef = 1
	goto hC
K:
	cj = iI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aY
fi:
	if base.F64_ge(B, float64(0)) == 0 {
		goto hD
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto K
	}
hD:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto bE
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto bE
	}
	ej = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
hE:
	cj = base.I64_extend_i32_u(ej) | -2212217395085312
	goto aY
fj:
	iL = 9221120237041090560
	goto fk
bE:
	on = 0
	eh = Fn2518(m, on, 4)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = eh + oo
	iM = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = iM
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.F64_lt(B, float64(0))
	if uint64(iM) < 4294967296 {
		goto hF
	}
	ei = 2
hG:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ei
	ej = eh
	goto hE
hF:
	ei = 1
	goto hG
L:
	ck = iN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto aZ
fl:
	if base.F64_ge(C, float64(0)) == 0 {
		goto hH
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto L
	}
hH:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto bF
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto bF
	}
	em = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
hI:
	ck = base.I64_extend_i32_u(em) | -2212217395085312
	goto aZ
fm:
	iQ = 9221120237041090560
	goto fn
bF:
	op = 0
	ek = Fn2518(m, op, 4)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = ek + oq
	iR = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = iR
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.F64_lt(C, float64(0))
	if uint64(iR) < 4294967296 {
		goto hJ
	}
	el = 2
hK:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = el
	em = ek
	goto hI
hJ:
	el = 1
	goto hK
M:
	cl = iS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto a0
fo:
	if base.F64_ge(D, float64(0)) == 0 {
		goto hL
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto M
	}
hL:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	ep = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
hM:
	cl = base.I64_extend_i32_u(ep) | -2212217395085312
	goto a0
fp:
	iV = 9221120237041090560
	goto fq
bG:
	or = 0
	en = Fn2518(m, or, 4)
	a = m.M
	os = *(*int32)(unsafe.Add(a, _consts[1]))
	br = en + os
	iW = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(br))) = base.F64_lt(D, float64(0))
	if uint64(iW) < 4294967296 {
		goto hN
	}
	eo = 2
hO:
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = eo
	ep = en
	goto hM
hN:
	eo = 1
	goto hO
N:
	cm = iX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto a1
fr:
	if base.F64_ge(E, float64(0)) == 0 {
		goto hP
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto N
	}
hP:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto bH
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto bH
	}
	es = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
hQ:
	cm = base.I64_extend_i32_u(es) | -2212217395085312
	goto a1
fs:
	i0 = 9221120237041090560
	goto ft
bH:
	ot = 0
	eq = Fn2518(m, ot, 4)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = eq + ou
	i1 = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = i1
	*(*int32)(unsafe.Add(a, uint32(bs))) = base.F64_lt(E, float64(0))
	if uint64(i1) < 4294967296 {
		goto hR
	}
	er = 2
hS:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = er
	es = eq
	goto hQ
hR:
	er = 1
	goto hS
O:
	cn = i2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto a2
fu:
	if base.F64_ge(F, float64(0)) == 0 {
		goto hT
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto O
	}
hT:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto bI
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto bI
	}
	ev = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
hU:
	cn = base.I64_extend_i32_u(ev) | -2212217395085312
	goto a2
fv:
	i5 = 9221120237041090560
	goto fw
bI:
	ov = 0
	et = Fn2518(m, ov, 4)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = et + ow
	i6 = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = i6
	*(*int32)(unsafe.Add(a, uint32(bt))) = base.F64_lt(F, float64(0))
	if uint64(i6) < 4294967296 {
		goto hV
	}
	eu = 2
hW:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = eu
	ev = et
	goto hU
hV:
	eu = 1
	goto hW
P:
	co = i7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto a3
fx:
	if base.F64_ge(G, float64(0)) == 0 {
		goto hX
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto P
	}
hX:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto bJ
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto bJ
	}
	ey = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
hY:
	co = base.I64_extend_i32_u(ey) | -2212217395085312
	goto a3
fy:
	ja = 9221120237041090560
	goto fz
bJ:
	ox = 0
	ew = Fn2518(m, ox, 4)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = ew + oy
	jb = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = jb
	*(*int32)(unsafe.Add(a, uint32(bu))) = base.F64_lt(G, float64(0))
	if uint64(jb) < 4294967296 {
		goto hZ
	}
	ex = 2
h0:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ex
	ey = ew
	goto hY
hZ:
	ex = 1
	goto h0
Q:
	cp = jc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto a4
fA:
	if base.F64_ge(H, float64(0)) == 0 {
		goto h1
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto Q
	}
h1:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto bK
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto bK
	}
	eB = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
h2:
	cp = base.I64_extend_i32_u(eB) | -2212217395085312
	goto a4
fB:
	jf = 9221120237041090560
	goto fC
bK:
	oz = 0
	ez = Fn2518(m, oz, 4)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = ez + oA
	jg = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = jg
	*(*int32)(unsafe.Add(a, uint32(bv))) = base.F64_lt(H, float64(0))
	if uint64(jg) < 4294967296 {
		goto h3
	}
	eA = 2
h4:
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = eA
	eB = ez
	goto h2
h3:
	eA = 1
	goto h4
R:
	cq = jh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto a5
fD:
	if base.F64_ge(I, float64(0)) == 0 {
		goto h5
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto R
	}
h5:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto bL
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto bL
	}
	eE = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
h6:
	cq = base.I64_extend_i32_u(eE) | -2212217395085312
	goto a5
fE:
	jk = 9221120237041090560
	goto fF
bL:
	oB = 0
	eC = Fn2518(m, oB, 4)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = eC + oC
	jl = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = jl
	*(*int32)(unsafe.Add(a, uint32(bw))) = base.F64_lt(I, float64(0))
	if uint64(jl) < 4294967296 {
		goto h7
	}
	eD = 2
h8:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = eD
	eE = eC
	goto h6
h7:
	eD = 1
	goto h8
S:
	cr = jm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto a6
fG:
	if base.F64_ge(J, float64(0)) == 0 {
		goto h9
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto S
	}
h9:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto bM
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto bM
	}
	eH = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
ia:
	cr = base.I64_extend_i32_u(eH) | -2212217395085312
	goto a6
fH:
	jp = 9221120237041090560
	goto fI
bM:
	oD = 0
	eF = Fn2518(m, oD, 4)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = eF + oE
	jq = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = jq
	*(*int32)(unsafe.Add(a, uint32(bx))) = base.F64_lt(J, float64(0))
	if uint64(jq) < 4294967296 {
		goto ib
	}
	eG = 2
ic:
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = eG
	eH = eF
	goto ia
ib:
	eG = 1
	goto ic
T:
	cs = jr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto a7
fJ:
	if base.F64_ge(K, float64(0)) == 0 {
		goto id
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto T
	}
id:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto bN
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto bN
	}
	eK = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
ie:
	cs = base.I64_extend_i32_u(eK) | -2212217395085312
	goto a7
fK:
	ju = 9221120237041090560
	goto fL
bN:
	oF = 0
	eI = Fn2518(m, oF, 4)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, _consts[1]))
	by = eI + oG
	jv = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = jv
	*(*int32)(unsafe.Add(a, uint32(by))) = base.F64_lt(K, float64(0))
	if uint64(jv) < 4294967296 {
		goto ig
	}
	eJ = 2
ih:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = eJ
	eK = eI
	goto ie
ig:
	eJ = 1
	goto ih
c8:
	oK = Fn2540(m, eN, eM)
	a = m.M
	f = oK
	goto c9
r:
	aG = jw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto az
da:
	if base.F64_ge(L, float64(0)) == 0 {
		goto ii
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto r
	}
ii:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	eR = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
ij:
	aG = base.I64_extend_i32_u(eR) | -2212217395085312
	goto az
db:
	jz = 9221120237041090560
	goto dc
bO:
	oL = 0
	eP = Fn2518(m, oL, 4)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = eP + oM
	jA = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = jA
	*(*int32)(unsafe.Add(a, uint32(bA))) = base.F64_lt(L, float64(0))
	if uint64(jA) < 4294967296 {
		goto ik
	}
	eQ = 2
il:
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = eQ
	eR = eP
	goto ij
ik:
	eQ = 1
	goto il
dd:
	jB = -2243003720663040
	goto de
s:
	aH = jC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto aA
df:
	if base.F64_ge(N, float64(0)) == 0 {
		goto im
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto s
	}
im:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto bP
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto bP
	}
	eW = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
in:
	aH = base.I64_extend_i32_u(eW) | -2212217395085312
	goto aA
dg:
	jF = 9221120237041090560
	goto dh
bP:
	oP = 0
	eU = Fn2518(m, oP, 4)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = eU + oQ
	jG = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = jG
	*(*int32)(unsafe.Add(a, uint32(bB))) = base.F64_lt(N, float64(0))
	if uint64(jG) < 4294967296 {
		goto io
	}
	eV = 2
ip:
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = eV
	eW = eU
	goto in
io:
	eV = 1
	goto ip
di:
	jH = -2243003720663040
	goto dj
t:
	aI = jI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto aB
dk:
	if base.F64_ge(O, float64(0)) == 0 {
		goto iq
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto t
	}
iq:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto bQ
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto bQ
	}
	e1 = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
ir:
	aI = base.I64_extend_i32_u(e1) | -2212217395085312
	goto aB
dl:
	jL = 9221120237041090560
	goto dm
bQ:
	oS = 0
	eZ = Fn2518(m, oS, 4)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = eZ + oT
	jM = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = jM
	*(*int32)(unsafe.Add(a, uint32(bC))) = base.F64_lt(O, float64(0))
	if uint64(jM) < 4294967296 {
		goto is
	}
	e0 = 2
it:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = e0
	e1 = eZ
	goto ir
is:
	e0 = 1
	goto it
dn:
	jN = -2243003720663040
	goto do
u:
	aJ = jO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto aC
dp:
	if base.F64_ge(P, float64(0)) == 0 {
		goto iu
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto u
	}
iu:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto bR
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto bR
	}
	e6 = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
iv:
	aJ = base.I64_extend_i32_u(e6) | -2212217395085312
	goto aC
dq:
	jR = 9221120237041090560
	goto dr
bR:
	oV = 0
	e4 = Fn2518(m, oV, 4)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = e4 + oW
	jS = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = jS
	*(*int32)(unsafe.Add(a, uint32(bD))) = base.F64_lt(P, float64(0))
	if uint64(jS) < 4294967296 {
		goto iw
	}
	e5 = 2
ix:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = e5
	e6 = e4
	goto iv
iw:
	e5 = 1
	goto ix
ds:
	jT = -2243003720663040
	goto dt
v:
	aK = jU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Q)) | -2251799813685248
	goto aD
du:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto iy
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto v
	}
iy:
	if base.F64_ge(Q, float64(2.251799813685248e+15)) == 0 {
		goto bS
	}
	if base.F64_lt(Q, float64(2.251804108652544e+15)) == 0 {
		goto bS
	}
	fb = base.I32_trunc_sat_f64_u(base.F64_add(Q, float64(-2.251799813685248e+15)))
iz:
	aK = base.I64_extend_i32_u(fb) | -2212217395085312
	goto aD
dv:
	jX = 9221120237041090560
	goto dw
bS:
	oY = 0
	e9 = Fn2518(m, oY, 4)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = e9 + oZ
	jY = base.I64_trunc_sat_f64_u(base.F64_abs(Q))
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = jY
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.F64_lt(Q, float64(0))
	if uint64(jY) < 4294967296 {
		goto iA
	}
	fa = 2
iB:
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = fa
	fb = e9
	goto iz
iA:
	fa = 1
	goto iB
dx:
	jZ = -2243003720663040
	goto dy
w:
	aL = j0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(R)) | -2251799813685248
	goto aE
dz:
	if base.F64_ge(R, float64(0)) == 0 {
		goto iC
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto w
	}
iC:
	if base.F64_ge(R, float64(2.251799813685248e+15)) == 0 {
		goto bT
	}
	if base.F64_lt(R, float64(2.251804108652544e+15)) == 0 {
		goto bT
	}
	fg = base.I32_trunc_sat_f64_u(base.F64_add(R, float64(-2.251799813685248e+15)))
iD:
	aL = base.I64_extend_i32_u(fg) | -2212217395085312
	goto aE
dA:
	j3 = 9221120237041090560
	goto dB
bT:
	o1 = 0
	fe = Fn2518(m, o1, 4)
	a = m.M
	o2 = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = fe + o2
	j4 = base.I64_trunc_sat_f64_u(base.F64_abs(R))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = j4
	*(*int32)(unsafe.Add(a, uint32(bF))) = base.F64_lt(R, float64(0))
	if uint64(j4) < 4294967296 {
		goto iE
	}
	ff = 2
iF:
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ff
	fg = fe
	goto iD
iE:
	ff = 1
	goto iF
dC:
	j5 = -2243003720663040
	goto dD
x:
	aM = j6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto aF
dE:
	if base.F64_ge(S, float64(0)) == 0 {
		goto iG
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto x
	}
iG:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto bU
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto bU
	}
	fl = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
iH:
	aM = base.I64_extend_i32_u(fl) | -2212217395085312
	goto aF
dF:
	j9 = 9221120237041090560
	goto dG
bU:
	o4 = 0
	fj = Fn2518(m, o4, 4)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = fj + o5
	ka = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = ka
	*(*int32)(unsafe.Add(a, uint32(bG))) = base.F64_lt(S, float64(0))
	if uint64(ka) < 4294967296 {
		goto iI
	}
	fk = 2
iJ:
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = fk
	fl = fj
	goto iH
iI:
	fk = 1
	goto iJ
dH:
	kb = -2243003720663040
	goto dI
y:
	aN = kc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto aG
dJ:
	if base.F64_ge(T, float64(0)) == 0 {
		goto iK
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto y
	}
iK:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto bV
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto bV
	}
	fq = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
iL:
	aN = base.I64_extend_i32_u(fq) | -2212217395085312
	goto aG
dK:
	kf = 9221120237041090560
	goto dL
bV:
	o7 = 0
	fo = Fn2518(m, o7, 4)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = fo + o8
	kg = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = kg
	*(*int32)(unsafe.Add(a, uint32(bH))) = base.F64_lt(T, float64(0))
	if uint64(kg) < 4294967296 {
		goto iM
	}
	fp = 2
iN:
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = fp
	fq = fo
	goto iL
iM:
	fp = 1
	goto iN
dM:
	kh = -2243003720663040
	goto dN
z:
	aO = ki<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto aH
dO:
	if base.F64_ge(U, float64(0)) == 0 {
		goto iO
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto z
	}
iO:
	if base.F64_ge(U, float64(2.251799813685248e+15)) == 0 {
		goto bW
	}
	if base.F64_lt(U, float64(2.251804108652544e+15)) == 0 {
		goto bW
	}
	fv = base.I32_trunc_sat_f64_u(base.F64_add(U, float64(-2.251799813685248e+15)))
iP:
	aO = base.I64_extend_i32_u(fv) | -2212217395085312
	goto aH
dP:
	kl = 9221120237041090560
	goto dQ
bW:
	pa = 0
	ft = Fn2518(m, pa, 4)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = ft + pb
	km = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = km
	*(*int32)(unsafe.Add(a, uint32(bI))) = base.F64_lt(U, float64(0))
	if uint64(km) < 4294967296 {
		goto iQ
	}
	fu = 2
iR:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fu
	fv = ft
	goto iP
iQ:
	fu = 1
	goto iR
dR:
	kn = -2243003720663040
	goto dS
A:
	aP = ko<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto aI
dT:
	if base.F64_ge(V, float64(0)) == 0 {
		goto iS
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto A
	}
iS:
	if base.F64_ge(V, float64(2.251799813685248e+15)) == 0 {
		goto bX
	}
	if base.F64_lt(V, float64(2.251804108652544e+15)) == 0 {
		goto bX
	}
	fA = base.I32_trunc_sat_f64_u(base.F64_add(V, float64(-2.251799813685248e+15)))
iT:
	aP = base.I64_extend_i32_u(fA) | -2212217395085312
	goto aI
dU:
	kr = 9221120237041090560
	goto dV
bX:
	pd = 0
	fy = Fn2518(m, pd, 4)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = fy + pe
	ks = base.I64_trunc_sat_f64_u(base.F64_abs(V))
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = ks
	*(*int32)(unsafe.Add(a, uint32(bJ))) = base.F64_lt(V, float64(0))
	if uint64(ks) < 4294967296 {
		goto iU
	}
	fz = 2
iV:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = fz
	fA = fy
	goto iT
iU:
	fz = 1
	goto iV
dW:
	kt = -2243003720663040
	goto dX
B:
	aQ = ku<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto aJ
dY:
	if base.F64_ge(W, float64(0)) == 0 {
		goto iW
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto B
	}
iW:
	if base.F64_ge(W, float64(2.251799813685248e+15)) == 0 {
		goto bY
	}
	if base.F64_lt(W, float64(2.251804108652544e+15)) == 0 {
		goto bY
	}
	fF = base.I32_trunc_sat_f64_u(base.F64_add(W, float64(-2.251799813685248e+15)))
iX:
	aQ = base.I64_extend_i32_u(fF) | -2212217395085312
	goto aJ
dZ:
	kx = 9221120237041090560
	goto d0
bY:
	pg = 0
	fD = Fn2518(m, pg, 4)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = fD + ph
	ky = base.I64_trunc_sat_f64_u(base.F64_abs(W))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = ky
	*(*int32)(unsafe.Add(a, uint32(bK))) = base.F64_lt(W, float64(0))
	if uint64(ky) < 4294967296 {
		goto iY
	}
	fE = 2
iZ:
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = fE
	fF = fD
	goto iX
iY:
	fE = 1
	goto iZ
d1:
	kz = -2243003720663040
	goto d2
C:
	aR = kA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto aK
d3:
	if base.F64_ge(X, float64(0)) == 0 {
		goto i0
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto C
	}
i0:
	if base.F64_ge(X, float64(2.251799813685248e+15)) == 0 {
		goto bZ
	}
	if base.F64_lt(X, float64(2.251804108652544e+15)) == 0 {
		goto bZ
	}
	fK = base.I32_trunc_sat_f64_u(base.F64_add(X, float64(-2.251799813685248e+15)))
i1:
	aR = base.I64_extend_i32_u(fK) | -2212217395085312
	goto aK
d4:
	kD = 9221120237041090560
	goto d5
bZ:
	pj = 0
	fI = Fn2518(m, pj, 4)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = fI + pk
	kE = base.I64_trunc_sat_f64_u(base.F64_abs(X))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = kE
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.F64_lt(X, float64(0))
	if uint64(kE) < 4294967296 {
		goto i2
	}
	fJ = 2
i3:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = fJ
	fK = fI
	goto i1
i2:
	fJ = 1
	goto i3
d6:
	kF = -2243003720663040
	goto d7
D:
	aS = kG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto aL
d8:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto i4
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto D
	}
i4:
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto b0
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto b0
	}
	fP = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
i5:
	aS = base.I64_extend_i32_u(fP) | -2212217395085312
	goto aL
d9:
	kJ = 9221120237041090560
	goto ea
b0:
	pm = 0
	fN = Fn2518(m, pm, 4)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = fN + pn
	kK = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = kK
	*(*int32)(unsafe.Add(a, uint32(bM))) = base.F64_lt(Y, float64(0))
	if uint64(kK) < 4294967296 {
		goto i6
	}
	fO = 2
i7:
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = fO
	fP = fN
	goto i5
i6:
	fO = 1
	goto i7
eb:
	kL = -2243003720663040
	goto ec
E:
	aT = kM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto aM
ed:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto i8
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto E
	}
i8:
	if base.F64_ge(Z, float64(2.251799813685248e+15)) == 0 {
		goto b1
	}
	if base.F64_lt(Z, float64(2.251804108652544e+15)) == 0 {
		goto b1
	}
	fU = base.I32_trunc_sat_f64_u(base.F64_add(Z, float64(-2.251799813685248e+15)))
i9:
	aT = base.I64_extend_i32_u(fU) | -2212217395085312
	goto aM
ee:
	kP = 9221120237041090560
	goto ef
b1:
	pp = 0
	fS = Fn2518(m, pp, 4)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = fS + pq
	kQ = base.I64_trunc_sat_f64_u(base.F64_abs(Z))
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = kQ
	*(*int32)(unsafe.Add(a, uint32(bN))) = base.F64_lt(Z, float64(0))
	if uint64(kQ) < 4294967296 {
		goto ja
	}
	fT = 2
jb:
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = fT
	fU = fS
	goto i9
ja:
	fT = 1
	goto jb
eg:
	kR = -2243003720663040
	goto eh
ek:
	Fn2538(m, 42, 67144)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
el:
	if kV == 0 {
		bO = fW
		goto aN
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s3
	pw = Fn2524(m, b+112)
	a = m.M
	bO = base.B2i32(pw == 0)
	goto aN
em:
	kX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kX
	*(*int64)(unsafe.Add(a, uint32(l0))) = kX
	goto p
d:
	ct = kY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto aj
cp:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto jc
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto d
	}
jc:
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto b2
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto b2
	}
	f1 = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
jd:
	ct = base.I64_extend_i32_u(f1) | -2212217395085312
	goto aj
cq:
	k1 = 9221120237041090560
	goto cr
b2:
	pA = 0
	fZ = Fn2518(m, pA, 4)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = fZ + pB
	k2 = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = k2
	*(*int32)(unsafe.Add(a, uint32(bP))) = base.F64_lt(aa, float64(0))
	if uint64(k2) < 4294967296 {
		goto je
	}
	f0 = 2
jf:
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = f0
	f1 = fZ
	goto jd
je:
	f0 = 1
	goto jf
e:
	cu = k3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto ak
cs:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto jg
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto e
	}
jg:
	if base.F64_ge(ab, float64(2.251799813685248e+15)) == 0 {
		goto b3
	}
	if base.F64_lt(ab, float64(2.251804108652544e+15)) == 0 {
		goto b3
	}
	f4 = base.I32_trunc_sat_f64_u(base.F64_add(ab, float64(-2.251799813685248e+15)))
jh:
	cu = base.I64_extend_i32_u(f4) | -2212217395085312
	goto ak
ct:
	k6 = 9221120237041090560
	goto cu
b3:
	pC = 0
	f2 = Fn2518(m, pC, 4)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = f2 + pD
	k7 = base.I64_trunc_sat_f64_u(base.F64_abs(ab))
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = k7
	*(*int32)(unsafe.Add(a, uint32(bQ))) = base.F64_lt(ab, float64(0))
	if uint64(k7) < 4294967296 {
		goto ji
	}
	f3 = 2
jj:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = f3
	f4 = f2
	goto jh
ji:
	f3 = 1
	goto jj
f:
	cv = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto al
cv:
	if base.F64_ge(c, float64(0)) == 0 {
		goto jk
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
jk:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto b4
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto b4
	}
	f7 = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
jl:
	cv = base.I64_extend_i32_u(f7) | -2212217395085312
	goto al
cw:
	la = 9221120237041090560
	goto cx
b4:
	pE = 0
	f5 = Fn2518(m, pE, 4)
	a = m.M
	pF = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = f5 + pF
	lb = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = lb
	*(*int32)(unsafe.Add(a, uint32(bR))) = base.F64_lt(c, float64(0))
	if uint64(lb) < 4294967296 {
		goto jm
	}
	f6 = 2
jn:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = f6
	f7 = f5
	goto jl
jm:
	f6 = 1
	goto jn
g:
	cw = lc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto am
cy:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto jo
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto g
	}
jo:
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto b5
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto b5
	}
	ga = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
jp:
	cw = base.I64_extend_i32_u(ga) | -2212217395085312
	goto am
cz:
	lf = 9221120237041090560
	goto cA
b5:
	pG = 0
	f8 = Fn2518(m, pG, 4)
	a = m.M
	pH = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = f8 + pH
	lg = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = lg
	*(*int32)(unsafe.Add(a, uint32(bS))) = base.F64_lt(ac, float64(0))
	if uint64(lg) < 4294967296 {
		goto jq
	}
	f9 = 2
jr:
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = f9
	ga = f8
	goto jp
jq:
	f9 = 1
	goto jr
h:
	cx = lh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto an
cB:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto js
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto h
	}
js:
	if base.F64_ge(ad, float64(2.251799813685248e+15)) == 0 {
		goto b6
	}
	if base.F64_lt(ad, float64(2.251804108652544e+15)) == 0 {
		goto b6
	}
	gd = base.I32_trunc_sat_f64_u(base.F64_add(ad, float64(-2.251799813685248e+15)))
jt:
	cx = base.I64_extend_i32_u(gd) | -2212217395085312
	goto an
cC:
	lk = 9221120237041090560
	goto cD
b6:
	pI = 0
	gb = Fn2518(m, pI, 4)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = gb + pJ
	ll = base.I64_trunc_sat_f64_u(base.F64_abs(ad))
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = ll
	*(*int32)(unsafe.Add(a, uint32(bT))) = base.F64_lt(ad, float64(0))
	if uint64(ll) < 4294967296 {
		goto ju
	}
	gc = 2
jv:
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = gc
	gd = gb
	goto jt
ju:
	gc = 1
	goto jv
i:
	cy = lm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	goto ao
cE:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto jw
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto i
	}
jw:
	if base.F64_ge(ae, float64(2.251799813685248e+15)) == 0 {
		goto b7
	}
	if base.F64_lt(ae, float64(2.251804108652544e+15)) == 0 {
		goto b7
	}
	gg = base.I32_trunc_sat_f64_u(base.F64_add(ae, float64(-2.251799813685248e+15)))
jx:
	cy = base.I64_extend_i32_u(gg) | -2212217395085312
	goto ao
cF:
	lp = 9221120237041090560
	goto cG
b7:
	pK = 0
	ge = Fn2518(m, pK, 4)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = ge + pL
	lq = base.I64_trunc_sat_f64_u(base.F64_abs(ae))
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = lq
	*(*int32)(unsafe.Add(a, uint32(bU))) = base.F64_lt(ae, float64(0))
	if uint64(lq) < 4294967296 {
		goto jy
	}
	gf = 2
jz:
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = gf
	gg = ge
	goto jx
jy:
	gf = 1
	goto jz
j:
	cz = lr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
	goto ap
cH:
	if base.F64_ge(af, float64(0)) == 0 {
		goto jA
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		goto j
	}
jA:
	if base.F64_ge(af, float64(2.251799813685248e+15)) == 0 {
		goto b8
	}
	if base.F64_lt(af, float64(2.251804108652544e+15)) == 0 {
		goto b8
	}
	gj = base.I32_trunc_sat_f64_u(base.F64_add(af, float64(-2.251799813685248e+15)))
jB:
	cz = base.I64_extend_i32_u(gj) | -2212217395085312
	goto ap
cI:
	lu = 9221120237041090560
	goto cJ
b8:
	pM = 0
	gh = Fn2518(m, pM, 4)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = gh + pN
	lv = base.I64_trunc_sat_f64_u(base.F64_abs(af))
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = lv
	*(*int32)(unsafe.Add(a, uint32(bV))) = base.F64_lt(af, float64(0))
	if uint64(lv) < 4294967296 {
		goto jC
	}
	gi = 2
jD:
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = gi
	gj = gh
	goto jB
jC:
	gi = 1
	goto jD
k:
	cA = lw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto aq
cK:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto jE
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto k
	}
jE:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto b9
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto b9
	}
	gm = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
jF:
	cA = base.I64_extend_i32_u(gm) | -2212217395085312
	goto aq
cL:
	lz = 9221120237041090560
	goto cM
b9:
	pO = 0
	gk = Fn2518(m, pO, 4)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = gk + pP
	lA = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = lA
	*(*int32)(unsafe.Add(a, uint32(bW))) = base.F64_lt(ag, float64(0))
	if uint64(lA) < 4294967296 {
		goto jG
	}
	gl = 2
jH:
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = gl
	gm = gk
	goto jF
jG:
	gl = 1
	goto jH
l:
	cB = lB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto ar
cN:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto jI
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto l
	}
jI:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto ca
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto ca
	}
	gq = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
jJ:
	cB = base.I64_extend_i32_u(gq) | -2212217395085312
	goto ar
cO:
	lE = 9221120237041090560
	goto cP
ca:
	pQ = 0
	gn = Fn2518(m, pQ, 4)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = gn + pR
	lF = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = lF
	*(*int32)(unsafe.Add(a, uint32(bX))) = base.F64_lt(ah, float64(0))
	if uint64(lF) < 4294967296 {
		goto jK
	}
	gp = 2
jL:
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = gp
	gq = gn
	goto jJ
jK:
	gp = 1
	goto jL
m:
	cC = lG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
	goto as
cQ:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto jM
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto m
	}
jM:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto cb
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto cb
	}
	gt = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
jN:
	cC = base.I64_extend_i32_u(gt) | -2212217395085312
	goto as
cR:
	lJ = 9221120237041090560
	goto cS
cb:
	pS = 0
	gr = Fn2518(m, pS, 4)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = gr + pT
	lK = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(bY))) = base.F64_lt(ai, float64(0))
	if uint64(lK) < 4294967296 {
		goto jO
	}
	gs = 2
jP:
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = gs
	gt = gr
	goto jN
jO:
	gs = 1
	goto jP
n:
	cD = lL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aj)) | -2251799813685248
	goto at
cT:
	if base.F64_ge(aj, float64(0)) == 0 {
		goto jQ
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		goto n
	}
jQ:
	if base.F64_ge(aj, float64(2.251799813685248e+15)) == 0 {
		goto cc
	}
	if base.F64_lt(aj, float64(2.251804108652544e+15)) == 0 {
		goto cc
	}
	gw = base.I32_trunc_sat_f64_u(base.F64_add(aj, float64(-2.251799813685248e+15)))
jR:
	cD = base.I64_extend_i32_u(gw) | -2212217395085312
	goto at
cU:
	lO = 9221120237041090560
	goto cV
cc:
	pU = 0
	gu = Fn2518(m, pU, 4)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = gu + pV
	lP = base.I64_trunc_sat_f64_u(base.F64_abs(aj))
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = lP
	*(*int32)(unsafe.Add(a, uint32(bZ))) = base.F64_lt(aj, float64(0))
	if uint64(lP) < 4294967296 {
		goto jS
	}
	gv = 2
jT:
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = gv
	gw = gu
	goto jR
jS:
	gv = 1
	goto jT
o:
	cE = lQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ak)) | -2251799813685248
	goto au
cW:
	if base.F64_ge(ak, float64(0)) == 0 {
		goto jU
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		goto o
	}
jU:
	if base.F64_ge(ak, float64(2.251799813685248e+15)) == 0 {
		goto cd
	}
	if base.F64_lt(ak, float64(2.251804108652544e+15)) == 0 {
		goto cd
	}
	gz = base.I32_trunc_sat_f64_u(base.F64_add(ak, float64(-2.251799813685248e+15)))
jV:
	cE = base.I64_extend_i32_u(gz) | -2212217395085312
	goto au
cX:
	lT = 9221120237041090560
	goto cY
cd:
	pW = 0
	gx = Fn2518(m, pW, 4)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = gx + pX
	lU = base.I64_trunc_sat_f64_u(base.F64_abs(ak))
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = lU
	*(*int32)(unsafe.Add(a, uint32(b0))) = base.F64_lt(ak, float64(0))
	if uint64(lU) < 4294967296 {
		goto jW
	}
	gy = 2
jX:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = gy
	gz = gx
	goto jV
jW:
	gy = 1
	goto jX
cZ:
	lV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lV
	*(*int64)(unsafe.Add(a, uint32(l0))) = lV
	goto p
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f8, b, f9, ga, ay, az, V, t, gb, gc, gd, ge, c, gf, u, aA int32
	var aB, gg, aC, gh, aD, W, gi, gj, aE, gk, aF, e, aG, gl, aH, gm int32
	var h, d, gn, aI, gp, aJ, aK, gq, gr, gs, aL, gt, aM, gu, gv, aN int32
	var gw, aO, aP, gx, gy, gz, aQ, gA, aR, gB, gC, aS, gD, aT, aU, gE int32
	var gF, gG, aV, gH, aW, gI, gJ, aX, gK, aY, aZ, gL, gM, a0, a1, gN int32
	var a2, gO, gP, a3, gQ, a4, a5, gR, gS, gT, a6, gU, a7, gV, gW, a8 int32
	var gX, a9, ba, gY, gZ, g0, bb, g1, bc, g2, g3, bd, g4, be, bf, g5 int32
	var g6, g7, g8, bg, g9, bh, bi, ha, hb, hc, hd, bj, he, bk, bl, hf int32
	var hg, hh, hi, hj, hk, hl, bm, hm, bn, bo, hn, ho, hp, hq, bp, hr int32
	var bq, br, hs, ht, hu, hv, bs, hw, bt, bu, hx, hy, hz, hA, hB, bv int32
	var hC, bw, bx, hD, hE, hF, hG, by, hH, bz, bA, hI, hJ, hK, hL, hM int32
	var bB, hN, bC, bD, hO, hP, bE, bF, hQ, bG, bH, bI, hR, bJ, bK, bL int32
	var hS, bM, bN, bO, hT, bP, bQ, hU, bR, bS, X, v, hV, hW, hX, hY int32
	var w, hZ, h0, x, bT, bU, bV, j, h1, h2, bW, h3, h4, k, h5, q int32
	var Y, bX, Z, h6, h7, h8, aa, ab, ac, h9, ia, bY, bZ, ib, ic, b0 int32
	var id, b1, b2, ie, ig, ih, ii, b3, ij, b4, b5, ik, il, im, b6, b7 int32
	var ad, y, in, io, ip, iq, z, ir, is, A, b8, b9, ca, it, cb, iu int32
	var cc, cd, iv, iw, ix, ce, iy, cf, iz, iA, cg, ch, ae, B, iB, iC int32
	var iD, iE, C, iF, iG, D, ci, cj, ck, iH, iI, iJ, cl, cm, iK, cn int32
	var iL, iM, iN, co, cp, iO, cq, iP, iQ, cr, cs, iR, ct, iS, iT, iU int32
	var cu, iV, cv, iW, cw, cx, af, E, iX, iY, iZ, i0, F, i1, i2, G int32
	var cy, cz, cA, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, cB int32
	var jf, cC, cD, jg, jh, ji, cE, cF, ag, H, jj, jk, jl, jm, I, jn int32
	var jo, J, cG, cH, cI, K, cJ, jp, cK, jq, jr, l, js, r, ah, cL int32
	var ai, jt, ju, jv, aj, ak, al, jw, jx, cM, cN, jy, jz, cO, jA, cP int32
	var cQ, jB, jC, jD, jE, jF, jG, cR, jH, cS, cT, jI, jJ, jK, jL, cU int32
	var jM, cV, cW, jN, jO, jP, cX, p, jQ, jR, g, cY, am, jS, jT, jU int32
	var cZ, jV, c0, c1, jW, c2, jX, jY, jZ, c3, j0, c4, c5, j1, j2, j3 int32
	var c6, j4, c7, j5, c8, j6, c9, j7, da, j8, db, j9, dc, ka, dd, de int32
	var kb, df, dg, an, L, kc, kd, ke, kf, N, kg, kh, O, dh, di, dj int32
	var i, ki, kj, kk, dk, kl, km, n, kn, s, ao, dl, ap, ko, kp, kq int32
	var aq, ar, as, kr, ks, dm, dn, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, do, dp, at, P, kG, kH, kI, kJ, Q, kK, kL, R int32
	var dq, dr, ds, kM, kN, dt, kO, du, kP, kQ, kR, kS, dv, dw, kT, dx int32
	var kU, kV, dy, dz, kW, dA, kX, kY, kZ, dB, k0, dC, k1, k2, k3, dD int32
	var k4, dE, k5, k6, k7, dF, k8, dG, k9, la, dH, dI, lb, dJ, lc, ld int32
	var le, dK, lf, dL, lg, lh, li, lj, dM, lk, dN, ll, lm, ln, dO, lo int32
	var dP, lp, lq, lr, ls, dQ, lt, dR, lu, lv, lw, dS, lx, dT, ly, lz int32
	var lA, dU, lB, dV, lC, lD, lE, dW, lF, dX, lG, lH, lI, dY, lJ, dZ int32
	var lK, lL, d0, d1, lM, d2, lN, lO, lP, d3, lQ, d4, lR, lS, lT, d5 int32
	var lU, d6, lV, lW, lX, d7, lY, d8, lZ, l3, l4, d9, l5, ea, l6, l7 int32
	var l8, eb, l9, ec, ma, mb, mc, ed, md, ee, me, mf, mg, ef, mh, eg int32
	var mi, mj, mk, eh, ml, ei, mm, mn, mo, ej, mp, ek, mq, mr, ms, el int32
	var mt, em, mu, mv, mw, en, mx, eo, my, mz, mA, ep, mB, eq, mC, mD int32
	var mE, er, mF, es, mG, mH, mI, et, mJ, eu, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl int32
	var f, ev, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int64
	var ew, ex, ey, nA, nB, ez, eA, eB, nC, nD, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, nE, nF, eL, eM, eN, nG, nH, eO, eP, eQ, nI, nJ, eR int64
	var eS, eT, eU, eV, nK, nL, eW, eX, eY, nM, nN, eZ, e0, e1, e2, e3 int64
	var nO, nP, nQ, nR, e4, e5, nS, e6, nT, nU, nV, e7, nW, nX, nY, nZ int64
	var au, n0, n1, n2, e8, e9, fa, n3, n4, n5, n6, n7, n8, n9, oa, ob int64
	var fb, fc, oc, od, oe, of, og, oh, oi, oj, ok, ol, fd, fe, om, on int64
	var oo, op, oq, or, os, ot, ou, ov, ff, ow, fg, fh, ox, oy, fi, fj int64
	var fk, fl, oz, oA, fm, oB, oC, oD, fn, fo, oE, oF, oG, oH, oI, oJ int64
	var oK, oL, fp, fq, fr, fs, oM, oN, oO, oP, oQ, oR, ft, fu, oS, oT int64
	var fv, fw, S, oU, oV, oW, oX, fx, fy, oY, oZ, o0, o1, o2, o3, o4 int64
	var o5, T, fz, fA, o6, fB, o7, o8, o9, pa, av, pb, pc, fC, pd, fD int64
	var pe, pf, fE, U, fF, fG, pg, ph, pi, pj, fH, pk, pl, pm, fI, o int64
	var fJ, fK, pn, po, pp, pq, pr, ps, pt, aw, pu, pv, pw, px, py, fL int64
	var fM, pz, fN, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM int64
	var pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2 int64
	var p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi int64
	var qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy int64
	var qz, qA, fO, fP, fQ, fR, fS, fT, fU, qB, qC, qD, qE, qF, qG, qH int64
	var qI, qJ, fV, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW int64
	var qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int64
	var rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int64
	var rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI int64
	var fW, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX int64
	var rY, rZ, r0, r1, r2, r3, fX, r4, r5, r6, r7, r8, r9, sa, sb, sc int64
	var sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss int64
	var st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI int64
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY int64
	var sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te int64
	var tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu int64
	var tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK int64
	var tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0 int64
	var t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug int64
	var uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw int64
	var ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, fY, fZ, uJ, uK int64
	var f0 int64
	var uL, uM, uN, uO, uP, uQ, uR, uS, f1, f2, uT, uU, uV, uW, uX, uY float64
	var uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, f3, ax, f4, f5, va float64
	var f6, f7, vb, vc, vd, ve, vf, vg float64
	f8 = m.G0
	b = f8 - 7360
	m.G0 = b
	if 33030144 <= uint32(b+3248) {
		goto q
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f9-(b+3248)) < 131073 {
		goto q
	}
	Fn937(m, b+3248)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
q:
	f = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[12]))))
	V = ay * 12
	t = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	gb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	if uint32(gb) <= uint32(t) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))) = t + az
	gc = *(*int32)(unsafe.Add(a, _consts[15]))
	gd = 37
	*(*uint8)(unsafe.Add(a, uint32(gc+int32(uint32(t)>>4)))) = uint8(gd)
	c = t
D:
	gf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gf+c))) = 0
	u = c + 32
	aA = 0
E:
	aB = 0
	gg = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = gg + u
	*(*uint8)(unsafe.Add(a, uint32(aC+-16))) = uint8(aB)
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(aC+-24))) = ev
	gh = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = gh + u
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(aD+-8))) = ev
	W = aA + 2
	if 22 != W {
		u = u + 32
		aA = W
		goto E
	}
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = gj + c + W<<4
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+16)) = uint8(gi)
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gk+c)+4)) = 23
	aF = 0
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	aG = Fn2518(m, aF, 6)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = aG + gl
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH))) = e + 44
	gm = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + h
	gn = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(gn)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(aG)
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	if aI == gm {
		goto r
	}
	if uint32(c) < uint32(aI) {
		goto F
	}
	gp = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = int32(uint32(c) >> 5)
	aK = gp + aJ&134217472 + aJ&224
	nm = *(*int64)(unsafe.Add(a, uint32(aK)))
	nn = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if nm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nn^-1) == 0 {
		goto r
	}
F:
	gq = *(*int32)(unsafe.Add(a, _consts[10]))
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(c)>>9)))) = uint8(gr)
r:
	gs = 0
	aL = Fn2518(m, gs, 6)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = aL + gt
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aM))) = e + 47
	gu = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(gu)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(aL)
	gv = 0
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	if aN == gv {
		goto s
	}
	if uint32(c) < uint32(aN) {
		goto G
	}
	gw = *(*int32)(unsafe.Add(a, _consts[9]))
	aO = int32(uint32(c) >> 5)
	aP = gw + aO&134217472 + aO&224
	no = *(*int64)(unsafe.Add(a, uint32(aP)))
	np = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if no&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(np^-1) == 0 {
		goto s
	}
G:
	gx = *(*int32)(unsafe.Add(a, _consts[10]))
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(gx+int32(uint32(c)>>9)))) = uint8(gy)
s:
	gz = 0
	aQ = Fn2518(m, gz, 6)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = aQ + gA
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aR))) = e + 54
	gB = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(gB)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(aQ)
	gC = 0
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	if aS == gC {
		goto t
	}
	if uint32(c) < uint32(aS) {
		goto H
	}
	gD = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = int32(uint32(c) >> 5)
	aU = gD + aT&134217472 + aT&224
	nq = *(*int64)(unsafe.Add(a, uint32(aU)))
	nr = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	if nq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nr^-1) == 0 {
		goto t
	}
H:
	gE = *(*int32)(unsafe.Add(a, _consts[10]))
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(gE+int32(uint32(c)>>9)))) = uint8(gF)
t:
	gG = 0
	aV = Fn2518(m, gG, 6)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = aV + gH
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aW))) = e + 56
	gI = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(gI)
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = base.F64_convert_i32_u(aV)
	gJ = 0
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	if aX == gJ {
		goto u
	}
	if uint32(c) < uint32(aX) {
		goto I
	}
	gK = *(*int32)(unsafe.Add(a, _consts[9]))
	aY = int32(uint32(c) >> 5)
	aZ = gK + aY&134217472 + aY&224
	ns = *(*int64)(unsafe.Add(a, uint32(aZ)))
	nt = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if ns&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nt^-1) == 0 {
		goto u
	}
I:
	gL = *(*int32)(unsafe.Add(a, _consts[10]))
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(gL+int32(uint32(c)>>9)))) = uint8(gM)
u:
	a0 = 0
	a1 = Fn2518(m, a0, 6)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = a1 + gN
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2))) = e + 58
	gO = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(gO)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = base.F64_convert_i32_u(a1)
	gP = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a3 == gP {
		goto v
	}
	if uint32(c) < uint32(a3) {
		goto J
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[9]))
	a4 = int32(uint32(c) >> 5)
	a5 = gQ + a4&134217472 + a4&224
	nu = *(*int64)(unsafe.Add(a, uint32(a5)))
	nv = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	if nu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nv^-1) == 0 {
		goto v
	}
J:
	gR = *(*int32)(unsafe.Add(a, _consts[10]))
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(gR+int32(uint32(c)>>9)))) = uint8(gS)
v:
	gT = 0
	a6 = Fn2518(m, gT, 6)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = a6 + gU
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a7))) = e + 62
	gV = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(gV)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(a6)
	gW = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a8 == gW {
		goto w
	}
	if uint32(c) < uint32(a8) {
		goto K
	}
	gX = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = int32(uint32(c) >> 5)
	ba = gX + a9&134217472 + a9&224
	nw = *(*int64)(unsafe.Add(a, uint32(ba)))
	nx = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if nw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nx^-1) == 0 {
		goto w
	}
K:
	gY = *(*int32)(unsafe.Add(a, _consts[10]))
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(gY+int32(uint32(c)>>9)))) = uint8(gZ)
w:
	g0 = 0
	bb = Fn2518(m, g0, 6)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = bb + g1
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bc))) = e + 63
	g2 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(g2)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(bb)
	g3 = 0
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	if bd == g3 {
		goto x
	}
	if uint32(c) < uint32(bd) {
		goto L
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[9]))
	be = int32(uint32(c) >> 5)
	bf = g4 + be&134217472 + be&224
	ny = *(*int64)(unsafe.Add(a, uint32(bf)))
	nz = *(*int64)(unsafe.Add(a, uint32(bf)+16))
	if ny&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nz^-1) == 0 {
		goto x
	}
L:
	g5 = *(*int32)(unsafe.Add(a, _consts[10]))
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g5+int32(uint32(c)>>9)))) = uint8(g6)
x:
	ew = 4679431877616992256
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ew
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ex
	Fn1471(m, b+5312, b+2432)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	uL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ey)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = uL
	if uint32(base.I32_wrap_i64(ey)) < 3 {
		goto c
	}
	g8 = 0
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	if bg == g8 {
		goto c
	}
	if uint32(c) < uint32(bg) {
		goto M
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[9]))
	bh = int32(uint32(c) >> 5)
	bi = g9 + bh&134217472 + bh&224
	nA = *(*int64)(unsafe.Add(a, uint32(bi)))
	nB = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	if nA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nB^-1) == 0 {
		goto c
	}
M:
	ha = *(*int32)(unsafe.Add(a, _consts[10]))
	hb = 1
	*(*uint8)(unsafe.Add(a, uint32(ha+int32(uint32(c)>>9)))) = uint8(hb)
c:
	ez = 4679434076640247808
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ez
	eA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eA
	Fn1471(m, b+5312, b+2416)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	uM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(eB)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = uM
	if uint32(base.I32_wrap_i64(eB)) < 3 {
		goto d
	}
	hd = 0
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	if bj == hd {
		goto d
	}
	if uint32(c) < uint32(bj) {
		goto N
	}
	he = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = int32(uint32(c) >> 5)
	bl = he + bk&134217472 + bk&224
	nC = *(*int64)(unsafe.Add(a, uint32(bl)))
	nD = *(*int64)(unsafe.Add(a, uint32(bl)+16))
	if nC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nD^-1) == 0 {
		goto d
	}
N:
	hf = *(*int32)(unsafe.Add(a, _consts[10]))
	hg = 1
	*(*uint8)(unsafe.Add(a, uint32(hf+int32(uint32(c)>>9)))) = uint8(hg)
d:
	eC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = eC
	eD = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eC
	Fn1471(m, b+3232, b+2400)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	eE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eE
	eF = 4679436825419317248
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eE
	Fn1471(m, b+3216, b+2384)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	eG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eG
	eH = 4679438474686758912
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eG
	Fn1471(m, b+3200, b+2368)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	eI = 4679440123954200576
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eI
	eJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eJ
	Fn1471(m, b+5312, b+2352)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	uN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(eK)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = uN
	if uint32(base.I32_wrap_i64(eK)) < 3 {
		goto e
	}
	hl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	if bm == hl {
		goto e
	}
	if uint32(c) < uint32(bm) {
		goto O
	}
	hm = *(*int32)(unsafe.Add(a, _consts[9]))
	bn = int32(uint32(c) >> 5)
	bo = hm + bn&134217472 + bn&224
	nE = *(*int64)(unsafe.Add(a, uint32(bo)))
	nF = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	if nE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nF^-1) == 0 {
		goto e
	}
O:
	hn = *(*int32)(unsafe.Add(a, _consts[10]))
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(c)>>9)))) = uint8(ho)
e:
	eL = 4679441773221642240
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eL
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eM
	Fn1471(m, b+5312, b+2336)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	uO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(eN)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = uO
	if uint32(base.I32_wrap_i64(eN)) < 3 {
		goto f
	}
	hq = 0
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	if bp == hq {
		goto f
	}
	if uint32(c) < uint32(bp) {
		goto P
	}
	hr = *(*int32)(unsafe.Add(a, _consts[9]))
	bq = int32(uint32(c) >> 5)
	br = hr + bq&134217472 + bq&224
	nG = *(*int64)(unsafe.Add(a, uint32(br)))
	nH = *(*int64)(unsafe.Add(a, uint32(br)+16))
	if nG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nH^-1) == 0 {
		goto f
	}
P:
	hs = *(*int32)(unsafe.Add(a, _consts[10]))
	ht = 1
	*(*uint8)(unsafe.Add(a, uint32(hs+int32(uint32(c)>>9)))) = uint8(ht)
f:
	eO = 4679443422489083904
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eO
	eP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eP
	Fn1471(m, b+5312, b+2320)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	uP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(eQ)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = uP
	if uint32(base.I32_wrap_i64(eQ)) < 3 {
		goto g
	}
	hv = 0
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	if bs == hv {
		goto g
	}
	if uint32(c) < uint32(bs) {
		goto Q
	}
	hw = *(*int32)(unsafe.Add(a, _consts[9]))
	bt = int32(uint32(c) >> 5)
	bu = hw + bt&134217472 + bt&224
	nI = *(*int64)(unsafe.Add(a, uint32(bu)))
	nJ = *(*int64)(unsafe.Add(a, uint32(bu)+16))
	if nI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nJ^-1) == 0 {
		goto g
	}
Q:
	hx = *(*int32)(unsafe.Add(a, _consts[10]))
	hy = 1
	*(*uint8)(unsafe.Add(a, uint32(hx+int32(uint32(c)>>9)))) = uint8(hy)
g:
	eR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eR
	eS = 4679445071756525568
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eR
	Fn1471(m, b+3184, b+2304)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	eT = 4679446721023967232
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = eT
	eU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eU
	Fn1471(m, b+5312, b+2288)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	uQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(eV)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = uQ
	if uint32(base.I32_wrap_i64(eV)) < 3 {
		goto h
	}
	hB = 0
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	if bv == hB {
		goto h
	}
	if uint32(c) < uint32(bv) {
		goto R
	}
	hC = *(*int32)(unsafe.Add(a, _consts[9]))
	bw = int32(uint32(c) >> 5)
	bx = hC + bw&134217472 + bw&224
	nK = *(*int64)(unsafe.Add(a, uint32(bx)))
	nL = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	if nK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nL^-1) == 0 {
		goto h
	}
R:
	hD = *(*int32)(unsafe.Add(a, _consts[10]))
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(hD+int32(uint32(c)>>9)))) = uint8(hE)
h:
	eW = 4679447820535595008
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = eW
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eX
	Fn1471(m, b+5312, b+2272)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	uR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(eY)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = uR
	if uint32(base.I32_wrap_i64(eY)) < 3 {
		goto i
	}
	hG = 0
	by = *(*int32)(unsafe.Add(a, _consts[8]))
	if by == hG {
		goto i
	}
	if uint32(c) < uint32(by) {
		goto S
	}
	hH = *(*int32)(unsafe.Add(a, _consts[9]))
	bz = int32(uint32(c) >> 5)
	bA = hH + bz&134217472 + bz&224
	nM = *(*int64)(unsafe.Add(a, uint32(bA)))
	nN = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	if nM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nN^-1) == 0 {
		goto i
	}
S:
	hI = *(*int32)(unsafe.Add(a, _consts[10]))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hI+int32(uint32(c)>>9)))) = uint8(hJ)
i:
	eZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = eZ
	e0 = 4679448920047222784
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eZ
	Fn1471(m, b+3168, b+2256)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e1
	e2 = 4679450569314664448
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e1
	Fn1471(m, b+3152, b+2240)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	uS = *(*float64)(unsafe.Add(a, _consts[27]))
	e3 = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e3)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = uS
	if uint32(base.I32_wrap_i64(e3)) < 3 {
		goto j
	}
	hM = 0
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	if bB == hM {
		goto j
	}
	if uint32(c) < uint32(bB) {
		goto T
	}
	hN = *(*int32)(unsafe.Add(a, _consts[9]))
	bC = int32(uint32(c) >> 5)
	bD = hN + bC&134217472 + bC&224
	nO = *(*int64)(unsafe.Add(a, uint32(bD)))
	nP = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if nO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nP^-1) == 0 {
		goto j
	}
T:
	hO = *(*int32)(unsafe.Add(a, _consts[10]))
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(c)>>9)))) = uint8(hP)
j:
	bE = 0
	bF = Fn2518(m, bE, 6)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = bF + hQ
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bG))) = e + 35
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(bF)
	bH = 0
	bI = Fn2518(m, bH, 6)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = bI + hR
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e + 36
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(bI)
	bK = 0
	bL = Fn2518(m, bK, 6)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = bL + hS
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bM))) = e + 37
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	f1 = base.F64_convert_i32_u(bL)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = f1
	bN = 0
	bO = Fn2518(m, bN, 6)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = bO + hT
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bP))) = e + 38
	bQ = b + 3088
	hU = 4
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[12]))))
	X = bR * 12
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	hV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	if uint32(hV) <= uint32(v) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13]))) = v + bS
	hW = *(*int32)(unsafe.Add(a, _consts[15]))
	hX = 7
	*(*uint8)(unsafe.Add(a, uint32(hW+int32(uint32(v)>>4)))) = uint8(hX)
	w = v
V:
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bQ))) = base.F64_convert_i32_u(w)
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = h0 + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(hU)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(hZ)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	bT = w + 16
	bU = 2147483647
	if uint32(bT) < uint32(bU) {
		goto W
	}
	bV = bU
X:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bV
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	j = h + base.I32_trunc_sat_f64_u(f2)
	uT = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = uT
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(nQ)
	uU = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = uU
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(nR)
	h1 = 1542
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(h1)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = f1
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = base.F64_convert_i32_u(bO)
	h2 = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(h2)
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if bW != 0 {
		goto Y
	}
	h3 = 0
	h4 = m.G0
	k = h4 - 32
	m.G0 = k
	h5 = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[31])))
	Y = Fn2609(m, q, q)
	a = m.M
	bX = q << 3
	if bX == h3 {
		goto Z
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	h6 = *(*int32)(unsafe.Add(a, uint32(Z+Y)+4))
	base.MemoryCopy(m, Z+h6, Z+68736, bX)
Z:
	if q < 1 {
		goto aa
	}
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = 68736
	ab = h7
	ac = h8
ab:
	e4 = *(*int64)(unsafe.Add(a, uint32(ac+aa)))
	if e4&-8796093022208 != -1618481116086272 {
		bY = ac
		goto ac
	}
	h9 = Fn2618(m, base.I32_wrap_i64(e4))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(h9)
	e5 = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = e5
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = e5
	nS = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = nS
	Fn2615(m, Y, ab, k)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = ia
ac:
	bZ = ab + 1
	if q != bZ {
		aa = aa + 8
		ab = bZ
		ac = bY
		goto ab
	}
aa:
	m.G0 = k + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(Y)
	e6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e6
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = nV
	Fn1490(m, b+5312, b+2224, 1052864, b+2208)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
ad:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(e7)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = f2
	if uint32(base.I32_wrap_i64(e7)) < 3 {
		goto k
	}
	ic = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b0 == ic {
		goto k
	}
	if uint32(c) < uint32(b0) {
		goto ae
	}
	id = *(*int32)(unsafe.Add(a, _consts[9]))
	b1 = int32(uint32(c) >> 5)
	b2 = id + b1&134217472 + b1&224
	nW = *(*int64)(unsafe.Add(a, uint32(b2)))
	nX = *(*int64)(unsafe.Add(a, uint32(b2)+16))
	if nW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nX^-1) == 0 {
		goto k
	}
ae:
	ie = *(*int32)(unsafe.Add(a, _consts[10]))
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(ie+int32(uint32(c)>>9)))) = uint8(ig)
k:
	ih = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(ih)
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = 4678295532349685760
	ii = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b3 == ii {
		goto y
	}
	if uint32(c) < uint32(b3) {
		goto af
	}
	ij = *(*int32)(unsafe.Add(a, _consts[9]))
	b4 = int32(uint32(c) >> 5)
	b5 = ij + b4&134217472 + b4&224
	nY = *(*int64)(unsafe.Add(a, uint32(b5)))
	nZ = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	if nY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(nZ^-1) == 0 {
		goto y
	}
af:
	ik = *(*int32)(unsafe.Add(a, _consts[10]))
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(ik+int32(uint32(c)>>9)))) = uint8(il)
y:
	im = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[12]))))
	ad = b6 * 12
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13])))
	in = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	if uint32(in) <= uint32(y) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13]))) = y + b7
	io = *(*int32)(unsafe.Add(a, _consts[15]))
	ip = 7
	*(*uint8)(unsafe.Add(a, uint32(io+int32(uint32(y)>>4)))) = uint8(ip)
	z = y
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(z)
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[1]))
	A = is + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(im)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ir)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	b8 = z + 16
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto ai
	}
	ca = b9
aj:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ca
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = au
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = n0
	uV = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = uV
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto l
	}
	it = 0
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	if cb == it {
		goto l
	}
	if uint32(c) < uint32(cb) {
		goto ak
	}
	iu = *(*int32)(unsafe.Add(a, _consts[9]))
	cc = int32(uint32(c) >> 5)
	cd = iu + cc&134217472 + cc&224
	n1 = *(*int64)(unsafe.Add(a, uint32(cd)))
	n2 = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	if n1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(n2^-1) == 0 {
		goto l
	}
ak:
	iv = *(*int32)(unsafe.Add(a, _consts[10]))
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(iv+int32(uint32(c)>>9)))) = uint8(iw)
l:
	ix = 0
	ce = Fn2518(m, ix, 6)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = ce + iy
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cf))) = e + 39
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(ce)
	e8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = e8
	e9 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = e9
	fa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fa
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = n3
	Fn1173(m, b+5312, b+2192, b+2176, 132808088)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = n5
	iA = 2
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[12]))))
	ae = cg * 12
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	iB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	if uint32(iB) <= uint32(B) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13]))) = B + ch
	iC = *(*int32)(unsafe.Add(a, _consts[15]))
	iD = 7
	*(*uint8)(unsafe.Add(a, uint32(iC+int32(uint32(B)>>4)))) = uint8(iD)
	C = B
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(C)
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[1]))
	D = iG + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(iA)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(iF)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	ci = C + 16
	cj = 2147483647
	if uint32(ci) < uint32(cj) {
		goto an
	}
	ck = cj
ao:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ck
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = n7
	iH = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if iH == 0 {
		goto ap
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ob
	Fn1565(m, b+3104, b+2160, 68824, b+2144, 1079792, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	fb = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fb
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fc
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = od
	Fn1173(m, b+5312, b+2128, b+2112, 132808088)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = of
	cl = 0
	cm = Fn2518(m, cl, 6)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = cm + iK
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(cn))) = e + 40
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(cm)
	iL = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if iL == 0 {
		goto aq
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = oj
	Fn1565(m, b+5312, b+2096, 68848, b+2080, 1080008, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ol
	fd = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fd
	fe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fe
	om = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = on
	Fn1173(m, b+5312, b+2064, b+2048, 132808088)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = op
	co = 0
	cp = Fn2518(m, co, 6)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, _consts[1]))
	cq = cp + iO
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(cq))) = e + 41
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(cp)
	iP = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if iP == 0 {
		goto ar
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ot
	Fn1565(m, b+5312, b+2032, 68976, b+2016, 1080224, 1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ov
	cr = 0
	cs = Fn2518(m, cr, 6)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = cs + iR
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ct))) = e + 42
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(cs)
	ff = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ff
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ow
	fg = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fg
	fh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fh
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = oy
	Fn1173(m, b+5312, b+2000, b+1984, 132808088)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fj
	fk = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fk
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fl
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fi
	Fn1176(m, b+5312, b+1968, b+1952, b+1936, 132808088)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	iU = 0
	cu = Fn2518(m, iU, 6)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = cu + iV
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cv))) = e + 43
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(cu)
	fm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fm
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = oB
	iW = 2
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[12]))))
	af = cw * 12
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13])))
	iX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	if uint32(iX) <= uint32(E) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13]))) = E + cx
	iY = *(*int32)(unsafe.Add(a, _consts[15]))
	iZ = 7
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(E)>>4)))) = uint8(iZ)
	F = E
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(F)
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[1]))
	G = i2 + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(iW)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(i1)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	cy = F + 16
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto au
	}
	cA = cz
av:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cA
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = oD
	fn = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fn
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fo
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = oF
	Fn1173(m, b+2672, b+1920, b+1904, 132808088)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = oJ
	Fn1182(m, b+5312, b+1888, b+1872)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = oL
	if 33030144 <= uint32(b+5312) {
		goto z
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i5-(b+5312)) < 131073 {
		goto z
	}
	Fn937(m, b+5312)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
z:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fq
	fr = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fr
	fs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fs
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fp
	Fn1176(m, b+3040, b+1856, b+1840, b+1824, 132808088)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if i8 == 0 {
		goto aw
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = oR
	Fn1565(m, b+5312, b+1808, 16, b+1792, 1080584, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4678295532349685760
	ft = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ft
	fu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fu
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = oT
	Fn1173(m, b+5312, b+1776, b+1760, 132808088)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fw
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = S
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fw
	Fn1723(m, b+5312, b+1744, b+1728, b+1712, b+1696)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	fx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fx
	fy = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fy
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = oZ
	Fn1565(m, b+5312, b+1680, 68992, b+1664, 1080656, 1)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = o1
	jd = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(jd)
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 4678169088512491520
	je = 0
	cB = *(*int32)(unsafe.Add(a, _consts[8]))
	if cB == je {
		goto A
	}
	if uint32(c) < uint32(cB) {
		goto ax
	}
	jf = *(*int32)(unsafe.Add(a, _consts[9]))
	cC = int32(uint32(c) >> 5)
	cD = jf + cC&134217472 + cC&224
	o2 = *(*int64)(unsafe.Add(a, uint32(cD)))
	o3 = *(*int64)(unsafe.Add(a, uint32(cD)+16))
	if o2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(o3^-1) == 0 {
		goto A
	}
ax:
	jg = *(*int32)(unsafe.Add(a, _consts[10]))
	jh = 1
	*(*uint8)(unsafe.Add(a, uint32(jg+int32(uint32(c)>>9)))) = uint8(jh)
A:
	ji = 4
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[12]))))
	ag = cE * 12
	H = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	jj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	if uint32(jj) <= uint32(H) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13]))) = H + cF
	jk = *(*int32)(unsafe.Add(a, _consts[15]))
	jl = 7
	*(*uint8)(unsafe.Add(a, uint32(jk+int32(uint32(H)>>4)))) = uint8(jl)
	I = H
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(I)
	jn = 0
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
	J = jo + I
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(ji)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(jn)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 65536
	cG = I + 16
	cH = 2147483647
	if uint32(cG) < uint32(cH) {
		goto aA
	}
	cI = cH
aB:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cI
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = o5
	uW = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(uW))+24)) = T
	uX = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	K = 7
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(uX))+16)) = uint8(K)
	uY = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(uY))+32)) = T
	uZ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(uZ))+17)) = uint8(K)
	u0 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(u0))+40)) = T
	u1 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(u1))+18)) = uint8(K)
	u2 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(u2))+48)) = T
	u3 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(u3))+19)) = uint8(K)
	u4 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	cJ = h + base.I32_trunc_sat_f64_u(u4)
	jp = 4
	*(*uint16)(unsafe.Add(a, uint32(cJ))) = uint16(jp)
	cK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	if cK != 0 {
		goto aC
	}
	jq = 0
	jr = m.G0
	l = jr - 32
	m.G0 = l
	js = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[36])))
	ah = Fn2609(m, r, r)
	a = m.M
	cL = r << 3
	if cL == jq {
		goto aD
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	jt = *(*int32)(unsafe.Add(a, uint32(ai+ah)+4))
	base.MemoryCopy(m, ai+jt, ai+69064, cL)
aD:
	if r < 1 {
		goto aE
	}
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = 69064
	ak = ju
	al = jv
aF:
	fz = *(*int64)(unsafe.Add(a, uint32(al+aj)))
	if fz&-8796093022208 != -1618481116086272 {
		cM = al
		goto aG
	}
	jw = Fn2618(m, base.I32_wrap_i64(fz))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(jw)
	fA = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fA
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fA
	o6 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = o6
	Fn2615(m, ah, ak, l)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = jx
aG:
	cN = ak + 1
	if r != cN {
		aj = aj + 8
		ak = cN
		al = cM
		goto aF
	}
aE:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(ah)
	fB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fB
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = o9
	Fn1490(m, b+5312, b+1648, 1052936, b+1632)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
aH:
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	av = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = pa
	u5 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = u5
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = av
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto m
	}
	jz = 0
	cO = *(*int32)(unsafe.Add(a, _consts[8]))
	if cO == jz {
		goto m
	}
	if uint32(c) < uint32(cO) {
		goto aI
	}
	jA = *(*int32)(unsafe.Add(a, _consts[9]))
	cP = int32(uint32(c) >> 5)
	cQ = jA + cP&134217472 + cP&224
	pb = *(*int64)(unsafe.Add(a, uint32(cQ)))
	pc = *(*int64)(unsafe.Add(a, uint32(cQ)+16))
	if pb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pc^-1) == 0 {
		goto m
	}
aI:
	jB = *(*int32)(unsafe.Add(a, _consts[10]))
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(jB+int32(uint32(c)>>9)))) = uint8(jC)
m:
	jD = Fn1362(m)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(jD)
	fC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fC
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = pd
	Fn2649(m, b+5312, b+1616, 67040, 1053008)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	u6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(fD)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = u6
	if uint32(base.I32_wrap_i64(fD)) < 3 {
		goto n
	}
	jG = 0
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	if cR == jG {
		goto n
	}
	if uint32(c) < uint32(cR) {
		goto aJ
	}
	jH = *(*int32)(unsafe.Add(a, _consts[9]))
	cS = int32(uint32(c) >> 5)
	cT = jH + cS&134217472 + cS&224
	pe = *(*int64)(unsafe.Add(a, uint32(cT)))
	pf = *(*int64)(unsafe.Add(a, uint32(cT)+16))
	if pe&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pf^-1) == 0 {
		goto n
	}
aJ:
	jI = *(*int32)(unsafe.Add(a, _consts[10]))
	jJ = 1
	*(*uint8)(unsafe.Add(a, uint32(jI+int32(uint32(c)>>9)))) = uint8(jJ)
n:
	fE = 4679484654175125504
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fE
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = U
	fF = 4679485203930939392
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = U
	Fn1197(m, b+5312, b+1600, b+1584)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	u7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(fG)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = u7
	if uint32(base.I32_wrap_i64(fG)) < 3 {
		goto o
	}
	jL = 0
	cU = *(*int32)(unsafe.Add(a, _consts[8]))
	if cU == jL {
		goto o
	}
	if uint32(c) < uint32(cU) {
		goto aK
	}
	jM = *(*int32)(unsafe.Add(a, _consts[9]))
	cV = int32(uint32(c) >> 5)
	cW = jM + cV&134217472 + cV&224
	pg = *(*int64)(unsafe.Add(a, uint32(cW)))
	ph = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if pg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ph^-1) == 0 {
		goto o
	}
aK:
	jN = *(*int32)(unsafe.Add(a, _consts[10]))
	jO = 1
	*(*uint8)(unsafe.Add(a, uint32(jN+int32(uint32(c)>>9)))) = uint8(jO)
o:
	pi = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = pi
	pj = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = pj
	Fn2649(m, b+5312, b+1568, 69112, 1080728)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fH
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pk
	cX = base.I32_wrap_i64(fH)
	if cX != 33 {
		goto aL
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = pm
	p = b + 2528
	jQ = 0
	jR = m.G0
	g = jR - 48
	m.G0 = g
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	u8 = *(*float64)(unsafe.Add(a, uint32(b+1552)))
	am = cY + base.I32_trunc_sat_f64_u(u8)
	jS = *(*int32)(unsafe.Add(a, uint32(am)))
	if jS == jQ {
		goto aM
	}
	jT = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if jT != 0 {
		goto aN
	}
aM:
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fI
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = fI
b:
	fK = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fK
	pn = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = pn
	cZ = base.I32_wrap_i64(fK)
	if cZ == 33 {
		goto aO
	}
	if cZ != 6 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665131079630323712
B:
	m.G0 = g + 48
	pq = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = pr
	jV = Fn2630(m, b+1536, 7648, 8)
	a = m.M
	ax = base.F64_convert_i32_s(jV)
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ax
	if base.F64_ne(ax, float64(0)) != 0 {
		goto aR
	}
	c0 = 0
	c1 = Fn2518(m, c0, 6)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = c1 + jW
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(c2))) = e + 61
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	f4 = base.F64_convert_i32_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = f4
	jX = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(jX)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = f4
aS:
	jZ = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if c3 == jZ {
		goto p
	}
	if uint32(c) < uint32(c3) {
		goto aT
	}
	j0 = *(*int32)(unsafe.Add(a, _consts[9]))
	c4 = int32(uint32(c) >> 5)
	c5 = j0 + c4&134217472 + c4&224
	pu = *(*int64)(unsafe.Add(a, uint32(c5)))
	pv = *(*int64)(unsafe.Add(a, uint32(c5)+16))
	if pu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pv^-1) == 0 {
		goto p
	}
aT:
	j1 = *(*int32)(unsafe.Add(a, _consts[10]))
	j2 = 1
	*(*uint8)(unsafe.Add(a, uint32(j1+int32(uint32(c)>>9)))) = uint8(j2)
p:
	pw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pw
	va = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = va
	j3 = 0
	c6 = Fn2518(m, j3, 6)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = c6 + j4
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c7))) = e + 64
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(c6)
	j5 = 0
	c8 = Fn2518(m, j5, 6)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = c8 + j6
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c9))) = e + 66
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	f6 = base.F64_convert_i32_u(c8)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = f6
	j7 = 0
	da = Fn2518(m, j7, 6)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, _consts[1]))
	db = da + j8
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(db))) = e + 68
	j9 = 0
	dc = Fn2518(m, j9, 6)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = dc + ka
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dd))) = e + 70
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 6
	f7 = base.F64_convert_i32_u(dc)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = f7
	de = b + 2992
	kb = 5
	df = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(df<<1)+uint32(_consts[12]))))
	an = df * 12
	L = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[13])))
	kc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[14])))
	if uint32(kc) <= uint32(L) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[13]))) = L + dg
	kd = *(*int32)(unsafe.Add(a, _consts[15]))
	ke = 7
	*(*uint8)(unsafe.Add(a, uint32(kd+int32(uint32(L)>>4)))) = uint8(ke)
	N = L
aV:
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(de))) = base.F64_convert_i32_u(N)
	kg = 0
	kh = *(*int32)(unsafe.Add(a, _consts[1]))
	O = kh + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(kb)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(kg)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	dh = N + 16
	di = 2147483647
	if uint32(dh) < uint32(di) {
		goto aW
	}
	dj = di
aX:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dj
	vb = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	i = h + base.I32_trunc_sat_f64_u(vb)
	vc = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = vc
	px = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(px)
	vd = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = vd
	py = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(py)
	ki = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ki)
	kj = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+19)) = uint16(kj)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = f6
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = base.F64_convert_i32_u(da)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = f7
	kk = 5
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(kk)
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	if dk != 0 {
		goto aY
	}
	kl = 0
	km = m.G0
	n = km - 32
	m.G0 = n
	kn = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[41])))
	ao = Fn2609(m, s, s)
	a = m.M
	dl = s << 3
	if dl == kl {
		goto aZ
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	ko = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+ko, ap+70088, dl)
aZ:
	if s < 1 {
		goto a0
	}
	kp = 0
	kq = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = 70088
	ar = kp
	as = kq
a1:
	fL = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if fL&-8796093022208 != -1618481116086272 {
		dm = as
		goto a2
	}
	kr = Fn2618(m, base.I32_wrap_i64(fL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(kr)
	fM = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fM
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fM
	pz = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = pz
	Fn2615(m, ao, ar, n)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, _consts[1]))
	dm = ks
a2:
	dn = ar + 1
	if s != dn {
		aq = aq + 8
		ar = dn
		as = dm
		goto a1
	}
a0:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(ao)
	fN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fN
	pA = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = pC
	Fn1490(m, b+5312, b+1504, 1053368, b+1488)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
a3:
	ku = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ku == 0 {
		goto a4
	}
	pD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pG
	Fn1565(m, b+5312, b+1472, 70128, b+1456, 1084328, 1)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pM
	Fn1565(m, b+5312, b+1440, 70144, b+1424, 1084400, 1)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pS
	Fn1565(m, b+5312, b+1408, 70160, b+1392, 1084472, 1)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pY
	Fn1565(m, b+5312, b+1376, 70176, b+1360, 1084544, 1)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p4
	Fn1565(m, b+5312, b+1344, 70192, b+1328, 1084616, 1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qa
	Fn1565(m, b+5312, b+1312, 70208, b+1296, 1084688, 1)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qg
	Fn1565(m, b+5312, b+1280, 70232, b+1264, 1084760, 1)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = qm
	Fn1565(m, b+5312, b+1248, 70248, b+1232, 1084832, 1)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = qs
	Fn1565(m, b+5312, b+1216, 70264, b+1200, 1084904, 1)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = qy
	Fn1565(m, b+5312, b+1184, 70288, b+1168, 1084976, 1)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qA
	kF = 2
	do = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(do<<1)+uint32(_consts[12]))))
	at = do * 12
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13])))
	kG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	if uint32(kG) <= uint32(P) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13]))) = P + dp
	kH = *(*int32)(unsafe.Add(a, _consts[15]))
	kI = 7
	*(*uint8)(unsafe.Add(a, uint32(kH+int32(uint32(P)>>4)))) = uint8(kI)
	Q = P
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(Q)
	kK = 0
	kL = *(*int32)(unsafe.Add(a, _consts[1]))
	R = kL + Q
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(kF)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(kK)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 65536
	dq = Q + 16
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto a7
	}
	ds = dr
a8:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ds
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fP
	fQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fQ
	fR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fO
	Fn1182(m, b+5312, b+1152, b+1136)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = 0
	dt = Fn2518(m, kN, 6)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, _consts[1]))
	du = dt + kO
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(du))) = e + 71
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(dt)
	fS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fS
	fT = 4679573164861161472
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fT
	fU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fU
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qD
	Fn1556(m, b+5312, b+1120, b+1104, b+1088)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if kQ == 0 {
		goto a9
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qH
	Fn1565(m, b+5312, b+1072, 70360, b+1056, 1085192, 1)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = qJ
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fV
	ve = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ve
	qK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fV
	Fn1565(m, b+5312, b+1040, 70408, b+1024, 1086128, 1)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qQ
	dv = 0
	dw = Fn2518(m, dv, 6)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = dw + kT
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(dx))) = e + 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dw)
	kU = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if kU == 0 {
		goto ba
	}
	qR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = qU
	Fn1565(m, b+5312, b+1008, 70456, b+992, 1086272, 1)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = qY
	dy = 0
	dz = Fn2518(m, dy, 6)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = dz + kW
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(dA))) = e + 74
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dz)
	kX = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if kX == 0 {
		goto bb
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q2
	Fn1565(m, b+5312, b+976, 70472, b+960, 1086344, 1)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = q6
	kZ = 0
	dB = Fn2518(m, kZ, 6)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = dB + k0
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dC))) = e + 75
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dB)
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if k1 == 0 {
		goto bc
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ra
	Fn1565(m, b+5312, b+944, 70488, b+928, 1087064, 1)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = re
	k3 = 0
	dD = Fn2518(m, k3, 6)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = dD + k4
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dE))) = e + 76
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dD)
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if k5 == 0 {
		goto bd
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ri
	Fn1565(m, b+5312, b+912, 70616, b+896, 1087136, 1)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rm
	k7 = 0
	dF = Fn2518(m, k7, 6)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, _consts[1]))
	dG = dF + k8
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dG))) = e + 77
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dF)
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if k9 == 0 {
		goto be
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = rq
	Fn1565(m, b+5312, b+880, 70848, b+864, 1087568, 1)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ru
	dH = 0
	dI = Fn2518(m, dH, 6)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = dI + lb
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(dJ))) = e + 78
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dI)
	lc = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lc == 0 {
		goto bf
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ry
	Fn1565(m, b+5312, b+848, 70888, b+832, 1087640, 1)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rC
	le = 0
	dK = Fn2518(m, le, 6)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, _consts[1]))
	dL = dK + lf
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dL))) = e + 79
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dK)
	lg = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lg == 0 {
		goto bg
	}
	rD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = rG
	Fn1565(m, b+5312, b+816, 70944, b+800, 1087712, 1)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rI
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fW
	vf = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = vf
	rJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rL
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fW
	Fn1565(m, b+5312, b+784, 71008, b+768, 1087784, 1)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rP
	lj = 0
	dM = Fn2518(m, lj, 6)
	a = m.M
	lk = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = dM + lk
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dN))) = e + 80
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dM)
	ll = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if ll == 0 {
		goto bh
	}
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rT
	Fn1565(m, b+5312, b+752, 71032, b+736, 1089512, 1)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = rX
	ln = 0
	dO = Fn2518(m, ln, 6)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = dO + lo
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dP))) = e + 81
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dO)
	lp = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lp == 0 {
		goto bi
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r1
	Fn1565(m, b+5312, b+720, 71144, b+704, 1089584, 1)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = r3
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fX
	vg = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = vg
	r4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fX
	Fn1565(m, b+5312, b+688, 71208, b+672, 1089656, 1)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sa
	ls = 0
	dQ = Fn2518(m, ls, 6)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = dQ + lt
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dR))) = e + 82
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dQ)
	lu = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lu == 0 {
		goto bj
	}
	sb = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = se
	Fn1565(m, b+5312, b+656, 71232, b+640, 1089872, 1)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = si
	lw = 0
	dS = Fn2518(m, lw, 6)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = dS + lx
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dT))) = e + 83
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dS)
	ly = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if ly == 0 {
		goto bk
	}
	sj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = sm
	Fn1565(m, b+5312, b+624, 71288, b+608, 1090016, 1)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sq
	lA = 0
	dU = Fn2518(m, lA, 6)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, _consts[1]))
	dV = dU + lB
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dV))) = e + 84
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dU)
	lC = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lC == 0 {
		goto bl
	}
	sr = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = su
	Fn1565(m, b+5312, b+592, 71296, b+576, 1090232, 1)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sy
	lE = 0
	dW = Fn2518(m, lE, 6)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, _consts[1]))
	dX = dW + lF
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dX))) = e + 85
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dW)
	lG = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lG == 0 {
		goto bm
	}
	sz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sC
	Fn1565(m, b+5312, b+560, 71320, b+544, 1090448, 1)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sG
	lI = 0
	dY = Fn2518(m, lI, 6)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, _consts[1]))
	dZ = dY + lJ
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dZ))) = e + 86
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(dY)
	lK = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lK == 0 {
		goto bn
	}
	sH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = sK
	Fn1565(m, b+5312, b+528, 71336, b+512, 1090664, 1)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sO
	d0 = 0
	d1 = Fn2518(m, d0, 6)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = d1 + lM
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d2))) = e + 87
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d1)
	lN = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lN == 0 {
		goto bo
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sS
	Fn1565(m, b+5312, b+496, 71352, b+480, 1090736, 1)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sW
	lP = 0
	d3 = Fn2518(m, lP, 6)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, _consts[1]))
	d4 = d3 + lQ
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d4))) = e + 88
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d3)
	lR = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lR == 0 {
		goto bp
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s0
	Fn1565(m, b+5312, b+464, 71376, b+448, 1090952, 1)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = s4
	lT = 0
	d5 = Fn2518(m, lT, 6)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, _consts[1]))
	d6 = d5 + lU
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d6))) = e + 89
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d5)
	lV = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lV == 0 {
		goto bq
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s8
	Fn1565(m, b+5312, b+432, 71400, b+416, 1091168, 1)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tc
	lX = 0
	d7 = Fn2518(m, lX, 6)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = d7 + lY
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d8))) = e + 90
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d7)
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if lZ == 0 {
		goto br
	}
	td = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tg
	Fn1565(m, b+5312, b+400, 71416, b+384, 1091384, 1)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tk
	l4 = 0
	d9 = Fn2518(m, l4, 6)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ea = d9 + l5
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ea))) = e + 91
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(d9)
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if l6 == 0 {
		goto bs
	}
	tl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = to
	Fn1565(m, b+5312, b+368, 71440, b+352, 1091600, 1)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ts
	l8 = 0
	eb = Fn2518(m, l8, 6)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = eb + l9
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ec))) = e + 92
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(eb)
	ma = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if ma == 0 {
		goto bt
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = tw
	Fn1565(m, b+5312, b+336, 71456, b+320, 1091816, 1)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tA
	mc = 0
	ed = Fn2518(m, mc, 6)
	a = m.M
	md = *(*int32)(unsafe.Add(a, _consts[1]))
	ee = ed + md
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ee))) = e + 93
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ed)
	me = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if me == 0 {
		goto bu
	}
	tB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = tE
	Fn1565(m, b+5312, b+304, 71480, b+288, 1092032, 1)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tI
	mg = 0
	ef = Fn2518(m, mg, 6)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, _consts[1]))
	eg = ef + mh
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eg))) = e + 94
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ef)
	mi = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mi == 0 {
		goto bv
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = tM
	Fn1565(m, b+5312, b+272, 71504, b+256, 1092248, 1)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tQ
	mk = 0
	eh = Fn2518(m, mk, 6)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, _consts[1]))
	ei = eh + ml
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ei))) = e + 95
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(eh)
	mm = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mm == 0 {
		goto bw
	}
	tR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tU
	Fn1565(m, b+5312, b+240, 71528, b+224, 1092464, 1)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = tY
	mo = 0
	ej = Fn2518(m, mo, 6)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, _consts[1]))
	ek = ej + mp
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ek))) = e + 96
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ej)
	mq = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mq == 0 {
		goto bx
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t2
	Fn1565(m, b+5312, b+208, 71544, b+192, 1092680, 1)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = t6
	ms = 0
	el = Fn2518(m, ms, 6)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, _consts[1]))
	em = el + mt
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(em))) = e + 97
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(el)
	mu = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mu == 0 {
		goto by
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ua
	Fn1565(m, b+5312, b+176, 71568, b+160, 1092896, 1)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ue
	mw = 0
	en = Fn2518(m, mw, 6)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, _consts[1]))
	eo = en + mx
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eo))) = e + 98
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(en)
	my = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if my == 0 {
		goto bz
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ui
	Fn1565(m, b+5312, b+144, 71584, b+128, 1093112, 1)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = um
	mA = 0
	ep = Fn2518(m, mA, 6)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, _consts[1]))
	eq = ep + mB
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eq))) = e + 99
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ep)
	mC = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mC == 0 {
		goto bA
	}
	un = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = uq
	Fn1565(m, b+5312, b+112, 71600, b+96, 1093328, 1)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = uu
	mE = 0
	er = Fn2518(m, mE, 6)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, _consts[1]))
	es = er + mF
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(es))) = e + 100
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(er)
	mG = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mG == 0 {
		goto bB
	}
	uv = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = uy
	Fn1565(m, b+5312, b+80, 71616, b+64, 1093544, 1)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = uC
	mI = 0
	et = Fn2518(m, mI, 6)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, _consts[1]))
	eu = et + mJ
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eu))) = e + 101
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(et)
	mK = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if mK == 0 {
		goto bC
	}
	uD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uG
	Fn1565(m, b+5312, b+48, 71640, b+32, 1093760, 1)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = uI
	fY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fY
	fZ = 4679662225303011328
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fZ
	uJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	uK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = uK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = uJ
	Fn1565(m, b+5312, b+16, 71664, b, 1093832, 1)
	a = m.M
	mM = m.ExcPending
	if mM == 0 {
		f0 = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f0
		*(*int64)(unsafe.Add(a, uint32(l0))) = f0
		m.G0 = b + 7360
		return
	}
a:
	return
C:
	ge = Fn2540(m, az, 37)
	a = m.M
	c = ge
	goto D
U:
	hY = Fn2540(m, bS, 7)
	a = m.M
	w = hY
	goto V
W:
	bV = bT
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bW)
	goto ad
ag:
	iq = Fn2540(m, b7, 7)
	a = m.M
	z = iq
	goto ah
ai:
	ca = b8
	goto aj
al:
	iE = Fn2540(m, ch, 7)
	a = m.M
	C = iE
	goto am
an:
	ck = ci
	goto ao
bC:
	Fn2538(m, 42, 67144)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn2538(m, 42, 67144)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn2538(m, 42, 67144)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn2538(m, 42, 67144)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn2538(m, 42, 67144)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn2538(m, 42, 67144)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn2538(m, 42, 67144)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn2538(m, 42, 67144)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn2538(m, 42, 67144)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn2538(m, 42, 67144)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn2538(m, 42, 67144)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn2538(m, 42, 67144)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn2538(m, 42, 67144)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn2538(m, 42, 67144)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn2538(m, 42, 67144)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn2538(m, 42, 67144)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn2538(m, 42, 67144)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn2538(m, 42, 67144)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn2538(m, 42, 67144)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn2538(m, 42, 67144)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn2538(m, 42, 67144)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn2538(m, 42, 67144)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn2538(m, 42, 67144)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn2538(m, 42, 67144)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn2538(m, 42, 67144)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn2538(m, 42, 67144)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn2538(m, 42, 67144)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn2538(m, 42, 67144)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn2538(m, 42, 67144)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn2538(m, 42, 67144)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn2538(m, 42, 67144)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn2538(m, 42, 67144)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn2538(m, 42, 67144)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2538(m, 42, 67144)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn2538(m, 42, 67144)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	i0 = Fn2540(m, cx, 7)
	a = m.M
	F = i0
	goto at
au:
	cA = cy
	goto av
ay:
	jm = Fn2540(m, cF, 7)
	a = m.M
	I = jm
	goto az
aA:
	cI = cG
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(cJ)+6)) = uint16(cK)
	goto aH
aL:
	if cX == 6 {
		goto bD
	}
	f3 = float64(0)
bE:
	ax = f3
	goto aQ
aN:
	jU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	o = *(*int64)(unsafe.Add(a, uint32(cY+jU)))
	if o == 0 {
		fJ = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = fJ
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = fJ
		goto b
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
		goto b
	}
	if o&4398046511104 != 0 {
		Fn2519(m, g+32, o)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto b
aP:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665148671816368128
	goto B
aO:
	po = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = po
	pp = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = pp
	Fn1317(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	u9 = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(u9))
	goto B
bD:
	f3 = float64(1)
	goto bE
aR:
	ps = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ps
	pt = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pt
	Fn2649(m, b+5312, b+1520, 69112, 1080800)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aw
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = f5
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = f5
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto p
	}
	goto aS
aU:
	kf = Fn2540(m, dg, 7)
	a = m.M
	N = kf
	goto aV
aW:
	dj = dh
	goto aX
aY:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(dk)
	goto a3
a5:
	kJ = Fn2540(m, dp, 7)
	a = m.M
	Q = kJ
	goto a6
a7:
	ds = dq
	goto a8
}
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ex, b, ey, ez, az, aA, T, y, eA, eB, eC, eD, e, eE, aB, eF int32
	var aC, eG, eH, eI, eJ, eK, eL, eM, v, eN, d, h, eO, eP, eQ, aD int32
	var eR, eS, eT, w, eU, eV, eW, eX, aE, eY, eZ, l, e0, e1, e2, e3 int32
	var e4, e5, e6, aF, e7, e8, p, e9, fa, fb, fc, fd, U, fe, ff, fg int32
	var aG, fh, aH, aI, fi, aJ, fj, aK, fk, V, fl, fm, W, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, aL, fw, fx, fy, fz, fA, aM, aN, aO, fB int32
	var fC, fD, fE, fF, fG, aP, fH, fI, fJ, fK, fL, fM, fN, fO, fP, aQ int32
	var fQ, fR, aR, fS, fT, fU, aS, aT, aU, fV, fW, fX, fY, fZ, aV, aW int32
	var aX, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, aY, aZ, ga, gb, a0 int32
	var a1, gc, a2, a3, X, z, gd, ge, gf, gg, A, gh, gi, B, a4, a5 int32
	var a6, gj, gk, gl, gm, gn, gp, gq, gr, gs, a7, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, a8, a9, ba, gC, bb, bc, Y, C, gD, gE, gF, gG int32
	var D, gH, gI, E, bd, be, bf, gJ, gK, bg, gL, bh, bi, Z, F, gM int32
	var gN, gO, gP, G, gQ, gR, H, bj, bk, bl, i, gS, gT, bm, gU, gV int32
	var n, gW, x, aa, bn, ab, gX, gY, gZ, ac, ad, ae, g0, g1, bo, bp int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, bq, br, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, bs, ht, bt int32
	var hu, bu, hv, bv, bw, hw, hx, hy, hz, bx, hA, by, hB, hC, hD, hE int32
	var hF, hG, hH, bz, bA, bB, hI, hJ, hK, hL, hM, hN, hO, hP, g, hQ int32
	var bC, bD, bE, af, I, hR, hS, hT, q, J, bF, hU, bG, hV, ag, bH int32
	var bI, hW, hX, bJ, bK, hY, bL, hZ, ah, bM, bN, h0, bO, h1, h2, h3 int32
	var c, h4, h5, bP, h6, h7, h8, h9, ia, bQ, ib, ic, id, ie, ig, ih int64
	var ii, ij, bR, ik, il, bS, im, in, io, ip, bT, bU, iq, ir, bV, bW int64
	var is, it, bX, iu, iv, iw, ix, iy, iz, iA, iB, bY, bZ, iC, iD, b0 int64
	var b1, iE, iF, iG, iH, b2, b3, iI, iJ, b4, iK, iL, b5, b6, iM, iN int64
	var iO, iP, iQ, iR, b7, b8, iS, b9, ca, iT, iU, cb, cc, iV, iW, cd int64
	var iX, ce, iY, iZ, i0, i1, i2, cf, i3, i4, cg, i5, i6, ch, ci, i7 int64
	var i8, cj, i9, ja, ck, jb, jc, cl, jd, je, cm, jf, jg, jh, ji, jj int64
	var jk, cn, jl, jm, jn, jo, jp, jq, co, cp, cq, jr, js, jt, ju, jv int64
	var jw, jx, jy, jz, cr, jA, cs, jB, jC, ct, jD, jE, jF, cu, jG, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, cv, cw, cx, jP, jQ, jR, jS, jT, jU int64
	var jV, cy, cz, jW, jX, cA, cB, jY, jZ, j0, j1, ai, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, cC, cD, cE, kb, kc, kd, ke, kf, kg, kh, cF int64
	var cG, ki, kj, cH, cI, kk, kl, km, aj, kn, ko, kp, kq, kr, cJ, cK int64
	var ks, kt, cL, ku, cM, kv, kw, cN, kx, ky, kz, cO, kA, kB, kC, kD int64
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, cP, kS int64
	var kT, kU, ak, kV, kW, kX, kY, cQ, cR, K, kZ, k0, k1, k2, k3, k4 int64
	var k5, k6, k7, k8, L, cS, k9, la, lb, lc, cT, cU, ld, le, al, am int64
	var cV, cW, lf, lg, lh, li, cX, cY, cZ, lj, lk, ll, c0, c1, lm, ln int64
	var lo, lp, lq, lr, an, ao, c2, c3, ls, lt, lu, lv, lw, lx, ly, lz int64
	var c4, c5, lA, lB, lC, lD, lE, lF, lG, c6, c7, lH, lI, c8, c9, lJ int64
	var lK, da, db, dc, lL, dd, lM, lN, lO, lP, N, lQ, lR, lS, lT, lU int64
	var lV, lW, lX, lY, ap, lZ, l5, l6, l7, l8, de, df, aq, ar, dg, dh int64
	var l9, ma, di, dj, dk, dl, mb, mc, md, me, mf, mg, dm, dn, mh, mi int64
	var mj, mk, ml, mm, mn, mo, do, dp, mp, mq, dq, mr, ms, mt, O, dr int64
	var mu, mv, mw, mx, my, mz, mA, mB, P, ds, mC, mD, mE, mF, dt, du int64
	var as, at, dv, dw, mG, mH, mI, mJ, dx, dy, dz, mK, mL, mM, au, mN int64
	var mO, Q, dA, dB, dC, mP, mQ, mR, mS, mT, mU, mV, dD, dE, mW, mX int64
	var mY, mZ, m0, m1, dF, m2, dG, m3, m4, dH, m5, m6, m7, dI, m8, m9 int64
	var na, nb, nc, nd, ne, dJ, dK, nf, ng, nh, ni, nj, nk, nl, nm, dL int64
	var dM, nn, no, np, nq, dN, dO, dP, dQ, dR, dS, dT, R, dU, nr, ns int64
	var dV, dW, dX, dY, dZ, S, d0, o, d1, d2, d3, nt, d4, d5, f, nu int64
	var nv int64
	var nw, nx, ny, nz, nA, d6, d7, nB, nC, nD, nE, d8, d9, nF, r, ea float64
	var av, eb, nG, ec, ed, nH, s, ee, aw, ef, eg, eh, t, ei, ax, ej float64
	var nI, nJ, ek, el, nK, em, en, nL, nM, nN, nO, nP, eo, ep, nQ, eq float64
	var er, es, et, nR, eu, u, ev, ay, ew, j, k float64
	ex = m.G0
	b = ex - 7952
	m.G0 = b
	if 33030144 <= uint32(b+3808) {
		goto s
	}
	ey = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ey-(b+3808)) < 131073 {
		goto s
	}
	Fn937(m, b+3808)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c
	az = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[12]))))
	T = az * 12
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	eA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	if uint32(eA) <= uint32(y) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13]))) = y + aA
	eB = *(*int32)(unsafe.Add(a, _consts[15]))
	eC = 37
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(y)>>4)))) = uint8(eC)
	e = y
Q:
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(eE+e))) = l1
	aB = 0
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = eF + e + aB
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+16)) = uint8(aB)
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(eG+e)+4)) = 1
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h5
	Fn2649(m, b+5904, b+3008, 70032, 1207448)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	nw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = nw
	if base.I32_wrap_i64(bP) != 1 {
		goto R
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h7
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	nx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_add(nx, float64(1))
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ia
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bQ
	if base.I32_wrap_i64(bQ) == 0 {
		goto T
	}
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ie
	Fn1565(m, b+3760, b+2976, 70032, b+2960, 1207520, 1)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ih
	Fn2649(m, b+5904, b+2944, 91800, 1207592)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if eL != 7 {
		goto t
	}
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if base.I32_trunc_sat_f64_u(ny) != 0 {
		goto t
	}
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ij
	Fn2649(m, b+3792, b+2640, 69568, 1207664)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+3800))
	if v|128 == 195 {
		goto U
	}
	eN = *(*int32)(unsafe.Add(a, _consts[1]))
	g = eN
b:
	nn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = no
	Fn2649(m, b+5904, b+176, 69568, 1212056)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = nq
	bC = 72
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[12]))))
	af = bD * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13])))
	hR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	if uint32(hR) <= uint32(I) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13]))) = I + bE
	hS = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(I)>>4)))) = uint8(bC)
	q = I
W:
	J = g + q
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	dN = 4646500954609287168
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dN
	dO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	bF = b + 160
	j = *(*float64)(unsafe.Add(a, uint32(bF)))
	dP = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	dQ = dP + -1
	if 3 < uint64(dQ) {
		goto d
	}
	switch base.I32_wrap_i64(dQ) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto X
	}
	dR = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dR) {
		goto Y
	}
	dS = dR
Z:
	R = dS
u:
	hW = 0
	hX = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = hX + q
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 1
	if R == 0 {
		goto aa
	}
	dU = R
ab:
	*(*int64)(unsafe.Add(a, uint32(bJ+hW)+16)) = dU
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ns
	bK = b + 144
	k = *(*float64)(unsafe.Add(a, uint32(bK)))
	dV = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	dW = dV + -1
	if 3 < uint64(dW) {
		goto e
	}
	switch base.I32_wrap_i64(dW) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ac
	}
	dX = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dX) {
		goto ad
	}
	dY = dX
ae:
	S = dY
v:
	h0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = h0 + q
	*(*int32)(unsafe.Add(a, uint32(bO))) = 2
	if S == 0 {
		goto af
	}
	d0 = S
ag:
	*(*int64)(unsafe.Add(a, uint32(bO+8)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = o
	d1 = 4646500954609287168
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d1
	d2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d2
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(q)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d3
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nt
	Fn831(m, b+5904, b+128, b+112, b+96, b+80)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = d5
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	Fn1018(m, b+3104, b+64, b+48, b+32, b+16)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b))) = nv
	Fn2536(m, b)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
P:
	eD = Fn2540(m, aA, 37)
	a = m.M
	e = eD
	goto Q
R:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h9
	Fn1023(m, b+5888, b+2992)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto S
ah:
	Fn2538(m, 42, 67144)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2538(m, 42, 67144)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2538(m, 42, 67144)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 7952
	return
f:
	hh = *(*int32)(unsafe.Add(a, uint32(l)))
	mp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mq
	Fn180(m, b+3744, hh, b+1520)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(bq)
	br = d + bq
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[47]))))
	nQ = *(*float64)(unsafe.Add(a, uint32(br)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mt
	Fn1714(m, b+5904, b+1504, b+1488)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = O
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = O
	if 1 < uint64(O+-1) {
		goto ak
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) == 1 {
		goto w
	}
g:
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = mB
	Fn2649(m, b+5904, b+1424, 94616, 1210184)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = P
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = P
	if 1 < uint64(P+-1) {
		goto al
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) != 1 {
		goto h
	}
x:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dt
	Fn2649(m, b+5904, b+1392, 70848, 1210256)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = as
	dv = 4680778779361017856
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dv
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = as
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mH
	Fn1716(m, b+5904, b+1376, b+1360, b+1344)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = mJ
	hq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 33030144 <= uint32(b+5904) {
		goto y
	}
	hr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hr-(b+5904)) < 131073 {
		goto y
	}
	Fn937(m, b+5904)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
y:
	bs = d + hq
	nR = *(*float64)(unsafe.Add(a, uint32(bs)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nR
	dx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dx
	dy = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = dy
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dz
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dy
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = mM
	Fn1719(m, b+5856, b+1328, b+1312, b+1296)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = eu
	bt = base.I32_wrap_i64(au)
	if uint32(bt) < 3 {
		goto i
	}
	hu = 0
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	if bu == hu {
		goto i
	}
	if uint32(e) < uint32(bu) {
		goto am
	}
	hv = *(*int32)(unsafe.Add(a, _consts[9]))
	bv = int32(uint32(e) >> 5)
	bw = hv + bv&134217472 + bv&224
	mN = *(*int64)(unsafe.Add(a, uint32(bw)))
	mO = *(*int64)(unsafe.Add(a, uint32(bw)+16))
	if mN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(mO^-1) == 0 {
		goto i
	}
am:
	hw = *(*int32)(unsafe.Add(a, _consts[10]))
	hx = 1
	*(*uint8)(unsafe.Add(a, uint32(hw+int32(uint32(e)>>9)))) = uint8(hx)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = eu
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[24]))
	bx = Fn2518(m, hy, 6)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, _consts[1]))
	by = bx + hA
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(by))) = hz + 813
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(bx)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = Q
	dA = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = Q
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dB
	dC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Q
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mP
	Fn1400(m, b+3728, b+1280, b+1264, b+1248)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if bt == 0 {
		goto aj
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = mT
	Fn1565(m, b+5904, b+1232, 98112, b+1216, 1210472, 1)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = mV
	dD = 4680778779361017856
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dD
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dE
	hD = *(*int32)(unsafe.Add(a, uint32(l)))
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dE
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mZ
	Fn295(m, b+5904, hD, b+1200, b+1184, b+1168)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = m1
	Fn2649(m, b+5904, b+1152, 97056, 1210544)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dF
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = m2
	if base.I32_wrap_i64(dF) == 0 {
		goto ai
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dG
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = m4
	dH = 4681475319977213952
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	Fn1173(m, b+3632, b+1136, b+1120, 775144822)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if m5 == 1 {
		bz = b + 3632
		goto an
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = m7
	Fn1035(m, b+5888, b+1104)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	bz = b + 5888
an:
	u = *(*float64)(unsafe.Add(a, uint32(bz)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_s(bB | 4)
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dI
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dI
	na = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = na
	Fn1565(m, b+5904, b+1088, 98064, b+1072, 1210616, 1)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ne
	Fn2649(m, b+5904, b+1056, 72768, 1210688)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dK
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ng
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dJ
	nh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ni
	Fn343(m, b+5904, b+1040, b+1024, b+1008)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hL == 0 {
		goto ah
	}
	nj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = nm
	Fn1565(m, b+5904, b+992, 91800, b+976, 1210760, 1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dM
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(a8)
	a9 = d + a8
	lA = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+1136)))
	nM = *(*float64)(unsafe.Add(a, uint32(a9)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lA
	ba = b + 3728
	gC = 2
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[12]))))
	Y = bb * 12
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	gD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	if uint32(gD) <= uint32(C) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13]))) = C + bc
	gE = *(*int32)(unsafe.Add(a, _consts[15]))
	gF = 7
	*(*uint8)(unsafe.Add(a, uint32(gE+int32(uint32(C)>>4)))) = uint8(gF)
	D = C
ar:
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_convert_i32_u(D)
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[1]))
	E = gI + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(gC)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(gH)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	bd = D + 16
	be = 2147483647
	if uint32(bd) < uint32(be) {
		goto as
	}
	bf = be
at:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bf
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lG
	Fn2649(m, b+5904, b+576, 87952, 1207952)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c6
	lH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lI
	Fn2649(m, b+5904, b+560, 72768, 1208024)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c8
	bg = b + 3600
	gL = 4
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[12]))))
	Z = bh * 12
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13])))
	gM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	if uint32(gM) <= uint32(F) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13]))) = F + bi
	gN = *(*int32)(unsafe.Add(a, _consts[15]))
	gO = 7
	*(*uint8)(unsafe.Add(a, uint32(gN+int32(uint32(F)>>4)))) = uint8(gO)
	G = F
av:
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_convert_i32_u(G)
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	H = gR + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(gL)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(gQ)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	bj = G + 16
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto aw
	}
	bl = bk
ax:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bl
	nN = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	i = d + base.I32_trunc_sat_f64_u(nN)
	nO = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = nO
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(lJ)
	nP = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = nP
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(lK)
	gS = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(gS)
	da = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = da
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = da
	gT = 4
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(gT)
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if bm != 0 {
		goto ay
	}
	gU = 0
	gV = m.G0
	n = gV - 32
	m.G0 = n
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[52])))
	aa = Fn2609(m, x, x)
	a = m.M
	bn = x << 3
	if bn == gU {
		goto az
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	gX = *(*int32)(unsafe.Add(a, uint32(ab+aa)+4))
	base.MemoryCopy(m, ab+gX, ab+97888, bn)
az:
	if x < 1 {
		goto aA
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = 97888
	ad = gY
	ae = gZ
aB:
	db = *(*int64)(unsafe.Add(a, uint32(ae+ac)))
	if db&-8796093022208 != -1618481116086272 {
		bo = ae
		goto aC
	}
	g0 = Fn2618(m, base.I32_wrap_i64(db))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(g0)
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dc
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dc
	lL = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = lL
	Fn2615(m, aa, ad, n)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = g1
aC:
	bp = ad + 1
	if x != bp {
		ac = ac + 8
		ad = bp
		ae = bo
		goto aB
	}
aA:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(aa)
	dd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dd
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lO
	Fn1490(m, b+5904, b+544, 1062944, b+528)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
aD:
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lP
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = N
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lW
	Fn2476(m, b+3616, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lY
	Fn2649(m, b+3776, b+432, 94616, 1208096)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ap
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lZ
	if 1 < uint64(ap+-1) {
		goto aE
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) != 1 {
		goto k
	}
z:
	de = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = de
	Fn2649(m, b+5904, b+400, 70848, 1208168)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aq
	dg = 4679735892582072320
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dg
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ma
	Fn1716(m, b+5904, b+384, b+368, b+352)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = dj
	g8 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = di
	Fn667(m, b+5904, g8, b+336)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dk = 4679735892582072320
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dk
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dl
	ha = *(*int32)(unsafe.Add(a, uint32(w)))
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dl
	md = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = me
	Fn295(m, b+5904, ha, b+320, b+304, b+288)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mg
	Fn2649(m, b+5904, b+272, 72768, 1208960)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dn
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	mj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mk
	Fn343(m, b+5904, b+256, b+240, b+224)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if he == 0 {
		goto aF
	}
	ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mo
	Fn1565(m, b+5904, b+208, 91800, b+192, 1209032, 1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dp
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	goto c
l:
	kQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(aY)
	aZ = d + aY
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[47]))))
	nJ = *(*float64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cP
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kU
	Fn1714(m, b+5904, b+2304, b+2288)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ak
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kV
	if 1 < uint64(ak+-1) {
		goto aG
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) == 1 {
		goto A
	}
m:
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = k8
	Fn2649(m, b+5904, b+2160, 94616, 1211696)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = L
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = L
	if 1 < uint64(L+-1) {
		goto aH
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	en = float64(0)
	if base.F64_gt(em, en)|base.F64_lt(em, en) != 1 {
		goto n
	}
B:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cT
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = le
	Fn2649(m, b+5904, b+2128, 70848, 1211768)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = al
	cV = 4679740840384397312
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cV
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = al
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lg
	Fn1716(m, b+5904, b+2112, b+2096, b+2080)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = li
	gq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 33030144 <= uint32(b+5904) {
		goto C
	}
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gr-(b+5904)) < 131073 {
		goto C
	}
	Fn937(m, b+5904)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
C:
	a7 = d + gq
	nL = *(*float64)(unsafe.Add(a, uint32(a7)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nL
	cX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cX
	cY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cY
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cZ
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cY
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ll
	Fn1719(m, b+5856, b+2064, b+2048, b+2032)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	c0 = 4680778779361017856
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c1
	gu = *(*int32)(unsafe.Add(a, uint32(p)))
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c1
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lp
	Fn295(m, b+5904, gu, b+2016, b+2000, b+1984)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lr
	Fn2649(m, b+5904, b+1968, 88064, 1211840)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = an
	Fn2649(m, b+3728, b+1952, 97088, 1211912)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c2
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lv
	Fn1716(m, b+5904, b+1936, b+1920, b+1904)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gz == 0 {
		goto aI
	}
	lw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lz
	Fn1565(m, b+5904, b+1888, 91800, b+1872, 1211984, 1)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c5
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	goto c
aJ:
	Fn2538(m, 42, 67144)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn2538(m, 42, 67144)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn2538(m, 42, 67144)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn2538(m, 42, 67144)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn2538(m, 42, 67144)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2538(m, 42, 67144)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kh
	Fn2649(m, b+5904, b+2928, 69568, 1212128)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cF
	aR = Fn2630(m, b+2912, 88000, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_s(aR)
	if aR == 0 {
		goto aO
	}
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kj
	Fn2649(m, b+5904, b+2896, 97056, 1212200)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cH
	Fn2649(m, b+3728, b+2880, 98064, 1212272)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	if kk == 1 {
		aS = b + 3728
		goto aP
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = km
	Fn1035(m, b+5904, b+2864)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	aS = b + 5904
aP:
	s = *(*float64)(unsafe.Add(a, uint32(aS)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(int32(uint32(aU^-1)>>2) & 1)
aO:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aj
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kn
	if 1 < uint64(aj+-1) {
		goto aS
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) == 1 {
		goto D
	}
o:
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kO
	Fn2649(m, b+5904, b+2656, 91800, 1212632)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	nI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kP
	*(*float64)(unsafe.Add(a, uint32(l0))) = nI
	goto c
U:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	nz = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	h = d + base.I32_trunc_sat_f64_u(nz)
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	switch eO + -4 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
		g = d
		goto b
	case 6:
		goto aW
	}
E:
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cy
	cz = 4681482466802794496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cy
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jX
	Fn1202(m, b+3248, b+2480, b+2464)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cB
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cB
	Fn1716(m, b+5904, b+2448, b+2432, b+2416)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ai
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = j2
	if 1 < uint64(ai+-1) {
		goto aX
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) == 1 {
		goto F
	}
	goto l
p:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jV
	goto E
G:
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jz
	Fn2649(m, b+5904, b+1696, 97056, 1209248)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cr
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jA
	if base.I32_wrap_i64(cr) == 0 {
		goto aM
	}
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cs
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jC
	ct = 4681475319977213952
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cs
	Fn1173(m, b+3632, b+1680, b+1664, 775144822)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if jD == 1 {
		aM = b + 3632
		goto aY
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jF
	Fn1035(m, b+5888, b+1648)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aM = b + 5888
aY:
	r = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_s(aO | 4)
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cu
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cu
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jI
	Fn1565(m, b+5904, b+1632, 98064, b+1616, 1209320, 1)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jK
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fC == 0 {
		goto aL
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jO
	Fn1565(m, b+3728, b+1600, 91800, b+1584, 1209392, 1)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 33030144 <= uint32(b+5904) {
		goto H
	}
	fF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fF-(b+5904)) < 131073 {
		goto H
	}
	Fn937(m, b+5904)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
H:
	aP = d + fE
	nG = *(*float64)(unsafe.Add(a, uint32(aP)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nG
	cv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cv
	cw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cw
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cx
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cw
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jR
	Fn1719(m, b+5856, b+1568, b+1552, b+1536)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jT
	goto c
a1:
	if b2 == 0 {
		goto f
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jx
	fx = Fn2524(m, b+1712)
	a = m.M
	if fx == 0 {
		goto f
	}
	goto G
I:
	aH = d + eU
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = iX
	nC = *(*float64)(unsafe.Add(a, uint32(aH)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = nC
	aI = 0
	fi = *(*int32)(unsafe.Add(a, _consts[24]))
	aJ = Fn2518(m, aI, 6)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = aJ + fj
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi + 204
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(aJ)
	ce = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ce
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i2
	Fn1728(m, b+3696, b+896, b+880, b+864)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+3704))
	if V < 6 {
		goto q
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nD) == 0) != 0 {
		goto q
	}
	if V|128 == 195 {
		goto q
	}
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cf
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i4
	cg = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cf
	Fn1161(m, b+3680, b+848, b+832)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
a2:
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ch
	ci = 4681457178035355648
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i8
	Fn1202(m, b+3664, b+816, b+800)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if W < 6 {
		goto r
	}
	nE = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nE) == 0) != 0 {
		goto r
	}
	if W|128 == 195 {
		goto r
	}
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cj
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ja
	ck = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	Fn1161(m, b+3648, b+784, b+768)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
a3:
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cl
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = je
	cm = 4681458827302797312
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cl
	Fn1202(m, b+3632, b+752, b+736)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ji = *(*int64)(unsafe.Add(a, uint32(l2)))
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jh
	Fn1716(m, b+3744, b+720, b+704, b+688)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if 1 < uint64(cn+-1) {
		goto a4
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) == 1 {
		goto J
	}
	goto j
aT:
	if v != 195 {
		goto a5
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aG = ff
a6:
	if aG != 118 {
		g = d
		goto b
	}
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cc
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iW
	cd = 4681456628279541760
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cc
	fh = Fn2631(m, b+2624, b+2608)
	a = m.M
	if fh == 0 {
		g = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aV:
	if v != 195 {
		goto a7
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aF = e5
a8:
	if aF != 115 {
		g = d
		goto b
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = b3
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iJ
	b4 = 4679740840384397312
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b3
	e7 = Fn2631(m, b+2592, b+2576)
	a = m.M
	if e7 == 0 {
		g = d
		goto b
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iL
	Fn2649(m, b+5904, b+2560, 88048, 1210832)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = b6
	p = d + e
	e9 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = b6
	Fn187(m, b+5904, e9, b+2544)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iR
	Fn2649(m, b+5904, b+2528, 97688, 1210904)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = b7
	nB = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 33030144 <= uint32(b+5904) {
		goto K
	}
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fc-(b+5904)) < 131073 {
		goto K
	}
	Fn937(m, b+5904)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
K:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = b9
	U = base.I32_wrap_i64(iS)
	if U < 6 {
		goto p
	}
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nB) == 0) != 0 {
		goto p
	}
	if U|128 == 195 {
		goto p
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ca
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iU
	cb = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ca
	Fn1161(m, b+5888, b+2512, b+2496)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto E
aW:
	if v != 195 {
		goto a9
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aE = eW
ba:
	if aE != 115 {
		g = d
		goto b
	}
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bW
	is = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = it
	bX = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bW
	eY = Fn2631(m, b+1856, b+1840)
	a = m.M
	if eY == 0 {
		g = d
		goto b
	}
	iu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iv
	Fn2649(m, b+3776, b+1824, 87952, 1209104)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	l = d + e
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ix
	Fn178(m, b+3616, e0, b+1808)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = iB
	Fn2649(m, b+5904, b+1792, 97688, 1209176)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bY
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iD
	Fn179(m, b+5904, b+1776)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = b1
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iG
	Fn1716(m, b+3584, b+1760, b+1744, b+1728)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(b2+-1) {
		goto a1
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) == 1 {
		goto G
	}
	goto f
aU:
	if v != 195 {
		goto bb
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aD = eP
bc:
	if aD != 115 {
		g = d
		goto b
	}
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bR
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = il
	bS = 4679735892582072320
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	eR = Fn2631(m, b+960, b+944)
	a = m.M
	if eR == 0 {
		g = d
		goto b
	}
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ip
	Fn2649(m, b+5904, b+928, 97688, 1207736)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bT
	iq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ir
	Fn2649(m, b+3712, b+912, 87952, 1207808)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if bV == 0 {
		goto bd
	}
	w = d + e
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	if bV != 7 {
		goto I
	}
	nA = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	if base.I32_trunc_sat_f64_u(nA) != 0 {
		goto I
	}
bd:
	Fn2538(m, 42, 69496)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aD = eQ
	goto bc
a9:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aE = eX
	goto ba
a7:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aF = e6
	goto a8
a5:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aG = fg
	goto a6
q:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = i6
	goto a2
r:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = jc
	goto a3
J:
	fr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fr == 0 {
		goto aN
	}
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jq
	Fn1565(m, b+3776, b+656, 91800, b+640, 1207880, 1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 33030144 <= uint32(b+5904) {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fu-(b+5904)) < 131073 {
		goto L
	}
	Fn937(m, b+5904)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
L:
	aL = d + ft
	nF = *(*float64)(unsafe.Add(a, uint32(aL)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nF
	co = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = co
	cp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cp
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jt
	Fn1719(m, b+5856, b+624, b+608, b+592)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jv
	goto c
a4:
	if cn == 0 {
		goto j
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jm
	fq = Fn2524(m, b+672)
	a = m.M
	if fq == 0 {
		goto j
	}
	goto J
aZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aN = 0
		goto be
	}
	ea = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), ea)), r)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bf
	}
	eb = av
bg:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eb))
be:
	aO = aN
	goto a0
bf:
	eb = base.F64_add(av, ea)
	goto bg
F:
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fL == 0 {
		goto aK
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j8
	Fn1565(m, b+5904, b+2384, 91800, b+2368, 1210976, 1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ka
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 33030144 <= uint32(b+5904) {
		goto M
	}
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fO-(b+5904)) < 131073 {
		goto M
	}
	Fn937(m, b+5904)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
M:
	aQ = d + fN
	nH = *(*float64)(unsafe.Add(a, uint32(aQ)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nH
	cC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cC
	cD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cD
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cE
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cD
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kd
	Fn1719(m, b+5856, b+2352, b+2336, b+2320)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kf
	goto c
aX:
	if ai == 0 {
		goto l
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = j4
	fK = Fn2524(m, b+2400)
	a = m.M
	if fK == 0 {
		goto l
	}
	goto F
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aT = 0
		goto bh
	}
	ee = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), ee)), s)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto bi
	}
	ef = aw
bj:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ef))
bh:
	aU = aT
	goto aR
bi:
	ef = base.F64_add(aw, ee)
	goto bj
D:
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = kr
	Fn2649(m, b+5904, b+2832, 91800, 1212344)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cJ
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kt
	Fn2649(m, b+5904, b+2816, 97056, 1212416)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cL
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ku
	if base.I32_wrap_i64(cL) == 0 {
		goto aJ
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cM
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kw
	cN = 4681475319977213952
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cM
	Fn1173(m, b+3632, b+2800, b+2784, 775144822)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if kx == 1 {
		aV = b + 3632
		goto bk
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kz
	Fn1035(m, b+5888, b+2768)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aV = b + 5888
bk:
	t = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bl
	}
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bm:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_s(aX | 4)
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cO
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cO
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kC
	Fn1565(m, b+5904, b+2752, 98064, b+2736, 1212488, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kG
	Fn2649(m, b+3680, b+2720, 72768, 1212560)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kM
	Fn343(m, b+5904, b+2704, b+2688, b+2672)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto o
aS:
	if aj == 0 {
		goto o
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kp
	fV = Fn2524(m, b+2848)
	a = m.M
	if fV == 0 {
		goto o
	}
	goto D
bl:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aW = 0
		goto bn
	}
	ei = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), ei)), t)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bo
	}
	ej = ax
bp:
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ej))
bn:
	aX = aW
	goto bm
bo:
	ej = base.F64_add(ax, ei)
	goto bp
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 37
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(a0)
	a1 = d + a0
	kY = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+1136)))
	nK = *(*float64)(unsafe.Add(a, uint32(a1)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = kY
	gc = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[12]))))
	X = a2 * 12
	z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	gd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	if uint32(gd) <= uint32(z) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13]))) = z + a3
	ge = *(*int32)(unsafe.Add(a, _consts[15]))
	gf = 7
	*(*uint8)(unsafe.Add(a, uint32(ge+int32(uint32(z)>>4)))) = uint8(gf)
	A = z
br:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.F64_convert_i32_u(A)
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	B = gi + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(gc)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(gh)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	a4 = A + 16
	a5 = 2147483647
	if uint32(a4) < uint32(a5) {
		goto bs
	}
	a6 = a5
bt:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a6
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = cR
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cR
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = k2
	Fn1723(m, b+3744, b+2256, b+2240, b+2224, b+2208)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k6
	Fn507(m, b+5904, b+2192, b+2176)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto m
aG:
	if ak == 0 {
		goto m
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kX
	gb = Fn2524(m, b+2272)
	a = m.M
	if gb == 0 {
		goto m
	}
	goto A
bq:
	gg = Fn2540(m, a3, 7)
	a = m.M
	A = gg
	goto br
bs:
	a6 = a4
	goto bt
n:
	lb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lc
	goto B
aH:
	if L == 0 {
		goto n
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = la
	gm = Fn2524(m, b+2144)
	a = m.M
	if gm != 0 {
		goto B
	}
	goto n
aI:
	Fn2538(m, 42, 67144)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	gG = Fn2540(m, bc, 7)
	a = m.M
	D = gG
	goto ar
as:
	bf = bd
	goto at
au:
	gP = Fn2540(m, bi, 7)
	a = m.M
	G = gP
	goto av
aw:
	bl = bj
	goto ax
ay:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bm)
	goto aD
k:
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = l8
	goto z
aE:
	if ap == 0 {
		goto k
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l6
	g5 = Fn2524(m, b+416)
	a = m.M
	if g5 != 0 {
		goto z
	}
	goto k
aF:
	Fn2538(m, 42, 67144)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = mz
	Fn181(m, b+5904, b+1456, b+1440)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto g
ak:
	if O == 0 {
		goto g
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = mv
	hk = Fn2524(m, b+1472)
	a = m.M
	if hk == 0 {
		goto g
	}
	goto w
h:
	mE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mF
	goto x
al:
	if P == 0 {
		goto h
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mD
	hn = Fn2524(m, b+1408)
	a = m.M
	if hn != 0 {
		goto x
	}
	goto h
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bA = 0
		goto bu
	}
	ev = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), ev)), u)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto bv
	}
	ew = ay
bw:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ew))
bu:
	bB = bA
	goto ap
bv:
	ew = base.F64_add(ay, ev)
	goto bw
V:
	hT = Fn2540(m, bE, bC)
	a = m.M
	q = hT
	goto W
d:
	R = dP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto u
X:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
bx:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	bI = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
by:
	R = base.I64_extend_i32_u(bI) | -2212217395085312
	goto u
Y:
	dS = 9221120237041090560
	goto Z
N:
	hU = 0
	bG = Fn2518(m, hU, 4)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = bG + hV
	dT = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.F64_lt(j, float64(0))
	if uint64(dT) < 4294967296 {
		goto bz
	}
	bH = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bH
	bI = bG
	goto by
bz:
	bH = 1
	goto bA
aa:
	dU = -2243003720663040
	goto ab
e:
	S = dV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto v
ac:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bB
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
bB:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bN = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bC:
	S = base.I64_extend_i32_u(bN) | -2212217395085312
	goto v
ad:
	dY = 9221120237041090560
	goto ae
O:
	hY = 0
	bL = Fn2518(m, hY, 4)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = bL + hZ
	dZ = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.F64_lt(k, float64(0))
	if uint64(dZ) < 4294967296 {
		goto bD
	}
	bM = 2
bE:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bM
	bN = bL
	goto bC
bD:
	bM = 1
	goto bE
af:
	d0 = -2243003720663040
	goto ag
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, d0, b, a6, d, c, e, f, i, u, az, Z, a7, d1, d2, d3 int32
	var H, d4, d5, d6, d7, K, d8, a8, aA, a9, aj, d9, ba, bb, ea, eb int32
	var bc, aB, aC, aa, bd, ec, ed, be, ee, bf, ef, bg, bh, h, g, L int32
	var bi, j, eg, eh, ei, ej, ek, bj, ab, el, em, en, eo, bk, bl, bm int32
	var aD, ak, ep, eq, er, es, N, et, bn, al, bo, bp, eu, bq, ev, aE int32
	var br, bs, ew, ex, bt, ey, ez, eA, bu, bv, aF, am, eB, eC, eD, ac int32
	var an, bw, eE, bx, eF, aG, by, bz, eG, eH, bA, eI, eJ, eK, eL, eM int32
	var eN, bB, bC, bD, aH, ao, eO, eP, eQ, ad, ap, bE, eR, bF, eS, aI int32
	var bG, bH, eT, eU, bI, eV, eW, eX, eY, aJ, eZ, ae, O, e0, v, bJ int32
	var bK, e1, aq, bL, bM, bN, aK, ar, e2, e3, e4, af, as, bO, e5, bP int32
	var e6, aL, bQ, bR, e7, e8, bS, e9, fa, fb, fc, fd, fe, ff, bT, fg int32
	var bU, fh, fi, bV, fj, fk, fl, bW, aM, o, bX, fm, fn, fo, fp, bY int32
	var aN, aO, bZ, fq, ag, fr, fs, ft, b0, fu, b1, fv, fw, fx, fy, fz int32
	var fA, b2, fB, b3, fC, aP, aQ, fD, fE, fF, fG, fH, b4, fI, fJ, I int32
	var J, fK, fL, at, fM, fN, b5, aR, aS, b6, fO, w, x, y, z, A int32
	var b7, B, fP, b8, aT, P, b9, ca, fQ, fR, fS, cb, aU, cc, cd, fT int32
	var fU, ce, cf, aV, cg, ch, fV, aW, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4 int32
	var k, ci, f5, f6, f7, f8, f9, ga, gb, cj, gc, gd, ge, gf, ck, cl int64
	var gg, gh, cm, gi, gj, gk, gl, gm, gn, cn, co, Q, gp, gq, cp, gr int64
	var gs, gt, gu, gv, gw, gx, gy, cq, cr, cs, ct, cu, au, cv, aX, gz int64
	var cw, cx, cy, cz, gA, gB, gC, gD, gE, gF, gG, cA, cB, cC, cD, cE int64
	var av, cF, cG, gH, gI, gJ, gK, cH, cI, cJ, gL, gM, gN, gO, gP, gQ int64
	var gR, gS, ah, gT, gU, cK, gV, gW, gX, gY, cL, cM, aY, cN, cO, cP int64
	var cQ, cR, cS, cT, aw, cU, C, cV, cW, cX, gZ, cY, cZ, l, g0, g1 int64
	var g2, g3, R, g4, aZ, c0, g5, g6, c1, g7, g8, g9, ha, hb, c2, c3 int64
	var c4, c5, c6, c7, c8, ax, c9, D, da, db, dc, hc, dd, de, n, hd int64
	var he, hf, hg, hh, hi, hj, hk, df, E, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, dg, dh, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, di, dj, hH, hI, dk, dl, hJ, hK, hL, hM, hN, dm, hO, hP, hQ int64
	var hR, hS, dn, F, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, do int64
	var dp, h4, h5, h6, dq, G, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int64
	var ii, dr, ds, ij, ik, il, im, in, io, dt, du, ip, iq, ir, is, dv int64
	var dw, dx, it, iu, dy, iv, iw, ix, dz, iy, iz, iA, iB, iC, dA, iD int64
	var iE, dB, dC, iF, iG, dD, iH, iI, iJ, dE, iK, iL, iM, iN, dF int64
	var S, dG, a0, dH, iO, dI, dJ, T, iP, dK, dL, q, dM, iQ, r, iR float64
	var dN, ai, dO, dP, iS, s, ay, iT, iU, iV, iW, t, U, dQ, a1, dR float64
	var V, dS, a2, dT, iX, W, dU, a3, dV, X, dW, a4, dX, Y, dY, a5 float64
	var dZ float64
	_, _, _, _, _, _ = d9, eb, ec, eZ, fD, fG
	p = 0
	d0 = m.G0
	b = d0 - 5120
	m.G0 = b
	a6 = -1
	d = p
	c = p
	e = p
	f = p
	i = p
	u = p
	az = p
	Z = p
	a7 = p
L:
	if a6 == 1 {
		h = u
		g = az
		L = Z
		bi = a7
		goto k
	}
	if 33030144 <= uint32(b+3008) {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d1-(b+3008)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = az
	d2 = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(d2)
	Fn937(m, b+3008)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
l:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = k
	H = l2 + 8
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ci != 9 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = H
	d4 = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(d4)
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f6
	Fn1133(m, b+2976, b+1608)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
N:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gb
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cj
	K = base.B2i32(cj == 1)
	if K == 0 {
		goto O
	}
	a8 = b + 2992
P:
	S = *(*float64)(unsafe.Add(a, uint32(a8)))
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
	aj = u
R:
	if a9&2 == 0 {
		w = e
		x = f
		y = i
		z = aj
		A = H
		b7 = K
		dA = ci
		goto m
	}
	d9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[63]))
	bb = ba + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = bb
	ea = *(*int32)(unsafe.Add(a, _consts[64]))
	if ba < ea {
		bf = bb
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = H
	eb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[63]))
	aB = *(*int32)(unsafe.Add(a, _consts[64]))
	if bc <= aB {
		bd = aB
		goto S
	}
	aC = aB
T:
	if aC != 0 {
		goto U
	}
	aa = 8
V:
	if aa < bc {
		aC = aa
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = aa
	bd = aa
S:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[65]))
	be = Fn933(m, ed, bd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[65])) = be
	if be != 0 {
		goto W
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	m.G0 = b + 5120
	return
o:
	goto X
a:
	fU = int32(m.ExcTag)
	iN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fU == 0 {
		goto Y
	}
	m.ExcPending = 1
Z:
	return
m:
	B = b7 & 1
	if B == 0 {
		goto aa
	}
	b8 = b + 2992
ab:
	X = *(*float64)(unsafe.Add(a, uint32(b8)))
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	P = d
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	ca = b9 & 4096
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(ca)
	if ca == 0 {
		goto o
	}
	if base.I32_wrap_i64(dA) != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(B)
	Fn2538(m, 42, 67144)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto b
k:
	if bi != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	j = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gf
	Fn2649(m, b+2672, b+1512, 4488, 1191752)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ck
ag:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if eh != 7 {
		goto ah
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.I32_trunc_sat_f64_u(iO) == 0 {
		goto p
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gh
	Fn824(m, b+2656, l1, b+1496)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(cm+-1) {
		goto ai
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dJ = float64(0)
	if base.F64_gt(dI, dJ)|base.F64_lt(dI, dJ) == 1 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ii
	Fn2649(m, b+2640, b+1464, 4488, 1192256)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dr
	goto ag
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = H
	d6 = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(d6)
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f8
	Fn2649(m, b+2704, b+1624, 32952, 1191680)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ga
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = H
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gd
	Fn1035(m, b+2688, b+1592)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	a8 = b + 2688
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = H
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		aA = 0
		goto aj
	}
	dG = float64(4.294967296e+09)
	a0 = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), dG)), S)
	if base.F64_lt(a0, float64(0)) != 0 {
		goto ak
	}
	dH = a0
al:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dH))
aj:
	a9 = aA
	aj = aA
	goto R
ak:
	dH = base.F64_add(a0, dG)
	goto al
n:
	ef = *(*int32)(unsafe.Add(a, _consts[65]))
	bg = ef + bf*164 + -164
	bh = b + 1644
	if bh == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	h = aj
	g = H
	L = K
	bi = 0
	goto k
W:
	ee = *(*int32)(unsafe.Add(a, _consts[63]))
	bf = ee
	goto n
U:
	aa = aC << 1
	goto V
am:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	if dv != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	fK = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(fK)
	Fn2538(m, 42, 67144)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto b
af:
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = fH + -1
	ij = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ij
	ik = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	b4 = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = io
	Fn2649(m, b+1840, b+1576, 4488, 1198304)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(b4)
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dt
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = is
	Fn764(m, b+1824, l1, b+1560, b+1544, b+1528)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	I = f
	J = i
	goto s
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gn
	Fn2649(m, b+2624, b+1448, 4488, 1192328)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cn
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = 7
	T = float64(0)
ao:
	el = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if el != 7 {
		goto ap
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.I32_trunc_sat_f64_u(iP) == 0 {
		goto t
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gq
	Fn887(m, b+5056, b+1432)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if 1 < uint64(cp+-1) {
		goto aq
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	dL = float64(0)
	if base.F64_gt(dK, dL)|base.F64_lt(dK, dL) == 1 {
		goto u
	}
	ah = Q
	ai = T
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gU
	Fn888(m, b+5072, b+1192)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if 1 < uint64(cK+-1) {
		goto ar
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) != 1 {
		goto d
	}
t:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if aY == 0 {
		goto as
	}
	if aY != 7 {
		goto v
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.I32_trunc_sat_f64_u(iS) != 0 {
		goto v
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	bB = 72
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[12]))))
	aH = bC * 12
	ao = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[13])))
	eO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[14])))
	if uint32(eO) <= uint32(ao) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[13]))) = ao + bD
	eP = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(ao)>>4)))) = uint8(bB)
	ad = ao
au:
	ap = ab + ad
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ad + 16
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cN
	cO = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cO
	bE = b + 152
	s = *(*float64)(unsafe.Add(a, uint32(bE)))
	cP = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	cQ = cP + -1
	if 3 < uint64(cQ) {
		goto e
	}
	switch base.I32_wrap_i64(cQ) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto av
	}
	cR = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(cR) {
		goto aw
	}
	cS = cR
ax:
	aw = cS
w:
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = eU + ad
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	if aw == 0 {
		goto ay
	}
	cU = aw
az:
	*(*int64)(unsafe.Add(a, uint32(bI+eT)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = C
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cV
	cW = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cW
	cX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cX
	Fn831(m, b+2512, b+136, b+120, b+104, b+88)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cZ
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn1018(m, b+2432, b+72, b+56, b+40, b+24)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g1
	Fn2536(m, b+8)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto b
q:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gl
	goto p
ai:
	if cm == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gj
	ej = Fn2524(m, b+1480)
	a = m.M
	if ej == 0 {
		goto r
	}
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gu
	Fn2649(m, b+2608, b+1400, 87656, 1192400)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gw
	bk = base.I32_trunc_sat_f64_u(T)
	if Q != 7 {
		goto aA
	}
	if bk != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[12]))))
	aD = bl * 12
	ak = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[13])))
	ep = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[14])))
	if uint32(ep) <= uint32(ak) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[13]))) = ak + bm
	eq = *(*int32)(unsafe.Add(a, _consts[15]))
	er = 72
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(ak)>>4)))) = uint8(er)
	N = ak
aD:
	et = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bn + N
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 4
	bo = N + 16
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	base.MemoryFill(m, bn+bo, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gy
	bp = b + 1208
	q = *(*float64)(unsafe.Add(a, uint32(bp)))
	cq = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	cr = cq + -1
	if 3 < uint64(cr) {
		goto f
	}
	switch base.I32_wrap_i64(cr) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aE
	}
	cs = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cs) {
		goto aF
	}
	ct = cs
aG:
	au = ct
x:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = ex + N
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	if au == 0 {
		goto aH
	}
	cv = au
aI:
	*(*int64)(unsafe.Add(a, uint32(bt+ew)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(ab+N))) = 1
	dM = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dM
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aX
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gz
	ah = aX
	ai = dM
	goto c
aq:
	if cp == 0 {
		ah = Q
		ai = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gs
	en = Fn2524(m, b+1416)
	a = m.M
	if en == 0 {
		ah = Q
		ai = T
		goto c
	}
	goto u
y:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gS
	ah = Q
	ai = T
	goto c
aB:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cJ
	Fn2649(m, b+2720, b+1272, 67336, 1471760)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gQ
	Fn1716(m, b+2912, b+1256, b+1240, b+1224)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto y
aA:
	ey = *(*int32)(unsafe.Add(a, uint32(ab+bk)+12))
	if ey == 0 {
		goto aJ
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cx
	Fn2649(m, b+2880, b+1384, 67336, 1192472)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gD
	Fn1716(m, b+2592, b+1368, b+1352, b+1336)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cH = gE
	dN = iQ
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dN
	goto y
aC:
	es = Fn2540(m, bm, 72)
	a = m.M
	N = es
	goto aD
f:
	au = cq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto x
aE:
	if base.F64_ge(q, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto f
	}
aL:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	bs = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
aM:
	au = base.I64_extend_i32_u(bs) | -2212217395085312
	goto x
aF:
	ct = 9221120237041090560
	goto aG
z:
	eu = 0
	bq = Fn2518(m, eu, 4)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = bq + ev
	cu = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(q, float64(0))
	if uint64(cu) < 4294967296 {
		goto aN
	}
	br = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = br
	bs = bq
	goto aM
aN:
	br = 1
	goto aO
aH:
	cv = -2243003720663040
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	bu = 72
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[12]))))
	aF = bj * 12
	am = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[13])))
	eB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[14])))
	if uint32(eB) <= uint32(am) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[13]))) = am + bv
	eC = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(eC+int32(uint32(am)>>4)))) = uint8(bu)
	ac = am
aQ:
	an = ab + ac
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gG
	bw = b + 1320
	r = *(*float64)(unsafe.Add(a, uint32(bw)))
	cA = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	cB = cA + -1
	if 3 < uint64(cB) {
		goto g
	}
	switch base.I32_wrap_i64(cB) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aR
	}
	cC = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cC) {
		goto aS
	}
	cD = cC
aT:
	av = cD
A:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = eH + ac
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	if av == 0 {
		goto aU
	}
	cF = av
aV:
	*(*int64)(unsafe.Add(a, uint32(bA+eG)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cG
	Fn1170(m, b+2576, b+1304, b+1288)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cH = gK
	dN = iR
	goto aK
aP:
	eD = Fn2540(m, bv, bu)
	a = m.M
	ac = eD
	goto aQ
g:
	av = cA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto A
aR:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto g
	}
aW:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	bz = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
aX:
	av = base.I64_extend_i32_u(bz) | -2212217395085312
	goto A
aS:
	cD = 9221120237041090560
	goto aT
B:
	eE = 0
	bx = Fn2518(m, eE, 4)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = bx + eF
	cE = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(r, float64(0))
	if uint64(cE) < 4294967296 {
		goto aY
	}
	by = 2
aZ:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = by
	bz = bx
	goto aX
aY:
	by = 1
	goto aZ
aU:
	cF = -2243003720663040
	goto aV
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gY
	Fn2649(m, b+2544, b+1160, 4488, 1192544)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cL
	Q = ah
	T = ai
	goto ao
ar:
	if cK == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gW
	eM = Fn2524(m, b+1176)
	a = m.M
	if eM != 0 {
		goto t
	}
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = g3
	Fn2649(m, b+2368, b+1144, 87584, 1192616)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = R
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g4
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if R != 1 {
		goto a0
	}
	if base.F64_eq(ay, float64(27)) != 0 {
		goto C
	}
	if base.F64_eq(ay, float64(5)) != 0 {
		goto D
	}
	if base.F64_ne(ay, float64(3)) != 0 {
		goto h
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h3
	Fn2649(m, b+2080, b+936, 87656, 1196576)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dp
	Fn2649(m, b+2064, b+920, 72488, 1196648)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h4
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h6
	Fn825(m, b+2768, l1, b+904)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[24]))
	b2 = Fn2518(m, fz, 6)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = b2 + fB
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fA + 570
	dq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dq
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dq
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = G
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ig
	Fn826(m, b+2016, b+888, l1, b+872, b+856, b+840, b+824, b+808, b+792)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aP = f
	aQ = i
F:
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = fE + -1
	I = aP
	J = aQ
	goto s
at:
	eQ = Fn2540(m, bD, bB)
	a = m.M
	ad = eQ
	goto au
e:
	aw = cP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto w
av:
	if base.F64_ge(s, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto e
	}
a1:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	bH = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
a2:
	aw = base.I64_extend_i32_u(bH) | -2212217395085312
	goto w
aw:
	cS = 9221120237041090560
	goto ax
G:
	eR = 0
	bF = Fn2518(m, eR, 4)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = bF + eS
	cT = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(s, float64(0))
	if uint64(cT) < 4294967296 {
		goto a3
	}
	bG = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bG
	bH = bF
	goto a2
a3:
	bG = 1
	goto a4
ay:
	cU = -2243003720663040
	goto az
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hv
	Fn2649(m, b+2272, b+776, 87656, 1196360)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dg
	bV = base.I32_wrap_i64(aY)
	if bV != 9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hx
	Fn1133(m, b+2256, b+744)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hz
a6:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if hE != 1 {
		goto a7
	}
	bW = b + 2912
a8:
	U = *(*float64)(unsafe.Add(a, uint32(bW)))
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	o = i
	bX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
ba:
	if bX&32 == 0 {
		ag = f
		goto H
	}
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = di
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = di
	Fn879(m, b+2192, b+712, b+696)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if bV != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	Fn2538(m, 42, 67144)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hg
	Fn2649(m, b+2336, b+472, 87656, 1192688)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hk
	Fn825(m, b+2848, l1, b+456)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[24]))
	bT = Fn2518(m, fe, 6)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = bT + fg
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ff + 571
	df = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = df
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ht
	Fn827(m, b+2288, b+440, l1, b+424, b+408, b+392, b+376, b+360, b+344)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	aP = f
	aQ = i
	goto F
h:
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aZ
	c0 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aZ
	ae = b + 1128
	O = b + 1112
	e0 = m.G0
	v = e0 - 32
	m.G0 = v
	c1 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if c1 != aZ {
		goto bc
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	iT = *(*float64)(unsafe.Add(a, uint32(ae)))
	iU = *(*float64)(unsafe.Add(a, uint32(O)))
	aq = base.B2i32(g7 == 1) & base.F64_eq(iT, iU)
i:
	m.G0 = v + 32
	if aq != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	bL = 72
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[12]))))
	aK = bM * 12
	ar = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	if uint32(e2) <= uint32(ar) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13]))) = ar + bN
	e3 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(ar)>>4)))) = uint8(bL)
	af = ar
be:
	as = ab + af
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = af + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c2
	c3 = 4639868700470542336
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c3
	bO = b + 1096
	t = *(*float64)(unsafe.Add(a, uint32(bO)))
	c4 = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	c5 = c4 + -1
	if 3 < uint64(c5) {
		goto j
	}
	switch base.I32_wrap_i64(c5) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bf
	}
	c6 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(c6) {
		goto bg
	}
	c7 = c6
bh:
	ax = c7
I:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = e8 + af
	*(*int32)(unsafe.Add(a, uint32(bS))) = 1
	if ax == 0 {
		goto bi
	}
	c9 = ax
bj:
	*(*int64)(unsafe.Add(a, uint32(bS+e7)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = D
	da = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = da
	db = 4639868700470542336
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = db
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(af)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = da
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
	Fn831(m, b+1984, b+1080, b+1064, b+1048, b+1032)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = de
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = n
	Fn1018(m, b+1904, b+1016, b+1000, b+984, b+968)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = he
	Fn2536(m, b+952)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto b
a0:
	aJ = base.I32_trunc_sat_f64_u(ay)
	eZ = base.B2i32(base.I32_wrap_i64(R) != 1)
	if base.I32_wrap_i64(R) != 1 {
		goto bk
	}
	if aJ == 27 {
		goto C
	}
bk:
	if base.I32_wrap_i64(R) != 1 {
		goto bl
	}
	if aJ == 5 {
		goto D
	}
bl:
	if base.I32_wrap_i64(R) != 1 {
		goto h
	}
	if aJ == 3 {
		goto E
	}
	goto h
bc:
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bK = base.I32_wrap_i64(c1)
	if bK&-129 != 67 {
		goto bm
	}
	if bJ&-129 == 67 {
		g8 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = g8
		g9 = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = g9
		ha = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(v))) = ha
		hb = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = hb
		e1 = Fn2631(m, v+16, v)
		a = m.M
		aq = e1
		goto i
	}
bm:
	if bK != bJ {
		aq = 0
		goto i
	}
	iV = *(*float64)(unsafe.Add(a, uint32(ae)))
	iW = *(*float64)(unsafe.Add(a, uint32(O)))
	aq = base.B2i32(base.I32_trunc_sat_f64_u(iV) == base.I32_trunc_sat_f64_u(iW))
	goto i
bd:
	e4 = Fn2540(m, bN, bL)
	a = m.M
	af = e4
	goto be
j:
	ax = c4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto I
bf:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto j
	}
bn:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bR = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
bo:
	ax = base.I64_extend_i32_u(bR) | -2212217395085312
	goto I
bg:
	c7 = 9221120237041090560
	goto bh
J:
	e5 = 0
	bP = Fn2518(m, e5, 4)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = bP + e6
	c8 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(t, float64(0))
	if uint64(c8) < 4294967296 {
		goto bp
	}
	bQ = 2
bq:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bQ
	bR = bP
	goto bo
bp:
	bQ = 1
	goto bq
bi:
	c9 = -2243003720663040
	goto bj
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hB
	Fn2649(m, b+2240, b+760, 32952, 1196432)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hD
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hG
	Fn1035(m, b+2224, b+728)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	bW = b + 2224
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		aM = 0
		goto br
	}
	dQ = float64(4.294967296e+09)
	a1 = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), dQ)), U)
	if base.F64_lt(a1, float64(0)) != 0 {
		goto bs
	}
	dR = a1
bt:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dR))
br:
	o = aM
	bX = aM
	goto ba
bs:
	dR = base.F64_add(a1, dQ)
	goto bt
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hS
	Fn825(m, b+2800, l1, b+600)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[24]))
	b0 = Fn2518(m, fs, 6)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = b0 + fu
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ft + 571
	dn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dn
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dn
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h1
	Fn827(m, b+2096, b+584, l1, b+568, b+552, b+536, b+520, b+504, b+488)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	aP = ag
	aQ = o
	goto F
bb:
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dk
	dl = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dk
	Fn1173(m, b+2864, b+680, b+664, -1554927784)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if hL != 1 {
		goto bu
	}
	bY = b + 2864
bv:
	V = *(*float64)(unsafe.Add(a, uint32(bY)))
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	aO = f
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
bx:
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_s(bZ & -33)
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dm
	Fn1565(m, b+2896, b+632, 32952, b+616, 1196504, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ag = aO
	goto H
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hN
	Fn1035(m, b+2144, b+648)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	bY = b + 2144
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(j)
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		aN = 0
		goto by
	}
	dS = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), dS)), V)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto bz
	}
	dT = a2
bA:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dT))
by:
	aO = aN
	bZ = aN
	goto bx
bz:
	dT = base.F64_add(a2, dS)
	goto bA
an:
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dw
	dx = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	at = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(at)
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dw
	Fn1173(m, b+1808, b+328, b+312, -1554927784)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dy
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iv
	if dy != 1 {
		goto bB
	}
	b5 = b + 2864
bC:
	W = *(*float64)(unsafe.Add(a, uint32(b5)))
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	aS = e
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
bE:
	dz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(b6 & -3)
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dz
	Fn1565(m, b+1776, b+280, 32952, b+264, 1198376, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iC
	w = aS
	x = I
	y = J
	z = h
	A = g
	b7 = L
	dA = dv
	goto m
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(at)
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ix
	Fn1035(m, b+1744, b+296)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	b5 = b + 1744
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(at)
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		aR = 0
		goto bF
	}
	dU = float64(4.294967296e+09)
	a3 = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), dU)), W)
	if base.F64_lt(a3, float64(0)) != 0 {
		goto bG
	}
	dV = a3
bH:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dV))
bF:
	aS = aR
	b6 = aR
	goto bE
bG:
	dV = base.F64_add(a3, dU)
	goto bH
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(B)
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iE
	Fn1035(m, b+1728, b+248)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	b8 = b + 1728
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(B)
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		aT = 0
		goto bI
	}
	dW = float64(4.294967296e+09)
	a4 = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), dW)), X)
	if base.F64_lt(a4, float64(0)) != 0 {
		goto bJ
	}
	dX = a4
bK:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dX))
bI:
	P = aT
	b9 = aT
	goto ad
bJ:
	dX = base.F64_add(a4, dW)
	goto bK
ae:
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dB
	dC = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(B)
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dB
	Fn1173(m, b+1712, b+232, b+216, -1554927784)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dD
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iH
	if dD != 1 {
		goto bL
	}
	cb = b + 2864
bM:
	Y = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_lt(base.F64_abs(Y), float64(9.223372036854776e+18)) == 0 {
		goto bN
	}
	cc = c
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
bO:
	dE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_s(cd & -4097)
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dE
	Fn1565(m, b+1680, b+184, 32952, b+168, 1198448, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto o
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(B)
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iJ
	Fn1035(m, b+1648, b+200)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cb = b + 1648
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(B)
	if 9218868437227405311 < base.I64_reinterpret_f64(Y)&9223372036854775807 {
		aU = 0
		goto bP
	}
	dY = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(Y, base.F64_mul(base.F64_trunc(base.F64_mul(Y, float64(2.3283064365386963e-10))), dY)), Y)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto bQ
	}
	dZ = a5
bR:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dZ))
bP:
	cc = aU
	cd = aU
	goto bO
bQ:
	dZ = base.F64_add(a5, dY)
	goto bR
Y:
	ce = int32(iN)
	m.G0 = b
	cf = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = b + 1644
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if ch == 0 {
		goto K
	}
	if cg == 0 {
		goto K
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fV == cg {
		goto bS
	}
	aW = 0
bT:
	if aW != 0 {
		fW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
		fX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))))
		fY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
		fZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
		f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
		f1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
		f2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
		f3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
		a6 = aW
		d = f2
		c = f3
		e = f1
		f = f0
		i = fZ
		u = fY
		az = fW
		Z = fX
		a7 = cf
		goto L
	}
	Fn21(m, aV, cf)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	aW = ch
	goto bT
}
func Fn941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, d5, b, n, bs, d, e, f, c, bt, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, R, bu, bv, aN, at, ef, eg, eh, ah, ei, S, au, bw int32
	var ej, bx, ek, aO, by, bz, el, em, bA, en, eo, bB, bC, aP, av, ep int32
	var eq, er, ai, aw, bD, es, bE, et, aQ, bF, bG, eu, ev, bH, ew, ex int32
	var bI, bJ, aR, ax, ey, ez, eA, aj, ay, bK, eB, bL, eC, aS, bM, bN int32
	var eD, eE, bO, eF, eG, eH, eI, bP, eJ, bQ, eK, eL, bR, eM, bS, eN int32
	var eO, bT, eP, bU, eQ, eR, eS, eT, eU, eV, aT, bV, eW, eX, bW, eY int32
	var aU, bX, bY, eZ, e0, e1, e2, e3, e4, bZ, b0, e5, e6, b1, aV, aW int32
	var ak, b2, e7, e8, b3, e9, b4, fa, b5, b6, b7, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, aX, b8, fl, fm, b9, fn, aY, ca, cb, fo, fp int32
	var fq, fr, fs, cc, az, aA, ft, k, fu, fv, fw, fx, cd, ce, aZ, aB int32
	var fy, fz, fA, al, aC, cf, fB, cg, fC, a0, ch, ci, fD, fE, cj, fF int32
	var a1, F, T, ck, a2, fG, fH, fI, cl, fJ, fK, fL, fM, am, fN, fO int32
	var fP, fQ, o, cm, aD, cn, co, a3, cp, U, r, cq, fR, fS, cr, fT int32
	var a4, V, G, fU, fV, fW, cs, fX, fY, fZ, f0, W, f1, ct, cu, g int32
	var f2, f3, f4, f5, an, X, f6, z, cv, cw, f7, aE, f8, f9, A, ga int32
	var ao, aF, cx, a5, gb, gc, gd, a6, a7, a8, ge, gf, cy, cz, aG, cA int32
	var Y, s, j, cB, gg, gh, cC, gi, ap, gj, a9, Z, H, cD, ba, gk int32
	var gl, gm, cE, gn, gp, gq, gr, l, aq, cF, aa, gs, gt, i, cG, bb int32
	var gu, gv, gw, cH, gx, bc, ab, I, cI, bd, gy, gz, gA, cJ, gB, gC int32
	var gD, gE, ar, gF, be, cK, cL, ac, ad, ae, af, gG, gH, bf, bg, bh int32
	var bi, gI, gJ, gK, cM, cN, bj, cO, cP, gL, bk, gM, gN, gO, gP, gQ int32
	var gR int32
	var h, gS, gT, cQ, gU, gV, gW, gX, gY, gZ, g0, cR, g1, g2, g3, g4 int64
	var cS, cT, cU, cV, cW, aH, cX, B, cY, g5, g6, g7, g8, g9, ha, hb int64
	var hc, hd, he, cZ, c0, c1, c2, c3, aI, c4, C, c5, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, c6, c7, c8, c9, da, aJ, db, D, dc, hp int64
	var hq, hr, hs, ht, hu, dd, de, df, dg, dh, bl, hv, hw, hx, hy, hz int64
	var hA, hB, hC, bm, hD, hE, hF, hG, hH, hI, hJ, di, hK, hL, hM, hN int64
	var hO, hP, hQ, hR, hS, dj, dk, dl, dm, dn, bn, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, do int64
	var dp, dq, dr, ds, aK, dt, E, du, id, ie, ig, J, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, dv, dw, ix, dx int64
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, dy, dz, iH, iI, K, dA, dB int64
	var iJ, dC, iK, aL, dD, iL, iM, L, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, dE, dF, i3, dG, i4, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, jg, dH, dI, jh, ji, dJ, jj, jk int64
	var jl, jm, jn, dK, dL, jo, N, dM, dN, jp, dO, jq, jr, js, aM, jt int64
	var O, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, dP, dQ, jK, dR, jL, jM, jN, jO, jP, jQ, jR, dS, P, dT, dU int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, Q, j1, bo, dV, j2, j3, bp int64
	var j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj int64
	var kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz int64
	var kA, dW int64
	var dX, kB, dY, t, kC, u, kD, v, kE, kF, dZ, kG, w, kH, d0, kI float64
	var kJ, kK, d1, kL, x, kM, p, kN, kO, kP, y, kQ, kR, kS, as, kT float64
	var kU, kV, kW, kX, d2, q, kY, kZ, k0, d3, bq, k1, k2, d4, k3, br float64
	_, _, _, _, _, _, _, _, _ = eZ, e6, e7, fc, fo, ft, fO, gj, gG
	ag = 0
	d5 = m.G0
	b = d5 - 23056
	m.G0 = b
	n = 33030144
	bs = -1
	d = ag
	e = ag
	f = ag
	c = ag
	bt = ag
aq:
	if bs == 1 {
		b7 = bt
		goto C
	}
	if uint32(n) <= uint32(b+2560) {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d6-(b+2560)) < 131073 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+2560)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
D:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = h
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h
	gS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gT
	d9 = *(*int32)(unsafe.Add(a, _consts[76]))
	if d9 != 0 {
		dX = float64(57576)
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	ea = Fn1345(m)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	dX = base.F64_convert_i32_u(ea)
ar:
	cQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cQ
	*(*float64)(unsafe.Add(a, uint32(b)+2296)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	gU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cQ
	Fn1304(m, b+2312, b+1392, b+1376)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	kB = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	if base.F64_eq(kB, float64(0)) != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	gX = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gX
	gY = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g0
	Fn1714(m, b+2280, b+1360, b+1344)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+2280))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_wrap_i64(cR) != 0 {
		goto at
	}
	if base.I32_trunc_sat_f64_u(dY) == 0 {
		goto au
	}
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*float64)(unsafe.Add(a, uint32(l0))) = dY
e:
	m.G0 = b + 23056
	return
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+2492))
	if gR != 2 {
		goto ax
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kA
	goto e
a:
	gK = int32(m.ExcTag)
	ky = int64(m.ExcVals[0])
	m.ExcPending = 0
	if gK == 0 {
		goto ay
	}
	m.ExcPending = 1
az:
	return
C:
	if b7 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hG = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hG
	hH = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hJ
	Fn1714(m, b+2008, b+976, b+960)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d0
	di = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = di
	if base.I32_wrap_i64(di) != 0 {
		goto aB
	}
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		goto aC
	}
aB:
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = fd + -1
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = kI
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 2
	bf = d
	bg = e
	bh = f
	bi = c
E:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, _consts[79])) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, _consts[80])) = kv
	gI = *(*int32)(unsafe.Add(a, uint32(b)+2492))
	if gI != 1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = bi
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kx
	Fn2536(m, b+240)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto av
as:
	bm = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bm
	hD = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hD
	if bm == 0 {
		goto aD
	}
	if bm != 7 {
		goto F
	}
	kH = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.I32_trunc_sat_f64_u(kH) != 0 {
		goto F
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn936(m, b+2024)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, _consts[79])) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, _consts[80])) = hF
F:
	e4 = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[63]))
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e4
	e5 = *(*int32)(unsafe.Add(a, _consts[64]))
	if bZ < e5 {
		b4 = b0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	e6 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[63]))
	aV = *(*int32)(unsafe.Add(a, _consts[64]))
	if b1 <= aV {
		b2 = aV
		goto aE
	}
	aW = aV
aF:
	if aW != 0 {
		goto aG
	}
	ak = 8
aH:
	if ak < b1 {
		aW = ak
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = ak
	b2 = ak
aE:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[65]))
	b3 = Fn933(m, e8, b2*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[65])) = b3
	if b3 != 0 {
		goto aI
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	g1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g2
	Fn2649(m, b+2528, b+1328, 320, 1050552)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	R = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bu = 72
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[12]))))
	aN = R * 12
	at = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[13])))
	ef = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[14])))
	if uint32(ef) <= uint32(at) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[13]))) = at + bv
	eg = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(eg+int32(uint32(at)>>4)))) = uint8(bu)
	ah = at
aK:
	ei = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	au = S + ah
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ah + 16
	*(*int32)(unsafe.Add(a, uint32(au))) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g4
	bw = b + 1312
	t = *(*float64)(unsafe.Add(a, uint32(bw)))
	cS = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	cT = cS + -1
	if 3 < uint64(cT) {
		goto f
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aL
	}
	cU = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cU) {
		goto aM
	}
	cV = cU
aN:
	aH = cV
H:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = em + ah
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	if aH == 0 {
		goto aO
	}
	cX = aH
aP:
	*(*int64)(unsafe.Add(a, uint32(bA+el)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = B
	cY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = base.F64_convert_i32_u(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = B
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cY
	Fn1100(m, b+2264, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2272)))
	kC = *(*float64)(unsafe.Add(a, uint32(b)+2264))
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ha
	Fn2649(m, b+2200, b+1232, 344, 1050624)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	bB = 72
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[12]))))
	aP = R * 12
	av = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[13])))
	ep = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
	if uint32(ep) <= uint32(av) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[13]))) = av + bC
	eq = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(av)>>4)))) = uint8(bB)
	ai = av
aR:
	aw = S + ai
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = he
	bD = b + 1216
	u = *(*float64)(unsafe.Add(a, uint32(bD)))
	cZ = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	c0 = cZ + -1
	if 3 < uint64(c0) {
		goto g
	}
	switch base.I32_wrap_i64(c0) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aS
	}
	c1 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(c1) {
		goto aT
	}
	c2 = c1
aU:
	aI = c2
I:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = ev + ai
	*(*int32)(unsafe.Add(a, uint32(bH))) = 1
	if aI == 0 {
		goto aV
	}
	c4 = aI
aW:
	*(*int64)(unsafe.Add(a, uint32(bH+eu)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = C
	c5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = base.F64_convert_i32_u(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c5
	Fn1100(m, b+2184, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2192)))
	kD = *(*float64)(unsafe.Add(a, uint32(b)+2184))
	hj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hk
	Fn2649(m, b+2120, b+1136, 64208, 1050696)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	bI = 72
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[12]))))
	aR = R * 12
	ax = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[13])))
	ey = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[14])))
	if uint32(ey) <= uint32(ax) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[13]))) = ax + bJ
	ez = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(ez+int32(uint32(ax)>>4)))) = uint8(bI)
	aj = ax
aY:
	ay = S + aj
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aj + 16
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ho
	bK = b + 1120
	v = *(*float64)(unsafe.Add(a, uint32(bK)))
	c6 = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	c7 = c6 + -1
	if 3 < uint64(c7) {
		goto h
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aZ
	}
	c8 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(c8) {
		goto a0
	}
	c9 = c8
a1:
	aJ = c9
J:
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = eE + aj
	*(*int32)(unsafe.Add(a, uint32(bO))) = 1
	if aJ == 0 {
		goto a2
	}
	db = aJ
a3:
	*(*int64)(unsafe.Add(a, uint32(bO+eD)+16)) = db
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = D
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2056)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dc
	Fn1100(m, b+2104, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2112)))
	kE = *(*float64)(unsafe.Add(a, uint32(b)+2104))
	if uint32(n) <= uint32(b+4608) {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eG-(b+4608)) < 131073 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+4608)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
K:
	eI = 4
	bP = S + base.I32_trunc_sat_f64_u(kC)
	eJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, _consts[81])) = eJ
	if g8 == 195 {
		goto a4
	}
	bQ = 5
a5:
	*(*int32)(unsafe.Add(a, _consts[82])) = bQ
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(bP + 4)
	if uint32(n) <= uint32(b+6656) {
		goto L
	}
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eK-(b+6656)) < 131073 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+6656)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
L:
	bR = S + base.I32_trunc_sat_f64_u(kD)
	eM = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, _consts[84])) = eM
	if hi == 195 {
		goto a6
	}
	bS = 5
a7:
	*(*int32)(unsafe.Add(a, _consts[85])) = bS
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(bR + 4)
	if uint32(n) <= uint32(b+8704) {
		goto M
	}
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eN-(b+8704)) < 131073 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+8704)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
M:
	bT = S + base.I32_trunc_sat_f64_u(kE)
	eP = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, _consts[87])) = eP
	if hs == 195 {
		goto a8
	}
	bU = 5
a9:
	*(*int32)(unsafe.Add(a, _consts[88])) = bU
	*(*float64)(unsafe.Add(a, _consts[89])) = base.F64_convert_i32_u(bT + 4)
	kF = *(*float64)(unsafe.Add(a, _consts[90]))
	if uint32(n) <= uint32(b+10752) {
		goto N
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eQ-(b+10752)) < 131073 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+10752)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(kF), int32(3))
	a = m.M
	if uint32(n) <= uint32(b+12800) {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eS-(b+12800)) < 131073 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+12800)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	dZ = *(*float64)(unsafe.Add(a, _consts[83]))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = dZ
	kG = *(*float64)(unsafe.Add(a, _consts[91]))
	if uint32(n) <= uint32(b+14848) {
		goto P
	}
	eU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eU-(b+14848)) < 131073 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+14848)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hu
	aT = base.I32_trunc_sat_f64_u(dZ)
	bV = b + 1040
	eW = base.I32_trunc_sat_f64_u(kG)
	Fn2665(m, aT)
	a = m.M
	w = *(*float64)(unsafe.Add(a, uint32(bV)))
	dd = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	de = dd + -1
	if 3 < uint64(de) {
		goto i
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ba
	}
	df = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(df) {
		goto bb
	}
	dg = df
bc:
	bl = dg
Q:
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(e0+aT<<3))) = bl
	e1 = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint8)(unsafe.Add(a, uint32(e1+aT))) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hv = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hy = *(*int64)(unsafe.Add(a, uint32(l1)))
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hx
	Fn1721(m, b+2040, b+1024, b+1008, b+992)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hC
	goto e
aJ:
	eh = Fn2540(m, bv, bu)
	a = m.M
	ah = eh
	goto aK
f:
	aH = cS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto H
aL:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto f
	}
bd:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bz = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
be:
	aH = base.I64_extend_i32_u(bz) | -2212217395085312
	goto H
aM:
	cV = 9221120237041090560
	goto aN
R:
	ej = 0
	bx = Fn2518(m, ej, 4)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = bx + ek
	cW = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.F64_lt(t, float64(0))
	if uint64(cW) < 4294967296 {
		goto bf
	}
	by = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = by
	bz = bx
	goto be
bf:
	by = 1
	goto bg
aO:
	cX = -2243003720663040
	goto aP
aQ:
	er = Fn2540(m, bC, bB)
	a = m.M
	ai = er
	goto aR
g:
	aI = cZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto I
aS:
	if base.F64_ge(u, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto g
	}
bh:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bG = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
bi:
	aI = base.I64_extend_i32_u(bG) | -2212217395085312
	goto I
aT:
	c2 = 9221120237041090560
	goto aU
S:
	es = 0
	bE = Fn2518(m, es, 4)
	a = m.M
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = bE + et
	c3 = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(u, float64(0))
	if uint64(c3) < 4294967296 {
		goto bj
	}
	bF = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bF
	bG = bE
	goto bi
bj:
	bF = 1
	goto bk
aV:
	c4 = -2243003720663040
	goto aW
aX:
	eA = Fn2540(m, bJ, bI)
	a = m.M
	aj = eA
	goto aY
h:
	aJ = c6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto J
aZ:
	if base.F64_ge(v, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto h
	}
bl:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bN = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
bm:
	aJ = base.I64_extend_i32_u(bN) | -2212217395085312
	goto J
a0:
	c9 = 9221120237041090560
	goto a1
T:
	eB = 0
	bL = Fn2518(m, eB, 4)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = bL + eC
	da = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(v, float64(0))
	if uint64(da) < 4294967296 {
		goto bn
	}
	bM = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bM
	bN = bL
	goto bm
bn:
	bM = 1
	goto bo
a2:
	db = -2243003720663040
	goto a3
a4:
	bQ = eI
	goto a5
a6:
	bS = 4
	goto a7
a8:
	bU = 4
	goto a9
i:
	bl = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto Q
ba:
	if base.F64_ge(w, float64(0)) == 0 {
		goto bp
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto i
	}
bp:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bY = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
bq:
	bl = base.I64_extend_i32_u(bY) | -2212217395085312
	goto Q
bb:
	dg = 9221120237041090560
	goto bc
U:
	eX = 0
	bW = Fn2518(m, eX, 4)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = bW + eY
	dh = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(w, float64(0))
	if uint64(dh) < 4294967296 {
		goto br
	}
	bX = 2
bs:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bX
	bY = bW
	goto bq
br:
	bX = 1
	goto bs
G:
	fa = *(*int32)(unsafe.Add(a, _consts[65]))
	b5 = fa + b4*164 + -164
	b6 = b + 1412
	if b6 == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	b7 = 0
	goto C
aI:
	e9 = *(*int32)(unsafe.Add(a, _consts[63]))
	b4 = e9
	goto G
aG:
	ak = aW << 1
	goto aH
bt:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = gH + -1
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 2
	bf = ac
	bg = ad
	bh = ae
	bi = af
	goto E
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	iH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iI
	Fn1616(m, b+2544, b+848)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cm = base.I32_trunc_sat_f64_u(kR)
	aD = o + cm
	cn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cn < 1 {
		g = f
		goto bv
	}
	kS = *(*float64)(unsafe.Add(a, uint32(l1)))
	co = base.I32_trunc_sat_f64_u(kS)
	a3 = o + co
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = 0
	r = f
	cq = cn
bw:
	if uint32(cq) <= uint32(U) {
		goto j
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(fR) <= uint32(U) {
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	K = *(*int64)(unsafe.Add(a, uint32(o+fS+U<<3)))
	if K == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(K) {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = K
k:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dB
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iJ
	if base.I32_wrap_i64(dB) != 0 {
		goto by
	}
	dC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = base.F64_convert_i32_u(cm)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dC
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iK
	Fn1617(m, b+2424, b+832, U)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
by:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aL
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dD
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aL
	if cp != 72 {
		goto bz
	}
	if aL != 1 {
		goto l
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	if base.F64_gt(as, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(as, float64(4.294967296e+09)) == 0 {
		goto V
	}
	V = r
	G = base.I32_trunc_sat_f64_u(as)
bA:
	if 2147483646 < uint32(G) {
		goto W
	}
	if base.F64_ne(as, base.F64_convert_i32_u(G)) != 0 {
		goto W
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(fU) <= uint32(G) {
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(fV) <= uint32(G) {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	L = *(*int64)(unsafe.Add(a, uint32(o+fW+G<<3)))
	if L == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(L) {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
n:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dF
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i3
	if base.I32_wrap_i64(dF) != 0 {
		goto bC
	}
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dG
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(co)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dG
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i4
	Fn1617(m, b+1768, b+720, G)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i6
bC:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i8
	W = V
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = je
	Fn942(m, b+1704, b+704, b+688, b+672)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	ct = U + 1
	cu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ct < cu {
		U = ct
		r = W
		cq = cu
		goto bw
	}
	g = W
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	jf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jg
	Fn1285(m, b+2328, b+656)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	f3 = Fn1362(m)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+2336))
	if f5 != 7 {
		goto bD
	}
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2328))
	if f3 == base.I32_trunc_sat_f64_u(kT) {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
bD:
	dH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dH
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dH
	an = b + 640
	X = b + 624
	f6 = m.G0
	z = f6 - 32
	m.G0 = z
	dJ = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if dJ != 1 {
		goto bE
	}
	jj = *(*int64)(unsafe.Add(a, uint32(X)+8))
	kU = *(*float64)(unsafe.Add(a, uint32(an)))
	kV = *(*float64)(unsafe.Add(a, uint32(X)))
	aE = base.B2i32(jj == 1) & base.F64_eq(kU, kV)
p:
	m.G0 = z + 32
	if aE != 0 {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	f8 = 0
	f9 = m.G0
	A = f9 - 32
	m.G0 = A
	ga = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[94])))
	aF = Fn2609(m, ao, ao)
	a = m.M
	cx = ao << 3
	if cx == f8 {
		goto bF
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*int32)(unsafe.Add(a, uint32(a5+aF)+4))
	base.MemoryCopy(m, a5+gb, a5+64240, cx)
bF:
	if ao < 1 {
		goto bG
	}
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = 64240
	a7 = gc
	a8 = gd
bH:
	dK = *(*int64)(unsafe.Add(a, uint32(a8+a6)))
	if dK&-8796093022208 != -1618481116086272 {
		cy = a8
		goto bI
	}
	ge = Fn2618(m, base.I32_wrap_i64(dK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(ge)
	dL = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dL
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dL
	jo = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = jo
	Fn2615(m, aF, a7, A)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = gf
bI:
	cz = a7 + 1
	if ao != cz {
		a6 = a6 + 8
		a7 = cz
		a8 = cy
		goto bH
	}
bG:
	m.G0 = A + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 72
	d2 = base.F64_convert_i32_u(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = d2
	aG = o + aF
	cA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cA < 1 {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
	Y = 0
	s = d
	j = e
	cB = cA
bJ:
	if uint32(cB) <= uint32(Y) {
		goto q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(gg) <= uint32(Y) {
		goto q
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	N = *(*int64)(unsafe.Add(a, uint32(o+gh+Y<<3)))
	if N == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(N) {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = N
r:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dN
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jp
	if base.I32_wrap_i64(dN) != 0 {
		goto bL
	}
	dO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dO
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dO
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jq
	Fn1617(m, b+1656, b+608, Y)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = js
bL:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aM
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jt
	q = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gj = base.B2i32(ap != 72)
	if ap != 72 {
		goto bM
	}
	if aM != 1 {
		goto s
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto X
	}
	Z = s
	H = base.I32_trunc_sat_f64_u(q)
bN:
	if 2147483646 < uint32(H) {
		goto Y
	}
	if base.F64_ne(q, base.F64_convert_i32_u(H)) != 0 {
		goto Y
	}
	kY = *(*float64)(unsafe.Add(a, uint32(l1)))
	cD = base.I32_trunc_sat_f64_u(kY)
	ba = o + cD
	gk = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(gk) <= uint32(H) {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if uint32(gl) <= uint32(H) {
		goto t
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	O = *(*int64)(unsafe.Add(a, uint32(o+gm+H<<3)))
	if O == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(O) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = O
u:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dQ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jK
	if base.I32_wrap_i64(dQ) != 0 {
		goto bP
	}
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1592)) = base.F64_convert_i32_u(cD)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dR
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jL
	Fn1617(m, b+1608, b+496, H)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jN
bP:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jP
	l = Z
	aq = 1
v:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+2416))
	if cF != 33 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jR
	aa = b + 1544
	gs = 0
	gt = m.G0
	i = gt - 48
	m.G0 = i
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	kZ = *(*float64)(unsafe.Add(a, uint32(b+480)))
	bb = cG + base.I32_trunc_sat_f64_u(kZ)
	gu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if gu == gs {
		goto bR
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if gv != 0 {
		goto bS
	}
bR:
	dS = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dS
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dS
c:
	dU = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dU
	jS = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = jS
	cH = base.I32_wrap_i64(dU)
	if cH == 33 {
		goto bT
	}
	if cH != 6 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4665131079630323712
Z:
	m.G0 = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jW
	gx = Fn2630(m, b+464, 64280, 8)
	a = m.M
	bq = base.F64_convert_i32_s(gx)
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2392)) = bq
	if base.F64_eq(bq, float64(0)) != 0 {
		be = j
		goto bW
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = j0
	if ap != 72 {
		goto bX
	}
	if aq == 0 {
		goto aa
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	ab = j
	I = base.I32_trunc_sat_f64_u(q)
bY:
	if 2147483646 < uint32(I) {
		goto ac
	}
	if base.F64_ne(q, base.F64_convert_i32_u(I)) != 0 {
		goto ac
	}
	k1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cI = base.I32_trunc_sat_f64_u(k1)
	bd = o + cI
	gy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(gy) <= uint32(I) {
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(gz) <= uint32(I) {
		goto d
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(o+gA+I<<3)))
	if Q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(Q) {
		goto bZ
	}
	br = base.F64_reinterpret_i64(Q)
	bp = 1
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+2344)) = br
	ar = ab
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	km = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kr
	Fn942(m, b+1432, b+336, b+320, b+304)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	be = ar
bW:
	cK = Y + 1
	cL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cK < cL {
		Y = cK
		s = l
		j = be
		cB = cL
		goto bJ
	}
	ac = l
	ad = be
	ae = g
	af = c
	goto b
aA:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = fP + -1
	dy = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dy
	dz = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 1
	bf = d
	bg = e
	bh = f
	bi = c
	goto E
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hM
	Fn1199(m, b+1992, b+944)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+1992))
	if base.F64_eq(kJ, float64(0)) != 0 {
		goto b0
	}
	hN = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hN
	hO = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hO
b1:
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if uint32(n) <= uint32(b+16896) {
		goto ae
	}
	ff = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ff-(b+16896)) < 131073 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+16896)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(kK), int32(0))
	a = m.M
	if uint32(n) <= uint32(b+18944) {
		goto af
	}
	fh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fh-(b+18944)) < 131073 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+18944)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 1
	d1 = *(*float64)(unsafe.Add(a, _consts[83]))
	*(*float64)(unsafe.Add(a, uint32(b)+2440)) = d1
	kL = *(*float64)(unsafe.Add(a, _consts[91]))
	if uint32(n) <= uint32(b+20992) {
		goto ag
	}
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fj-(b+20992)) < 131073 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	Fn937(m, b+20992)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hS
	aX = base.I32_trunc_sat_f64_u(d1)
	b8 = b + 928
	fl = base.I32_trunc_sat_f64_u(kL)
	Fn2665(m, aX)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(b8)))
	dj = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	dk = dj + -1
	if 3 < uint64(dk) {
		goto x
	}
	switch base.I32_wrap_i64(dk) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto b2
	}
	dl = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(dl) {
		goto b3
	}
	dm = dl
b4:
	bn = dm
ah:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(fp+aX<<3))) = bn
	fq = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*uint8)(unsafe.Add(a, uint32(fq+aX))) = uint8(fl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hT = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hT
	hU = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hW = *(*int64)(unsafe.Add(a, uint32(l1)))
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hV
	Fn1721(m, b+1976, b+912, b+896, b+880)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	hZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h0
	Fn1199(m, b+1960, b+864)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	kM = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	if base.F64_eq(kM, float64(0)) != 0 {
		goto bu
	}
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ft = base.B2i32(aA != 72)
	k = c
	p = float64(0)
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = p
	if aA != 72 {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	kN = *(*float64)(unsafe.Add(a, uint32(l1)))
	fu = *(*int32)(unsafe.Add(a, uint32(az+base.I32_trunc_sat_f64_u(kN))))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(fu)
b7:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if h3 != 1 {
		goto ai
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if h4 != 1 {
		goto ai
	}
	kO = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	kP = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_lt(kO, kP) != 0 {
		goto aj
	}
	ac = d
	ad = e
	ae = f
	af = k
	goto b
b0:
	hP = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hP
	hQ = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hQ
	goto b1
x:
	bn = dj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto ah
b2:
	if base.F64_ge(x, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto x
	}
b8:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	cb = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
b9:
	bn = base.I64_extend_i32_u(cb) | -2212217395085312
	goto ah
b3:
	dm = 9221120237041090560
	goto b4
ak:
	fm = 0
	b9 = Fn2518(m, fm, 4)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = b9 + fn
	dn = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.F64_lt(x, float64(0))
	if uint64(dn) < 4294967296 {
		goto ca
	}
	ca = 2
cb:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ca
	cb = b9
	goto b9
ca:
	ca = 1
	goto cb
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = k
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h2
	Fn1724(m, b+2528, b+288)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto b7
aj:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = k
	cd = 72
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[12]))))
	aZ = cc * 12
	aB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[13])))
	fy = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[14])))
	if uint32(fy) <= uint32(aB) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[13]))) = aB + ce
	fz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(aB)>>4)))) = uint8(cd)
	al = aB
cd:
	aC = az + al
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = al + 16
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = k
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ic
	cf = b + 224
	y = *(*float64)(unsafe.Add(a, uint32(cf)))
	do = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	dp = do + -1
	if 3 < uint64(dp) {
		goto y
	}
	switch base.I32_wrap_i64(dp) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto ce
	}
	dq = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(dq) {
		goto cf
	}
	dr = dq
cg:
	aK = dr
al:
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = fE + al
	*(*int32)(unsafe.Add(a, uint32(cj))) = 1
	if aK == 0 {
		goto ch
	}
	dt = aK
ci:
	*(*int64)(unsafe.Add(a, uint32(cj+fD)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(aC))) = 1
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = E
	du = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	id = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = du
	Fn1100(m, b+2392, b+208, b+192, b+176, b+160)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2376)) = p
	if aA != 72 {
		goto cj
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto am
	}
	F = base.I32_trunc_sat_f64_u(p)
	T = k
ck:
	if 2147483646 < uint32(F) {
		goto an
	}
	if base.F64_ne(p, base.F64_convert_i32_u(F)) != 0 {
		goto an
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ck = base.I32_trunc_sat_f64_u(kQ)
	a2 = az + ck
	fG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(fG) <= uint32(F) {
		goto z
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if uint32(fH) <= uint32(F) {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	J = *(*int64)(unsafe.Add(a, uint32(az+fI+F<<3)))
	if J == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(J) {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = J
A:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ix
	if base.I32_wrap_i64(dw) != 0 {
		goto cm
	}
	dx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = base.F64_convert_i32_u(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dx
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iy
	Fn1617(m, b+2344, b+48, F)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
cm:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iA
	am = T
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = am
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b))) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iG
	Fn942(m, b+1832, b+32, b+16, b)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	k = am
	p = base.F64_add(p, float64(1))
	goto b5
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = k
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h8
	fw = Fn2643(m, b+272, b+256)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw != -1 {
		ac = d
		ad = e
		ae = f
		af = k
		goto b
	}
	goto aj
cc:
	fA = Fn2540(m, ce, cd)
	a = m.M
	al = fA
	goto cd
y:
	aK = do<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto al
ce:
	if base.F64_ge(y, float64(0)) == 0 {
		goto cn
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto y
	}
cn:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto ao
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto ao
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
co:
	aK = base.I64_extend_i32_u(ci) | -2212217395085312
	goto al
cf:
	dr = 9221120237041090560
	goto cg
ao:
	fB = 0
	cg = Fn2518(m, fB, 4)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = cg + fC
	ds = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(a0))) = base.F64_lt(y, float64(0))
	if uint64(ds) < 4294967296 {
		goto cp
	}
	ch = 2
cq:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ch
	ci = cg
	goto co
cp:
	ch = 1
	goto cq
ch:
	dt = -2243003720663040
	goto ci
z:
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dv
	goto A
cj:
	if aA&-129 != 67 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = k
	il = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = io
	Fn1120(m, b+1864, b+112, b+96)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iq
	am = k
	goto B
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = k
	if base.F64_gt(p, float64(0)) != 0 {
		goto cs
	}
	a1 = 0
ct:
	F = a1
	T = a1
	goto ck
cs:
	a1 = -1
	goto ct
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = T
	ih = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ik
	Fn1717(m, b+2360, b+80, b+64)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	am = T
	goto B
cl:
	if J&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = T
		cl = b + 1896
		*(*int64)(unsafe.Add(a, uint32(cl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1896)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto A
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = k
	ir = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iu
	Fn1717(m, b+1848, b+144, b+128)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iw
	am = k
	goto B
j:
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dA
	goto k
bx:
	if K&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
		cr = b + 1816
		*(*int64)(unsafe.Add(a, uint32(cr)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cr))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto k
m:
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dE
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	iX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i0
	Fn1717(m, b+1720, b+784, b+768)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i2
	W = r
	goto o
bz:
	if cp&-129 != 67 {
		goto l
	}
	if aL != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	iR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iU
	Fn1120(m, b+1736, b+816, b+800)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iW
	W = r
	goto o
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	if base.F64_gt(as, float64(0)) != 0 {
		goto cu
	}
	a4 = 0
cv:
	V = a4
	G = a4
	goto bA
cu:
	a4 = -1
	goto cv
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	iN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iQ
	Fn1717(m, b+2376, b+752, b+736)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	W = V
	goto o
bB:
	if L&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
		cs = b + 1784
		*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1784)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto n
bE:
	cv = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cw = base.I32_wrap_i64(dJ)
	if cw&-129 != 67 {
		goto cw
	}
	if cv&-129 == 67 {
		jk = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = jk
		jl = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = jl
		jm = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(z))) = jm
		jn = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = jn
		f7 = Fn2631(m, z+16, z)
		a = m.M
		aE = f7
		goto p
	}
cw:
	if cw != cv {
		aE = 0
		goto p
	}
	kW = *(*float64)(unsafe.Add(a, uint32(an)))
	kX = *(*float64)(unsafe.Add(a, uint32(X)))
	aE = base.B2i32(base.I32_trunc_sat_f64_u(kW) == base.I32_trunc_sat_f64_u(kX))
	goto p
q:
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dM
	goto r
bK:
	if N&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
		cC = b + 1672
		*(*int64)(unsafe.Add(a, uint32(cC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto r
t:
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dP
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jH
	Fn1717(m, b+1560, b+560, b+544)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jJ
	l = s
	aq = base.B2i32(aM == 1)
	goto v
bM:
	if ap&-129 != 67 {
		goto s
	}
	if aM != 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	jy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jB
	Fn1120(m, b+1576, b+592, b+576)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jD
	l = s
	aq = 1
	goto v
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	if base.F64_gt(q, float64(0)) != 0 {
		goto cx
	}
	a9 = 0
cy:
	Z = a9
	H = a9
	goto bN
cx:
	a9 = -1
	goto cy
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	ju = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jx
	Fn1717(m, b+2408, b+528, b+512)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	l = Z
	aq = 1
	goto v
bO:
	if O&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
		cE = b + 1624
		*(*int64)(unsafe.Add(a, uint32(cE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1624)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto u
bQ:
	if cF == 6 {
		goto cz
	}
	d3 = float64(0)
cA:
	bq = d3
	goto bV
bS:
	gw = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	P = *(*int64)(unsafe.Add(a, uint32(cG+gw)))
	if P == 0 {
		dT = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = dT
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = dT
		goto c
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = P
		goto c
	}
	if P&4398046511104 != 0 {
		Fn2519(m, i+32, P)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto c
bU:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4665148671816368128
	goto Z
bT:
	jT = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = jU
	Fn1317(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	k0 = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(k0))
	goto Z
cz:
	d3 = float64(1)
	goto cA
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	kg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kj
	Fn1717(m, b+1448, b+416, b+400)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kl
	ar = j
	goto w
bX:
	if base.B2i32(ap&-129 == 67)&aq != 1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	ka = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kd
	Fn1120(m, b+1464, b+448, b+432)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kf
	ar = j
	goto w
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	if base.F64_gt(q, float64(0)) != 0 {
		goto cB
	}
	bc = 0
cC:
	ab = bc
	I = bc
	goto bY
cB:
	bc = -1
	goto cC
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j7
	Fn1717(m, b+1480, b+384, b+368)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = j9
	ar = ab
	goto w
d:
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1496)) = base.F64_convert_i32_u(cI)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dV
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j2
	Fn1617(m, b+1512, b+352, I)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	br = k3
	bp = j3
	goto ad
bZ:
	if Q&4398046511104 == 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	cJ = b + 1528
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+1528))
	d4 = k2
	bo = j1
cE:
	if base.I32_wrap_i64(bo) != 0 {
		br = d4
		bp = bo
		goto ad
	}
	goto d
cD:
	d4 = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	bo = int64(uint64(Q)>>43) & 255
	goto cE
ay:
	cM = int32(ky)
	m.G0 = b
	cN = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = b + 1412
	cP = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cP == 0 {
		goto ap
	}
	if cO == 0 {
		goto ap
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if gL == cO {
		goto cF
	}
	bk = 0
cG:
	if bk != 0 {
		gM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
		gN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
		gO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
		gP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
		bs = bk
		d = gO
		e = gP
		f = gN
		c = gM
		bt = cN
		goto aq
	}
	Fn21(m, bj, cN)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	bk = cP
	goto cG
ax:
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	*(*int64)(unsafe.Add(a, uint32(l0))) = dW
	goto e
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, c, l, n, o, p, q, r, s, t, u, d, v, e, w int32
	var x, y, z int32
	var A, B, C, D, E, f, g, F, G, h, i, j int64
	var H, I, J float64
	_ = r
	k = m.G0
	b = k - 4192
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+96) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn943(m, b+2144, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l3))) = D
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(c) <= uint32(b+2144) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2144)) < 131073 {
		goto c
	}
	Fn937(m, b+2144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, _consts[83])) = H
	*(*int64)(unsafe.Add(a, _consts[82])) = 6
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.B2i32(33030144 <= uint32(b+2144))
	if 33030144 <= uint32(b+2144) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+2144)) < 131073 {
		goto d
	}
	Fn937(m, b+2144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	d = u + base.I32_trunc_sat_f64_u(I)
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[84])) = v
	if E == 195 {
		goto f
	}
	e = 5
g:
	*(*int32)(unsafe.Add(a, _consts[85])) = e
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(d + 4)
	f = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn944(m, b+2144, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, _consts[99]))
	if 33030144 <= uint32(b+2144) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+2144)) < 131073 {
		goto e
	}
	Fn937(m, b+2144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(J), int32(3))
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn945(m, b+2144, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 4192
		return
	}
a:
	return
f:
	e = 4
	goto g
}
func Fn943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, j, e, T, U, c, o, k, V, W, X, p, Y int32
	var q, r, Z, aa, ab, ac, s, ad, t, u, l, g, ae, af, ag, ah int32
	var h, ai, aj, i, v, w, x, ak, al, am int32
	var f, y, an, ao, z, d, A, B, ap, aq, ar, as, at, C, D, au int64
	var av, aw, ax, ay, az, aA, aB, E, aC, aD, aE, aF, F, G, H, I int64
	var aG, aH, aI, aJ, J, K, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, n, L, N, O, P float64
	Q = m.G0
	b = Q - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+384)) < 131073 {
		goto e
	}
	Fn937(m, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if y != 7 {
		goto h
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto a
	}
h:
	j = base.I32_wrap_i64(y)
	if j != 33 {
		goto i
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	e = b + 320
	T = 0
	U = m.G0
	c = U - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*float64)(unsafe.Add(a, uint32(b+224)))
	k = o + base.I32_trunc_sat_f64_u(aR)
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == T {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if W != 0 {
		goto k
	}
j:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
c:
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	p = base.I32_wrap_i64(B)
	if p == 33 {
		goto l
	}
	if p != 6 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
f:
	m.G0 = c + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	Y = Fn2630(m, b+208, 7664, 6)
	a = m.M
	n = base.F64_convert_i32_s(Y)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	if base.F64_eq(n, float64(0)) != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, _consts[100]))
	N = *(*float64)(unsafe.Add(a, _consts[101]))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D != 1 {
		goto o
	}
	if C != 1 {
		goto d
	}
	if base.F64_eq(L, N) != 0 {
		goto a
	}
d:
	ay = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn1720(m, b+304, b+160, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(E+-1) {
		goto p
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto a
	}
g:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	Fn941(m, b+368, b+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	s = b + 352
	ad = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[12]))))
	l = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if uint32(ae) <= uint32(g) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = g + u
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	ag = 7
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(g)>>4)))) = uint8(ag)
	h = g
r:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(h)
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aj + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ad)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	v = h + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto s
	}
	x = w
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	G = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	I = 4682999243093311488
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn1173(m, b+288, b+96, b+80, 132808088)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn1182(m, b+256, b+64, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	J = 4682999243093311488
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn1748(m, l0, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
u:
	m.G0 = b + 2432
	return
b:
	return
a:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto u
i:
	n = base.F64_convert_i32_u(base.B2i32(2 < uint32(j&-5)) & base.B2i32(j&-129 != 67))
	goto n
k:
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(o+X)))
	if d == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn2519(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto f
l:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aS = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aS))
	goto f
o:
	q = base.I32_wrap_i64(C)
	r = base.I32_wrap_i64(D)
	if r&-129 != 67 {
		goto v
	}
	if q&-129 == 67 {
		goto w
	}
v:
	if r != q {
		goto d
	}
	if base.I32_trunc_sat_f64_u(L) != base.I32_trunc_sat_f64_u(N) {
		goto d
	}
	goto a
w:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	Z = Fn2631(m, b+192, b+176)
	a = m.M
	if Z != 0 {
		goto a
	}
	goto d
p:
	if E == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	ab = Fn2524(m, b+128)
	a = m.M
	if ab != 0 {
		goto a
	}
	goto g
q:
	ah = Fn2540(m, u, 7)
	a = m.M
	h = ah
	goto r
s:
	x = v
	goto t
}
func Fn2478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 33561638
	*(*int32)(unsafe.Add(a, uint32(b))) = 33561786
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = Fn2512(m, d, 33561804, b)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
