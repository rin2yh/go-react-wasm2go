package p12

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p11"
	"unsafe"
)

func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, hj, b, cc, a2, do, o, n, e, p, q, aq, ar, as, au, av int32
	var aw, az, aA, aB, aG, aH, aI, a3, a6, a7, cd, ce, cf, cg, ch, cr int32
	var hk, hl, aX, aM, cv, aY, aZ, hm, bj, bk, hn, ci, dp, ho, hp, dq int32
	var dr, hq, hr, ds, cw, cx, cj, dt, hs, ht, du, hu, dv, hv, dw, dx int32
	var aP, aN, aO, aQ, aR, aC, a0, a1, dy, hw, hx, hy, hz, hA, hB, dz int32
	var cy, hC, hD, hE, hF, hG, g, h, i, j, k, c, f, l, hH, hI int32
	var r, hJ, s, t, hK, hL, y, z, u, a8, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, B, h5, C int32
	var D, h6, h7, F, h8, G, H, h9, cs, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, cz, io, ip, iq, ir, is, it, iu, iv, iw int32
	var ix, iy, iz, iA, cA, iB, iC, iD, cB, dA, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, dB, cC, iR, iS, iT, iU, dC, iV, cD int32
	var dD, dE, cE, iW, aS, aT, iX, iY, iZ, i0, i1, cF, i2, i3, dF, dG int32
	var i4, i5, dH, cG, cH, ck, dI, i6, i7, dJ, i8, dK, i9, dL, dM, be int32
	var bf, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, a4, bC, bD, dN, ja, jb, jc, jd, je, jf, jg, jh, dO, cI int32
	var ji, jj, jk, jl, jm, jn, jo, dP, jp, cJ, cK, jq, jr, js, cL, dQ int32
	var jt, ju, cM, jv, jw, jx, cN, jy, jz, jA, cO, jB, jC, jD, jE, dR int32
	var jF, jG, jH, jI, cl, jJ, jK, jL, jM, jN, dS, cP, dT, cm, dU, jO int32
	var jP, jQ, cQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, dV, dW, j0, j1 int32
	var dX, cR, cS, cn, dY, j2, j3, dZ, j4, d0, j5, d1, d2, bg, bh, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var a5, bV, bW, d3, j6, j7, j8, j9, ka, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, kb int32
	var kc, kd, ke, kf, cT, kg, cU, kh, ki, kj, kk, kl, af, ag, ah, T int32
	var U, V, W, X, Y, Z, L, N, O, aa, P, ai, aj, ak, al, am int32
	var K, an, S, km, eq, kn, er, cV, ax, es, ko, cW, et, aD, kp, eu int32
	var ev, kq, kr, ew, ks, kt, ku, ex, kv, cX, kw, ey, a9, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, ez int32
	var kP, ba, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, eA, k7, k8, k9, eB, la, lb, lc, ld, eC, eD, cY, eE int32
	var eF, le, cZ, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE int32
	var co, at, ay, aE, aJ, cp, aU, c0, eG, lF, eH, c1, aL, lG, lH, lI float64
	var eI, eJ, d, v, w, E, I, cq, lJ, eK, eL, lK, eM, eN, eO, lL float64
	var eP, eQ, eR, lM, eS, eT, lN, lO, lP, lQ, lR, lS, eU, eV, lT, eW float64
	var lU, lV, lW, lX, lY, c2, eX, bX, bY, bZ, b0, bb, lZ, l5, l6, eY float64
	var c3, eZ, l7, e0, l8, l9, ma, mb, mc, md, me, mf, mg, e1, e2, mh float64
	var mi, e3, e4, e5, e6, mj, e7, e8, e9, mk, b1, fa, c4, fb, ml, fc float64
	var fd, c5, fe, mm, mn, mo, mp, mq, b2, b3, b4, b5, bc, mr, ms, ff float64
	var fg, fh, fi, c6, fj, fk, c7, fl, fm, fn, ab, ac, Q, R, J, fo float64
	var b6, fp, c8, fq, mt, bi, fr, c9, fs, mu, ft, fu, fv, fw, fx, fy float64
	var mv, fz, fA, ct, fB, fC, mw, mx, fD, my, mz, mA, mB, mC, mD float64
	var fE, aF, aK, ao, mE, mF, fF, mG, mH, mI, mJ, mK, mL, mM, mN, da int64
	var db, fG, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, fH, fI, fJ int64
	var fK, fL, fM, mZ, m0, m1, m2, x, fN, A, m3, m4, b7, fO, fP, m5 int64
	var m6, fQ, fR, m7, m8, fS, fT, m9, na, fU, fV, nb, nc, fW, fX, nd int64
	var ne, fY, fZ, nf, ng, f0, f1, nh, ni, f2, f3, nj, nk, f4, f5, nl int64
	var nm, f6, f7, nn, no, f8, f9, np, nq, nr, ns, nt, nu, nv, nw, nx int64
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int64
	var nO, ga, gb, nP, nQ, dc, nR, nS, nT, nU, nV, gc, gd, ge, nW, nX int64
	var nY, nZ, n0, n1, gf, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, gg, gh, gi, og, oh, oi, oj, dd, ok, ol, om, on, oo int64
	var op, oq, or, os, ot, ou, ov, ow, gj, gk, ox, oy, oz, oA, oB, gl int64
	var gm, oC, oD, gn, gp, oE, oF, bd, oG, oH, oI, oJ, oK, oL, oM, oN int64
	var oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, gq, o1, o2 int64
	var o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, gr, gs, pf, pg int64
	var b8, b9, gt, ph, pi, pj, pk, pl, pm, gu, gv, aV, pn, po, pp, pq int64
	var pr, ps, pt, pu, pv, pw, px, py, gw, gx, gy, pz, pA, pB, pC, pD int64
	var pE, gz, gA, gB, gC, pF, pG, pH, pI, pJ, pK, gD, gE, pL, pM, pN int64
	var pO, pP, pQ, gF, gG, pR, pS, gH, gI, pT, pU, pV, pW, pX, pY, pZ int64
	var p0, gJ, gK, p1, p2, gL, p3, p4, p5, p6, p7, p8, gM, p9, qa, qb int64
	var qc, qd, qe, qf, gN, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq int64
	var qr, qs, qt, qu, qv, qw, qx, qy, de, df, gO, qz, qA, qB, qC, qD int64
	var qE, gP, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS int64
	var qT, qU, qV, qW, qX, qY, gQ, gR, qZ, q0, q1, q2, q3, q4, q5, q6 int64
	var q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm int64
	var rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC int64
	var rD, gS, gT, gU, gV, gW, dg, rE, rF, rG, rH, rI, rJ, rK, rL, rM int64
	var gX, gY, rN, rO, rP, rQ, ca, cb, gZ, rR, rS, rT, rU, rV, rW, g0 int64
	var g1, aW, rX, rY, rZ, r0, r1, r2, g2, g3, r3, r4, r5, r6, r7, r8 int64
	var r9, sa, cu, g4, sb, sc, sd, se, dh, sf, sg, sh, si, sj, g5, g6 int64
	var sk, sl, di, dj, g7, g8, sm, sn, so, sp, sq, sr, ad, ae, ss, st int64
	var su, sv, g9, sw, sx, sy, sz, sA, ha, hb, sB, sC, sD, sE, dk, sF int64
	var sG, sH, hc, hd, sI, sJ, sK, sL, dl, sM, sN, sO, sP, sQ, he, hf int64
	var sR, sS, sT, sU, sV, sW, dm, sX, sY, sZ, hg, s0, s1, dn, hh, s2 int64
	var s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti int64
	var tj, tk, hi int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hp, hr, hs, hy, hA, ia, i3, i5, i6, jd, jf, jZ, j1, j2, j9, kb
	ap = 0
	co = float64(0)
	fE = 0
	hj = m.G0
	b = hj - 15984
	m.G0 = b
	cc = 33030144
	a2 = b + 5144
	do = -1
	o = ap
	n = ap
	e = ap
	p = ap
	q = ap
	aq = ap
	ar = ap
	at = co
	as = ap
	au = ap
	av = ap
	ay = co
	aw = ap
	aF = fE
	az = ap
	aA = ap
	aE = co
	aB = ap
	aK = fE
	aG = ap
	aH = ap
	aJ = co
	aI = ap
	a3 = ap
	a6 = ap
	a7 = ap
	cd = ap
	ce = ap
	cf = ap
	cg = ap
	ch = ap
	cp = co
	cr = ap
al:
	switch do + -1 {
	case 0:
		aP = a3
		aN = a6
		aO = a7
		aQ = cd
		aR = ce
		aC = cf
		a0 = cg
		a1 = ch
		aL = cp
		dy = cr
		goto z
	case 1:
		be = p
		bf = q
		bl = aq
		bm = ar
		bX = at
		bn = as
		bo = au
		bp = av
		bY = ay
		bq = aw
		b8 = aF
		br = az
		bs = aA
		bZ = aE
		bt = aB
		b9 = aK
		bu = aG
		bv = aH
		b0 = aJ
		bw = aI
		bx = a3
		by = a6
		bz = a7
		bA = cd
		bB = ce
		a4 = cf
		bC = cg
		bD = ch
		bb = cp
		dN = cr
		goto A
	case 2:
		bg = p
		bh = q
		bE = aq
		bF = ar
		b2 = at
		bG = as
		bH = au
		bI = av
		b3 = ay
		bJ = aw
		ca = aF
		bK = az
		bL = aA
		b4 = aE
		bM = aB
		cb = aK
		bN = aG
		bO = aH
		b5 = aJ
		bP = aI
		bQ = a3
		bR = a6
		bS = a7
		bT = cd
		bU = ce
		a5 = cf
		bV = cg
		bW = ch
		bc = cp
		d3 = cr
		goto B
	default:
	}
	if uint32(cc) <= uint32(b+5152) {
		goto C
	}
	hk = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hk-(b+5152)) < 131073 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cp
	Fn1427(m, b+5152)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
C:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ao
	aU = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 37
	aX = *(*int32)(unsafe.Add(a, _consts[65]))
	aM = aX + l1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+992)))
	c0 = *(*float64)(unsafe.Add(a, uint32(aM)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(cv) & 255
	aY = aM + 992
	aZ = aM + 984
	if 1 < uint32((cv+-1)&255) {
		goto am
	}
	eG = float64(0)
	if base.F64_gt(c0, eG)|base.F64_lt(c0, eG) == 1 {
		goto D
	}
	g = a3
	h = a6
	i = a7
	j = aY
	k = aZ
	c = aM
	f = aX
	l = a2
	d = aU
c:
	if uint32(cc) <= uint32(b+7216) {
		goto E
	}
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hH-(b+7216)) < 131073 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn1427(m, b+7216)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
E:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = uint8(hJ)
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = -4615739258092021350
	s = c + 4384
	t = c + 4376
	x = base.I64_extend_i32_u(r) & 255
	if uint32(cc) <= uint32(b+9264) {
		goto F
	}
	hK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hK-(b+9264)) < 131073 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn1427(m, b+9264)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
F:
	y = c + 4400
	z = c + 4392
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	fN = base.I64_extend_i32_u(u)
	A = fN & 255
	w = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if fN&127 != 67 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	a8 = base.I32_trunc_sat_f64_u(w)
	hM = *(*int32)(unsafe.Add(a, _consts[72]))
	if hM != a8 {
		goto an
	}
	hN = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = hN
an:
	hO = *(*int32)(unsafe.Add(a, _consts[74]))
	if hO != a8 {
		goto ao
	}
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = hP
ao:
	hQ = *(*int32)(unsafe.Add(a, _consts[76]))
	if hQ != a8 {
		goto ap
	}
	hR = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = hR
ap:
	hS = *(*int32)(unsafe.Add(a, _consts[78]))
	if hS != a8 {
		goto aq
	}
	hT = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = hT
aq:
	hU = *(*int32)(unsafe.Add(a, _consts[80]))
	if hU != a8 {
		goto ar
	}
	hV = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = hV
ar:
	hW = *(*int32)(unsafe.Add(a, _consts[82]))
	if hW != a8 {
		goto as
	}
	hX = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = hX
as:
	hY = *(*int32)(unsafe.Add(a, _consts[84]))
	if hY != a8 {
		goto at
	}
	hZ = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = hZ
at:
	h0 = *(*int32)(unsafe.Add(a, _consts[86]))
	if h0 != a8 {
		goto G
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = h1
G:
	h2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = uint8(h2)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = int64(-9223372036854775807 - 1)
	if uint32(cc) <= uint32(b+11312) {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h3-(b+11312)) < 131073 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn1427(m, b+11312)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
H:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	h5 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = uint8(h5)
	E = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	C = c + 4416
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	D = c + 4408
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, l1)
	a = m.M
	if uint32(cc) <= uint32(b+13360) {
		goto I
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h6-(b+13360)) < 131073 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn1427(m, b+13360)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
I:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))))
	h8 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = uint8(h8)
	I = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	G = c + 4128
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	H = c + 4120
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	m3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = m4
	Fn3806(m, b+5136, b+3208, 86328, 1172672)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if b7 != 1 {
		goto au
	}
	if base.F64_eq(cq, float64(26)) != 0 {
		goto J
	}
	if base.F64_eq(cq, float64(27)) != 0 {
		goto K
	}
	if base.F64_eq(cq, float64(5)) != 0 {
		goto L
	}
	if base.F64_ne(cq, float64(6)) != 0 {
		goto g
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oZ
	Fn3806(m, b+4336, b+1592, 86328, 1233368)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = o0
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	lT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	dC = base.B2i32(gq == 1) & base.F64_eq(lT, float64(6))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(dC)
	if dC != 1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	o1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = o2
	Fn509(m, b+4320, l1, b+1576)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
av:
	eW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = eW
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.I64_extend_i32_u(cD) & 255
	lU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	dE = base.I32_trunc_sat_f64_u(d)
	cE = f + dE
	iW = 7
	*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[95]))) = uint8(iW)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	aS = c + 8032
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	aT = c + 8024
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	o3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = o4
	Fn3806(m, b+15600, b+1560, 146088, 1173248)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = o6
aw:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if iY != 7 {
		goto ax
	}
	lV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	if base.I32_trunc_sat_f64_u(lV) == 0 {
		goto ay
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	pa = *(*int64)(unsafe.Add(a, uint32(l3)))
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = o9
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = pc
	Fn763(m, b+15584, l1, b+1544, b+1528, b+1512)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = pe
	Fn3806(m, b+15568, b+1496, 149136, 1173320)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = gr
	goto aw
az:
	hi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hi
	*(*int64)(unsafe.Add(a, uint32(l0))) = hi
	m.G0 = b + 15984
	return
N:
	goto az
a:
	ld = int32(m.ExcTag)
	ti = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ld == 0 {
		goto aA
	}
	m.ExcPending = 1
aB:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	ss = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = st
	Fn3806(m, b+3536, b+344, 123240, 1241720)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = sv
	g9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = J
	fo = *(*float64)(unsafe.Add(a, uint32(K)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = fo
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(eq) & 255
	sw = *(*int64)(unsafe.Add(a, uint32(S)))
	if sw != 1 {
		goto aC
	}
	er = b + 5136
aD:
	b6 = *(*float64)(unsafe.Add(a, uint32(er)))
	if base.F64_lt(base.F64_abs(b6), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	ax = o
	es = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b6))
aF:
	if eq&255 == 1 {
		bi = fo
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sA
	Fn1523(m, b+3504, b+312)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	mt = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bi = mt
aG:
	if base.F64_lt(base.F64_abs(bi), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	et = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
	aD = n
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3424)))
	eu = 1
	mu = *(*float64)(unsafe.Add(a, uint32(K)+3416))
	ev = base.B2i32(kp != eu) | base.F64_ne(mu, base.F64_convert_i32_s(et&es))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(ev)
	if ev != eu {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	ft = *(*float64)(unsafe.Add(a, uint32(P)))
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ha
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ft
	hb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = hb
	if ha != hb {
		goto aK
	}
	ew = base.F64_ge(ft, float64(0))
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(ew)
aJ:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dk
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sF
	if 1 < uint64(dk+-1) {
		goto aM
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fv = float64(0)
	if base.F64_gt(fu, fv)|base.F64_lt(fu, fv) == 1 {
		goto O
	}
h:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dl
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = sM
	if 1 < uint64(dl+-1) {
		goto aN
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	fy = float64(0)
	if base.F64_gt(fx, fy)|base.F64_lt(fx, fy) == 1 {
		goto P
	}
i:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dm
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = sX
	if 1 < uint64(dm+-1) {
		goto aO
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	fC = float64(0)
	if base.F64_gt(fB, fC)|base.F64_lt(fB, fC) == 1 {
		goto Q
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 0
	eA = aa & 255
	if eA != 1 {
		goto aP
	}
	if base.F64_ge(R, float64(0)) == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(P))) = R
	k7 = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(k7)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 0
	eB = Z & 255
	if eB != 1 {
		goto aQ
	}
	if base.F64_ge(Q, float64(0)) == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(N))) = Q
	la = 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(la)
e:
	*(*int64)(unsafe.Add(a, uint32(S))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = J
	*(*float64)(unsafe.Add(a, uint32(Y))) = ac
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(W)
	if uint32(W&255) < 3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	Fn3723(m, l1)
	a = m.M
aR:
	*(*int64)(unsafe.Add(a, uint32(S))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = J
	*(*float64)(unsafe.Add(a, uint32(V))) = ab
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(T)
	if uint32(T&255) < 3 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	Fn3723(m, l1)
	a = m.M
	goto N
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	r9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sa
	Fn3806(m, b+4544, b+504, 147208, 1173680)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cu
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cu
	if 1 < uint64(cu+-1) {
		goto aS
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	fk = float64(0)
	if base.F64_gt(fj, fk)|base.F64_lt(fj, fk) == 1 {
		goto R
	}
l:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dh
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sf
	if 1 < uint64(dh+-1) {
		goto aT
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fn = float64(0)
	if base.F64_gt(fm, fn)|base.F64_lt(fm, fn) == 1 {
		goto S
	}
m:
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = sr
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
aU:
	kb = 0
	kc = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = kc + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bh
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ca
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cb
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bc
	r3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	r7 = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = r6
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = r5
	r8 = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r8
	Fn1376(m, b+4128, l1, b+1288, b+1272, b+1256)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	af = e
	ag = bg
	ah = bh
	T = bE
	U = bF
	ab = b2
	V = bG
	W = bH
	X = bI
	ac = b3
	Y = bJ
	ad = ca
	Z = bK
	L = bL
	Q = b4
	N = bM
	ae = cb
	O = bN
	aa = bO
	R = b5
	P = bP
	ai = bQ
	aj = bR
	ak = bS
	al = bT
	am = bU
	K = a5
	an = bV
	S = bW
	J = bc
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c6
	af = e
	ag = d4
	ah = d5
	T = d6
	U = d7
	ab = ff
	V = d8
	W = d9
	X = ea
	ac = fg
	Y = eb
	ad = g2
	Z = ec
	L = ed
	Q = fh
	N = ee
	ae = g3
	O = ef
	aa = eg
	R = fi
	P = eh
	ai = ei
	aj = ej
	ak = ek
	al = el
	am = em
	K = en
	an = eo
	S = ep
	J = c6
	goto b
B:
	if d3 != 0 {
		goto aU
	}
	gZ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bc
	rR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = rS
	rT = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[121]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rT
	mr = *(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = mr
	rU = int64(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ms = *(*float64)(unsafe.Add(a, uint32(bh)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bh
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cb
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bc
	rV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = rW
	Fn3806(m, b+4208, b+1240, 147208, 1234016)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = g1
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bh
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ca
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cb
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bc
	rX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aW
	Fn488(m, b+4144, l1, b+1224, b+1208, b+1192, b+1176, b+1160, b+1144, b+1128)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = 2
	*(*uint8)(unsafe.Add(a, uint32(a5)+1472)) = uint8(j8)
	*(*int64)(unsafe.Add(a, uint32(a5)+1464)) = 4607182418800017408
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = ka + -1
	d4 = bg
	d5 = bh
	d6 = bE
	d7 = bF
	ff = b2
	d8 = bG
	d9 = bH
	ea = bI
	fg = b3
	eb = bJ
	g2 = ca
	ec = bK
	ed = bL
	fh = b4
	ee = bM
	g3 = cb
	ef = bN
	eg = bO
	fi = b5
	eh = bP
	ei = bQ
	ej = bR
	ek = bS
	el = bT
	em = bU
	en = a5
	eo = bV
	ep = bW
	c6 = bc
	goto T
n:
	jZ = 0
	dV = *(*int32)(unsafe.Add(a, _consts[118]))
	dW = dV + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = dW
	j0 = *(*int32)(unsafe.Add(a, _consts[131]))
	if dV < j0 {
		d0 = dW
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	j1 = 0
	dX = *(*int32)(unsafe.Add(a, _consts[118]))
	cR = *(*int32)(unsafe.Add(a, _consts[131]))
	if dX <= cR {
		dY = cR
		goto aV
	}
	cS = cR
aW:
	if cS != 0 {
		goto aX
	}
	cn = 8
aY:
	if cn < dX {
		cS = cn
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = cn
	dY = cn
aV:
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[132]))
	dZ = Fn1423(m, j3, dY*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[132])) = dZ
	if dZ != 0 {
		goto aZ
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	rK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rK
	mq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = mq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = rM
	Fn3806(m, b+3968, b+2920, 147208, 1239920)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gX
	Fn607(m, b+3952, l1, b+2904, b+2888)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	rP = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rQ
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
V:
	mm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(mm))+uint32(_consts[133]))) = fe
	mn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(mn))+uint32(_consts[134]))) = uint8(dg)
	if uint32(base.I32_wrap_i64(dg)) < 3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	mo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(mo))
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = rJ
	Fn1072(m, b+3696, l1, b+2056, b+2040, b+2024)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(d))+uint32(_consts[134]))) = uint8(cl)
	if uint32(cl&255) < 3 {
		af = e
		ag = p
		ah = q
		T = F
		U = G
		ab = I
		V = H
		W = B
		X = C
		ac = E
		Y = D
		ad = A
		Z = u
		L = y
		Q = w
		N = z
		ae = x
		O = s
		aa = r
		R = v
		P = t
		ai = g
		aj = h
		ak = i
		al = j
		am = k
		K = c
		an = f
		S = l
		J = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	mp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(mp))
	a = m.M
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = rD
	Fn3806(m, b+3728, b+2104, 149152, 1241360)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gT
	gU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gU
	gV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gS
	jV = Fn3804(m, b+2088, b+2072)
	a = m.M
	gW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gW
	if jV != 0 {
		goto a1
	}
	c5 = float64(1)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c5
	fe = c5
	dg = gW
	goto V
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	ml = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ml
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(cQ) & 255
	if 1 < uint32((cQ+-1)&255) {
		goto a4
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	fd = float64(0)
	if base.F64_gt(fc, fd)|base.F64_lt(fc, fd) != 1 {
		goto q
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = rB
	Fn1072(m, b+3568, l1, b+1752, b+1736, b+1720)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
a5:
	jK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jK != 9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	q3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = q4
	Fn1996(m, b+3680, b+1960)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = q6
a7:
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if rb != 1 {
		goto a8
	}
	dS = b + 5120
a9:
	b1 = *(*float64)(unsafe.Add(a, uint32(dS)))
	if base.F64_lt(base.F64_abs(b1), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	dT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b1))
	cm = e
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 1
	dU = dT & 18874368
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(dU)
	if dU == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	re = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = rf
	Fn515(m, b+3632, l1, b+1928)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = rj
	Fn505(m, b+3616, l1, b+1912, b+1896)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = rp
	Fn1072(m, b+3600, l1, b+1880, b+1864, b+1848)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	af = cm
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
bd:
	e7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = e7
	gQ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = gQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	gR = base.I64_extend_i32_u(cl) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gR
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gR
	if 1 < uint32((cl+-1)&255) {
		goto be
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) == 1 {
		goto X
	}
	goto p
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = qY
	Fn1072(m, b+3744, l1, b+2200, b+2184, b+2168)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	mi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mi
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(cO) & 255
	if 1 < uint32((cO+-1)&255) {
		goto bh
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	e4 = float64(0)
	if base.F64_gt(e3, e4)|base.F64_lt(e3, e4) != 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = qS
	Fn1072(m, b+3760, l1, b+2280, b+2264, b+2248)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gM
	mf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gM
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = qd
	Fn501(m, b+3888, l1, b+2632, b+2616, b+2600)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	mg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mg
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(cN) & 255
	if 1 < uint32((cN+-1)&255) {
		goto bi
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	e2 = float64(0)
	if base.F64_gt(e1, e2)|base.F64_lt(e1, e2) != 1 {
		goto t
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	ql = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = qq
	Fn1072(m, b+3856, l1, b+2520, b+2504, b+2488)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = e0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.I64_extend_i32_u(cL) & 255
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	l8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = p0
	Fn3806(m, b+3936, b+2840, 147208, 1239992)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gK
	Fn3806(m, b+3920, b+2824, 96992, 1240064)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = p2
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	ma = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(l9))+uint32(_consts[94]))) = ma
	mb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(mb))+uint32(_consts[95]))) = uint8(gL)
	if uint32(base.I32_wrap_i64(gL)) < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	mc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(mc))
	a = m.M
bk:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	cM = f + base.I32_trunc_sat_f64_u(d)
	jv = 2
	*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[97]))) = uint8(jv)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = p8
	Fn1072(m, b+3904, l1, b+2808, b+2792, b+2776)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[95]))) = uint8(cL)
	if uint32(cL&255) < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	md = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(md))
	a = m.M
bl:
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[97]))) = uint8(dQ)
	if uint32(dQ&255) < 3 {
		af = e
		ag = p
		ah = q
		T = F
		U = G
		ab = I
		V = H
		W = B
		X = C
		ac = E
		Y = D
		ad = A
		Z = u
		L = y
		Q = w
		N = z
		ae = x
		O = s
		aa = r
		R = v
		P = t
		ai = g
		aj = h
		ak = i
		al = j
		am = k
		K = c
		an = f
		S = l
		J = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	me = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(me))
	a = m.M
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	gw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = gw
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = gy
	l6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = l6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gx
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gy
	dO = Fn3804(m, b+3160, b+3144)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 2
	if dO != 0 {
		goto bn
	}
	eY = float64(1)
bo:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eY
	if dO != 0 {
		af = e
		ag = p
		ah = q
		T = F
		U = G
		ab = I
		V = H
		W = B
		X = C
		ac = E
		Y = D
		ad = A
		Z = u
		L = y
		Q = w
		N = z
		ae = x
		O = s
		aa = r
		R = v
		P = t
		ai = g
		aj = h
		ak = i
		al = j
		am = k
		K = c
		an = f
		S = l
		J = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	c3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = base.I64_extend_i32_u(cI) & 255
	if 1 < uint32((cI+-1)&255) {
		goto bp
	}
	eZ = float64(0)
	if base.F64_gt(c3, eZ)|base.F64_lt(c3, eZ) == 1 {
		goto Z
	}
	goto o
A:
	if dN != 0 {
		goto bq
	}
	gt = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bb
	ph = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = pi
	pj = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[142]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pj
	lZ = *(*float64)(unsafe.Add(a, uint32(a4)+uint32(_consts[143])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lZ
	pk = int64(*(*uint8)(unsafe.Add(a, uint32(be))))
	l5 = *(*float64)(unsafe.Add(a, uint32(bf)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = pk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bf
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(bo)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bb
	pl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pm
	Fn3806(m, b+4304, b+1416, 147208, 1233872)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gv
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bf
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bb
	pn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aV
	Fn488(m, b+4240, l1, b+1400, b+1384, b+1368, b+1352, b+1336, b+1320, b+1304)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = 2
	*(*uint8)(unsafe.Add(a, uint32(a4)+1472)) = uint8(jc)
	*(*int64)(unsafe.Add(a, uint32(a4)+1464)) = 4607182418800017408
	jd = 0
	je = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = je + -1
	d4 = be
	d5 = bf
	d6 = bl
	d7 = bm
	ff = bX
	d8 = bn
	d9 = bo
	ea = bp
	fg = bY
	eb = bq
	g2 = b8
	ec = br
	ed = bs
	fh = bZ
	ee = bt
	g3 = b9
	ef = bu
	eg = bv
	fi = b0
	eh = bw
	ei = bx
	ej = by
	ek = bz
	el = bA
	em = bB
	en = a4
	eo = bC
	ep = bD
	c6 = bb
	goto T
z:
	if dy != 0 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(aO))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aL
	mL = int64(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*int64)(unsafe.Add(a, uint32(aN))) = mL
	lG = *(*float64)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = lG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = mN
	Fn3806(m, b+4864, b+3288, 149040, 1172456)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aL
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+976)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fG
	lH = *(*float64)(unsafe.Add(a, uint32(aC)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aL
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = db
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = fG
	mR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = mS
	Fn2469(m, b+4848, b+3272, b+3256, b+3240, b+3224)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = hz + -1
	g = aP
	h = aN
	i = aO
	j = aQ
	k = aR
	c = aC
	f = a0
	l = a1
	d = aL
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aU
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(aY))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fF
	lF = *(*float64)(unsafe.Add(a, uint32(aZ)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	bj = b + 5112
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	bk = b + 5128
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = mG
	Fn3806(m, b+5088, b+3448, 149040, 1172384)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ci = b + 5096
	dp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if dp != 33 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aU
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mI
	Fn1896(m, b+4880, b+3432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aU
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = mK
	ho = Fn3786(m, b+3416, 26696, 8)
	a = m.M
	c1 = base.F64_convert_i32_s(ho)
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c1
	if base.F64_ne(c1, float64(0)) != 0 {
		goto bu
	}
	g = ci
	h = bj
	i = bk
	j = aY
	k = aZ
	c = aM
	f = aX
	l = a2
	d = aU
	goto c
am:
	if cv&255 == 0 {
		g = a3
		h = a6
		i = a7
		j = aY
		k = aZ
		c = aM
		f = aX
		l = a2
		d = aU
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aU
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = mF
	hm = Fn3680(m, b+3464)
	a = m.M
	if hm != 0 {
		goto D
	}
	g = a3
	h = a6
	i = a7
	j = aY
	k = aZ
	c = aM
	f = aX
	l = a2
	d = aU
	goto c
bs:
	if dp == 6 {
		goto bv
	}
	eH = float64(0)
bw:
	c1 = eH
	goto bt
bv:
	eH = float64(1)
	goto bw
bu:
	hp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[118]))
	dr = dq + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = dr
	hq = *(*int32)(unsafe.Add(a, _consts[131]))
	if dq < hq {
		dv = dr
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aU
	hr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[118]))
	cw = *(*int32)(unsafe.Add(a, _consts[131]))
	if ds <= cw {
		dt = cw
		goto bx
	}
	cx = cw
by:
	if cx != 0 {
		goto bz
	}
	cj = 8
bA:
	if cj < ds {
		cx = cj
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = cj
	dt = cj
bx:
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[132]))
	du = Fn1423(m, ht, dt*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[132])) = du
	if du != 0 {
		goto bB
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	hv = *(*int32)(unsafe.Add(a, _consts[132]))
	dw = hv + dv*164 + -164
	dx = b + 3484
	if dx == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	aP = ci
	aN = bj
	aO = bk
	aQ = aY
	aR = aZ
	aC = aM
	a0 = aX
	a1 = a2
	aL = aU
	dy = 0
	goto z
bB:
	hu = *(*int32)(unsafe.Add(a, _consts[118]))
	dv = hu
	goto aa
bz:
	cj = cx << 1
	goto bA
bC:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	hA = 0
	mT = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mT
	mU = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mU
	*(*int64)(unsafe.Add(a, uint32(aO))) = 37
	hB = *(*int32)(unsafe.Add(a, _consts[118]))
	dz = -1
	*(*int32)(unsafe.Add(a, _consts[118])) = hB + dz
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1040)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = base.I64_extend_i32_u(cy) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aL
	lI = *(*float64)(unsafe.Add(a, uint32(aC)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = lI
	if 1 < uint32((cy+dz)&255) {
		goto bD
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	eJ = float64(0)
	if base.F64_gt(eI, eJ)|base.F64_lt(eI, eJ) == 1 {
		g = aP
		h = aN
		i = aO
		j = aQ
		k = aR
		c = aC
		f = a0
		l = a1
		d = aL
		goto c
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(aP))) = 37
	*(*int64)(unsafe.Add(a, uint32(aC)+1032)) = 4607182418800017408
	hD = 2
	*(*uint8)(unsafe.Add(a, uint32(aC)+1040)) = uint8(hD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aL
	mX = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mX
	mY = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mY
	Fn3806(m, b+5072, b+3384, 84560, 1172528)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fI
	Fn3806(m, b+5040, b+3368, 84576, 1172600)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fK
	fL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = fL
	fM = 4684361812878032896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fK
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fL
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = m2
	Fn2469(m, b+4816, b+3352, b+3336, b+3320, b+3304)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	g = aP
	h = aN
	i = aO
	j = aQ
	k = aR
	c = aC
	f = a0
	l = a1
	d = aL
	goto c
bD:
	if cy&255 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = as
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aG
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aL
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = mW
	hC = Fn3680(m, b+3400)
	a = m.M
	if hC != 0 {
		g = aP
		h = aN
		i = aO
		j = aQ
		k = aR
		c = aC
		f = a0
		l = a1
		d = aL
		goto c
	}
	goto ab
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	lS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = lS
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(cC) & 255
	if 1 < uint32((cC+-1)&255) {
		goto bE
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) != 1 {
		goto u
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = oX
	Fn509(m, b+4352, l1, b+1608)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto M
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	lL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = lL
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(cA) & 255
	if 1 < uint32((cA+-1)&255) {
		goto bF
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	eQ = float64(0)
	if base.F64_gt(eP, eQ)|base.F64_lt(eP, eQ) != 1 {
		goto v
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = od
	Fn509(m, b+4480, l1, b+1064)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	eR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = eR
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.I64_extend_i32_u(cB) & 255
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	lM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = of
	Fn3806(m, b+4464, b+1048, 86568, 1176128)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gh
	Fn756(m, b+5104, b+1032)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if 1 < uint64(gi+-1) {
		goto bG
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	eT = float64(0)
	if base.F64_gt(eS, eT)|base.F64_lt(eS, eT) == 1 {
		goto ae
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	ol = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = om
	Fn3806(m, b+15536, b+984, 146088, 1173248)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = oo
bH:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if iK != 7 {
		goto bI
	}
	lO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if base.I32_trunc_sat_f64_u(lO) == 0 {
		goto bJ
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	op = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	os = *(*int64)(unsafe.Add(a, uint32(l3)))
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = os
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = or
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ou
	Fn763(m, b+15520, l1, b+968, b+952, b+936)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ow
	Fn3806(m, b+15504, b+920, 149136, 1173320)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = gj
	goto bH
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	lJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = lJ
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.I64_extend_i32_u(cz) & 255
	if 1 < uint32((cz+-1)&255) {
		goto bK
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	eL = float64(0)
	if base.F64_gt(eK, eL)|base.F64_lt(eK, eL) != 1 {
		goto x
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nE
	Fn3806(m, b+15456, b+696, 146088, 1173248)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = nG
bL:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if ir != 7 {
		goto bM
	}
	lK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if base.I32_trunc_sat_f64_u(lK) == 0 {
		goto bN
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nK = *(*int64)(unsafe.Add(a, uint32(l3)))
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nJ
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nM
	Fn763(m, b+15440, l1, b+680, b+664, b+648)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nO
	Fn3806(m, b+15424, b+632, 149136, 1173320)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = ga
	goto bL
g:
	fO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = fO
	fP = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fO
	ib = Fn3804(m, b+3192, b+3176)
	a = m.M
	if ib != 0 {
		goto bm
	}
	fQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = fQ
	fR = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fQ
	ic = Fn3804(m, b+2872, b+2856)
	a = m.M
	if ic != 0 {
		goto bj
	}
	fS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = fS
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fS
	id = Fn3804(m, b+2760, b+2744)
	a = m.M
	if id != 0 {
		goto f
	}
	fU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = fU
	fV = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fU
	ie = Fn3804(m, b+2728, b+2712)
	a = m.M
	if ie != 0 {
		goto f
	}
	fW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = fW
	fX = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fW
	ig = Fn3804(m, b+2696, b+2680)
	a = m.M
	if ig != 0 {
		goto f
	}
	fY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = fY
	fZ = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ng
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fY
	ih = Fn3804(m, b+2664, b+2648)
	a = m.M
	if ih != 0 {
		goto f
	}
	f0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = f0
	f1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = f0
	ii = Fn3804(m, b+2472, b+2456)
	a = m.M
	if ii != 0 {
		goto bg
	}
	f2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = f2
	f3 = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f2
	ij = Fn3804(m, b+2232, b+2216)
	a = m.M
	if ij != 0 {
		goto bf
	}
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = f4
	f5 = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f4
	ik = Fn3804(m, b+2152, b+2136)
	a = m.M
	if ik != 0 {
		goto bd
	}
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = f6
	f7 = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f6
	il = Fn3804(m, b+2008, b+1992)
	a = m.M
	if il != 0 {
		goto a5
	}
	f8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = f8
	f9 = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f8
	im = Fn3804(m, b+1832, b+1816)
	a = m.M
	if im != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = nw
	Fn1072(m, b+3552, l1, b+1704, b+1688, b+1672)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
au:
	cs = base.I32_trunc_sat_f64_u(cq)
	ia = base.B2i32(base.I32_wrap_i64(b7) != 1)
	if base.I32_wrap_i64(b7) != 1 {
		goto bO
	}
	if cs == 26 {
		goto J
	}
bO:
	if base.I32_wrap_i64(b7) != 1 {
		goto bP
	}
	if cs == 27 {
		goto K
	}
bP:
	if base.I32_wrap_i64(b7) != 1 {
		goto bQ
	}
	if cs == 5 {
		goto L
	}
bQ:
	if base.I32_wrap_i64(b7) != 1 {
		goto g
	}
	if cs == 6 {
		goto M
	}
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nC
	Fn505(m, b+4624, l1, b+728, b+712)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto af
bK:
	if cz&255 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ny
	io = Fn3680(m, b+744)
	a = m.M
	if io != 0 {
		goto af
	}
	goto x
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nQ
	Fn3806(m, b+4608, b+616, 149152, 1173392)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dc
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = nR
	if 1 < uint64(dc+-1) {
		goto bR
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) != 1 {
		goto k
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nV
	Fn3806(m, b+4592, b+584, 149152, 1173464)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gd
	Fn3806(m, b+4576, b+568, 89080, 1173536)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ge
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nW
	if base.I32_wrap_i64(ge) != 1 {
		goto bT
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = nY
bU:
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = n1
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	eO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_add(eO, float64(-1))
	if base.I32_wrap_i64(gf) != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	if dc == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nT
	iv = Fn3680(m, b+600)
	a = m.M
	if iv == 0 {
		goto k
	}
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n0
	Fn1514(m, b+4560, b+552)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n5
	Fn1559(m, b+5008, b+536, 89080, b+520, 1173608, 1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eO
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	n8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ob
	Fn505(m, b+4496, l1, b+1096, b+1080)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto ad
bF:
	if cA&255 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = n7
	iB = Fn3680(m, b+1112)
	a = m.M
	if iB != 0 {
		goto ad
	}
	goto v
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = oj
	Fn3806(m, b+4448, b+1000, 147208, 1176200)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dd
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ok
	lN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = lN
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = uint8(dd)
	if uint32(base.I32_wrap_i64(dd)) < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, l1)
	a = m.M
bW:
	iI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = uint8(iI)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	goto w
bG:
	if gi == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = oh
	iG = Fn3680(m, b+1016)
	a = m.M
	if iG == 0 {
		goto w
	}
	goto ae
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	ox = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = oy
	oz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[206]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = oz
	lP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = oB
	Fn3806(m, b+4432, b+904, 147208, 1233152)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = oD
	Fn3806(m, b+4416, b+888, 86568, 1233224)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = oF
	Fn3806(m, b+4992, b+872, 159616, 1233296)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = oP
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bd
	Fn488(m, b+4368, l1, b+856, b+840, b+824, b+808, b+792, b+776, b+760)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	dB = f + base.I32_trunc_sat_f64_u(d)
	*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[95]))) = uint8(cB)
	if uint32(cB&255) < 3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(lQ))
	a = m.M
bX:
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[97]))) = uint8(dA)
	if uint32(dA&255) < 3 {
		af = e
		ag = p
		ah = q
		T = F
		U = G
		ab = I
		V = H
		W = B
		X = C
		ac = E
		Y = D
		ad = A
		Z = u
		L = y
		Q = w
		N = z
		ae = x
		O = s
		aa = r
		R = v
		P = t
		ai = g
		aj = h
		ak = i
		al = j
		am = k
		K = c
		an = f
		S = l
		J = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	lR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(lR))
	a = m.M
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oV
	Fn505(m, b+5104, l1, b+1640, b+1624)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto ac
bE:
	if cC&255 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oR
	iR = Fn3680(m, b+1656)
	a = m.M
	if iR != 0 {
		goto ac
	}
	goto u
ay:
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[95]))) = uint8(cD)
	if uint32(cD&255) < 3 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	lW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(lW))
	a = m.M
bY:
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[97]))) = uint8(dD)
	if uint32(dD&255) < 3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	lX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Fn3723(m, base.I32_trunc_sat_f64_u(lX))
	a = m.M
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	if i1 != 7 {
		goto b0
	}
	lY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if base.I32_trunc_sat_f64_u(lY) == 0 {
		af = e
		ag = aS
		ah = aT
		T = F
		U = G
		ab = I
		V = H
		W = B
		X = C
		ac = E
		Y = D
		ad = A
		Z = u
		L = y
		Q = w
		N = z
		ae = x
		O = s
		aa = r
		R = v
		P = t
		ai = g
		aj = h
		ak = i
		al = j
		am = k
		K = c
		an = f
		S = l
		J = d
		goto b
	}
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = base.I64_extend_i32_u(cF) & 255
	if 1 < uint32((cF+-1)&255) {
		goto b1
	}
	eX = float64(0)
	if base.F64_gt(c2, eX)|base.F64_lt(c2, eX) != 1 {
		goto n
	}
b2:
	i3 = 0
	dF = *(*int32)(unsafe.Add(a, _consts[118]))
	dG = dF + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = dG
	i4 = *(*int32)(unsafe.Add(a, _consts[131]))
	if dF < i4 {
		dK = dG
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	i5 = 0
	dH = *(*int32)(unsafe.Add(a, _consts[118]))
	cG = *(*int32)(unsafe.Add(a, _consts[131]))
	if dH <= cG {
		dI = cG
		goto b3
	}
	cH = cG
b4:
	if cH != 0 {
		goto b5
	}
	ck = 8
b6:
	if ck < dH {
		cH = ck
		goto b4
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = ck
	dI = ck
b3:
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[132]))
	dJ = Fn1423(m, i7, dI*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[132])) = dJ
	if dJ != 0 {
		goto b7
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	if cF&255 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aT
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pg
	i2 = Fn3680(m, b+1480)
	a = m.M
	if i2 == 0 {
		goto n
	}
	goto b2
ag:
	i9 = *(*int32)(unsafe.Add(a, _consts[132]))
	dL = i9 + dK*164 + -164
	dM = b + 3484
	if dM == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	be = aS
	bf = aT
	bl = F
	bm = G
	bX = I
	bn = H
	bo = B
	bp = C
	bY = E
	bq = D
	b8 = A
	br = u
	bs = y
	bZ = w
	bt = z
	b9 = x
	bu = s
	bv = r
	b0 = v
	bw = t
	bx = g
	by = h
	bz = i
	bA = j
	bB = k
	a4 = c
	bC = f
	bD = l
	bb = d
	dN = 0
	goto A
b7:
	i8 = *(*int32)(unsafe.Add(a, _consts[118]))
	dK = i8
	goto ag
b5:
	ck = cH << 1
	goto b6
b8:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bf
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bn
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = b8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bb
	pt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	pw = *(*int64)(unsafe.Add(a, uint32(l3)))
	px = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = pv
	py = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = py
	Fn1376(m, b+4224, l1, b+1464, b+1448, b+1432)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	af = e
	ag = be
	ah = bf
	T = bl
	U = bm
	ab = bX
	V = bn
	W = bo
	X = bp
	ac = bY
	Y = bq
	ad = b8
	Z = br
	L = bs
	Q = bZ
	N = bt
	ae = b9
	O = bu
	aa = bv
	R = b0
	P = bw
	ai = bx
	aj = by
	ak = bz
	al = bA
	am = bB
	K = a4
	an = bC
	S = bD
	J = bb
	goto b
bn:
	eY = float64(0)
	goto bo
Z:
	pC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	l7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(a, uint32(l2))) = l7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = pE
	Fn3806(m, b+4080, b+3112, 96928, 1239488)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gA
	gB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = gB
	gC = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gz
	jk = Fn3804(m, b+3096, b+3080)
	a = m.M
	if jk == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = pG
	Fn3806(m, b+4048, b+3064, 149896, 1239560)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = pI
	cK = b + 4992
ca:
	gF = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = pS
	Fn3806(m, b+4016, b+2984, 147208, 1239848)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gH
	Fn607(m, b+4000, l1, b+2968, b+2952)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = pW
	Fn390(m, b+3984, l1, b+2936)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pY
	af = e
	ag = p
	ah = q
	T = F
	U = G
	ab = I
	V = H
	W = B
	X = C
	ac = E
	Y = D
	ad = A
	Z = u
	L = y
	Q = w
	N = z
	ae = x
	O = s
	aa = r
	R = v
	P = t
	ai = g
	aj = h
	ak = i
	al = j
	am = k
	K = c
	an = f
	S = l
	J = d
	goto b
bp:
	if cI&255 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = pB
	ji = Fn3680(m, b+3128)
	a = m.M
	if ji == 0 {
		goto o
	}
	goto Z
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = pK
	Fn3806(m, b+4032, b+3048, 156192, 1239632)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gE
	jn = Fn3786(m, b+3032, 161640, 4)
	a = m.M
	if jn == 0 {
		cJ = l2
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	pL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = pM
	Fn3806(m, b+4960, b+3016, 156784, 1239704)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	dP = b + 4928
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = pO
	Fn3806(m, dP, b+3000, 149896, 1239776)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	cJ = dP
cb:
	pP = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = pQ
	cK = b + 4976
	goto ca
t:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[213]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gN
	mh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = qi
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = qk
	Fn67(m, b+3872, l1, b+2568, b+2552, b+2536)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto Y
bi:
	if cN&255 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = qf
	jy = Fn3680(m, b+2584)
	a = m.M
	if jy != 0 {
		goto Y
	}
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = qw
	Fn505(m, b+3840, l1, b+2424, b+2408)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = qy
	Fn3806(m, b+3824, b+2392, 147208, 1240784)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = de
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = df
	Fn3806(m, b+3808, b+2376, 162176, 1240856)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gO
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qz
	dR = base.I32_wrap_i64(gO)
	if dR != 33 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = qB
	Fn1896(m, b+3792, b+2360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qC = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = qD
	jF = Fn3786(m, b+2344, 26696, 8)
	a = m.M
	e6 = base.F64_convert_i32_s(jF)
cd:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = e6
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qE
	gP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gP
	mj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if base.F64_eq(mj, float64(0)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qI = *(*int64)(unsafe.Add(a, uint32(l3)))
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = qH
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qK
	Fn504(m, b+3776, l1, b+2328, b+2312, b+2296)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = qM
	goto s
bh:
	if cO&255 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = qs
	jB = Fn3680(m, b+2440)
	a = m.M
	if jB != 0 {
		goto s
	}
	goto r
cc:
	if dR == 6 {
		goto ce
	}
	e5 = float64(0)
cf:
	e6 = e5
	goto cd
ce:
	e5 = float64(1)
	goto cf
X:
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	mk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	fe = mk
	dg = q2
	goto V
be:
	if cl&255 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = q1
	jJ = Fn3680(m, b+2120)
	a = m.M
	if jJ == 0 {
		goto p
	}
	goto X
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	q7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = q8
	Fn3806(m, b+3664, b+1976, 48512, 1241432)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ra
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = rd
	Fn1523(m, b+3648, b+1944)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	dS = b + 3648
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(b1)&9223372036854775807 {
		cP = 0
		goto cg
	}
	fa = float64(4.294967296e+09)
	c4 = base.F64_copysign(base.F64_sub(b1, base.F64_mul(base.F64_trunc(base.F64_mul(b1, float64(2.3283064365386963e-10))), fa)), b1)
	if base.F64_lt(c4, float64(0)) != 0 {
		goto ch
	}
	fb = c4
ci:
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fb))
cg:
	dT = cP
	cm = cP
	goto bb
ch:
	fb = base.F64_add(c4, fa)
	goto ci
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = rv
	Fn505(m, b+3584, l1, b+1784, b+1768)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	goto W
a4:
	if cQ&255 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = rr
	jR = Fn3680(m, b+1800)
	a = m.M
	if jR != 0 {
		goto W
	}
	goto q
a1:
	c5 = float64(0)
	goto a2
U:
	j5 = *(*int32)(unsafe.Add(a, _consts[132]))
	d1 = j5 + d0*164 + -164
	d2 = b + 3484
	if d2 == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	bg = aS
	bh = aT
	bE = F
	bF = G
	b2 = I
	bG = H
	bH = B
	bI = C
	b3 = E
	bJ = D
	ca = A
	bK = u
	bL = y
	b4 = w
	bM = z
	cb = x
	bN = s
	bO = r
	b5 = v
	bP = t
	bQ = g
	bR = h
	bS = i
	bT = j
	bU = k
	a5 = c
	bV = f
	bW = l
	bc = d
	d3 = 0
	goto B
aZ:
	j4 = *(*int32)(unsafe.Add(a, _consts[118]))
	d0 = j4
	goto U
aX:
	cn = cS << 1
	goto aY
cj:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	c7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.I64_extend_i32_u(cT) & 255
	if 1 < uint32((cT+-1)&255) {
		goto ck
	}
	fl = float64(0)
	cU = base.F64_gt(c7, fl) | base.F64_lt(c7, fl) ^ 1
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(cU)
	goto l
aS:
	if cu == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sc
	kf = Fn3680(m, b+488)
	a = m.M
	if kf == 0 {
		goto l
	}
	goto R
ck:
	if cT&255 == 0 {
		cU = 1
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = se
	kg = Fn3680(m, b+472)
	a = m.M
	cU = base.B2i32(kg == 0)
	goto ah
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	si = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = sj
	Fn3806(m, b+4528, b+440, 147208, 1173752)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = g6
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g5
	*(*int64)(unsafe.Add(a, uint32(l2))) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sl
	Fn3806(m, b+4512, b+424, 149176, 1173824)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dj
	Fn3806(m, b+4976, b+408, 149192, 1173896)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g8
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sp
	Fn2464(m, b+5056, b+392, b+376, b+360)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto m
aT:
	if dh == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = sh
	kh = Fn3680(m, b+456)
	a = m.M
	if kh == 0 {
		goto m
	}
	goto S
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sy
	Fn1523(m, b+3520, b+328)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	er = b + 3520
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	if 9218868437227405311 < base.I64_reinterpret_f64(b6)&9223372036854775807 {
		cV = 0
		goto cl
	}
	fp = float64(4.294967296e+09)
	c8 = base.F64_copysign(base.F64_sub(b6, base.F64_mul(base.F64_trunc(base.F64_mul(b6, float64(2.3283064365386963e-10))), fp)), b6)
	if base.F64_lt(c8, float64(0)) != 0 {
		goto cm
	}
	fq = c8
cn:
	cV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fq))
cl:
	ax = cV
	es = cV
	goto aF
cm:
	fq = base.F64_add(c8, fp)
	goto cn
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	if 9218868437227405311 < base.I64_reinterpret_f64(bi)&9223372036854775807 {
		cW = 0
		goto co
	}
	fr = float64(4.294967296e+09)
	c9 = base.F64_copysign(base.F64_sub(bi, base.F64_mul(base.F64_trunc(base.F64_mul(bi, float64(2.3283064365386963e-10))), fr)), bi)
	if base.F64_lt(c9, float64(0)) != 0 {
		goto cp
	}
	fs = c9
cq:
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fs))
co:
	et = cW
	aD = cW
	goto aI
cp:
	fs = base.F64_add(c9, fr)
	goto cq
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sE
	kq = Fn3800(m, b+296, b+280)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ew = base.B2i32(kq < 1)
	goto aL
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	fw = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[222]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = hc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = fw
	hd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = hd
	if hc != hd {
		goto cr
	}
	ex = base.F64_ge(fw, float64(0))
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(ex)
	goto h
aM:
	if dk == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sH
	ks = Fn3680(m, b+264)
	a = m.M
	if ks == 0 {
		goto h
	}
	goto O
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sL
	kt = Fn3800(m, b+248, b+232)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	ex = base.B2i32(kt < 1)
	goto cs
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = J
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	mv = *(*float64)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.I64_extend_i32_u(cX) & 255
	if 1 < uint32((cX+-1)&255) {
		goto ct
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	fA = float64(0)
	if base.F64_gt(fz, fA)|base.F64_lt(fz, fA) != 1 {
		goto y
	}
ai:
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = sW
	goto i
aN:
	if dl == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sO
	kv = Fn3680(m, b+216)
	a = m.M
	if kv == 0 {
		goto i
	}
	goto P
y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = J
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	he = base.I64_extend_i32_u(ey)
	hf = he & 255
	ct = *(*float64)(unsafe.Add(a, uint32(N)))
	if he&127 != 67 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	a9 = base.I32_trunc_sat_f64_u(ct)
	kx = *(*int32)(unsafe.Add(a, _consts[72]))
	if kx != a9 {
		goto cv
	}
	ky = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = ky
cv:
	kz = *(*int32)(unsafe.Add(a, _consts[74]))
	if kz != a9 {
		goto cw
	}
	kA = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = kA
cw:
	kB = *(*int32)(unsafe.Add(a, _consts[76]))
	if kB != a9 {
		goto cx
	}
	kC = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = kC
cx:
	kD = *(*int32)(unsafe.Add(a, _consts[78]))
	if kD != a9 {
		goto cy
	}
	kE = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = kE
cy:
	kF = *(*int32)(unsafe.Add(a, _consts[80]))
	if kF != a9 {
		goto cz
	}
	kG = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = kG
cz:
	kH = *(*int32)(unsafe.Add(a, _consts[82]))
	if kH != a9 {
		goto cA
	}
	kI = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = kI
cA:
	kJ = *(*int32)(unsafe.Add(a, _consts[84]))
	if kJ != a9 {
		goto cB
	}
	kK = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = kK
cB:
	kL = *(*int32)(unsafe.Add(a, _consts[86]))
	if kL != a9 {
		goto cC
	}
	kM = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = kM
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = hf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ct
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sU
	kN = Fn3800(m, b+184, b+168)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	ez = base.B2i32(kN == -1)
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.F64_convert_i32_u(ez)
	goto ai
ct:
	if cX&255 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sQ
	kw = Fn3680(m, b+200)
	a = m.M
	if kw != 0 {
		goto ai
	}
	goto y
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = hf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = ct
	if ey&255 != 1 {
		goto cD
	}
	ez = base.F64_gt(ct, float64(0.05))
	goto cE
Q:
	hg = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = hg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = J
	s0 = int64(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = s0
	mw = *(*float64)(unsafe.Add(a, uint32(P)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = mw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = J
	mx = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = mx
	s1 = int64(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[222]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = s1
	fD = *(*float64)(unsafe.Add(a, uint32(N)))
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dn&127 != 67 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	ba = base.I32_trunc_sat_f64_u(fD)
	kQ = *(*int32)(unsafe.Add(a, _consts[72]))
	if kQ != ba {
		goto cF
	}
	kR = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = kR
cF:
	kS = *(*int32)(unsafe.Add(a, _consts[74]))
	if kS != ba {
		goto cG
	}
	kT = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = kT
cG:
	kU = *(*int32)(unsafe.Add(a, _consts[76]))
	if kU != ba {
		goto cH
	}
	kV = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = kV
cH:
	kW = *(*int32)(unsafe.Add(a, _consts[78]))
	if kW != ba {
		goto cI
	}
	kX = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = kX
cI:
	kY = *(*int32)(unsafe.Add(a, _consts[80]))
	if kY != ba {
		goto cJ
	}
	kZ = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = kZ
cJ:
	k0 = *(*int32)(unsafe.Add(a, _consts[82]))
	if k0 != ba {
		goto cK
	}
	k1 = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = k1
cK:
	k2 = *(*int32)(unsafe.Add(a, _consts[84]))
	if k2 != ba {
		goto cL
	}
	k3 = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = k3
cL:
	k4 = *(*int32)(unsafe.Add(a, _consts[86]))
	if k4 != ba {
		goto aj
	}
	k5 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = k5
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = dn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = fD
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hh
	my = *(*float64)(unsafe.Add(a, uint32(Y)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = my
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	s2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dn
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hh
	Fn362(m, b+3488, l1, b+136, b+120, b+104, b+88, b+72)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto j
aO:
	if dm == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sZ
	kP = Fn3680(m, b+152)
	a = m.M
	if kP == 0 {
		goto j
	}
	goto Q
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = td
	k8 = Fn3800(m, b+56, b+40)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if 0 < k8 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(P))) = R
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aa)
	if uint32(eA) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	Fn3723(m, l1)
	a = m.M
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = th
	lb = Fn3800(m, b+24, b+8)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if 0 < lb {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(N))) = Q
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(Z)
	if uint32(eB) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	Fn3723(m, l1)
	a = m.M
	goto e
aA:
	eC = int32(ti)
	m.G0 = b
	eD = *(*int32)(unsafe.Add(a, uint32(eC+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = b + 3484
	eF = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if eF == 0 {
		goto ak
	}
	if eE == 0 {
		goto ak
	}
	le = *(*int32)(unsafe.Add(a, uint32(cY)))
	if le == eE {
		goto cM
	}
	cZ = 0
cN:
	if cZ != 0 {
		mz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		lf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		lg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		lh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		li = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		lj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		lk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		ll = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		lm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		ln = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		mA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		lo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		lp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))))
		tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		lq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		mB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		lr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		ls = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))))
		tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		lt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		mC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		lu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))))
		lw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		mD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		lx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		ly = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))))
		lz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		lA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		lB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		lC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		lD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		do = cZ
		o = lC
		n = lD
		e = lB
		p = lA
		q = lz
		aq = ly
		ar = lx
		at = mD
		as = lw
		au = lv
		av = lu
		ay = mC
		aw = lt
		aF = tk
		az = ls
		aA = lr
		aE = mB
		aB = lq
		aK = tj
		aG = lo
		aH = lp
		aJ = mA
		aI = ln
		a3 = lm
		a6 = ll
		a7 = lk
		cd = lj
		ce = li
		cf = lh
		cg = lg
		ch = lf
		cp = mz
		cr = eD
		goto al
	}
	Fn21(m, cY, eD)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	cZ = eF
	goto cN
}
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, c, d, e int64
	var z float64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+112)) < 131073 {
		goto b
	}
	Fn1427(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn3806(m, b+96, b+64, 146088, 1173248)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l4))) = q
c:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j != 7 {
		goto d
	}
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto e
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn763(m, b+80, l1, b+48, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn3806(m, b+80, b, 149136, 1173320)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
		d = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l4))) = d
		goto c
	}
a:
	return
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2160
	return
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bq, b, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, h, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, B, C, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, D, E, F, cc, G, cd, ce, cf, cg int32
	var d, H, ch, ci, I, cj, ck, J, K, L, N, O, cl, cm, cn, co int64
	var cp, P, Q, R, S, T, cq, cr, cs, ct, cu, U, V, W, cv, cw int64
	var cx, cy, cz, cA, cB, X, cC, cD, Y, cE, cF, cG, Z, cH, cI, aa int64
	var cJ, cK, ab, cL, cM, ac, ad, i, j, cN, cO, cP, cQ, cR, cS, ae int64
	var af, k, l, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, ag, c7, c8, ah, ai, c9, da, aj, ak, al, am, db, dc, dd, de int64
	var df, dg, an, ao, dh, di, ap, dj, n, o, dk, dl, dm, dn, p, do int64
	var dp, dq, dr, ds, q, dt, du, dv, r, s, aq, ar, as, at, dw, dx int64
	var dy, dz, au, av, aw, dA, dB, dC, ax, ay, dD, dE, dF, dG, dH, dI int64
	var t, u, az, aA, aB, aC, dJ, dK, dL, dM, dN, dO, aD, aE, aF, dP int64
	var dQ, dR, aG, dS, dT, aH, dU, dV, aI, aJ, v, w, dW, dX, dY, dZ int64
	var d0, d1, aK, aL, aM, aN, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, aO, eg, eh, ei, ej, ek, el, aP, em, aQ, aR, en int64
	var eo, ep, eq, x, er, es, et, eu, ev, y, ew, aS, aT, aU, ex, ey int64
	var ez, aV, aW, eA, eB, eC, eD, eE, eF, z, A, aX, aY, aZ, a0, eG int64
	var eH, eI, eJ, eK, eL, a1, a2, a3, eM, eN, eO int64
	var eP, e, a4, a5, eQ, eR, eS, a6, a7, eT, a8, a9, eU, ba, bb, bc float64
	var bd, eV, eW, be, bf, eX, eY, bg, bh, eZ, e0, bi, bj, bk, bl, e1 float64
	var bm, bn, e2, e3, f, g, bo, bp, e4 float64
	_ = cc
	bq = m.G0
	b = bq - 4032
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(br-(b+1984)) < 131073 {
		goto i
	}
	Fn1427(m, b+1984)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	bt = *(*int32)(unsafe.Add(a, _consts[65]))
	c = bt + l1
	eP = *(*float64)(unsafe.Add(a, uint32(c)+1400))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = eP
	e = base.F64_convert_i32_u(l1)
	if H != 6 {
		goto y
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ci
	Fn1927(m, b+1808, b+1488)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(I+-1) {
		goto z
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = e
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	eS = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cx
	Fn2464(m, b+1792, b+1376, b+1360, b+1344)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cz
A:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cB
B:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(X+-1) {
		goto C
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto l
	}
c:
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aa
	eU = *(*float64)(unsafe.Add(a, uint32(c)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = eU
	if aa != 9 {
		goto D
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cK
	Fn1927(m, b+1760, b+1200)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(ab+-1) {
		goto E
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto m
	}
n:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c2
	Fn1999(m, b+1792, b+1104, b+1088)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c4
F:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c6
G:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(ag+-1) {
		goto H
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto o
	}
d:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aG
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = e0
	if aG != 9 {
		goto I
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dT
	Fn1927(m, b+1632, b+464)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(aH+-1) {
		goto J
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto p
	}
q:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eb
	Fn1999(m, b+1792, b+368, b+352)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ed
K:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ef
L:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(aO+-1) {
		goto M
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto r
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
e:
	m.G0 = b + 4032
	return
a:
	return
y:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = P
	Fn3806(m, b+1872, b+1568, 84024, 1680272)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	eR = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = e
	R = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = S
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = R
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = T
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cu
	Fn2469(m, b+1952, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto B
j:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = J
	Fn3806(m, b+1904, b+1456, 84024, 1256840)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = e
	L = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	eQ = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eQ
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = L
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = O
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cp
	Fn2469(m, b+1936, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto A
z:
	if I == 0 {
		goto k
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ck
	bu = Fn3680(m, b+1472)
	a = m.M
	if bu == 0 {
		goto k
	}
	goto j
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = e
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	eT = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Y
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cG
	Fn2471(m, b+1776, b+1312, b+1296)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(Z+-1) {
		goto N
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) != 1 {
		goto c
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
C:
	if X == 0 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cD
	bA = Fn3680(m, b+1328)
	a = m.M
	if bA == 0 {
		goto c
	}
	goto l
N:
	if Z == 0 {
		goto c
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cI
	bC = Fn3680(m, b+1280)
	a = m.M
	if bC == 0 {
		goto c
	}
	goto O
D:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	Fn3806(m, b+1792, b+1264, 135328, 1680344)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = k
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = k
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cW
	Fn2464(m, b+1792, b+1248, b+1232, b+1216)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cY
	goto G
m:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	Fn3806(m, b+1792, b+1168, 135328, 1256912)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = i
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cQ
	Fn2464(m, b+1792, b+1152, b+1136, b+1120)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cS
	goto F
E:
	if ab == 0 {
		goto n
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cM
	bD = Fn3680(m, b+1184)
	a = m.M
	if bD == 0 {
		goto n
	}
	goto m
o:
	ah = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ai
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ai
	Fn2470(m, b+1792, b+1056, b+1040)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aj
	Fn2480(m, b+1920, b+1024)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if h < 6 {
		goto g
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eV) == 0) != 0 {
		goto g
	}
	if h|128 == 195 {
		goto g
	}
	al = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = am
	db = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = am
	Fn1765(m, b+1792, b+1008, b+992)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = de
P:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = an
	ao = 4684786774122168320
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = an
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = di
	Fn1710(m, l2, b+976, b+960)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = e
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	eW = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ap
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dj
	Fn3806(m, b+1792, b+944, 84000, 1680416)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = n
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dn
	Fn2464(m, b+1792, b+928, b+912, b+896)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = p
	do = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = do
	if 1 < uint64(p+-1) {
		goto Q
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
R:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dt
	if q == 0 {
		goto S
	}
	if q != 7 {
		goto u
	}
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eX) != 0 {
		goto u
	}
S:
	du = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dv
	Fn3806(m, b+1792, b+672, 84560, 1256984)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	Fn3806(m, b+1792, b+656, 84576, 1257056)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ar
	as = 4684878033587273728
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aq
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dz
	Fn2469(m, b+1792, b+640, b+624, b+608, b+592)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	eY = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eY
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = au
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = av
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = av
	Fn2466(m, l0, b+576, b+560, b+544)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto e
H:
	if ag == 0 {
		goto d
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c8
	bJ = Fn3680(m, b+1072)
	a = m.M
	if bJ == 0 {
		goto d
	}
	goto o
g:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dg
	goto P
s:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ds
	goto R
Q:
	if p == 0 {
		goto t
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	bQ = Fn3680(m, b+880)
	a = m.M
	if bQ == 0 {
		goto t
	}
	goto s
u:
	bg = *(*float64)(unsafe.Add(a, uint32(l3)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ay != 1 {
		goto T
	}
	if ax != 1 {
		goto f
	}
	if base.F64_eq(bg, bh) != 0 {
		goto d
	}
f:
	dH = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dI
	Fn3806(m, b+1792, b+832, 84560, 1257128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	Fn3806(m, b+1792, b+816, 84576, 1257200)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aA
	aB = 4684881607000064000
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dO
	Fn3633(m, b+1792, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	eZ = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eZ
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aD
	aE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aE
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	Fn2466(m, l0, b+720, b+704, b+688)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto e
T:
	B = base.I32_wrap_i64(ax)
	C = base.I32_wrap_i64(ay)
	if C&-129 != 67 {
		goto U
	}
	if B&-129 == 67 {
		goto V
	}
U:
	if C != B {
		goto f
	}
	if base.I32_trunc_sat_f64_u(bg) == base.I32_trunc_sat_f64_u(bh) {
		goto d
	}
	goto f
V:
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dG
	bV = Fn3787(m, b+864, b+848)
	a = m.M
	if bV != 0 {
		goto d
	}
	goto f
I:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aK
	Fn3806(m, b+1792, b+528, 135328, 1680488)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aM
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d5
	Fn2464(m, b+1792, b+512, b+496, b+480)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d7
	goto L
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	Fn3806(m, b+1792, b+432, 135328, 1257272)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = v
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dZ
	Fn2464(m, b+1792, b+416, b+400, b+384)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d1
	goto K
J:
	if aH == 0 {
		goto q
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dV
	b0 = Fn3680(m, b+448)
	a = m.M
	if b0 == 0 {
		goto q
	}
	goto p
r:
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	Fn2480(m, b+1792, b+320)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l2))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = e
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	e1 = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	em = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = em
	Fn3806(m, b+1792, b+304, 84000, 1680560)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	en = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eq
	Fn2464(m, b+1792, b+288, b+272, b+256)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = x
	er = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = er
	if 1 < uint64(x+-1) {
		goto W
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
X:
	y = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ew
	if y == 0 {
		goto Y
	}
	if y != 7 {
		goto x
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(e2) != 0 {
		goto x
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = e
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	e3 = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = e3
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aT
	aU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ey
	Fn2466(m, b+1792, b+32, b+16, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
M:
	if aO == 0 {
		goto b
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eh
	b6 = Fn3680(m, b+336)
	a = m.M
	if b6 == 0 {
		goto b
	}
	goto r
v:
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ev
	goto X
W:
	if x == 0 {
		goto w
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = et
	ca = Fn3680(m, b+240)
	a = m.M
	if ca == 0 {
		goto w
	}
	goto v
x:
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	g = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aW != 1 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 2
	D = base.B2i32(aV != 1) | base.F64_ne(f, g)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(D)
	if D == 0 {
		goto b
	}
h:
	eE = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eE
	eF = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eF
	Fn3806(m, b+1792, b+192, 84560, 1257344)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn3806(m, b+1888, b+176, 84576, 1257416)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aX = 4684883531145412608
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eL
	Fn3633(m, b+1792, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = e4
	a1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a2
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eN
	Fn2466(m, b+1792, b+80, b+64, b+48)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
Z:
	E = base.I32_wrap_i64(aV)
	F = base.I32_wrap_i64(aW)
	if F&-129 != 67 {
		goto aa
	}
	if E&-129 == 67 {
		goto ab
	}
aa:
	if F == E {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4607182418800017408
	goto h
ab:
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eD
	G = Fn3787(m, b+224, b+208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 2
	if G != 0 {
		goto ad
	}
	bp = float64(1)
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bp
	if G != 0 {
		goto b
	}
	goto h
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 2
	cc = base.B2i32(base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(g))
	if base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(g) {
		goto af
	}
	bo = float64(0)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bo
	if base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(g) {
		goto h
	}
	goto b
af:
	bo = float64(1)
	goto ag
ad:
	bp = float64(0)
	goto ae
}
func Fn3772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, b, h, i, j, c, k, f int32
	_ = g
	g = 0
	d = 6
	e = int32(*(*uint16)(unsafe.Add(a, _consts[231])))
	b = *(*int32)(unsafe.Add(a, _consts[232]))
	h = *(*int32)(unsafe.Add(a, _consts[233]))
	if uint32(h) <= uint32(b) {
		j = Fn3696(m, e, d)
		a = m.M
		c = j
	} else {
		*(*int32)(unsafe.Add(a, _consts[232])) = b + e
		i = *(*int32)(unsafe.Add(a, _consts[234]))
		*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(b)>>4)))) = uint8(d)
		c = b
	}
	k = *(*int32)(unsafe.Add(a, _consts[65]))
	f = c + k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	return c
}
