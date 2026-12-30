package p13

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p12"
	"unsafe"
)

func Fn79(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, by, gz, gA, bz, gB, gC, gD, gE, gF, aB, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, aC, gT, gU, gV, gW, gX, gY, gZ int64
	var aD, g0, g1, g2, g3, g4, g5, g6, bA, bB, j, bC, bD, bE, g7, g int64
	var g8, g9, ha, hb, bF, bG, hc, hd, he, hf, hg, aE, hh, hi, Q, hj int64
	var hk, bH, bI, hl, hm, bJ, hn, ho, hp, hq, bK, hr, hs, bL, bM, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, bN, hC, hD, hE, aF, hF, hG, hH int64
	var hI, aG, bO, hJ, hK, aH, bP, hL, hM, hN, hO, hP, hQ, bQ, bR, bS int64
	var bT, ag, bU, hR, hS, hT, hU, hV, hW, bV, hX, hY, bW, hZ, h0, h1 int64
	var bX, h2, h3, h4, h5, h6, bY, bZ, h7, h8, h9, ia, ib, b0, ic, id int64
	var b1, ie, ig, b2, b3, ih, ii, b4, ij, ik, il, im, in, b5, io, ip int64
	var iq, b6, ir, is, it, iu, aI, b7, b8, iv, iw, b9, ca, cb, cc, ix int64
	var iy, iz, iA, iB, iC, cd, aJ, iD, iE, iF, iG, iH, ce, iI, iJ, cf int64
	var cg, ch, iK, iL, iM, iN, iO, iP, iQ, iR, iS, ci, cj, ck, iT, iU int64
	var iV, iW, iX, cl, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ah, ja, aK, jb, jc, aL, jd, je, cm, cn, jf, jg, jh, ji, jj, aM int64
	var jk, jl, co, cp, jm, jn, jo, jp, jq, cq, cr, k, cs, ct, cu, jr int64
	var cv, cw, h, js, jt, cx, cy, l, cz, cA, cB, ju, cC, cD, i, jv int64
	var jw, ai, jx, jy, jz, jA, cE, jB, jC, jD, jE, jF, cF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, cG, jP, jQ, cH, cI, cJ, jR, jS, cK, jT int64
	var cL, aj, jU, jV, jW, jX, jY, jZ, j0, j1, cM, j2, j3, j4, j5, j6 int64
	var cN, j7, j8, j9, ka, kb, kc, kd, cO, cP, cQ, cR, ke, kf, kg, cS int64
	var kh, cT, ki, kj, kk, kl, cU, km, kn, cV, cW, ko, kp, kq, kr, ks int64
	var kt, ku, kv, kw, ak, cX, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int64
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW int64
	var kX, kY, kZ, k0, k1, k2, k3, k4, cY, cZ, k5, c0, c1, k6, c2, c3 int64
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int64
	var ln, lo, lp, lq, al, c4, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA int64
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int64
	var lR, lS, lT, lU, lV, lW, lX, lY, c5, c6, lZ, c7, c8, l5, c9, da int64
	var l6, l7, l8, l9, ma, mb, mc, md, me, am, mf, mg, mh, db, dc, dd int64
	var mi, mj, de, an, df, dg, dh, di, mk, aN, dj, dk, dl, dm, ml, aO int64
	var dn, do, mm, aP, dp, dq, mn, aQ, dr, ds, mo, aR, dt, du, dv, dw int64
	var mp, aS, dx, dy, mq, aT, dz, dA, mr, aU, dB, dC, ms, aV, dD, dE int64
	var mt, aW, dF, dG, dH, dI, mu, aX, mv, mw, mx, my, mz, mA, mB, mC int64
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS int64
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, m6, m7, m8, m9, na, nb, nc, ao, nd, ne int64
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, t, nr, ns, dS int64
	var nt, nu, aY, nv, nw, nx, dT, ap, dU, ny, nz, nA, nB, nC, nD, dV int64
	var nE, b, R, c, nF, dW, dX, dY, dZ, nG, d0, d1, d2, nH, nI, nJ int32
	var d3, d4, d5, nK, d6, d7, d8, nL, nM, nN, nO, d9, ea, eb, aZ, aq int32
	var nP, nQ, nR, S, ar, ec, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1 int32
	var n2, n3, n4, n5, ed, ee, ef, n6, eg, eh, ei, n7, n8, ej, ek, el int32
	var em, en, a0, a1, n9, oa, ob, oc, od, oe, of, og, eo, ep, eq, oh int32
	var oi, a2, oj, ok, ol, om, on, er, es, et, oo, eu, ev, ew, op, oq int32
	var ex, ey, or, ez, eA, eB, os, ot, ou, ov, ow, as, ox, eC, oy, eD int32
	var eE, oz, oA, eF, eG, oB, eH, oC, eI, eJ, oD, oE, oF, oG, oH, oI int32
	var oJ, oK, oL, oM, T, U, p, oN, oO, V, u, oP, n, eK, eL, oQ int32
	var at, W, v, oR, o, eM, eN, oS, au, eO, eP, eQ, a3, av, oT, oU int32
	var oV, X, aw, eR, oW, oX, oY, oZ, eS, eT, eU, a4, ax, o0, o1, o2 int32
	var Y, ay, eV, o3, o4, o5, o6, o7, eW, eX, eY, o8, eZ, e0, a5, e1 int32
	var o9, a6, pa, pb, pc, e2, pd, e3, e4, pe, pf, pg, e5, e6, e7, ph int32
	var e8, pi, pj, e9, pk, fa, a7, fb, pl, a8, pm, pn, po, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX int32
	var fc, fd, fe, ff, fg, fh, fi, pY, pZ, p0, p1, p2, p3, p4, p5, p6 int32
	var p7, p8, p9, qa, f, qb, az, fj, qc, qd, qe, qf, qg, qh, qi, qj int32
	var qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, a9, qv, qw, ba, qx int32
	var qy, qz int32
	var e, fk, qA, q, fl, bb, fm, bc, fn, fo, fp, w, fq, bd, fr, fs float64
	var ft, fu, x, fv, be, fw, y, fx, bf, fy, fz, fA, fB, fC, fD, fE float64
	var aA, fF, fG, fH, fI, qB, z, fJ, bg, fK, A, fL, bh, fM, B, fN float64
	var bi, fO, C, fP, bj, fQ, fR, qC, fS, fT, fU, D, fV, bk, fW, fX float64
	var bl, fY, fZ, f0, E, f1, bm, f2, F, f3, bn, f4, f5, qD, r, f6 float64
	var bo, f7, G, f8, bp, f9, ga, bq, gb, gc, gd, ge, qE, qF, qG, br float64
	var H, qH, qI, qJ, qK, qL, qM, qN, qO, I, gf, bs, gg, bt, qP, s float64
	var gh, bu, gi, qQ, bv, gj, J, gk, bw, gl, gm, gn, qR, qS, qT, gp float64
	var qU, bx, gq, qV, qW, qX, gr, gs, qY, qZ, q0, q1, q2, q3, q4, q5 float64
	var q6, q7, q8, q9, ra, rb, rc, K, L, N, O, Z, aa, ab, ac, ad float64
	var ae, af, rd, re, rf, rg, rh, ri, rj, P, rk, gt, gu, gv, gw, gx float64
	var gy float64
	_, _, _ = n3, oN, oO
	d = 0
	nE = m.G0
	b = nE - 5280
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	R = *(*int32)(unsafe.Add(a, _consts[64]))
	c = R + l1
	fk = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	by = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = by
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = fk
	if by == 1 {
		q = fk
		goto aj
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = gA
	Fn1001(m, b+5264, b+3264)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	qA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	q = qA
aj:
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	dX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
al:
	if dX&6 != 0 {
		goto am
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bz+-1) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 2
	bc = float64(0)
	fn = *(*float64)(unsafe.Add(a, uint32(l4)))
	dY = base.F64_gt(fn, bc) | base.F64_lt(fn, bc)
	if dY != 0 {
		goto ao
	}
	fo = float64(1)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = fo
	if dY == 0 {
		goto j
	}
A:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = aB
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = gG
	if 1 < uint64(aB+-1) {
		goto aq
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	fu = float64(0)
	if base.F64_gt(ft, fu)|base.F64_lt(ft, fu) == 1 {
		goto B
	}
k:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aC
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gT
	if 1 < uint64(aC+-1) {
		goto ar
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	fB = float64(0)
	if base.F64_gt(fA, fB)|base.F64_lt(fA, fB) != 1 {
		goto l
	}
C:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aD
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g0
	if 1 < uint64(aD+-1) {
		goto as
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fD = float64(0)
	if base.F64_gt(fC, fD)|base.F64_lt(fC, fD) == 1 {
		goto D
	}
E:
	bF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = bF
	bG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bG
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bF
	Fn81(m, b+5248, l1, b+2896, b+2880, b+2864)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
at:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hg
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hi
	fE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if aE != 1 {
		goto au
	}
	if base.F64_eq(fE, float64(0)) != 0 {
		goto F
	}
au:
	aA = fE
	Q = aE
G:
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hk
	Fn2612(m, b+5264, b+2848, 69792, 1160648)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bH
	Fn2612(m, b+5232, b+2832, 87824, 1160720)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = hm
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if 1 < uint64(bJ+-1) {
		goto av
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) == 1 {
		goto H
	}
e:
	n3 = base.B2i32(Q != 1)
	if Q != 1 {
		goto I
	}
	if base.F64_ne(aA, float64(2)) != 0 {
		goto I
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hB
	Fn2612(m, b+5264, b+2720, 94088, 1160792)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bN
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = hC
	if bN == 1 {
		ed = b + 5248
		goto aw
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hE
	Fn1001(m, b+5264, b+2704)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	ed = b + 5264
aw:
	z = *(*float64)(unsafe.Add(a, uint32(ed)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	ef = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ay:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if aF == 1 {
		eg = b + 5152
		goto az
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hG
	Fn1001(m, b+4576, b+2688)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	eg = b + 4576
az:
	A = *(*float64)(unsafe.Add(a, uint32(eg)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	ei = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
aB:
	if ei&ef == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 0
f:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ja
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aK
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jc
	H = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if aK != 1 {
		goto aD
	}
	if base.F64_eq(H, float64(0)) != 0 {
		goto g
	}
	if base.F64_eq(H, float64(1)) != 0 {
		goto g
	}
	if base.F64_eq(H, float64(4)) != 0 {
		goto J
	}
	if base.F64_eq(H, float64(6)) != 0 {
		goto h
	}
	if base.F64_ne(H, float64(2)) != 0 {
		goto m
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	pb = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(pb)
	*(*int64)(unsafe.Add(a, uint32(c)+2104)) = 0
	pc = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[71]))
	if e2 == pc {
		goto c
	}
	if uint32(l1) < uint32(e2) {
		goto aF
	}
	pd = *(*int32)(unsafe.Add(a, _consts[72]))
	e3 = int32(uint32(l1) >> 5)
	e4 = pd + e3&134217472 + e3&224
	jN = *(*int64)(unsafe.Add(a, uint32(e4)))
	jO = *(*int64)(unsafe.Add(a, uint32(e4)+16))
	if jN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(jO^-1) == 0 {
		goto c
	}
aF:
	pe = *(*int32)(unsafe.Add(a, _consts[73]))
	pf = 1
	*(*uint8)(unsafe.Add(a, uint32(pe+int32(uint32(l1)>>9)))) = uint8(pf)
c:
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cG == 1 {
		e5 = l3
		goto aG
	}
	jP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jQ
	Fn1001(m, b+5264, b+1456)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	e5 = b + 5264
aG:
	J = *(*float64)(unsafe.Add(a, uint32(e5)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	e7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
aI:
	if cG != 1 {
		goto n
	}
	gm = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(gm, base.F64_convert_i32_u(e7&62914560)) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cH
	gn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = gn
	if cH != 1 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_add(gn, float64(300))
	e8 = 1
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2336)))
	qR = *(*float64)(unsafe.Add(a, uint32(c)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cL
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aj
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jU
	Fn1693(m, b+5264, b+1408, b+1392)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jW
	if e8 != 0 {
		e9 = b + 5216
		goto aL
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jY
	Fn1001(m, b+5264, b+1376)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	e9 = b + 5264
aL:
	qS = *(*float64)(unsafe.Add(a, uint32(e9)))
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if jZ == 1 {
		fa = b + 5072
		goto aM
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = j1
	Fn1001(m, b+4576, b+1360)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	fa = b + 4576
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 1
	qT = *(*float64)(unsafe.Add(a, uint32(fa)))
	gp = base.F64_sub(qS, qT)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gp
	if base.F64_gt(gp, float64(10)) == 0 {
		goto n
	}
	cM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = j3
	j4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cM
	qU = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	bx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.I64_extend_i32_u(a7) & 255
	fb = 1
	if uint32(fb) < uint32((a7+-1)&255) {
		goto aN
	}
	gq = float64(0)
	a8 = base.F64_gt(bx, gq) | base.F64_lt(bx, gq) ^ 1
K:
	cN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(a8)
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j9
	Fn143(m, b+5264, l1, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cO
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cP
	cQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cQ
	cR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cR
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kf
	Fn410(m, b+3968, l1, b+1264, b+1248, b+1232)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if kg != 1 {
		goto b
	}
	qV = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	if base.F64_ne(qV, float64(0)) != 0 {
		goto b
	}
	po = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint8(po)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = gm
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	kh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cS
	qW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	qX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = qX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	cT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cT
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = kj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	if cS != 6 {
		goto aO
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kl
	Fn1507(m, b+3920, b+912)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	if 1 < uint64(cU+-1) {
		goto aP
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	gs = float64(0)
	if base.F64_gt(gr, gs)|base.F64_lt(gr, gs) == 1 {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	mB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mC
	mD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mD
	rd = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = rd
	mE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	re = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = re
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = mE
	rf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	mF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = mF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = rf
	rg = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	mG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = mG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = rg
	rh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	mH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = mH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rh
	ri = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	mI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ri
	rj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	mJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = mJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = rj
	qa = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	f = Fn2481(m, qa, 72)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	az = R + f
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = f + 16
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = fj
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mL
	Fn2575(m, f, fj, b+576)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mN
	Fn2575(m, f, 1, b+560)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mP
	Fn2575(m, f, 2, b+544)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mR
	Fn2575(m, f, 3, b+528)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mT
	Fn2575(m, f, 4, b+512)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mV
	Fn2575(m, f, 5, b+496)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mX
	Fn2575(m, f, 6, b+480)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mZ
	Fn2575(m, f, 7, b+464)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = m1
	Fn2575(m, f, 8, b+448)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = m3
	Fn2575(m, f, 9, b+432)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = m5
	Fn2575(m, f, 10, b+416)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = dJ
	dK = 4681204290360967168
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dJ
	Fn2574(m, f, 11, b+400)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	dL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dL
	dM = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dL
	Fn2574(m, f, 12, b+384)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	dN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dN
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dN
	Fn2574(m, f, 13, b+368)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 14
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dP
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = base.F64_convert_i32_u(f)
	dQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = dQ
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dR
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dP
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = m8
	Fn1138(m, b+5264, b+352, b+336, b+320)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = na
aQ:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = nc
aR:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ao
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ni
	Fn1689(m, b+5264, b+304, b+288, b+272, b+256)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nk
	qs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if qs == 0 {
		goto aS
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = no
	Fn1531(m, b+5264, b+240, 90544, b+224, 1161512, 1)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nq
b:
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nD
	Fn699(m, b+5264, l1, b+160)
	a = m.M
	qz = m.ExcPending
	if qz == 0 {
		dV = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
		*(*int64)(unsafe.Add(a, uint32(l0))) = dV
		m.G0 = b + 5280
		return
	}
a:
	return
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		dW = 0
		goto aT
	}
	fl = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), fl)), q)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto aU
	}
	fm = bb
aV:
	dW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fm))
aT:
	dX = dW
	goto al
aU:
	fm = base.F64_add(bb, fl)
	goto aV
am:
	d9 = 72
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea<<1)+uint32(_consts[91]))))
	aZ = ea * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[92])))
	nP = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[93])))
	if uint32(nP) <= uint32(aq) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[92]))) = aq + eb
	nQ = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(nQ+int32(uint32(aq)>>4)))) = uint8(d9)
	S = aq
aX:
	ar = R + S
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = S + 16
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = ec
	bA = 4644460261028134912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bA
	Fn2574(m, S, ec, b+3248)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = j
	bC = 4644460261028134912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = j
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(S)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bE
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = g7
	Fn776(m, b+5216, b+3232, b+3216, b+3200, b+3184)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = g
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = g9
	Fn984(m, b+4640, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hb
	Fn2499(m, b+3104)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gD == 1 {
		d0 = l3
		goto aY
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gF
	Fn1001(m, b+5264, b+3072)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	d0 = b + 5264
aY:
	w = *(*float64)(unsafe.Add(a, uint32(d0)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	d2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 2
	if d2&127 != 0 {
		goto a1
	}
	fs = float64(1)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = fs
	goto A
an:
	if bz != 0 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4607182418800017408
	goto j
ao:
	fo = bc
	goto ap
a3:
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gC
	dZ = Fn2487(m, b+3088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 2
	if dZ != 0 {
		goto a4
	}
	fp = float64(1)
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = fp
	if dZ != 0 {
		goto A
	}
	goto j
a4:
	fp = float64(0)
	goto a5
aZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		d1 = 0
		goto a6
	}
	fq = float64(4.294967296e+09)
	bd = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), fq)), w)
	if base.F64_lt(bd, float64(0)) != 0 {
		goto a7
	}
	fr = bd
a8:
	d1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fr))
a6:
	d2 = d1
	goto a0
a7:
	fr = base.F64_add(bd, fq)
	goto a8
a1:
	fs = float64(0)
	goto a2
B:
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gM
	Fn2612(m, b+5184, b+3040, 90736, 1160576)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if gN == 1 {
		d3 = b + 5216
		goto a9
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gP
	Fn1001(m, b+5264, b+3024)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	d3 = b + 5264
a9:
	x = *(*float64)(unsafe.Add(a, uint32(d3)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	d5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bb:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gQ == 1 {
		d6 = b + 5184
		goto bc
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gS
	Fn1001(m, b+4576, b+3008)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	d6 = b + 4576
bc:
	y = *(*float64)(unsafe.Add(a, uint32(d6)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	d8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	if d8&d5 != 0 {
		goto bf
	}
	fz = float64(1)
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = fz
	goto k
aq:
	if aB == 0 {
		goto k
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gI
	nH = Fn2487(m, b+3056)
	a = m.M
	if nH == 0 {
		goto k
	}
	goto B
ba:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		d4 = 0
		goto bh
	}
	fv = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), fv)), x)
	if base.F64_lt(be, float64(0)) != 0 {
		goto bi
	}
	fw = be
bj:
	d4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fw))
bh:
	d5 = d4
	goto bb
bi:
	fw = base.F64_add(be, fv)
	goto bj
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		d7 = 0
		goto bk
	}
	fx = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), fx)), y)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto bl
	}
	fy = bf
bm:
	d7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fy))
bk:
	d8 = d7
	goto be
bl:
	fy = base.F64_add(bf, fx)
	goto bm
bf:
	fz = float64(0)
	goto bg
l:
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gZ
	Fn71(m, b+5216, b+2976, b+2960)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto C
ar:
	if aC == 0 {
		goto l
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gV
	nL = Fn2487(m, b+2992)
	a = m.M
	if nL != 0 {
		goto C
	}
	goto l
D:
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = g6
	Fn80(m, b+5248, l1, b+2928, b+2912)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	goto at
as:
	if aD == 0 {
		goto E
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = g2
	nN = Fn2487(m, b+2944)
	a = m.M
	if nN == 0 {
		goto E
	}
	goto D
aW:
	nR = Fn2503(m, eb, d9)
	a = m.M
	S = nR
	goto aX
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))))
	rk = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = base.I64_extend_i32_u(a9) & 255
	if 1 < uint32((a9+-1)&255) {
		goto bn
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	gu = float64(0)
	if base.F64_gt(gt, gu)|base.F64_lt(gt, gu) == 1 {
		goto N
	}
o:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aY
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nv
	if 1 < uint64(aY+-1) {
		goto bo
	}
	gx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	gy = float64(0)
	if base.F64_gt(gx, gy)|base.F64_lt(gx, gy) == 1 {
		goto p
	}
	goto b
i:
	if t != 1 {
		aA = P
		Q = t
		goto G
	}
	if base.F64_ne(P, float64(0)) != 0 {
		aA = P
		Q = t
		goto G
	}
	goto F
H:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hq
	Fn276(m, b+4512, l1, b+2800)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if 1 < uint64(bK+-1) {
		goto bp
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) == 1 {
		goto e
	}
O:
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bM
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bL
	Fn81(m, b+5168, l1, b+2768, b+2752, b+2736)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 0
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	qB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	P = qB
	t = hx
	goto i
av:
	if bJ == 0 {
		goto e
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ho
	nZ = Fn2487(m, b+2816)
	a = m.M
	if nZ == 0 {
		goto e
	}
	goto H
bp:
	if bK == 0 {
		goto O
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hs
	n1 = Fn2487(m, b+2784)
	a = m.M
	if n1 != 0 {
		goto e
	}
	goto O
q:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i9
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 0
	br = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if ah != 1 {
		P = br
		t = ah
		goto i
	}
	if base.F64_ne(br, float64(2)) != 0 {
		P = br
		t = ah
		goto i
	}
	goto f
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	bq = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(c)+2104)) = fS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.I64_extend_i32_u(as) & 255
	if uint32(a1&255) < 3 {
		goto r
	}
	ox = 0
	eC = *(*int32)(unsafe.Add(a, _consts[71]))
	if eC == ox {
		goto r
	}
	if uint32(l1) < uint32(eC) {
		goto bq
	}
	oy = *(*int32)(unsafe.Add(a, _consts[72]))
	eD = int32(uint32(l1) >> 5)
	eE = oy + eD&134217472 + eD&224
	iB = *(*int64)(unsafe.Add(a, uint32(eE)))
	iC = *(*int64)(unsafe.Add(a, uint32(eE)+16))
	if iB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(iC^-1) == 0 {
		goto r
	}
bq:
	oz = *(*int32)(unsafe.Add(a, _consts[73]))
	oA = 1
	*(*uint8)(unsafe.Add(a, uint32(oz+int32(uint32(l1)>>9)))) = uint8(oA)
r:
	if as&255 == 7 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 4607182418800017408
bs:
	cd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cd
	gc = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	if aJ != 7 {
		goto P
	}
	if base.I32_trunc_sat_f64_u(gc) != 0 {
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(c)+2104)) = bq
	eG = b + 5152
	if uint32(as&255) < 3 {
		T = eG
		goto s
	}
	oB = 0
	eH = *(*int32)(unsafe.Add(a, _consts[71]))
	if eH == oB {
		goto Q
	}
	if uint32(l1) < uint32(eH) {
		goto bt
	}
	oC = *(*int32)(unsafe.Add(a, _consts[72]))
	eI = int32(uint32(l1) >> 5)
	eJ = oC + eI&134217472 + eI&224
	iD = *(*int64)(unsafe.Add(a, uint32(eJ)))
	iE = *(*int64)(unsafe.Add(a, uint32(eJ)+16))
	if iD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(iE^-1) == 0 {
		goto Q
	}
bt:
	oD = *(*int32)(unsafe.Add(a, _consts[73]))
	oE = 1
	*(*uint8)(unsafe.Add(a, uint32(oD+int32(uint32(l1)>>9)))) = uint8(oE)
Q:
	T = eG
s:
	i7 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i8
	goto q
bu:
	Fn2501(m, 42, 67560)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn2501(m, 42, 67560)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if Q != 1 {
		goto f
	}
	if base.F64_ne(aA, float64(1)) != 0 {
		goto f
	}
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = b7
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = b8
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b7
	Fn82(m, b+5264, l1, b+1888, b+1872)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ca
	cb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = cb
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cc
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cc
	Fn143(m, b+5264, l1, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	goto b
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		ee = 0
		goto bw
	}
	fJ = float64(4.294967296e+09)
	bg = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), fJ)), z)
	if base.F64_lt(bg, float64(0)) != 0 {
		goto bx
	}
	fK = bg
by:
	ee = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fK))
bw:
	ef = ee
	goto ay
bx:
	fK = base.F64_add(bg, fJ)
	goto by
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		eh = 0
		goto bz
	}
	fL = float64(4.294967296e+09)
	bh = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), fL)), A)
	if base.F64_lt(bh, float64(0)) != 0 {
		goto bA
	}
	fM = bh
bB:
	eh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fM))
bz:
	ei = eh
	goto aB
bA:
	fM = base.F64_add(bh, fL)
	goto bB
aC:
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hI
	Fn2612(m, b+5264, b+2672, 87720, 1160864)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = aG
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aG
	if aG == 1 {
		ej = b + 5216
		goto bC
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hK
	Fn1001(m, b+5264, b+2656)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	ej = b + 5264
bC:
	B = *(*float64)(unsafe.Add(a, uint32(ej)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	el = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 1
	em = el & -536870913
	C = base.F64_convert_i32_s(em)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = C
	if em != 0 {
		a0 = b + 5136
		goto bF
	}
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) != 0 {
		goto bG
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		en = 0
		goto bH
	}
	fP = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), fP)), C)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto bI
	}
	fQ = bj
bJ:
	en = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fQ))
bH:
	if en&536870912 != 0 {
		fR = float64(5.36870912e+08)
		goto bK
	}
bG:
	fR = float64(0)
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fR
	a0 = b + 5120
bF:
	aH = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aH
	if aH != 1 {
		goto bL
	}
	qC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_eq(qC, float64(0)) != 0 {
		goto f
	}
bL:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = hO
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3392)))
	fS = *(*float64)(unsafe.Add(a, uint32(c)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.I64_extend_i32_u(a1) & 255
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hQ
	Fn2612(m, b+5264, b+2640, 69792, 1160936)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bQ
	Fn2612(m, b+5264, b+2624, 87936, 1161008)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bS
	Fn2612(m, b+5216, b+2608, 94072, 1161080)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ag
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ag
	if 1 < uint64(ag+-1) {
		goto bM
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fU = float64(0)
	if base.F64_gt(fT, fU)|base.F64_lt(fT, fU) == 1 {
		goto R
	}
t:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bY
	bZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = bZ
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bZ
	Fn81(m, b+5264, l1, b+2464, b+2448, b+2432)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ib
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = b0
	if b0 != 1 {
		goto bN
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.F64_ne(fX, float64(2))&base.F64_ne(fX, float64(6)) == 0 {
		goto q
	}
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))))
	bl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.I64_extend_i32_u(a2) & 255
	if 1 < uint32((a2+-1)&255) {
		goto bO
	}
	fY = float64(0)
	if base.F64_gt(bl, fY)|base.F64_lt(bl, fY) == 1 {
		goto S
	}
	goto d
bD:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		ek = 0
		goto bP
	}
	fN = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), fN)), B)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto bQ
	}
	fO = bi
bR:
	ek = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fO))
bP:
	el = ek
	goto bE
bQ:
	fO = base.F64_add(bi, fN)
	goto bR
bI:
	fQ = base.F64_add(bj, fP)
	goto bJ
R:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hW
	Fn82(m, b+5232, l1, b+2576, b+2560)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if oe == 0 {
		goto bv
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = bV
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hY
	bW = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bV
	Fn1139(m, b+5120, b+2544, b+2528, -1554927784)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if hZ == 1 {
		eo = b + 5120
		goto bS
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h1
	Fn1001(m, b+4576, b+2512)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	eo = b + 4576
bS:
	D = *(*float64)(unsafe.Add(a, uint32(eo)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto bT
	}
	eq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
bU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_s(eq | 256)
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bX
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bX
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = h4
	Fn1531(m, b+5264, b+2496, 32800, b+2480, 1161152, 1)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h6
	goto t
bM:
	if ag == 0 {
		goto t
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hS
	oc = Fn2487(m, b+2592)
	a = m.M
	if oc == 0 {
		goto t
	}
	goto R
bT:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		ep = 0
		goto bV
	}
	fV = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), fV)), D)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto bW
	}
	fW = bk
bX:
	ep = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fW))
bV:
	eq = ep
	goto bU
bW:
	fW = base.F64_add(bk, fV)
	goto bX
S:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if 1 < uint64(b1+-1) {
		goto bY
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	f0 = float64(0)
	if base.F64_gt(fZ, f0)|base.F64_lt(fZ, f0) == 1 {
		goto d
	}
T:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if ol == 0 {
		goto bu
	}
	b2 = 4681202091337711616
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = b3
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b3
	Fn1139(m, b+5264, b+2384, b+2368, 118560404)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b4
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ij
	if b4 == 1 {
		er = b + 5120
		goto bZ
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = il
	Fn1001(m, b+4576, b+2352)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	er = b + 4576
bZ:
	E = *(*float64)(unsafe.Add(a, uint32(er)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto b0
	}
	et = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
b1:
	if aF == 1 {
		eu = b + 5152
		goto b2
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = in
	Fn1001(m, b+4400, b+2336)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	eu = b + 4400
b2:
	F = *(*float64)(unsafe.Add(a, uint32(eu)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto b3
	}
	ew = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
b4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_s(ew | et)
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = b5
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b5
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iq
	Fn1531(m, b+5264, b+2320, 94088, b+2304, 1161224, 1)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = b6
	f5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f5
	if b6 == 1 {
		r = f5
		goto b5
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = is
	Fn1001(m, b+5264, b+2288)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	qD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	r = qD
b5:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto b6
	}
	ey = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
b7:
	if aF == 1 {
		ez = b + 5152
		goto b8
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = iu
	Fn1001(m, b+4576, b+2272)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	ez = b + 4576
b8:
	G = *(*float64)(unsafe.Add(a, uint32(ez)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto b9
	}
	eB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
ca:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aI
	ga = base.F64_convert_i32_s(eB | ey)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ga
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = uint8(os)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4616189618054758400
	P = float64(4)
	t = aI
	goto i
bO:
	if a2&255 == 0 {
		goto d
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = id
	oj = Fn2487(m, b+2416)
	a = m.M
	if oj == 0 {
		goto d
	}
	goto S
bY:
	if b1 == 0 {
		goto T
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ig
	ok = Fn2487(m, b+2400)
	a = m.M
	if ok != 0 {
		goto d
	}
	goto T
b0:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		es = 0
		goto cb
	}
	f1 = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), f1)), E)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto cc
	}
	f2 = bm
cd:
	es = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f2))
cb:
	et = es
	goto b1
cc:
	f2 = base.F64_add(bm, f1)
	goto cd
b3:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		ev = 0
		goto ce
	}
	f3 = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), f3)), F)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto cf
	}
	f4 = bn
cg:
	ev = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f4))
ce:
	ew = ev
	goto b4
cf:
	f4 = base.F64_add(bn, f3)
	goto cg
b6:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		ex = 0
		goto ch
	}
	f6 = float64(4.294967296e+09)
	bo = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), f6)), r)
	if base.F64_lt(bo, float64(0)) != 0 {
		goto ci
	}
	f7 = bo
cj:
	ex = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f7))
ch:
	ey = ex
	goto b7
ci:
	f7 = base.F64_add(bo, f6)
	goto cj
b9:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		eA = 0
		goto ck
	}
	f8 = float64(4.294967296e+09)
	bp = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), f8)), G)
	if base.F64_lt(bp, float64(0)) != 0 {
		goto cl
	}
	f9 = bp
cm:
	eA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f9))
ck:
	eB = eA
	goto ca
cl:
	f9 = base.F64_add(bp, f8)
	goto cm
br:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 2
	eF = base.I32_trunc_sat_f64_u(bq)
	if eF != 0 {
		goto cn
	}
	gb = float64(0)
co:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = gb
	if eF == 0 {
		goto q
	}
	goto bs
cn:
	gb = float64(1)
	goto co
P:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aJ
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iF
	Fn2612(m, b+5072, b+2256, 68512, 1161296)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if oG != 6 {
		goto cp
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iH
	Fn1507(m, b+4384, b+2160)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if 1 < uint64(ce+-1) {
		goto cq
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	ge = float64(0)
	if base.F64_gt(gd, ge)|base.F64_lt(gd, ge) == 1 {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	qG = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cl
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cl
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i2
	Fn1565(m, b+5264, b+2048, b+2032, b+2016)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = i4
cr:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = i6
	T = b + 5056
	goto s
cp:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iS
	Fn2612(m, b+4992, b+2240, 7544, 1469528)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	qF = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = e
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cj
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ci
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ck
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iX
	Fn1689(m, b+5056, b+2224, b+2208, b+2192, b+2176)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	T = b + 5056
	goto s
U:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cf
	Fn2612(m, b+5008, b+2128, 7544, 1161368)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 37
	qE = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = qE
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ch
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ch
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iQ
	Fn1689(m, b+5040, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	goto cr
cq:
	if ce == 0 {
		goto V
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iJ
	oH = Fn2487(m, b+2144)
	a = m.M
	if oH == 0 {
		goto V
	}
	goto U
h:
	cE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = jC
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cE
	qQ = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = qQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	bv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.I64_extend_i32_u(a5) & 255
	e1 = 1
	if uint32(e1) < uint32((a5+-1)&255) {
		goto cs
	}
	gj = float64(0)
	a6 = base.F64_gt(bv, gj) | base.F64_lt(bv, gj) ^ 1
W:
	cF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(a6)
	jG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cF
	Fn143(m, b+5264, l1, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	goto b
J:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ai == 1 {
		eW = l3
		goto ct
	}
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jy
	Fn1001(m, b+5264, b+1568)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	eW = b + 5264
ct:
	I = *(*float64)(unsafe.Add(a, uint32(eW)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto cu
	}
	eY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
cv:
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	if ai != 1 {
		goto cw
	}
	if base.F64_eq(bt, base.F64_convert_i32_u(eY&4194048)) != 0 {
		goto h
	}
cw:
	if ai == 1 {
		s = bt
		goto cx
	}
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jA
	Fn1001(m, b+5264, b+1552)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	qP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	s = qP
cx:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto cy
	}
	e0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
cz:
	if ai != 1 {
		goto c
	}
	if base.F64_ne(bt, base.F64_convert_i32_u(e0&62914560)) != 0 {
		goto c
	}
	goto h
g:
	eS = 72
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(eT<<1)+uint32(_consts[91]))))
	a4 = eT * 12
	ax = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[92])))
	o0 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[93])))
	if uint32(o0) <= uint32(ax) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[92]))) = ax + eU
	o1 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(o1+int32(uint32(ax)>>4)))) = uint8(eS)
	Y = ax
cB:
	ay = R + Y
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Y + 16
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = eV
	cx = 4644776920376934400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = cx
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	Fn2574(m, Y, eV, b+144)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = l
	cz = 4644776920376934400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = base.F64_convert_i32_u(Y)
	cB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ju
	Fn776(m, b+5264, b+128, b+112, b+96, b+80)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cD
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn984(m, b+4208, b+64, b+48, b+32, b+16)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b))) = jw
	Fn2499(m, b)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = aL
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = je
	cm = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aL
	V = b + 1792
	u = b + 1776
	oP = m.G0
	n = oP - 32
	m.G0 = n
	cn = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if cn != aL {
		goto cC
	}
	jf = *(*int64)(unsafe.Add(a, uint32(u)+8))
	qH = *(*float64)(unsafe.Add(a, uint32(V)))
	qI = *(*float64)(unsafe.Add(a, uint32(u)))
	at = base.B2i32(jf == 1) & base.F64_eq(qH, qI)
u:
	m.G0 = n + 32
	if at != 0 {
		goto c
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = aM
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jl
	co = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aM
	W = b + 1760
	v = b + 1744
	oR = m.G0
	o = oR - 32
	m.G0 = o
	cp = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if cp != aM {
		goto cD
	}
	jm = *(*int64)(unsafe.Add(a, uint32(v)+8))
	qL = *(*float64)(unsafe.Add(a, uint32(W)))
	qM = *(*float64)(unsafe.Add(a, uint32(v)))
	au = base.B2i32(jm == 1) & base.F64_eq(qL, qM)
v:
	m.G0 = o + 32
	if au != 0 {
		goto c
	}
	eO = 72
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(eP<<1)+uint32(_consts[91]))))
	a3 = eP * 12
	av = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[92])))
	oT = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[93])))
	if uint32(oT) <= uint32(av) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[92]))) = av + eQ
	oU = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(oU+int32(uint32(av)>>4)))) = uint8(eO)
	X = av
cF:
	aw = R + X
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = X + 16
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = eR
	cq = 4644495445400223744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = cq
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cq
	Fn2574(m, X, eR, b+1728)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = k
	cs = 4644495445400223744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = cs
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(X)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cu
	jr = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jr
	Fn776(m, b+5264, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cw
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h
	Fn984(m, b+4064, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jt
	Fn2499(m, b+1584)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	U = base.I32_trunc_sat_f64_u(H)
	p = base.I32_wrap_i64(aK)
	oN = base.B2i32(p != 1)
	if p != 1 {
		goto cG
	}
	if U == 0 {
		goto g
	}
cG:
	if p != 1 {
		goto cH
	}
	if U == 1 {
		goto g
	}
cH:
	oO = base.B2i32(p != 1)
	if p != 1 {
		goto cI
	}
	if U == 4 {
		goto J
	}
cI:
	if p != 1 {
		goto cJ
	}
	if U == 6 {
		goto h
	}
cJ:
	if p != 1 {
		goto m
	}
	if U == 2 {
		goto aE
	}
	goto m
cC:
	eK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eL = base.I32_wrap_i64(cn)
	if eL&-129 != 67 {
		goto cK
	}
	if eK&-129 == 67 {
		jg = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = jg
		jh = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = jh
		ji = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(n))) = ji
		jj = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = jj
		oQ = Fn2594(m, n+16, n)
		a = m.M
		at = oQ
		goto u
	}
cK:
	if eL != eK {
		at = 0
		goto u
	}
	qJ = *(*float64)(unsafe.Add(a, uint32(V)))
	qK = *(*float64)(unsafe.Add(a, uint32(u)))
	at = base.B2i32(base.I32_trunc_sat_f64_u(qJ) == base.I32_trunc_sat_f64_u(qK))
	goto u
cD:
	eM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eN = base.I32_wrap_i64(cp)
	if eN&-129 != 67 {
		goto cL
	}
	if eM&-129 == 67 {
		jn = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = jn
		jo = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = jo
		jp = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(o))) = jp
		jq = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = jq
		oS = Fn2594(m, o+16, o)
		a = m.M
		au = oS
		goto v
	}
cL:
	if eN != eM {
		au = 0
		goto v
	}
	qN = *(*float64)(unsafe.Add(a, uint32(W)))
	qO = *(*float64)(unsafe.Add(a, uint32(v)))
	au = base.B2i32(base.I32_trunc_sat_f64_u(qN) == base.I32_trunc_sat_f64_u(qO))
	goto v
cE:
	oV = Fn2503(m, eQ, eO)
	a = m.M
	X = oV
	goto cF
cA:
	o2 = Fn2503(m, eU, eS)
	a = m.M
	Y = o2
	goto cB
cu:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		eX = 0
		goto cM
	}
	gf = float64(4.294967296e+09)
	bs = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), gf)), I)
	if base.F64_lt(bs, float64(0)) != 0 {
		goto cN
	}
	gg = bs
cO:
	eX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gg))
cM:
	eY = eX
	goto cv
cN:
	gg = base.F64_add(bs, gf)
	goto cO
cy:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		eZ = 0
		goto cP
	}
	gh = float64(4.294967296e+09)
	bu = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), gh)), s)
	if base.F64_lt(bu, float64(0)) != 0 {
		goto cQ
	}
	gi = bu
cR:
	eZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gi))
cP:
	e0 = eZ
	goto cz
cQ:
	gi = base.F64_add(bu, gh)
	goto cR
cs:
	if a5&255 == 0 {
		a6 = e1
		goto W
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jF
	o9 = Fn2487(m, b+1536)
	a = m.M
	a6 = base.B2i32(o9 == 0)
	goto W
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		e6 = 0
		goto cS
	}
	gk = float64(4.294967296e+09)
	bw = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), gk)), J)
	if base.F64_lt(bw, float64(0)) != 0 {
		goto cT
	}
	gl = bw
cU:
	e6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gl))
cS:
	e7 = e6
	goto aI
cT:
	gl = base.F64_add(bw, gk)
	goto cU
n:
	am = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = am
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	mf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = am
	rc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	mg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = mf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = rc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	K = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	db = base.I64_extend_i32_u(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = am
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e
	dc = base.I64_extend_i32_u(fd)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = am
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	N = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = N
	dd = base.I64_extend_i32_u(fe)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = dd
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mj
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	O = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = O
	de = base.I64_extend_i32_u(ff)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = de
	Z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	aa = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	ab = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = an
	ac = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	dg = df + -1
	if 3 < uint64(dg) {
		goto w
	}
	switch base.I32_wrap_i64(dg) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto cV
	}
	dh = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(dh) {
		goto cW
	}
	di = dh
cX:
	aN = di
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aN
	ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	dk = dj + -1
	if 3 < uint64(dk) {
		goto x
	}
	switch base.I32_wrap_i64(dk) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto cY
	}
	dl = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(dl) {
		goto cZ
	}
	dm = dl
c0:
	aO = dm
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aO
	switch fc + -1 {
	case 0:
		goto c1
	default:
	case 3:
		goto c2
	}
c3:
	aP = db<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aP
	switch fd + -1 {
	case 0:
		goto c4
	default:
	case 3:
		goto c5
	}
c6:
	aQ = dc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aQ
	switch fe + -1 {
	case 0:
		goto c7
	default:
	case 3:
		goto c8
	}
c9:
	aR = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aR
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	du = dt + -1
	if 3 < uint64(du) {
		goto y
	}
	switch base.I32_wrap_i64(du) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto da
	}
	dv = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(dv) {
		goto db
	}
	dw = dv
dc:
	aS = dw
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aS
	switch ff + -1 {
	case 0:
		goto dd
	default:
	case 3:
		goto de
	}
df:
	aT = de<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aT
	switch fg + -1 {
	case 0:
		goto dg
	default:
	case 3:
		goto dh
	}
di:
	aU = base.I64_extend_i32_u(fg)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aU
	switch fh + -1 {
	case 0:
		goto dj
	default:
	case 3:
		goto dk
	}
dl:
	aV = base.I64_extend_i32_u(fh)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
af:
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aV
	switch fi + -1 {
	case 0:
		goto dm
	default:
	case 3:
		goto dn
	}
do:
	aW = base.I64_extend_i32_u(fi)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aW
	af = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	dG = dF + -1
	if 3 < uint64(dG) {
		goto z
	}
	switch base.I32_wrap_i64(dG) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto dp
	}
	dH = base.I64_reinterpret_f64(af)
	if 18444492273895866367 < uint64(dH) {
		goto dq
	}
	dI = dH
dr:
	aX = dI
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aX
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mA
	Fn1718(m, b+5264, b+208, b+192, b+176, 14, b+3280)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	goto b
aJ:
	cI = 4643985272004935680
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cI
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cJ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cJ
	Fn1501(m, b+5264, b+1440, b+1424)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cK
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jT
	e8 = base.B2i32(cK == 1)
	goto aK
aN:
	if a7&255 == 0 {
		a8 = fb
		goto K
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = j6
	pl = Fn2487(m, b+1344)
	a = m.M
	a8 = base.B2i32(pl == 0)
	goto K
aO:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = lh
	Fn2612(m, b+5264, b+1216, 69336, 1469600)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lj
	lk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = lk
	q5 = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = q5
	ll = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ll
	q6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = q6
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = lm
	q7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = q7
	q8 = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ln
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q8
	q9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	lo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = lo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = q9
	ra = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	lp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = lp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ra
	rb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	lq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = lq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = rb
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = al
	c4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = al
	lr = Fn2480(m, b+1200)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = lt
	lu = Fn2480(m, b+1184)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lw
	lx = Fn2480(m, b+1168)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lz
	lA = Fn2480(m, b+1152)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lC
	lD = Fn2480(m, b+1136)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lF
	lG = Fn2480(m, b+1120)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lI
	lJ = Fn2480(m, b+1104)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lL
	lM = Fn2480(m, b+1088)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lO
	lP = Fn2480(m, b+1072)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lR
	lS = Fn2480(m, b+1056)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lU
	lV = Fn2480(m, b+1040)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lX
	lY = Fn2480(m, b+1024)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = lY
	c5 = 4681204290360967168
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c5
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c6
	lZ = Fn2480(m, b+1008)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lZ
	c7 = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c7
	c8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c8
	l5 = Fn2480(m, b+992)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = l5
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c9
	da = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = da
	l6 = Fn2480(m, b+976)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mc
	Fn1718(m, b+5264, b+960, b+944, b+928, 15, b+3504)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = me
	goto aR
L:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cV
	Fn2612(m, b+5024, b+880, 69336, 1161440)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = kp
	kq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = kq
	qY = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = qY
	kr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = kr
	qZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qZ
	q0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q0
	ks = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ks
	q1 = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	kt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = kt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = q1
	q2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	ku = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ku
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = q2
	q3 = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = kv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = q3
	q4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	kw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = kw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = q4
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	cX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ak
	kx = Fn2480(m, b+864)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kz
	kA = Fn2480(m, b+848)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kC
	kD = Fn2480(m, b+832)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kF
	kG = Fn2480(m, b+816)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kI
	kJ = Fn2480(m, b+800)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kL
	kM = Fn2480(m, b+784)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kO
	kP = Fn2480(m, b+768)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kR
	kS = Fn2480(m, b+752)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kU
	kV = Fn2480(m, b+736)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kX
	kY = Fn2480(m, b+720)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k0
	k1 = Fn2480(m, b+704)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k3
	k4 = Fn2480(m, b+688)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = k4
	cY = 4681204290360967168
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cY
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cZ
	k5 = Fn2480(m, b+672)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = k5
	c0 = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c0
	c1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c1
	k6 = Fn2480(m, b+656)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = k6
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c2
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c3
	k7 = Fn2480(m, b+640)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ld
	Fn1718(m, b+5264, b+624, b+608, b+592, 15, b+3784)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lf
	goto aQ
aP:
	if cU == 0 {
		goto M
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kn
	pp = Fn2487(m, b+896)
	a = m.M
	if pp == 0 {
		goto M
	}
	goto L
w:
	aN = df<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto X
cV:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto ds
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto w
	}
ds:
	mk = Fn2603(m, ac)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	aN = mk
	goto X
cW:
	di = 9221120237041090560
	goto cX
x:
	aO = dj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto Y
cY:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto dt
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto x
	}
dt:
	ml = Fn2603(m, ad)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	aO = ml
	goto Y
cZ:
	dm = 9221120237041090560
	goto c0
c2:
	if base.F64_ge(K, float64(0)) == 0 {
		goto du
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto c3
	}
du:
	mm = Fn2603(m, K)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	aP = mm
	goto Z
c1:
	dn = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(dn) {
		goto dv
	}
	do = dn
dw:
	aP = do
	goto Z
dv:
	do = 9221120237041090560
	goto dw
c5:
	if base.F64_ge(L, float64(0)) == 0 {
		goto dx
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto c6
	}
dx:
	mn = Fn2603(m, L)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	aQ = mn
	goto aa
c4:
	dp = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(dp) {
		goto dy
	}
	dq = dp
dz:
	aQ = dq
	goto aa
dy:
	dq = 9221120237041090560
	goto dz
c8:
	if base.F64_ge(N, float64(0)) == 0 {
		goto dA
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto c9
	}
dA:
	mo = Fn2603(m, N)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	aR = mo
	goto ab
c7:
	dr = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(dr) {
		goto dB
	}
	ds = dr
dC:
	aR = ds
	goto ab
dB:
	ds = 9221120237041090560
	goto dC
y:
	aS = dt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	goto ac
da:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto dD
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto y
	}
dD:
	mp = Fn2603(m, ae)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	aS = mp
	goto ac
db:
	dw = 9221120237041090560
	goto dc
de:
	if base.F64_ge(O, float64(0)) == 0 {
		goto dE
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto df
	}
dE:
	mq = Fn2603(m, O)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	aT = mq
	goto ad
dd:
	dx = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(dx) {
		goto dF
	}
	dy = dx
dG:
	aT = dy
	goto ad
dF:
	dy = 9221120237041090560
	goto dG
dh:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto dH
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto di
	}
dH:
	mr = Fn2603(m, Z)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	aU = mr
	goto ae
dg:
	dz = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(dz) {
		goto dI
	}
	dA = dz
dJ:
	aU = dA
	goto ae
dI:
	dA = 9221120237041090560
	goto dJ
dk:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto dK
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto dl
	}
dK:
	ms = Fn2603(m, aa)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	aV = ms
	goto af
dj:
	dB = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(dB) {
		goto dL
	}
	dC = dB
dM:
	aV = dC
	goto af
dL:
	dC = 9221120237041090560
	goto dM
dn:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto dN
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto do
	}
dN:
	mt = Fn2603(m, ab)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	aW = mt
	goto ag
dm:
	dD = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(dD) {
		goto dO
	}
	dE = dD
dP:
	aW = dE
	goto ag
dO:
	dE = 9221120237041090560
	goto dP
z:
	aX = dF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
	goto ah
dp:
	if base.F64_ge(af, float64(0)) == 0 {
		goto dQ
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		goto z
	}
dQ:
	mu = Fn2603(m, af)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	aX = mu
	goto ah
dq:
	dI = 9221120237041090560
	goto dr
aS:
	Fn2501(m, 42, 67560)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if 1 < uint64(dS+-1) {
		goto dR
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	gw = float64(0)
	ba = base.F64_gt(gv, gw) | base.F64_lt(gv, gw) ^ 1
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(ba)
	goto o
bn:
	if a9&255 == 0 {
		goto o
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ns
	qv = Fn2487(m, b+2000)
	a = m.M
	if qv == 0 {
		goto o
	}
	goto N
dR:
	if base.B2i32(dS == 0) != 0 {
		ba = 1
		goto ai
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = nu
	qw = Fn2487(m, b+1984)
	a = m.M
	ba = base.B2i32(qw == 0)
	goto ai
p:
	dT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = dT
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ap
	dU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = dU
	ny = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dU
	Fn143(m, b+5264, l1, b+1952, b+1936, b+1920, b+1904)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto b
bo:
	if aY == 0 {
		goto b
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = nx
	qx = Fn2487(m, b+1968)
	a = m.M
	if qx == 0 {
		goto b
	}
	goto p
	goto p
}
func Fn146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var C, dK, b, bF, f, e, g, h, i, n, o, s, t, u, v, x int32
	var y, B, E, I, O, at, au, ac, aU, aQ, a6, bG, dL, dM, j, dN int32
	var bH, bc, k, bI, l, dO, bJ, bd, bK, p, bL, dP, c, dQ, q, dR int32
	var be, bM, r, dS, dT, dU, bN, dV, bO, bP, dW, dX, bQ, dY, bR, bf int32
	var w, bS, dZ, d0, d1, bT, d2, bU, d3, bV, d4, bW, bX, d5, d6, bg int32
	var d7, d8, bY, bh, bZ, A, d9, ea, eb, b0, bi, b1, aV, aR, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, F, eo, G, H, ep, eq int32
	var er, b2, bj, J, b3, b4, es, et, b5, bk, b6, L, P, Q, eu, ev int32
	var ew, av, aw, ex, ey, ez, a7, a3, a4, eA, bl, b7, bm, b8, eB, b9 int32
	var ca, cb, eC, eD, cc, bn, bo, a5, cd, eE, eF, ce, eG, cf, eH, cg int32
	var ch, R, ad, S, T, U, V, W, X, Y, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, Z, ap, aa, bp, eI, eJ, eK, eL, ci, eM, cj int32
	var ck, eN, eO, eP, eQ, eR, eS, eT, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aq, ar, aI, aJ, aK, aL, z, as, aM, ab, aN, aO, cl int32
	var bq, eU, eV, eW, eX, cm, eY, cn, co, eZ, e0, e1, e2, e3, e4, cp int32
	var cq, br, cr, cs, e5, bs, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var aP, aW, ct, bt, cu, aX, cv, bu, cw, cx, d, cy, fu, aS, cz, bv float64
	var cA, aY, cB, bw, cC, fv, fw, cD, cE, cF, aZ, cG, bx, cH, a0, cI float64
	var by, cJ, fx, fy, a1, cK, bz, cL, cM, a2, cN, bA, cO, fz, fA, fB float64
	var fC, bB, fD, aT, cP, bC, cQ, cR, N, fE, fF, fG, K, bD, cS, fH float64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS float64
	var D, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, cT, cU, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, cV, gj, gk int64
	var gl, gm, gn, gp, gq, cW, cX, gr, gs, gt, gu, cY, gv, gw, cZ, gx int64
	var gy, gz, c0, gA, gB, gC, c1, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var c2, c3, gM, gN, gO, gP, c4, c5, gQ, gR, gS, c6, a8, c7, gT, gU int64
	var gV, gW, gX, gY, gZ, c8, c9, g0, g1, g2, g3, da, db, g4, g5, dc int64
	var dd, de, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, df int64
	var hj, hk, hl, dg, hm, dh, di, dj, dk, dl, hn, ho, hp, hq, dm, hr int64
	var dn, do, dp, dq, dr, hs, ht, hu, hv, ds, bE, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, dt, hG, hH, du, hI, hJ, hK, hL, dv, hM, hN int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, hY, hZ, h0, h1, h2, h3, h4, h5, h6, dF, h7, h8, a9 int64
	var dG, h9, ba, dH, ia, dI, bb, ib, ic, dJ int64
	_, _, _, _ = eB, eD, eE, eJ
	C = 0
	dK = m.G0
	b = dK - 2160
	m.G0 = b
	bF = -1
	f = C
	e = C
	g = C
	h = C
	i = C
	n = C
	o = C
	s = C
	t = C
	u = C
	v = C
	x = C
	y = C
	B = C
	E = C
	I = C
	O = C
	at = C
	au = C
	aP = float64(0)
	ac = C
	aU = C
	aQ = C
	a6 = C
	bG = C
r:
	if bF == 1 {
		R = f
		ad = e
		S = g
		T = h
		U = i
		V = n
		W = o
		X = s
		Y = t
		ae = u
		af = v
		ag = x
		ah = y
		ai = B
		aj = E
		ak = I
		al = O
		am = at
		an = au
		N = aP
		ao = ac
		Z = aU
		ap = aQ
		aa = a6
		bp = bG
		goto e
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = a6
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fU
	Fn2612(m, b+1944, b+1072, 88040, 1331288)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = a6
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fY
	Fn2612(m, b+1912, b+1056, 88024, 1331360)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	j = b + 1936
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	if fZ != 1 {
		goto s
	}
	bH = b + 1928
t:
	aW = *(*float64)(unsafe.Add(a, uint32(bH)))
	if base.F64_lt(base.F64_abs(aW), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	k = aQ
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
v:
	l = b + 1920
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	if f2 != 1 {
		goto w
	}
	bJ = b + 1912
x:
	aX = *(*float64)(unsafe.Add(a, uint32(bJ)))
	if base.F64_lt(base.F64_abs(aX), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
	p = ac
z:
	bL = bK | bI
	cx = base.F64_convert_i32_s(bL)
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = cx
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cT
	dP = *(*int32)(unsafe.Add(a, _consts[64]))
	c = dP + l1
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = uint8(dQ)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 37
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = d
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1696)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cU
	cy = *(*float64)(unsafe.Add(a, uint32(c)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = cy
	q = b + 1952
	if cU == cT {
		aS = cy
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f6
	Fn1001(m, b+1672, b+1008)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1672))
	aS = fu
A:
	if base.F64_lt(base.F64_abs(aS), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aS))
	r = O
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gg
	Fn130(m, b+1656, l1, b+992, b+976, base.F64_convert_i32_s(bM|bL), b+960, b+944, b+928)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = d
	dT = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = uint8(dT)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	dU = 0
	bN = *(*int32)(unsafe.Add(a, _consts[71]))
	if bN == dU {
		goto f
	}
	if uint32(l1) < uint32(bN) {
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, _consts[72]))
	bO = int32(uint32(l1) >> 5)
	bP = dV + bO&134217472 + bO&224
	gh = *(*int64)(unsafe.Add(a, uint32(bP)))
	gi = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if gh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gi^-1) == 0 {
		goto f
	}
D:
	dW = *(*int32)(unsafe.Add(a, _consts[73]))
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(l1)>>9)))) = uint8(dX)
f:
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cV == 1 {
		bR = l4
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	bQ = b + 1640
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gk
	Fn1001(m, bQ, b+912)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bR = bQ
E:
	aY = *(*float64)(unsafe.Add(a, uint32(bR)))
	if base.F64_lt(base.F64_abs(aY), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	w = I
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	if cV != 1 {
		goto g
	}
	fv = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(fv, base.F64_convert_i32_u(bS&335544064)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gn
	Fn2612(m, b+1992, b+896, 87736, 1332512)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gq
	if gl != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	Fn2501(m, 42, 67560)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	m.G0 = b + 2160
	return
c:
	goto I
a:
	e4 = int32(m.ExcTag)
	ic = int64(m.ExcVals[0])
	m.ExcPending = 0
	if e4 == 0 {
		goto J
	}
	m.ExcPending = 1
K:
	return
h:
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[100]))) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[98]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(as))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = K
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bD = *(*float64)(unsafe.Add(a, uint32(ar)))
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = base.I64_extend_i32_u(bq) & 255
	if uint32(cl) < uint32((bq+-1)&255) {
		goto L
	}
	cS = float64(0)
	if base.F64_gt(bD, cS)|base.F64_lt(bD, cS) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(ab))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = K
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a9
	fP = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1896)) = fP
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	Fn1693(m, b+1160, b+80, b+64)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = K
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ba
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dH
	fQ = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1864)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dH
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn1693(m, b+1128, b+48, b+32)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dI
	fR = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = fR
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dI
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ib
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn1693(m, b+1112, b+16, b)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto c
e:
	if bp != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aa
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hD
	Fn140(m, b+1224, l1, b+384, b+368, b+352)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
N:
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(aa))) = 37
	*(*int32)(unsafe.Add(a, _consts[155])) = eK + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = N
	fE = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(U))) = fE
	dt = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dt)
	if uint32(base.I32_wrap_i64(dt)) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aa
	eL = 0
	ci = *(*int32)(unsafe.Add(a, _consts[71]))
	if ci == eL {
		goto d
	}
	if uint32(l1) < uint32(ci) {
		goto O
	}
	eM = *(*int32)(unsafe.Add(a, _consts[72]))
	cj = int32(uint32(l1) >> 5)
	ck = eM + cj&134217472 + cj&224
	hG = *(*int64)(unsafe.Add(a, uint32(ck)))
	hH = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	if hG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(hH^-1) == 0 {
		goto d
	}
O:
	eN = *(*int32)(unsafe.Add(a, _consts[73]))
	eO = 1
	*(*uint8)(unsafe.Add(a, uint32(eN+int32(uint32(l1)>>9)))) = uint8(eO)
d:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = N
	du = int64(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*int64)(unsafe.Add(a, uint32(R))) = du
	fF = *(*float64)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+1896)) = fF
	if du != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aa
	Fn2501(m, 42, 67560)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f1
	Fn1001(m, b+1704, b+1040)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bH = b + 1704
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aW)&9223372036854775807 {
		bc = 0
		goto Q
	}
	ct = float64(4.294967296e+09)
	bt = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), ct)), aW)
	if base.F64_lt(bt, float64(0)) != 0 {
		goto R
	}
	cu = bt
S:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cu))
Q:
	k = bc
	bI = bc
	goto v
R:
	cu = base.F64_add(bt, ct)
	goto S
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f4
	Fn1001(m, b+1688, b+1024)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bJ = b + 1688
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aX)&9223372036854775807 {
		bd = 0
		goto T
	}
	cv = float64(4.294967296e+09)
	bu = base.F64_copysign(base.F64_sub(aX, base.F64_mul(base.F64_trunc(base.F64_mul(aX, float64(2.3283064365386963e-10))), cv)), aX)
	if base.F64_lt(bu, float64(0)) != 0 {
		goto U
	}
	cw = bu
V:
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cw))
T:
	bK = bd
	p = bd
	goto z
U:
	cw = base.F64_add(bu, cv)
	goto V
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aS)&9223372036854775807 {
		be = 0
		goto W
	}
	cz = float64(4.294967296e+09)
	bv = base.F64_copysign(base.F64_sub(aS, base.F64_mul(base.F64_trunc(base.F64_mul(aS, float64(2.3283064365386963e-10))), cz)), aS)
	if base.F64_lt(bv, float64(0)) != 0 {
		goto X
	}
	cA = bv
Y:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cA))
W:
	bM = be
	r = be
	goto C
X:
	cA = base.F64_add(bv, cz)
	goto Y
F:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aY)&9223372036854775807 {
		bf = 0
		goto Z
	}
	cB = float64(4.294967296e+09)
	bw = base.F64_copysign(base.F64_sub(aY, base.F64_mul(base.F64_trunc(base.F64_mul(aY, float64(2.3283064365386963e-10))), cB)), aY)
	if base.F64_lt(bw, float64(0)) != 0 {
		goto aa
	}
	cC = bw
ab:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cC))
Z:
	w = bf
	bS = bf
	goto G
aa:
	cC = base.F64_add(bw, cB)
	goto ab
k:
	*(*float64)(unsafe.Add(a, uint32(l5))) = cF
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cZ
	gx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gz
	Fn2612(m, b+1608, b+848, 88008, 1332656)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c0
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gA
	if c0 != 1 {
		goto ac
	}
	bY = b + 1944
ad:
	aZ = *(*float64)(unsafe.Add(a, uint32(bY)))
	if base.F64_lt(base.F64_abs(aZ), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
	A = E
af:
	if bg&bZ != 0 {
		aR = B
		goto ag
	}
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if c1 != 9 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gE
	Fn1099(m, b+1928, b+800)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
ai:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	if gJ != 1 {
		goto aj
	}
	b0 = b + 1928
ak:
	a0 = *(*float64)(unsafe.Add(a, uint32(b0)))
	if base.F64_lt(base.F64_abs(a0), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
	aV = B
am:
	if bg&b1 == 0 {
		goto an
	}
	aR = aV
ag:
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ec != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	Fn2501(m, 42, 67560)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	d3 = 0
	bV = *(*int32)(unsafe.Add(a, _consts[71]))
	if bV == d3 {
		goto m
	}
	if uint32(l1) < uint32(bV) {
		goto ap
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[72]))
	bW = int32(uint32(l1) >> 5)
	bX = d4 + bW&134217472 + bW&224
	gv = *(*int64)(unsafe.Add(a, uint32(bX)))
	gw = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	if gv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gw^-1) == 0 {
		goto m
	}
ap:
	d5 = *(*int32)(unsafe.Add(a, _consts[73]))
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(l1)>>9)))) = uint8(d6)
m:
	bg = bU
	cF = cE
	goto k
g:
	d2 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1664)) = uint8(d2)
	*(*int64)(unsafe.Add(a, uint32(c)+1656)) = 0
	bU = 10256
	cE = float64(10256)
	goto l
H:
	cW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cW
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cW
	Fn1531(m, b+1976, b+880, 87736, b+864, 1332584, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gu
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	*(*float64)(unsafe.Add(a, uint32(c)+1656)) = fw
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*uint8)(unsafe.Add(a, uint32(c)+1664)) = uint8(cY)
	bT = 10262
	cD = float64(10262)
	if 2 < uint32(base.I32_wrap_i64(cY)) {
		bU = bT
		cE = cD
		goto l
	}
	bg = bT
	cF = cD
	goto k
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gC
	Fn1001(m, b+1592, b+832)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bY = b + 1592
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aZ)&9223372036854775807 {
		bh = 0
		goto aq
	}
	cG = float64(4.294967296e+09)
	bx = base.F64_copysign(base.F64_sub(aZ, base.F64_mul(base.F64_trunc(base.F64_mul(aZ, float64(2.3283064365386963e-10))), cG)), aZ)
	if base.F64_lt(bx, float64(0)) != 0 {
		goto ar
	}
	cH = bx
as:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
aq:
	bZ = bh
	A = bh
	goto af
ar:
	cH = base.F64_add(bx, cG)
	goto as
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = d
	eo = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3632)) = uint8(eo)
	*(*int64)(unsafe.Add(a, uint32(c)+3624)) = 0
	G = c + 3632
	H = c + 3624
	if base.I32_wrap_i64(de) != 9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g7
	Fn1099(m, b+1416, b+560)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g9
au:
	he = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	if he != 1 {
		goto av
	}
	b2 = b + 1944
aw:
	a1 = *(*float64)(unsafe.Add(a, uint32(b2)))
	if base.F64_lt(base.F64_abs(a1), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	J = v
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
ay:
	b4 = b3 & 13878
	if b4 != 0 {
		goto az
	}
	cM = float64(0)
aA:
	*(*float64)(unsafe.Add(a, uint32(l5))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hi
	Fn2612(m, b+1368, b+528, 88008, 1333160)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = df
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hj
	if df != 1 {
		goto aB
	}
	b5 = b + 1944
aC:
	a2 = *(*float64)(unsafe.Add(a, uint32(b5)))
	if base.F64_lt(base.F64_abs(a2), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
	L = u
aE:
	if b6&13878|b4 == 0 {
		ax = f
		ay = e
		az = g
		aA = h
		aB = i
		aC = n
		aD = o
		aE = s
		aF = t
		aG = L
		aH = J
		aq = G
		ar = H
		aI = F
		aJ = A
		aK = w
		aL = r
		z = c
		as = q
		K = d
		aM = p
		ab = l
		aN = k
		aO = j
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dg
	fz = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	P = c + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	Q = c + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dg
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hm
	Fn2612(m, b+1336, b+496, 67848, 1333232)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = di
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(l5))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(P))))
	fA = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dj
	if dj != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	Fn2501(m, 42, 67560)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto b
an:
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ek != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	Fn2501(m, 42, 67560)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gG
	Fn2612(m, b+1576, b+816, 32800, 1332728)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gI
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gL
	Fn1001(m, b+1560, b+784)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b0 = b + 1560
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(a0)&9223372036854775807 {
		bi = 0
		goto aH
	}
	cI = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(a0, base.F64_mul(base.F64_trunc(base.F64_mul(a0, float64(2.3283064365386963e-10))), cI)), a0)
	if base.F64_lt(by, float64(0)) != 0 {
		goto aI
	}
	cJ = by
aJ:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cJ))
aH:
	b1 = bi
	aV = bi
	goto am
aI:
	cJ = base.F64_add(by, cI)
	goto aJ
ao:
	c2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c2
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c2
	Fn1531(m, b+1544, b+768, 90752, b+752, 1332800, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gP
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c4
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c4
	Fn1531(m, b+1896, b+736, 90768, b+720, 1332872, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gS
	fx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+1864)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	eg = *(*int32)(unsafe.Add(a, _consts[156]))
	eh = Fn2579(m, eg+657, l1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	c6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+1848)) = base.F64_convert_i32_u(eh)
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a8
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c7
	fy = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+2024)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c7
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c6
	Fn1689(m, b+1496, b+704, b+688, b+672, b+656)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gY
	gZ = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	F = aR
	de = gZ
	goto n
aG:
	c8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c8
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c8
	Fn1531(m, b+1480, b+640, 90752, b+624, 1332944, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = g3
	da = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = da
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = da
	Fn1531(m, b+1448, b+608, 90768, b+592, 1333016, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dc
	F = aV
	de = c1
	goto n
at:
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hb
	Fn2612(m, b+1400, b+576, 32800, 1333088)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hd
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hg
	Fn1001(m, b+1384, b+544)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	b2 = b + 1384
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(a1)&9223372036854775807 {
		bj = 0
		goto aK
	}
	cK = float64(4.294967296e+09)
	bz = base.F64_copysign(base.F64_sub(a1, base.F64_mul(base.F64_trunc(base.F64_mul(a1, float64(2.3283064365386963e-10))), cK)), a1)
	if base.F64_lt(bz, float64(0)) != 0 {
		goto aL
	}
	cL = bz
aM:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
aK:
	J = bj
	b3 = bj
	goto ay
aL:
	cL = base.F64_add(bz, cK)
	goto aM
az:
	cM = float64(1)
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hl
	Fn1001(m, b+1352, b+512)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b5 = b + 1352
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(a2)&9223372036854775807 {
		bk = 0
		goto aN
	}
	cN = float64(4.294967296e+09)
	bA = base.F64_copysign(base.F64_sub(a2, base.F64_mul(base.F64_trunc(base.F64_mul(a2, float64(2.3283064365386963e-10))), cN)), a2)
	if base.F64_lt(bA, float64(0)) != 0 {
		goto aO
	}
	cO = bA
aP:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
aN:
	b6 = bk
	L = bk
	goto aE
aO:
	cO = base.F64_add(bA, cN)
	goto aP
aF:
	dk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dk
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dk
	Fn1531(m, b+1320, b+480, 67848, b+464, 1333304, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dm
	fB = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	av = c + 672
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = av
	aw = c + 664
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dm
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hr
	Fn2612(m, b+1288, b+448, 72416, 1333376)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = do
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(l6))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(av))))
	fC = *(*float64)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dp
	if dp != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	Fn2501(m, 42, 67560)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
aQ:
	dq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dq
	dr = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dq
	Fn1531(m, b+1272, b+432, 72416, b+416, 1333448, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hv
	ds = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = bE
	bB = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(l7))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = bB
	a7 = l7 + 8
	a3 = c + 2544
	a4 = c + 2536
	if bE == 1 {
		aT = bB
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hx
	Fn1001(m, b+1240, b+400)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1240))
	aT = fD
aR:
	if base.F64_lt(base.F64_abs(aT), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	b7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
	bm = e
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 1
	cR = base.F64_convert_i32_s(b7 | 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1896)) = cR
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(b8)
	*(*float64)(unsafe.Add(a, uint32(a4))) = cR
	eB = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[155]))
	ca = b9 + b8
	*(*int32)(unsafe.Add(a, _consts[155])) = ca
	cb = b + 1904
	eC = *(*int32)(unsafe.Add(a, _consts[157]))
	if b9 < eC {
		cf = ca
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	eD = 0
	cc = *(*int32)(unsafe.Add(a, _consts[155]))
	bn = *(*int32)(unsafe.Add(a, _consts[157]))
	if cc <= bn {
		cd = bn
		goto aU
	}
	bo = bn
aV:
	if bo != 0 {
		goto aW
	}
	a5 = 8
aX:
	if a5 < cc {
		bo = a5
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = a5
	cd = a5
aU:
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[158]))
	ce = Fn906(m, eF, cd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = ce
	if ce != 0 {
		goto aY
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(aT)&9223372036854775807 {
		bl = 0
		goto aZ
	}
	cP = float64(4.294967296e+09)
	bC = base.F64_copysign(base.F64_sub(aT, base.F64_mul(base.F64_trunc(base.F64_mul(aT, float64(2.3283064365386963e-10))), cP)), aT)
	if base.F64_lt(bC, float64(0)) != 0 {
		goto a0
	}
	cQ = bC
a1:
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cQ))
aZ:
	b7 = bl
	bm = bl
	goto aT
a0:
	cQ = base.F64_add(bC, cP)
	goto a1
o:
	eH = *(*int32)(unsafe.Add(a, _consts[158]))
	cg = eH + cf*164 + -164
	ch = b + 1092
	if ch == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	R = cb
	ad = bm
	S = a7
	T = a3
	U = a4
	V = av
	W = aw
	X = P
	Y = Q
	ae = L
	af = J
	ag = G
	ah = H
	ai = F
	aj = A
	ak = w
	al = r
	am = c
	an = q
	N = d
	ao = p
	Z = l
	ap = k
	aa = j
	bp = 0
	goto e
aY:
	eG = *(*int32)(unsafe.Add(a, _consts[155]))
	cf = eG
	goto o
aW:
	a5 = bo << 1
	goto aX
a2:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	hE = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hE
	hF = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hF
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aa
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hL
	Fn1531(m, b+1880, b+336, 72416, b+320, 1344968, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1864)) = N
	fG = *(*float64)(unsafe.Add(a, uint32(Y)))
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+1848)) = fG
	if dv != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aa
	Fn2501(m, 42, 67560)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aa
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hP
	Fn1531(m, b+1816, b+304, 67848, b+288, 1345040, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if bp == 0 {
		ax = R
		ay = ad
		az = S
		aA = T
		aB = U
		aC = V
		aD = W
		aE = X
		aF = Y
		aG = ae
		aH = af
		aq = ag
		ar = ah
		aI = ai
		aJ = aj
		aK = ak
		aL = al
		z = am
		as = an
		K = N
		aM = ao
		ab = Z
		aN = ap
		aO = aa
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aa
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hR
	Fn2499(m, b+272)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(ab))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = K
	hU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aO
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hX
	Fn2612(m, b+1208, b+240, 72688, 1350008)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = K
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1664)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dy
	fH = *(*float64)(unsafe.Add(a, uint32(z)+1656))
	*(*float64)(unsafe.Add(a, uint32(b)+1848)) = fH
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dz
	fI = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = fI
	fJ = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dA
	*(*float64)(unsafe.Add(a, uint32(b)+1784)) = fJ
	fK = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dB
	*(*float64)(unsafe.Add(a, uint32(b)+1768)) = fK
	fL = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = fL
	fM = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+1736)) = fM
	fN = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dE
	*(*float64)(unsafe.Add(a, uint32(b)+1720)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aO
	hY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dw
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dy
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dz
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dB
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dD
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dE
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h6
	Fn147(m, b+1192, l1, b+224, b+208, b+192, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1192))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[51]))) = uint8(dF)
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[52]))) = fO
	if uint32(base.I32_wrap_i64(dF)) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aO
	eX = 0
	cm = *(*int32)(unsafe.Add(a, _consts[71]))
	if cm == eX {
		goto p
	}
	if uint32(l1) < uint32(cm) {
		goto a4
	}
	eY = *(*int32)(unsafe.Add(a, _consts[72]))
	cn = int32(uint32(l1) >> 5)
	co = eY + cn&134217472 + cn&224
	h7 = *(*int64)(unsafe.Add(a, uint32(co)))
	h8 = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if h7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(h8^-1) == 0 {
		goto p
	}
a4:
	eZ = *(*int32)(unsafe.Add(a, _consts[73]))
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(eZ+int32(uint32(l1)>>9)))) = uint8(e0)
p:
	goto c
L:
	if bq&255 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+2068)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+2100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2152)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = aO
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hT
	eU = Fn2487(m, b+256)
	a = m.M
	if eU == 0 {
		goto j
	}
	goto i
J:
	cp = int32(ic)
	m.G0 = b
	cq = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	br = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = b + 1092
	cs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cs == 0 {
		goto q
	}
	if cr == 0 {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if e5 == cr {
		goto a5
	}
	bs = 0
a6:
	if bs != 0 {
		e6 = *(*int32)(unsafe.Add(a, uint32(b)+2156))
		e7 = *(*int32)(unsafe.Add(a, uint32(b)+2152))
		e8 = *(*int32)(unsafe.Add(a, uint32(b)+2148))
		e9 = *(*int32)(unsafe.Add(a, uint32(b)+2144))
		fS = *(*float64)(unsafe.Add(a, uint32(b)+2136))
		fa = *(*int32)(unsafe.Add(a, uint32(b)+2132))
		fb = *(*int32)(unsafe.Add(a, uint32(b)+2128))
		fc = *(*int32)(unsafe.Add(a, uint32(b)+2124))
		fd = *(*int32)(unsafe.Add(a, uint32(b)+2120))
		fe = *(*int32)(unsafe.Add(a, uint32(b)+2116))
		ff = *(*int32)(unsafe.Add(a, uint32(b)+2112))
		fg = *(*int32)(unsafe.Add(a, uint32(b)+2108))
		fh = *(*int32)(unsafe.Add(a, uint32(b)+2104))
		fi = *(*int32)(unsafe.Add(a, uint32(b)+2100))
		fj = *(*int32)(unsafe.Add(a, uint32(b)+2096))
		fk = *(*int32)(unsafe.Add(a, uint32(b)+2092))
		fl = *(*int32)(unsafe.Add(a, uint32(b)+2088))
		fm = *(*int32)(unsafe.Add(a, uint32(b)+2084))
		fn = *(*int32)(unsafe.Add(a, uint32(b)+2080))
		fo = *(*int32)(unsafe.Add(a, uint32(b)+2076))
		fp = *(*int32)(unsafe.Add(a, uint32(b)+2072))
		fq = *(*int32)(unsafe.Add(a, uint32(b)+2068))
		fr = *(*int32)(unsafe.Add(a, uint32(b)+2064))
		fs = *(*int32)(unsafe.Add(a, uint32(b)+2060))
		bF = bs
		f = fs
		e = fr
		g = fq
		h = fp
		i = fo
		n = fn
		o = fm
		s = fl
		t = fk
		u = fj
		v = fi
		x = fh
		y = fg
		B = ff
		E = fe
		I = fd
		O = fc
		at = fb
		au = fa
		aP = fS
		ac = e9
		aU = e8
		aQ = e7
		a6 = e6
		bG = cq
		goto r
	}
	Fn20(m, br, cq)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	bs = cs
	goto a6
}
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, dV, b, A, bi, ac, d, c, e, n, o, dW, bj, bk, dX, dY int32
	var bl, aK, aL, ah, bm, dZ, d0, bn, d1, bo, d2, bp, bq, br, s, u int32
	var aM, d3, y, d4, d5, d6, d7, d8, d9, B, bs, ea, bt, bu, aN, aq int32
	var eb, ec, ed, ee, ar, ef, eg, as, bv, bw, bx, at, eh, ei, by, ej int32
	var ek, el, em, en, eo, ep, eq, er, bz, bA, es, et, bB, aO, aP, ai int32
	var bC, eu, ev, bD, ew, bE, ex, bF, bG, bH, ad, J, ae, K, L, bI int32
	var bJ, aQ, au, ey, ez, eA, eB, aj, eC, bK, av, bL, eD, eE, eF, bM int32
	var bN, aR, aw, eG, eH, eI, eJ, ak, eK, bO, ax, bP, eL, eM, bQ, bR int32
	var eN, eO, bS, aS, aT, al, bT, eP, eQ, bU, eR, bV, eS, bW, bX, bY int32
	var C, N, O, P, Q, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bZ int32
	var b0, aU, ay, e3, e4, e5, e6, af, b1, e7, az, e8, e9, fa, fb, fc int32
	var aV, aW, aX, fd, fe, aY, ff, fg, b2, aZ, a0, am, b3, fh, fi, b4 int32
	var fj, b5, fk, b6, b7, a1, k, i, l, g, j, fl, fm, fn, fo, fp int32
	var b8, fq, b9, ca, a2, aA, fr, fs, ft, fu, aB, fv, fw, aC, cb, cc int32
	var cd, an, fx, fy, ce, fz, fA, fB, fC, ao, a3, fD, w, cf, fE, cg int32
	var a4, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, ch, fP, ci, cj, a5 int32
	var aD, fQ, fR, fS, fT, aE, fU, fV, aF, ck, cl, cm, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, cn, co, f9, ga, cp, a6, a7 int32
	var ap, cq, gb, gc, cr, gd, cs, ge, ct, cu, cv, r, v, gf, gg, gh int32
	var gi, gj, gk, gl, cw, ag, gm, gn, p, cx, a8, gp, gq, gr, cy, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, S, T, U, V, W, gD int32
	var gE, D, E, F, G, H, gF, gG, gH, a9, ba, bb, gI, cz, cA, bc int32
	var cB, cC, gJ, bd, gK, gL, gM, gN, gO, gP int32
	var q, x, be, cD, gQ, cE, gR, X, gS, R, cF, cG, cH, cI, cJ, cK float64
	var gT, gU, h, gV, gW, cL, gX, gY, gZ, g0, g1, cM, cN, cO, cP, g2 float64
	var g3, g4, t, g5, cQ, cR, g6, g7, cS, cT, cU, cV, g8, Y, I, g9 float64
	var ha float64
	var f, hb, hc, cW, cX, cY, hd, cZ, he, hf, hg, c0, c1, hh, hi, hj int64
	var hk, c2, c3, c4, c5, aG, hl, hm, hn, ho, c6, c7, hp, c8, hq, hr int64
	var hs, ht, hu, hv, hw, c9, hx, hy, da, db, hz, hA, dc, dd, hB, hC int64
	var de, df, hD, bf, hE, hF, dg, hG, hH, hI, hJ, hK, hL, hM, dh, di int64
	var hN, hO, dj, dk, hP, hQ, hR, hS, hT, hU, hV, hW, aH, hX, hY, hZ int64
	var h0, dl, dm, h1, dn, do, h2, h3, h4, h5, dp, h6, dq, dr, ds, h7 int64
	var h8, h9, dt, du, ia, ib, ic, id, dv, dw, ie, dx, Z, dy, dz, dA int64
	var dB, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, dC, dD, is int64
	var it, bg, iu, iv, iw, dE, ix, dF, dG, iy, iz, iA, iB, iC, iD, dH int64
	var iE, dI, dJ, iF, iG, iH, iI, iJ, iK, z, iL, iM, dK, dL, dM, aI int64
	var iN, aJ, dN, iO, iP, iQ, iR, iS, iT, dO, aa, dP, dQ, iU, iV, iW int64
	var iX, iY, dR, iZ, bh, i0, i1, i2, dS, i3, i4, i5, i6, dT, dU, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dW, dY, dZ, er, et, eu, eM, eO, eP, eW, fe, fg, fh, fN, fZ, f8
	_, _, _, _ = ga, gb, gh, gD
	ab = 0
	dV = m.G0
	b = dV - 2272
	m.G0 = b
	A = b + 2184
	bi = -1
	ac = ab
	d = ab
	c = ab
	e = ab
	n = ab
	o = ab
	q = float64(0)
J:
	switch bi + -1 {
	case 0:
		br = ac
		goto n
	case 1:
		bH = ac
		ad = d
		J = c
		ae = e
		K = n
		L = o
		X = q
		goto o
	case 2:
		bY = ac
		C = d
		N = c
		O = e
		P = n
		Q = o
		R = q
		goto p
	case 3:
		a1 = ac
		k = d
		i = c
		l = e
		g = n
		j = o
		h = q
		goto q
	case 4:
		cv = ac
		r = n
		v = o
		t = q
		goto r
	default:
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f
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
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f
	dW = 0
	bj = *(*int32)(unsafe.Add(a, _consts[155]))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f
	dX = *(*int32)(unsafe.Add(a, _consts[157]))
	if bj < dX {
		bo = bk
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	dY = 0
	bl = *(*int32)(unsafe.Add(a, _consts[155]))
	aK = *(*int32)(unsafe.Add(a, _consts[157]))
	if bl <= aK {
		bm = aK
		goto K
	}
	aL = aK
L:
	if aL != 0 {
		goto M
	}
	ah = 8
N:
	if ah < bl {
		aL = ah
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = ah
	bm = ah
K:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[158]))
	bn = Fn906(m, d0, bm*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = bn
	if bn != 0 {
		goto O
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 2272
	return
P:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jl
	goto e
a:
	gI = int32(m.ExcTag)
	jj = int64(m.ExcVals[0])
	m.ExcPending = 0
	if gI == 0 {
		goto Q
	}
	m.ExcPending = 1
R:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = I
	gF = Fn2581(m, 91112)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(gF)
	gH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gH == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = I
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jg
	a9 = b + 96
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if ba < 6 {
		goto t
	}
	if ba&2147483519 == 67 {
		goto t
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(a9)))
	if base.B2i32(ba != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g9) != 0) != 0 {
		bb = a9
		goto S
	}
t:
	bb = b + 80
S:
	jh = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ji
	goto e
c:
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = gE + -1
	D = S
	E = T
	F = U
	G = V
	H = W
	I = Y
	goto b
r:
	if cv != 0 {
		goto T
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn984(m, b+1416, b+64, b+48, b+32, b+16)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b))) = iM
	Fn2499(m, b)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto d
i:
	f8 = 0
	cn = *(*int32)(unsafe.Add(a, _consts[155]))
	co = cn + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = co
	f9 = *(*int32)(unsafe.Add(a, _consts[157]))
	if cn < f9 {
		cs = co
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	ga = 0
	cp = *(*int32)(unsafe.Add(a, _consts[155]))
	a6 = *(*int32)(unsafe.Add(a, _consts[157]))
	if cp <= a6 {
		cq = a6
		goto U
	}
	a7 = a6
V:
	if a7 != 0 {
		goto W
	}
	ap = 8
X:
	if ap < cp {
		a7 = ap
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = ap
	cq = ap
U:
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[158]))
	cr = Fn906(m, gc, cq*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = cr
	if cr != 0 {
		goto Y
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if a1 != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dm
	gV = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dm
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h1
	Fn2612(m, b+2064, b+720, 328, 1146392)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dn
	do = 4679378001547231232
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dn
	Fn1141(m, b+1664, b+704, b+688)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = h5
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	gW = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gW
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dp
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h6
	Fn2612(m, b+1632, b+672, 328, 1146464)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	fo = Fn2579(m, l+160, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	cL = base.F64_convert_i32_u(fo)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = cL
	b8 = b + 1968
	fq = 2
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[91]))))
	a2 = b9 * 12
	aA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92])))
	fr = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[93])))
	if uint32(fr) <= uint32(aA) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92]))) = aA + ca
	fs = *(*int32)(unsafe.Add(a, _consts[94]))
	ft = 7
	*(*uint8)(unsafe.Add(a, uint32(fs+int32(uint32(aA)>>4)))) = uint8(ft)
	aB = aA
ab:
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b8))) = base.F64_convert_i32_u(aB)
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[64]))
	aC = fw + aB
	*(*uint16)(unsafe.Add(a, uint32(aC)+2)) = uint16(fq)
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(fv)
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = 65536
	cb = aB + 16
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto ac
	}
	cd = cc
ad:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cd
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	an = j + base.I32_trunc_sat_f64_u(gX)
	fx = 1538
	*(*uint16)(unsafe.Add(a, uint32(an)+16)) = uint16(fx)
	*(*float64)(unsafe.Add(a, uint32(an)+32)) = cL
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = 4607182418800017408
	fy = 2
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(fy)
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	if ce != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	fz = Fn2581(m, 91064)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	ds = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(fz)
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ds
	Fn1456(m, b+1600, b+656, 1059344, b+640)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
af:
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dt
	du = 4679378001547231232
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dt
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = id
	Fn1140(m, b+1568, b+624, b+608, b+592)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = 4607182418800017408
	dv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dv
	gY = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = gY
	*(*int64)(unsafe.Add(a, uint32(k))) = dv
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	gZ = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gZ
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dw
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ie
	ao = b + 1552
	a3 = b + 576
	fD = m.G0
	w = fD - 48
	m.G0 = w
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if cf == 6 {
		goto ag
	}
	if cf != 33 {
		goto ah
	}
	fE = 0
	cg = *(*int32)(unsafe.Add(a, _consts[64]))
	g0 = *(*float64)(unsafe.Add(a, uint32(a3)))
	a4 = cg + base.I32_trunc_sat_f64_u(g0)
	fF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fF == fE {
		goto ai
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if fG != 0 {
		goto aj
	}
ai:
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = dx
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dx
f:
	dz = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dA
	*(*int64)(unsafe.Add(a, uint32(w))) = dA
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dz
	Fn1221(m, ao, w)
	a = m.M
v:
	m.G0 = w + 48
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(dB+-1) {
		goto ak
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto j
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	ch = b + 1536
	fP = 4
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[91]))))
	a5 = ci * 12
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[92])))
	fQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[93])))
	if uint32(fQ) <= uint32(aD) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[92]))) = aD + cj
	fR = *(*int32)(unsafe.Add(a, _consts[94]))
	fS = 7
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(aD)>>4)))) = uint8(fS)
	aE = aD
an:
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_convert_i32_u(aE)
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[64]))
	aF = fV + aE
	*(*uint16)(unsafe.Add(a, uint32(aF)+2)) = uint16(fP)
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(fU)
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = 65536
	ck = aE + 16
	cl = 2147483647
	if uint32(ck) < uint32(cl) {
		goto ao
	}
	cm = cl
ap:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cm
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	im = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = in
	Fn2612(m, b+2000, b+544, 328, 1146536)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	io = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ir
	Fn1148(m, b+1520, b+528, b+512)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = -2251799813685248
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dD
	is = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	Fn1718(m, b+1496, b+496, b+480, b+464, 0, b+1512)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = f0 + -1
aq:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bg
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iu
	if 1 < uint64(bg+-1) {
		goto ar
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto w
	}
g:
	if a1 == 0 {
		S = k
		T = i
		U = l
		V = g
		W = j
		Y = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iK
	Fn2499(m, b+320)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto d
k:
	fe = 0
	aY = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 0
	dl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dl
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = gU
	*(*int64)(unsafe.Add(a, uint32(C))) = dl
	*(*int32)(unsafe.Add(a, _consts[155])) = aY
	ff = *(*int32)(unsafe.Add(a, _consts[157]))
	if aY <= ff {
		b5 = aY
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = R
	fg = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[155]))
	aZ = *(*int32)(unsafe.Add(a, _consts[157]))
	if b2 <= aZ {
		b3 = aZ
		goto as
	}
	a0 = aZ
at:
	if a0 != 0 {
		goto au
	}
	am = 8
av:
	if am < b2 {
		a0 = am
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = am
	b3 = am
as:
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[158]))
	b4 = Fn906(m, fi, b3*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = b4
	if b4 != 0 {
		goto aw
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = R
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	Fn1693(m, b+1712, b+752, b+736)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h0
	goto k
ax:
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = eX + -1
	hD = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hD
	bf = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bf
	if 1 < uint64(bf+-1) {
		goto ay
	}
	cH = *(*float64)(unsafe.Add(a, _consts[159]))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) != 1 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = q
		goto b
	}
az:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(dg+-1) {
		goto aA
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) != 1 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = q
		goto b
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hJ
	Fn2612(m, b+2192, b+1216, 90864, 1146824)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if hK&4294967167 != 67 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	e2 = 2
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[91]))))
	aU = bZ * 12
	ay = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[92])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[93])))
	if uint32(e3) <= uint32(ay) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[92]))) = ay + b0
	e4 = *(*int32)(unsafe.Add(a, _consts[94]))
	e5 = 72
	*(*uint8)(unsafe.Add(a, uint32(e4+int32(uint32(ay)>>4)))) = uint8(e5)
	af = ay
aD:
	b1 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[64]))
	az = e7 + af
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = af + 16
	*(*int32)(unsafe.Add(a, uint32(az))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hM
	Fn2612(m, b+1288, b+1200, 90864, 1146896)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = di
	Fn2578(m, af, 0, b+1184)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hO
	Fn2612(m, b+1272, b+1168, 90864, 1146968)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dk
	Fn2578(m, af, 1, b+1152)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(af)
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fc == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hS
	aV = b + 1136
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aW < 6 {
		goto y
	}
	if aW&2147483519 == 67 {
		goto y
	}
	gT = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.B2i32(aW != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gT) != 0) != 0 {
		aX = aV
		goto aF
	}
y:
	aX = b + 1120
aF:
	hT = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hU
	goto e
p:
	if bY != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = R
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hw
	Fn1507(m, b+1760, b+848)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(c9+-1) {
		goto aH
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto z
	}
	goto l
A:
	eM = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[155]))
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = bR
	eN = *(*int32)(unsafe.Add(a, _consts[157]))
	if bQ < eN {
		bV = bR
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	eO = 0
	bS = *(*int32)(unsafe.Add(a, _consts[155]))
	aS = *(*int32)(unsafe.Add(a, _consts[157]))
	if bS <= aS {
		bT = aS
		goto aI
	}
	aT = aS
aJ:
	if aT != 0 {
		goto aK
	}
	al = 8
aL:
	if al < bS {
		aT = al
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = al
	bT = al
aI:
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[158]))
	bU = Fn906(m, eQ, bT*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = bU
	if bU != 0 {
		goto aM
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if bH != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = X
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[91]))))
	aQ = bI * 12
	au = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[92])))
	ey = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[93])))
	if uint32(ey) <= uint32(au) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[92]))) = au + bJ
	ez = *(*int32)(unsafe.Add(a, _consts[94]))
	eA = 72
	*(*uint8)(unsafe.Add(a, uint32(ez+int32(uint32(au)>>4)))) = uint8(eA)
	aj = au
aP:
	eC = 0
	bK = *(*int32)(unsafe.Add(a, _consts[64]))
	av = bK + aj
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 4
	bL = aj + 16
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	base.MemoryFill(m, bK+bL, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(J))) = 72
	*(*int32)(unsafe.Add(a, uint32(L+aj))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(aj)
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = L
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aG
	Fn1289(m, b+1792, b+944, b+928, b+912)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
aQ:
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(J))) = 37
	*(*int32)(unsafe.Add(a, _consts[155])) = eF + -1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = K
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(K)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hp
	gS = *(*float64)(unsafe.Add(a, uint32(K)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gS
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[91]))))
	aR = bM * 12
	aw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[92])))
	eG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[93])))
	if uint32(eG) <= uint32(aw) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[92]))) = aw + bN
	eH = *(*int32)(unsafe.Add(a, _consts[94]))
	eI = 72
	*(*uint8)(unsafe.Add(a, uint32(eH+int32(uint32(aw)>>4)))) = uint8(eI)
	ak = aw
aS:
	eK = 0
	bO = *(*int32)(unsafe.Add(a, _consts[64]))
	ax = bO + ak
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 4
	bP = ak + 16
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ax))) = eE
	base.MemoryFill(m, bO+bP, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(L+ak))) = 0
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = X
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c8
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hu
	Fn1289(m, b+1776, b+896, b+880, b+864)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	S = ad
	T = J
	U = ae
	V = K
	W = L
	Y = X
	goto c
n:
	if br != 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	x = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = x
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	u = s + l1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	be = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(aM) & 255
	if 1 < uint32((aM+-1)&255) {
		goto aT
	}
	cD = float64(0)
	if base.F64_gt(be, cD)|base.F64_lt(be, cD) == 1 {
		goto C
	}
	goto i
s:
	d2 = *(*int32)(unsafe.Add(a, _consts[158]))
	bp = d2 + bo*164 + -164
	bq = b + 1268
	if bq == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = 0
	goto n
O:
	d1 = *(*int32)(unsafe.Add(a, _consts[155]))
	bo = d1
	goto s
M:
	ah = aL << 1
	goto N
aU:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	y = *(*int32)(unsafe.Add(a, _consts[156]))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+2160))
	if d4 == 6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	d5 = Fn2579(m, y+158, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2168)) = base.F64_convert_i32_u(d5)
aV:
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2168))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = gQ
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cW
	cX = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cY
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cW
	Fn1139(m, b+2144, b+1088, b+1072, 132808088)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	d8 = Fn2579(m, y+159, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	cE = base.F64_convert_i32_u(d8)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = cE
	B = b + 2136
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	bs = b + 2112
	ea = 2
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[91]))))
	aN = bt * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[92])))
	eb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[93])))
	if uint32(eb) <= uint32(aq) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[92]))) = aq + bu
	ec = *(*int32)(unsafe.Add(a, _consts[94]))
	ed = 7
	*(*uint8)(unsafe.Add(a, uint32(ec+int32(uint32(aq)>>4)))) = uint8(ed)
	ar = aq
aX:
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_convert_i32_u(ar)
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[64]))
	as = eg + ar
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(ea)
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(ef)
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 65536
	bv = ar + 16
	bw = 2147483647
	if uint32(bv) < uint32(bw) {
		goto aY
	}
	bx = bw
aZ:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bx
	gR = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	at = s + base.I32_trunc_sat_f64_u(gR)
	eh = 6
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(eh)
	*(*float64)(unsafe.Add(a, uint32(at)+24)) = cE
	ei = 1
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(ei)
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	if by != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	ej = Fn2581(m, 91040)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(ej)
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	he = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cZ
	Fn1456(m, b+1872, b+1056, 1059272, b+1040)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
a1:
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c0
	c1 = 4679378001547231232
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c0
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hk
	Fn1140(m, b+1840, b+1024, b+1008, b+992)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	en = Fn1335(m)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 7
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c2
	c3 = 4665051914793123840
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(en)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c3
	ep = Fn2593(m, b+976, 7576, 6)
	a = m.M
	if ep == 0 {
		goto A
	}
	c4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c4
	c5 = 4678836492070551552
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c5
	eq = Fn2487(m, b+960)
	a = m.M
	if eq == 0 {
		goto A
	}
	er = 0
	bz = *(*int32)(unsafe.Add(a, _consts[155]))
	bA = bz + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = bA
	es = *(*int32)(unsafe.Add(a, _consts[157]))
	if bz < es {
		bE = bA
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	et = 0
	bB = *(*int32)(unsafe.Add(a, _consts[155]))
	aO = *(*int32)(unsafe.Add(a, _consts[157]))
	if bB <= aO {
		bC = aO
		goto a2
	}
	aP = aO
a3:
	if aP != 0 {
		goto a4
	}
	ai = 8
a5:
	if ai < bB {
		aP = ai
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = ai
	bC = ai
a2:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[158]))
	bD = Fn906(m, ev, bC*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = bD
	if bD != 0 {
		goto a6
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if aM&255 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = x
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hc
	d3 = Fn2487(m, b+1104)
	a = m.M
	if d3 == 0 {
		goto i
	}
	goto C
aW:
	ee = Fn2503(m, bu, 7)
	a = m.M
	ar = ee
	goto aX
aY:
	bx = bv
	goto aZ
a0:
	*(*uint16)(unsafe.Add(a, uint32(at)+6)) = uint16(by)
	goto a1
D:
	ex = *(*int32)(unsafe.Add(a, _consts[158]))
	bF = ex + bE*164 + -164
	bG = b + 1268
	if bG == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	bH = 0
	ad = A
	J = B
	ae = y
	K = u
	L = s
	X = x
	goto o
a6:
	ew = *(*int32)(unsafe.Add(a, _consts[155]))
	bE = ew
	goto D
a4:
	ai = aP << 1
	goto a5
a7:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	c6 = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c6
	c7 = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c7
	goto aQ
aO:
	eB = Fn2503(m, bJ, 72)
	a = m.M
	aj = eB
	goto aP
aR:
	eJ = Fn2503(m, bN, 72)
	a = m.M
	ak = eJ
	goto aS
B:
	eS = *(*int32)(unsafe.Add(a, _consts[158]))
	bW = eS + bV*164 + -164
	bX = b + 1268
	if bX == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = 0
	C = A
	N = B
	O = y
	P = u
	Q = s
	R = x
	goto p
aM:
	eR = *(*int32)(unsafe.Add(a, _consts[155]))
	bV = eR
	goto B
aK:
	al = aT << 1
	goto aL
a8:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	de = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = de
	df = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = df
	goto k
z:
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = da
	db = 4679343366930956288
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = R
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = da
	Fn1139(m, b+1744, b+816, b+800, 1865583036)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dd
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hC
	Fn1693(m, b+2128, b+784, b+768)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto k
aH:
	if c9 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = R
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hy
	eT = Fn2487(m, b+832)
	a = m.M
	if eT == 0 {
		goto l
	}
	goto z
ay:
	if bf == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	hE = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hE
	eY = 0
	hF = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hF
	eZ = Fn2487(m, b+1248)
	a = m.M
	if eZ == eY {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = q
		goto b
	}
	goto az
aA:
	if dg == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = q
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hH
	e0 = Fn2487(m, b+1232)
	a = m.M
	if e0 == 0 {
		D = d
		E = c
		F = e
		G = n
		H = o
		I = q
		goto b
	}
	goto aB
aC:
	e6 = Fn2503(m, b0, 72)
	a = m.M
	af = e6
	goto aD
aE:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hW
	goto e
x:
	fk = *(*int32)(unsafe.Add(a, _consts[158]))
	b6 = fk + b5*164 + -164
	b7 = b + 1268
	if b7 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	a1 = 0
	k = C
	i = N
	l = O
	g = P
	j = Q
	h = R
	goto q
aw:
	fj = *(*int32)(unsafe.Add(a, _consts[155]))
	b5 = fj
	goto x
au:
	am = a0 << 1
	goto av
a9:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = fO + -1
	ii = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ii
	ij = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ij
	goto aq
aa:
	fu = Fn2503(m, ca, 7)
	a = m.M
	aB = fu
	goto ab
ac:
	cd = cb
	goto ad
ae:
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(ce)
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 2
	fI = *(*int32)(unsafe.Add(a, _consts[64]))
	g1 = *(*float64)(unsafe.Add(a, uint32(a3)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+base.I32_trunc_sat_f64_u(g1))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[166]))))
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(int32(uint32(fK)>>4) & 1)
	goto v
ah:
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	goto v
aj:
	fH = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(cg+fH)))
	if Z == 0 {
		dy = 0
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = dy
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = dy
		goto f
	}
	if !(18444492273895866367 < uint64(Z)) {
		*(*int64)(unsafe.Add(a, uint32(w)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = Z
		goto f
	}
	if Z&4398046511104 != 0 {
		Fn2482(m, w+32, Z)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	Fn2501(m, 42, 68104)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto d
ak:
	if dB == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ih
	fL = Fn2487(m, b+560)
	a = m.M
	if fL != 0 {
		goto al
	}
	goto j
am:
	fT = Fn2503(m, cj, 7)
	a = m.M
	aE = fT
	goto an
ao:
	cm = ck
	goto ap
w:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if f2 != 0 {
		goto ba
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.I32_trunc_sat_f64_u(g2) == 0 {
		goto bb
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dE
	g3 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dE
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ix
	Fn2612(m, b+1984, b+432, 328, 1146608)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dF
	dG = 4679378001547231232
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dF
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iB
	Fn1140(m, b+1480, b+416, b+400, b+384)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iD
	goto g
ar:
	if bg == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iw
	f1 = Fn2487(m, b+448)
	a = m.M
	if f1 == 0 {
		goto g
	}
	goto w
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dH
	g4 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dH
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iE
	Fn2612(m, b+1984, b+368, 328, 1146680)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dI
	dJ = 4679378001547231232
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = h
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dI
	Fn1229(m, b+1448, b+352, b+336)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iI
	goto g
u:
	ge = *(*int32)(unsafe.Add(a, _consts[158]))
	ct = ge + cs*164 + -164
	cu = b + 1268
	if cu == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	cv = 0
	r = u
	v = s
	t = x
	goto r
Y:
	gd = *(*int32)(unsafe.Add(a, _consts[155]))
	cs = gd
	goto u
W:
	ap = a7 << 1
	goto X
bc:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = gi + -1
	dK = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dK
	dL = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = t
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dM
	g5 = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dL
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn1693(m, b+1336, b+304, b+288)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aJ
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dN
	if 1 < uint64(aJ+-1) {
		goto bd
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto E
	}
m:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bh
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i0
	if 1 < uint64(bh+-1) {
		goto be
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto F
	}
	S = d
	T = c
	U = e
	V = r
	W = v
	Y = t
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iR
	Fn2612(m, b+2064, b+256, 91096, 1146752)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if cw != 33 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iT
	ag = b + 1304
	gm = 0
	gn = m.G0
	p = gn - 48
	m.G0 = p
	cx = *(*int32)(unsafe.Add(a, _consts[64]))
	g6 = *(*float64)(unsafe.Add(a, uint32(b+240)))
	a8 = cx + base.I32_trunc_sat_f64_u(g6)
	gp = *(*int32)(unsafe.Add(a, uint32(a8)))
	if gp == gm {
		goto bg
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if gq != 0 {
		goto bh
	}
bg:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = dO
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = dO
h:
	dQ = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dQ
	iU = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = iU
	cy = base.I32_wrap_i64(dQ)
	if cy == 33 {
		goto bi
	}
	if cy != 6 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ag))) = 4665034322607079424
G:
	m.G0 = p + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iY
	gs = Fn2593(m, b+224, 7560, 8)
	a = m.M
	cT = base.F64_convert_i32_s(gs)
bk:
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = cT
	dR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dR
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iZ
	goto m
bd:
	if aJ == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iP
	gk = Fn2487(m, b+272)
	a = m.M
	if gk == 0 {
		goto m
	}
	goto E
bf:
	if cw == 6 {
		goto bl
	}
	cS = float64(0)
bm:
	cT = cS
	goto bk
bh:
	gr = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aa = *(*int64)(unsafe.Add(a, uint32(cx+gr)))
	if aa == 0 {
		dP = 0
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = dP
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = dP
		goto h
	}
	if !(18444492273895866367 < uint64(aa)) {
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = aa
		goto h
	}
	if aa&4398046511104 != 0 {
		Fn2482(m, p+32, aa)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = int64(uint64(aa)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	goto h
bj:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ag))) = 4665051914793123840
	goto G
bi:
	iV = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = iW
	Fn1283(m, p+32, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 195
	g7 = *(*float64)(unsafe.Add(a, uint32(p)+32))
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g7))
	goto G
bl:
	cS = float64(1)
	goto bm
F:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if dS == 0 {
		goto bn
	}
	if dS != 7 {
		goto H
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.I32_trunc_sat_f64_u(g8) != 0 {
		goto H
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	Fn2501(m, 42, 68376)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto d
be:
	if bh == 0 {
		S = d
		T = c
		U = e
		V = r
		W = v
		Y = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i2
	gt = Fn2487(m, b+208)
	a = m.M
	if gt == 0 {
		S = d
		T = c
		U = e
		V = r
		W = v
		Y = t
		goto c
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[156]))
	gx = Fn2579(m, gw+161, gv)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(gx)
	gz = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if gz != 32 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i6
	Fn1286(m, b+1984, b+128, b+112)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	S = d
	T = c
	U = e
	V = r
	W = v
	Y = t
	goto c
bo:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dU
	Fn2612(m, b+1920, b+192, 91096, 1468952)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = t
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jc
	Fn1682(m, b+1984, b+176, b+160, b+144)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	S = d
	T = c
	U = e
	V = r
	W = v
	Y = t
	goto c
Q:
	cz = int32(jj)
	m.G0 = b
	cA = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = b + 1268
	cC = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if cC == 0 {
		goto I
	}
	if cB == 0 {
		goto I
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if gJ == cB {
		goto bp
	}
	bd = 0
bq:
	if bd != 0 {
		ha = *(*float64)(unsafe.Add(a, uint32(b)+2264))
		gK = *(*int32)(unsafe.Add(a, uint32(b)+2260))
		gL = *(*int32)(unsafe.Add(a, uint32(b)+2256))
		gM = *(*int32)(unsafe.Add(a, uint32(b)+2252))
		gN = *(*int32)(unsafe.Add(a, uint32(b)+2248))
		gO = *(*int32)(unsafe.Add(a, uint32(b)+2244))
		bi = bd
		ac = cA
		d = gN
		c = gO
		e = gM
		n = gL
		o = gK
		q = ha
		goto J
	}
	Fn20(m, bc, cA)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	bd = cC
	goto bq
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, c, d, e int64
	var x float64
	f = m.G0
	b = f - 112
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn2612(m, b+96, b+64, 87840, 1151216)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l4))) = o
b:
	h = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if h != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto d
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn774(m, b+80, l1, b+48, b+32, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn2612(m, b+80, b, 87808, 1151288)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
		d = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l4))) = d
		goto b
	}
a:
	return
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 112
	return
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, fp, b, X, b6, aU, aV, aW, aX, h, i, A, fq, p, bh, v int32
	var w, fr, fs, b7, Y, ft, fu, k, b8, bi, fv, fw, fx, b9, fy, fz int32
	var ca, cb, fA, fB, cc, bj, bk, ax, cd, fC, fD, ce, fE, cf, fF, cg int32
	var ch, S, ci, Z, aa, ab, fG, fH, fI, fJ, fK, fL, c, e, f, g int32
	var fM, aY, fN, ay, ac, fO, B, cj, ck, fP, aZ, az, ad, fQ, C, cl int32
	var cm, fR, a0, aA, ae, fS, D, cn, co, fT, a1, aB, af, fU, E, cp int32
	var cq, fV, a2, aC, ag, fW, F, cr, cs, fX, a3, aD, ah, fY, G, ct int32
	var cu, fZ, a4, aE, ai, f0, H, cv, cw, f1, a5, aF, aj, f2, I, cx int32
	var cy, f3, a6, aG, ak, f4, J, cz, cA, f5, a7, aH, al, f6, K, cB int32
	var cC, f7, a8, aI, am, f8, L, cD, cE, f9, a9, ga, bl, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, bm, gm, gn, gp, cF, cG, gq, gr int32
	var gs, gt, cH, gu, cI, cJ, gv, gw, gx, gy, gz, gA, gB, gC, gD, cK int32
	var gE, cL, cM, gF, gG, gH, cN, gI, cO, cP, gJ, gK, bn, gL, gM, gN int32
	var gO, cQ, gP, bo, gQ, x, y, cR, gR, cS, gS, cT, cU, gT, gU, gV int32
	var gW, cV, gX, cW, cX, gY, gZ, g0, cY, g1, cZ, c0, g2, g3, g4, bp int32
	var g5, g6, c1, c2, g7, g8, c3, bq, br, aJ, c4, g9, ha, c5, hb, c6 int32
	var hc, c7, c8, q, c9, s, t, n, o, u, hd, aK, an, he, N, da int32
	var db, hf, ba, dc, hg, hh, hi, hj, hk, bb, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, aL, ao, hu, O, dd, de, hv, aM, bs, hw, hx, aN, ap int32
	var hy, P, df, dg, hz, bc, dh, hA, hB, hC, hD, hE, bd, hF, hG, hH int32
	var di, dj, hI, hJ, hK, dk, hL, dl, dm, hM, hN, hO, hP, hQ, dn, hR int32
	var do, dp, hS, hT, hU, dq, hV, dr, ds, hW, hX, hY, bt, hZ, h0, h1 int32
	var bu, h2, h3, h4, h5, dt, aq, h6, h7, l, du, bv, h8, h9, ia, dv int32
	var ib, ic, id, ie, aO, ig, ih, aP, ar, ii, Q, dw, dx, ij, be, ik int32
	var il, im, bw, in, io, ip, iq, dy, ir, dz, dA, is, it, iu, iv, dB int32
	var iw, dC, dD, ix, iy, iz, iA, iB, dE, dF, iC, iD, dG, bx, by, aQ int32
	var dH, iE, iF, dI, iG, dJ, iH, dK, dL, T, dM, aR, aS, as, at, aT int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, bz, iT, bA, iU, iV int32
	var iW, iX, iY, iZ, dN, dO, bB, dP, dQ, i0, bC, i1, i2, i3, i4, i5 int32
	var i6, i7 int32
	var bf, bD, z, dR, i8, i9, ja, dS, bE, au, jb, jc, d, av, jd, je float64
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju float64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK float64
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, dT, dU, bF, dV, jW float64
	var jX, dW, dX, jY, jZ, j0, bG, dY, j1, j2, j3, dZ, d0, j4, d1, j5 float64
	var j6, bH, d2, r, j7, j8, j9, ka, kb, kc, d3, kd, ke, kf, kg, kh float64
	var d4, bI, d5, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, d6, d7, ks float64
	var d8, d9, kt, ku, ea, eb, kv, ec, ed, ee, kw, kx, ky, kz, bJ, kA float64
	var ef, eg, kB, kC, aw, kD, eh, ei, bK, ej, ek, el, kE float64
	var j, kF, kG, em, kH, kI, kJ, en, U, eo, ep, kK, kL, kM, kN, kO int64
	var kP, kQ, kR, bL, bM, eq, kS, kT, kU, kV, kW, kX, kY, V, bN, er int64
	var kZ, k0, es, k1, k2, k3, k4, k5, bO, et, k6, k7, eu, k8, k9, la int64
	var lb, lc, bP, ev, ld, le, ew, lf, lg, lh, li, lj, bQ, ex, lk, ll int64
	var ey, lm, ln, lo, lp, lq, bR, ez, lr, ls, eA, lt, lu, lv, lw, lx int64
	var bS, eB, ly, lz, eC, lA, lB, lC, lD, lE, bT, eD, lF, lG, eE, lH int64
	var lI, lJ, lK, lL, bU, eF, lM, lN, eG, lO, lP, lQ, lR, lS, bV, eH int64
	var lT, lU, eI, lV, lW, lX, lY, lZ, bW, eJ, l5, l6, eK, l7, l8, l9 int64
	var ma, mb, bX, eL, mc, md, eM, me, mf, mg, mh, mi, mj, mk, ml, mm int64
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int64
	var bY, mD, mE, mF, mG, eN, eO, mH, mI, mJ, mK, mL, eP, mM, mN, mO int64
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, eQ, m0, m1, m2, eR int64
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, eS, eT, ng int64
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int64
	var nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int64
	var nN, nO, nP, nQ, nR, nS, eU, nT, bZ, eV, nU, nV, eW, nW, nX, nY int64
	var nZ, n0, n1, n2, n3, n4, n5, n6, n7, b0, n8, n9, oa, ob, oc, b1 int64
	var b2, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or int64
	var os, eX, eY, eZ, ot, e0, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD int64
	var b3, e1, oE, oF, e2, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int64
	var oR, oS, oT, oU, oV, oW, oX, e3, e4, oY, oZ, o0, o1, o2, o3, o4 int64
	var o5, o6, o7, e5, e6, b4, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph int64
	var pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px int64
	var py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, e7, e8, pJ, pK, e9 int64
	var W, fa, fb, pL, pM, pN, pO, pP, pQ, fc, pR, pS, pT, pU, pV, pW int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, fd, p9, qa, qb int64
	var qc, qd, fe, ff, qe, qf, fg, qg, qh, qi, qj, qk, ql, qm, qn, qo int64
	var qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE int64
	var qF, qG, fh, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT int64
	var qU, qV, qW, qX, fi, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8 int64
	var q9, ra, rb, rc, rd, re, rf, rg, bg, fj, rh, ri, rj, rk, b5, rl int64
	var rm, rn, ro, rp, rq, rr, fk, fl, fm, fn, rs, rt, ru, rv, rw, fo int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fz, fB, fC, fI, fK, fN, g6, g8, g9, hp, hr, iB, iD, iE, iM, iO
	R = 0
	fp = m.G0
	b = fp - 4096
	m.G0 = b
	X = b + 3960
	b6 = -1
	aU = R
	aV = R
	aW = R
	aX = R
	bf = float64(0)
	h = R
	i = R
	A = R
aw:
	switch b6 + -1 {
	case 0:
		S = aU
		ci = aV
		Z = aW
		aa = aX
		au = bf
		ab = A
		goto O
	case 1:
		q = aU
		c9 = aV
		s = aW
		t = aX
		r = bf
		n = h
		o = i
		u = A
		goto P
	case 2:
		T = aU
		dM = aV
		aR = aW
		aS = aX
		aw = bf
		as = h
		at = i
		aT = A
		goto Q
	default:
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = j
	fq = *(*int32)(unsafe.Add(a, _consts[64]))
	p = fq + l1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+576)))
	bD = *(*float64)(unsafe.Add(a, uint32(p)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = base.I64_extend_i32_u(bh) & 255
	v = p + 576
	w = p + 568
	z = base.F64_convert_i32_u(l1)
	if 1 < uint32((bh+-1)&255) {
		goto ax
	}
	dR = float64(0)
	if base.F64_gt(bD, dR)|base.F64_lt(bD, dR) == 1 {
		goto R
	}
	c = p
	e = v
	f = w
	d = z
	g = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	kX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kY
	Fn2612(m, b+3680, b+2616, 87784, 1145672)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = V
	av = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = av
	if V != 1 {
		goto ay
	}
	if base.F64_eq(av, float64(26)) != 0 {
		goto S
	}
	if base.F64_eq(av, float64(27)) != 0 {
		goto T
	}
	if base.F64_eq(av, float64(5)) != 0 {
		goto U
	}
	if base.F64_ne(av, float64(6)) != 0 {
		goto g
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	nA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = nB
	Fn2612(m, b+3264, b+1096, 87784, 1184408)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	cQ = base.B2i32(nC == 1) & base.F64_eq(j4, float64(6))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(cQ)
	if cQ != 1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	nD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = nE
	Fn834(m, b+3248, l1, b+1080)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
az:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	gQ = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(gQ)
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*int64)(unsafe.Add(a, uint32(c)+4072)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = d1
	x = c + 4080
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = x
	y = c + 4072
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = base.I64_extend_i32_u(bo) & 255
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	j5 = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	gR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[71]))
	if cS == gR {
		goto W
	}
	if uint32(l1) < uint32(cS) {
		goto aA
	}
	gS = *(*int32)(unsafe.Add(a, _consts[72]))
	cT = int32(uint32(l1) >> 5)
	cU = gS + cT&134217472 + cT&224
	nF = *(*int64)(unsafe.Add(a, uint32(cU)))
	nG = *(*int64)(unsafe.Add(a, uint32(cU)+16))
	if nF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nG^-1) == 0 {
		goto W
	}
aA:
	gT = *(*int32)(unsafe.Add(a, _consts[73]))
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(l1)>>9)))) = uint8(gU)
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nM
	Fn773(m, b+3232, l1, b+1064, b+1048, b+1032)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bo)
	*(*float64)(unsafe.Add(a, uint32(y))) = d1
	if uint32(bo&255) < 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	gW = 0
	cV = *(*int32)(unsafe.Add(a, _consts[71]))
	if cV == gW {
		goto h
	}
	if uint32(l1) < uint32(cV) {
		goto aB
	}
	gX = *(*int32)(unsafe.Add(a, _consts[72]))
	cW = int32(uint32(l1) >> 5)
	cX = gX + cW&134217472 + cW&224
	nN = *(*int64)(unsafe.Add(a, uint32(cX)))
	nO = *(*int64)(unsafe.Add(a, uint32(cX)+16))
	if nN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nO^-1) == 0 {
		goto h
	}
aB:
	gY = *(*int32)(unsafe.Add(a, _consts[73]))
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(gY+int32(uint32(l1)>>9)))) = uint8(gZ)
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = uint8(cR)
	*(*float64)(unsafe.Add(a, uint32(c)+4088)) = j5
	if uint32(cR&255) < 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	g0 = 0
	cY = *(*int32)(unsafe.Add(a, _consts[71]))
	if cY == g0 {
		goto i
	}
	if uint32(l1) < uint32(cY) {
		goto aC
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[72]))
	cZ = int32(uint32(l1) >> 5)
	c0 = g1 + cZ&134217472 + cZ&224
	nP = *(*int64)(unsafe.Add(a, uint32(c0)))
	nQ = *(*int64)(unsafe.Add(a, uint32(c0)+16))
	if nP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nQ^-1) == 0 {
		goto i
	}
aC:
	g2 = *(*int32)(unsafe.Add(a, _consts[73]))
	g3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(l1)>>9)))) = uint8(g3)
i:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if g4 != 7 {
		goto aD
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.I32_trunc_sat_f64_u(j6) == 0 {
		goto b
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = d
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	bH = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = base.I64_extend_i32_u(bp) & 255
	if 1 < uint32((bp+-1)&255) {
		goto aE
	}
	d2 = float64(0)
	if base.F64_gt(bH, d2)|base.F64_lt(bH, d2) == 1 {
		goto X
	}
Y:
	iB = 0
	dE = *(*int32)(unsafe.Add(a, _consts[155]))
	dF = dE + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = dF
	iC = *(*int32)(unsafe.Add(a, _consts[157]))
	if dE < iC {
		dJ = dF
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	iD = 0
	dG = *(*int32)(unsafe.Add(a, _consts[155]))
	bx = *(*int32)(unsafe.Add(a, _consts[157]))
	if dG <= bx {
		dH = bx
		goto aF
	}
	by = bx
aG:
	if by != 0 {
		goto aH
	}
	aQ = 8
aI:
	if aQ < dG {
		by = aQ
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = aQ
	dH = aQ
aF:
	iE = 0
	iF = *(*int32)(unsafe.Add(a, _consts[158]))
	dI = Fn906(m, iF, dH*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = dI
	if dI != 0 {
		goto aJ
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	m.G0 = b + 4096
	return
b:
	goto aK
a:
	iZ = int32(m.ExcTag)
	rw = int64(m.ExcVals[0])
	m.ExcPending = 0
	if iZ == 0 {
		goto aL
	}
	m.ExcPending = 1
aM:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	rf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rg
	Fn2612(m, b+3408, b+152, 87856, 1151648)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bg
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bg
	if 1 < uint64(bg+-1) {
		goto aN
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) == 1 {
		goto aa
	}
k:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = b5
	rl = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = rl
	if 1 < uint64(b5+-1) {
		goto aO
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) == 1 {
		goto ab
	}
	goto b
Q:
	if dM != 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = aw
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = as
	kD = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = kD
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fi
	qY = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = qY
	Fn2612(m, b+3904, b+696, 91768, 1184984)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = q0
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = aw
	q1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q2
	Fn2612(m, b+3856, b+680, 87856, 1185056)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = aw
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = q8
	Fn1682(m, b+3168, b+664, b+648, b+632)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = 2
	*(*uint8)(unsafe.Add(a, uint32(T)+912)) = uint8(iL)
	*(*int64)(unsafe.Add(a, uint32(T)+904)) = 4607182418800017408
	iM = 0
	iN = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = iN + -1
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	qR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = qR
	kC = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = kC
	qS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = qT
	Fn2612(m, b+3856, b+2328, 87856, 1190168)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = qX
	Fn874(m, b+3920, l1, b+2312, b+2296)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qO
	Fn773(m, b+2864, l1, b+1496, b+1480, b+1464)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4016)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(c)+4008)) = ec
	if uint32(aO&255) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	iv = 0
	dB = *(*int32)(unsafe.Add(a, _consts[71]))
	if dB == iv {
		goto ac
	}
	if uint32(l1) < uint32(dB) {
		goto aQ
	}
	iw = *(*int32)(unsafe.Add(a, _consts[72]))
	dC = int32(uint32(l1) >> 5)
	dD = iw + dC&134217472 + dC&224
	qP = *(*int64)(unsafe.Add(a, uint32(dD)))
	qQ = *(*int64)(unsafe.Add(a, uint32(dD)+16))
	if qP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qQ^-1) == 0 {
		goto ac
	}
aQ:
	ix = *(*int32)(unsafe.Add(a, _consts[73]))
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(l1)>>9)))) = uint8(iy)
ac:
	goto b
ad:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*uint8)(unsafe.Add(a, uint32(c)+4016)) = uint8(fh)
	kB = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	*(*float64)(unsafe.Add(a, uint32(c)+4008)) = kB
	if uint32(base.I32_wrap_i64(fh)) < 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	iq = 0
	dy = *(*int32)(unsafe.Add(a, _consts[71]))
	if dy == iq {
		goto ae
	}
	if uint32(l1) < uint32(dy) {
		goto aR
	}
	ir = *(*int32)(unsafe.Add(a, _consts[72]))
	dz = int32(uint32(l1) >> 5)
	dA = ir + dz&134217472 + dz&224
	qH = *(*int64)(unsafe.Add(a, uint32(dA)))
	qI = *(*int64)(unsafe.Add(a, uint32(dA)+16))
	if qH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qI^-1) == 0 {
		goto ae
	}
aR:
	is = *(*int32)(unsafe.Add(a, _consts[73]))
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(is+int32(uint32(l1)>>9)))) = uint8(it)
ae:
	goto m
aS:
	kA = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = kA
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bw) & 255
	if 1 < uint32((bw+-1)&255) {
		goto aT
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) != 1 {
		goto n
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	qB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = qG
	Fn773(m, b+2800, l1, b+1256, b+1240, b+1224)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ql = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = qo
	Fn196(m, b+2848, l1, b+1416, b+1400)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	qp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = qu
	Fn773(m, b+2832, l1, b+1384, b+1368, b+1352)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto b
aV:
	ec = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = d
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	fd = base.I64_extend_i32_u(aO) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fd
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = fd
	if 1 < uint32((aO+-1)&255) {
		goto aW
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) != 1 {
		goto o
	}
	goto ad
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = p8
	Fn773(m, b+2896, l1, b+1640, b+1624, b+1608)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto b
aY:
	ks = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = ks
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bu) & 255
	if 1 < uint32((bu+-1)&255) {
		goto aZ
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) != 1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = p2
	Fn773(m, b+2912, l1, b+1720, b+1704, b+1688)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = po
	Fn506(m, b+3008, l1, float64(2), b+2040, b+2024)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	kr = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = kr
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bt) & 255
	if 1 < uint32((bt+-1)&255) {
		goto a0
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) != 1 {
		goto r
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pA
	Fn773(m, b+2976, l1, b+1960, b+1944, b+1928)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	ko = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	kp = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	o6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = o7
	Fn2612(m, b+3056, b+2248, 87856, 1190240)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e6
	Fn2612(m, b+3040, b+2232, 72688, 1190312)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = b4
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = o8
	kq = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = kq
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(b4)
	if uint32(base.I32_wrap_i64(b4)) < 3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	hK = 0
	dk = *(*int32)(unsafe.Add(a, _consts[71]))
	if dk == hK {
		goto s
	}
	if uint32(l1) < uint32(dk) {
		goto a2
	}
	hL = *(*int32)(unsafe.Add(a, _consts[72]))
	dl = int32(uint32(l1) >> 5)
	dm = hL + dl&134217472 + dl&224
	o9 = *(*int64)(unsafe.Add(a, uint32(dm)))
	pa = *(*int64)(unsafe.Add(a, uint32(dm)+16))
	if o9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(pa^-1) == 0 {
		goto s
	}
a2:
	hM = *(*int32)(unsafe.Add(a, _consts[73]))
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(l1)>>9)))) = uint8(hN)
s:
	hO = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = uint8(hO)
	*(*int64)(unsafe.Add(a, uint32(c)+4088)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = pg
	Fn773(m, b+3024, l1, b+2216, b+2200, b+2184)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(dj)
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = kp
	if uint32(dj&255) < 3 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	hQ = 0
	dn = *(*int32)(unsafe.Add(a, _consts[71]))
	if dn == hQ {
		goto t
	}
	if uint32(l1) < uint32(dn) {
		goto a3
	}
	hR = *(*int32)(unsafe.Add(a, _consts[72]))
	do = int32(uint32(l1) >> 5)
	dp = hR + do&134217472 + do&224
	ph = *(*int64)(unsafe.Add(a, uint32(dp)))
	pi = *(*int64)(unsafe.Add(a, uint32(dp)+16))
	if ph&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(pi^-1) == 0 {
		goto t
	}
a3:
	hS = *(*int32)(unsafe.Add(a, _consts[73]))
	hT = 1
	*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(l1)>>9)))) = uint8(hT)
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = uint8(di)
	*(*float64)(unsafe.Add(a, uint32(c)+4088)) = ko
	if uint32(di&255) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	hU = 0
	dq = *(*int32)(unsafe.Add(a, _consts[71]))
	if dq == hU {
		goto ah
	}
	if uint32(l1) < uint32(dq) {
		goto a4
	}
	hV = *(*int32)(unsafe.Add(a, _consts[72]))
	dr = int32(uint32(l1) >> 5)
	ds = hV + dr&134217472 + dr&224
	pj = *(*int64)(unsafe.Add(a, uint32(ds)))
	pk = *(*int64)(unsafe.Add(a, uint32(ds)+16))
	if pj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(pk^-1) == 0 {
		goto ah
	}
a4:
	hW = *(*int32)(unsafe.Add(a, _consts[73]))
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(hW+int32(uint32(l1)>>9)))) = uint8(hX)
ah:
	goto b
a5:
	eX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eX
	eY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eZ
	kd = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eY
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eZ
	aL = b + 2568
	ao = b + 2552
	hu = m.G0
	O = hu - 32
	m.G0 = O
	e0 = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	if e0 != 1 {
		goto a6
	}
	ou = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	ke = *(*float64)(unsafe.Add(a, uint32(aL)))
	kf = *(*float64)(unsafe.Add(a, uint32(ao)))
	aM = base.B2i32(ou == 1) & base.F64_eq(ke, kf)
u:
	m.G0 = O + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	if aM != 0 {
		goto a7
	}
	d4 = float64(1)
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = d4
	if aM != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = d
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	bI = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = base.I64_extend_i32_u(bs) & 255
	if 1 < uint32((bs+-1)&255) {
		goto a9
	}
	d5 = float64(0)
	if base.F64_gt(bI, d5)|base.F64_lt(bI, d5) == 1 {
		goto ai
	}
	goto l
P:
	if c9 != 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = r
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	j7 = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = j7
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eU
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nT
	Fn2612(m, b+3904, b+952, 72672, 1184480)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bZ
	eV = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eV
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = nV
	aK = b + 936
	an = b + 920
	he = m.G0
	N = he - 32
	m.G0 = N
	eW = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	if eW != bZ {
		goto bb
	}
	nW = *(*int64)(unsafe.Add(a, uint32(an)+8))
	j8 = *(*float64)(unsafe.Add(a, uint32(aK)))
	j9 = *(*float64)(unsafe.Add(a, uint32(an)))
	ba = base.B2i32(nW == 1) & base.F64_eq(j8, j9)
v:
	m.G0 = N + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = r
	n1 = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = n1
	kc = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = kc
	if ba == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	dc = b + 3824
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n3
	Fn2612(m, dc, b+904, 88272, 1184552)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	bb = dc
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	b1 = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	Fn2612(m, b+3840, b+824, 91768, 1184840)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = oe
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	of = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = og
	Fn2612(m, b+3808, b+808, 87856, 1184912)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = om
	Fn1682(m, b+3200, b+792, b+776, b+760)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+912)) = uint8(ho)
	*(*int64)(unsafe.Add(a, uint32(q)+904)) = 4607182418800017408
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = hq + -1
	goto b
O:
	if ci != 0 {
		goto bd
	}
	kP = int64(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*int64)(unsafe.Add(a, uint32(ab))) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = aa
	jb = *(*float64)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = jb
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = au
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kR
	Fn2612(m, b+3712, b+2696, 90840, 1145600)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = au
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(S)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = eq
	jc = *(*float64)(unsafe.Add(a, uint32(S)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = au
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bM
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eq
	kV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kW
	Fn1689(m, b+3696, b+2680, b+2664, b+2648, b+2632)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = fJ + -1
	c = S
	e = Z
	f = aa
	d = au
	g = ab
	goto c
R:
	em = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = w
	i8 = *(*float64)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = i8
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = em
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kH
	Fn2612(m, b+3936, b+2744, 90840, 1145528)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+3944))
	if b7 != 33 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = z
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kJ
	Y = b + 3728
	ft = 0
	fu = m.G0
	k = fu - 48
	m.G0 = k
	b8 = *(*int32)(unsafe.Add(a, _consts[64]))
	i9 = *(*float64)(unsafe.Add(a, uint32(b+2728)))
	bi = b8 + base.I32_trunc_sat_f64_u(i9)
	fv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fv == ft {
		goto bf
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if fw != 0 {
		goto bg
	}
bf:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = en
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = en
e:
	ep = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ep
	kK = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = kK
	b9 = base.I32_wrap_i64(ep)
	if b9 == 33 {
		goto bh
	}
	if b9 != 6 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665034322607079424
ak:
	m.G0 = k + 48
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = z
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kO
	fy = Fn2593(m, b+2712, 7560, 8)
	a = m.M
	bE = base.F64_convert_i32_s(fy)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = bE
	if base.F64_ne(bE, float64(0)) != 0 {
		goto bk
	}
	c = p
	e = v
	f = w
	d = z
	g = X
	goto c
ax:
	if bh&255 == 0 {
		c = p
		e = v
		f = w
		d = z
		g = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = z
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kG
	fr = Fn2487(m, b+2760)
	a = m.M
	if fr == 0 {
		c = p
		e = v
		f = w
		d = z
		g = A
		goto c
	}
	goto R
be:
	if b7 == 6 {
		goto bl
	}
	dS = float64(0)
bm:
	bE = dS
	goto bj
bg:
	fx = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	U = *(*int64)(unsafe.Add(a, uint32(b8+fx)))
	if U == 0 {
		eo = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = eo
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = eo
		goto e
	}
	if !(18444492273895866367 < uint64(U)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = U
		goto e
	}
	if U&4398046511104 != 0 {
		Fn2482(m, k+32, U)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto e
bi:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665051914793123840
	goto ak
bh:
	kL = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = kM
	Fn1283(m, k+32, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	ja = *(*float64)(unsafe.Add(a, uint32(k)+32))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ja))
	goto ak
bl:
	dS = float64(1)
	goto bm
bk:
	fz = 0
	ca = *(*int32)(unsafe.Add(a, _consts[155]))
	cb = ca + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = cb
	fA = *(*int32)(unsafe.Add(a, _consts[157]))
	if ca < fA {
		cf = cb
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = z
	fB = 0
	cc = *(*int32)(unsafe.Add(a, _consts[155]))
	bj = *(*int32)(unsafe.Add(a, _consts[157]))
	if cc <= bj {
		cd = bj
		goto bn
	}
	bk = bj
bo:
	if bk != 0 {
		goto bp
	}
	ax = 8
bq:
	if ax < cc {
		bk = ax
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = ax
	cd = ax
bn:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[158]))
	ce = Fn906(m, fD, cd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = ce
	if ce != 0 {
		goto br
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fF = *(*int32)(unsafe.Add(a, _consts[158]))
	cg = fF + cf*164 + -164
	ch = b + 2780
	if ch == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	S = p
	ci = 0
	Z = v
	aa = w
	au = z
	ab = X
	goto O
br:
	fE = *(*int32)(unsafe.Add(a, _consts[155]))
	cf = fE
	goto al
bp:
	ax = bk << 1
	goto bq
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = fL + -1
	c = S
	e = Z
	f = aa
	d = au
	g = ab
	goto c
U:
	j3 = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = j3
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bn) & 255
	if 1 < uint32((bn+-1)&255) {
		goto bt
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	d0 = float64(0)
	if base.F64_gt(dZ, d0)|base.F64_lt(dZ, d0) != 1 {
		goto w
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ny = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nz
	Fn834(m, b+3280, l1, b+1112)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto V
T:
	jX = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = jX
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bm) & 255
	if 1 < uint32((bm+-1)&255) {
		goto bu
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) != 1 {
		goto x
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mX
	Fn834(m, b+3376, l1, b+568)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	jY = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	jZ = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	mY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mZ
	Fn2612(m, b+3360, b+552, 68448, 1154096)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eQ
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eQ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = m0
	gr = Fn2593(m, b+536, 88264, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	bG = base.F64_convert_i32_s(gr)
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = bG
	dY = float64(0)
	if base.F64_gt(bG, dY)|base.F64_lt(bG, dY) != 1 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	m1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = m2
	Fn2612(m, b+3920, b+520, 87856, 1154168)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = j1
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(eR)
	if uint32(base.I32_wrap_i64(eR)) < 3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	gt = 0
	cH = *(*int32)(unsafe.Add(a, _consts[71]))
	if cH == gt {
		goto y
	}
	if uint32(l1) < uint32(cH) {
		goto bw
	}
	gu = *(*int32)(unsafe.Add(a, _consts[72]))
	cI = int32(uint32(l1) >> 5)
	cJ = gu + cI&134217472 + cI&224
	m3 = *(*int64)(unsafe.Add(a, uint32(cJ)))
	m4 = *(*int64)(unsafe.Add(a, uint32(cJ)+16))
	if m3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(m4^-1) == 0 {
		goto y
	}
bw:
	gv = *(*int32)(unsafe.Add(a, _consts[73]))
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(l1)>>9)))) = uint8(gw)
y:
	gx = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = uint8(gx)
	*(*int64)(unsafe.Add(a, uint32(c)+4088)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = d
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = na
	Fn773(m, b+3344, l1, b+504, b+488, b+472)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	nb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nc
	Fn2612(m, b+3328, b+456, 87856, 1184192)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = nd
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = j2
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ne = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nf
	Fn2612(m, b+3312, b+440, 68448, 1184264)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ng = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nh
	Fn2612(m, b+3904, b+424, 87976, 1184336)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nn
	Fn876(m, b+3296, l1, b+408, b+392, b+376)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(cG)
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = jZ
	if uint32(cG&255) < 3 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	gD = 0
	cK = *(*int32)(unsafe.Add(a, _consts[71]))
	if cK == gD {
		goto z
	}
	if uint32(l1) < uint32(cK) {
		goto bx
	}
	gE = *(*int32)(unsafe.Add(a, _consts[72]))
	cL = int32(uint32(l1) >> 5)
	cM = gE + cL&134217472 + cL&224
	no = *(*int64)(unsafe.Add(a, uint32(cM)))
	np = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if no&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(np^-1) == 0 {
		goto z
	}
bx:
	gF = *(*int32)(unsafe.Add(a, _consts[73]))
	gG = 1
	*(*uint8)(unsafe.Add(a, uint32(gF+int32(uint32(l1)>>9)))) = uint8(gG)
z:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = uint8(cF)
	*(*float64)(unsafe.Add(a, uint32(c)+4088)) = jY
	if uint32(cF&255) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	gH = 0
	cN = *(*int32)(unsafe.Add(a, _consts[71]))
	if cN == gH {
		goto ao
	}
	if uint32(l1) < uint32(cN) {
		goto by
	}
	gI = *(*int32)(unsafe.Add(a, _consts[72]))
	cO = int32(uint32(l1) >> 5)
	cP = gI + cO&134217472 + cO&224
	nq = *(*int64)(unsafe.Add(a, uint32(cP)))
	nr = *(*int64)(unsafe.Add(a, uint32(cP)+16))
	if nq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nr^-1) == 0 {
		goto ao
	}
by:
	gJ = *(*int32)(unsafe.Add(a, _consts[73]))
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(gJ+int32(uint32(l1)>>9)))) = uint8(gK)
ao:
	goto b
S:
	jV = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = jV
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bl) & 255
	if 1 < uint32((bl+-1)&255) {
		goto bz
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) != 1 {
		goto A
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mA
	Fn773(m, b+3472, l1, b+312, b+296, b+280)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mC
	Fn2612(m, b+3456, b+264, 87936, 1151360)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = bF
	if 1 < uint64(bY+-1) {
		goto bA
	}
	dV = float64(0)
	if base.F64_gt(bF, dV)|base.F64_lt(bF, dV) == 1 {
		goto aq
	}
	goto j
g:
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bN
	er = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bN
	ay = b + 2600
	ac = b + 2584
	fO = m.G0
	B = fO - 32
	m.G0 = B
	es = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if es != bN {
		goto bB
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	jd = *(*float64)(unsafe.Add(a, uint32(ay)))
	je = *(*float64)(unsafe.Add(a, uint32(ac)))
	aZ = base.B2i32(k1 == 1) & base.F64_eq(jd, je)
B:
	m.G0 = B + 32
	if aZ != 0 {
		goto a5
	}
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bO
	et = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bO
	az = b + 2280
	ad = b + 2264
	fQ = m.G0
	C = fQ - 32
	m.G0 = C
	eu = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if eu != bO {
		goto bC
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	jh = *(*float64)(unsafe.Add(a, uint32(az)))
	ji = *(*float64)(unsafe.Add(a, uint32(ad)))
	a0 = base.B2i32(k8 == 1) & base.F64_eq(jh, ji)
C:
	m.G0 = C + 32
	if a0 != 0 {
		goto a1
	}
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bP
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bP
	aA = b + 2168
	ae = b + 2152
	fS = m.G0
	D = fS - 32
	m.G0 = D
	ew = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if ew != bP {
		goto bD
	}
	lf = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	jl = *(*float64)(unsafe.Add(a, uint32(aA)))
	jm = *(*float64)(unsafe.Add(a, uint32(ae)))
	a1 = base.B2i32(lf == 1) & base.F64_eq(jl, jm)
D:
	m.G0 = D + 32
	if a1 != 0 {
		goto d
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bQ
	ex = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bQ
	aB = b + 2136
	af = b + 2120
	fU = m.G0
	E = fU - 32
	m.G0 = E
	ey = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if ey != bQ {
		goto bE
	}
	lm = *(*int64)(unsafe.Add(a, uint32(af)+8))
	jp = *(*float64)(unsafe.Add(a, uint32(aB)))
	jq = *(*float64)(unsafe.Add(a, uint32(af)))
	a2 = base.B2i32(lm == 1) & base.F64_eq(jp, jq)
E:
	m.G0 = E + 32
	if a2 != 0 {
		goto d
	}
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bR
	ez = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bR
	aC = b + 2104
	ag = b + 2088
	fW = m.G0
	F = fW - 32
	m.G0 = F
	eA = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if eA != bR {
		goto bF
	}
	lt = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	jt = *(*float64)(unsafe.Add(a, uint32(aC)))
	ju = *(*float64)(unsafe.Add(a, uint32(ag)))
	a3 = base.B2i32(lt == 1) & base.F64_eq(jt, ju)
F:
	m.G0 = F + 32
	if a3 != 0 {
		goto d
	}
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bS
	eB = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bS
	aD = b + 2072
	ah = b + 2056
	fY = m.G0
	G = fY - 32
	m.G0 = G
	eC = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if eC != bS {
		goto bG
	}
	lA = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	jx = *(*float64)(unsafe.Add(a, uint32(aD)))
	jy = *(*float64)(unsafe.Add(a, uint32(ah)))
	a4 = base.B2i32(lA == 1) & base.F64_eq(jx, jy)
G:
	m.G0 = G + 32
	if a4 != 0 {
		goto d
	}
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bT
	eD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bT
	aE = b + 1912
	ai = b + 1896
	f0 = m.G0
	H = f0 - 32
	m.G0 = H
	eE = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	if eE != bT {
		goto bH
	}
	lH = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	jB = *(*float64)(unsafe.Add(a, uint32(aE)))
	jC = *(*float64)(unsafe.Add(a, uint32(ai)))
	a5 = base.B2i32(lH == 1) & base.F64_eq(jB, jC)
H:
	m.G0 = H + 32
	if a5 != 0 {
		goto aY
	}
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bU
	eF = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bU
	aF = b + 1672
	aj = b + 1656
	f2 = m.G0
	I = f2 - 32
	m.G0 = I
	eG = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if eG != bU {
		goto bI
	}
	lO = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	jF = *(*float64)(unsafe.Add(a, uint32(aF)))
	jG = *(*float64)(unsafe.Add(a, uint32(aj)))
	a6 = base.B2i32(lO == 1) & base.F64_eq(jF, jG)
I:
	m.G0 = I + 32
	if a6 != 0 {
		goto aX
	}
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bV
	eH = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bV
	aG = b + 1592
	ak = b + 1576
	f4 = m.G0
	J = f4 - 32
	m.G0 = J
	eI = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if eI != bV {
		goto bJ
	}
	lV = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	jJ = *(*float64)(unsafe.Add(a, uint32(aG)))
	jK = *(*float64)(unsafe.Add(a, uint32(ak)))
	a7 = base.B2i32(lV == 1) & base.F64_eq(jJ, jK)
J:
	m.G0 = J + 32
	if a7 != 0 {
		goto aV
	}
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bW
	eJ = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bW
	aH = b + 1448
	al = b + 1432
	f6 = m.G0
	K = f6 - 32
	m.G0 = K
	eK = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if eK != bW {
		goto bK
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	jN = *(*float64)(unsafe.Add(a, uint32(aH)))
	jO = *(*float64)(unsafe.Add(a, uint32(al)))
	a8 = base.B2i32(l7 == 1) & base.F64_eq(jN, jO)
K:
	m.G0 = K + 32
	if a8 != 0 {
		goto aU
	}
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bX
	eL = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bX
	aI = b + 1336
	am = b + 1320
	f8 = m.G0
	L = f8 - 32
	m.G0 = L
	eM = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if eM != bX {
		goto bL
	}
	me = *(*int64)(unsafe.Add(a, uint32(am)+8))
	jR = *(*float64)(unsafe.Add(a, uint32(aI)))
	jS = *(*float64)(unsafe.Add(a, uint32(am)))
	a9 = base.B2i32(me == 1) & base.F64_eq(jR, jS)
L:
	m.G0 = L + 32
	if a9 != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mo
	Fn773(m, b+2784, l1, b+1208, b+1192, b+1176)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto b
ay:
	aY = base.I32_trunc_sat_f64_u(av)
	fN = base.B2i32(base.I32_wrap_i64(V) != 1)
	if base.I32_wrap_i64(V) != 1 {
		goto bM
	}
	if aY == 26 {
		goto S
	}
bM:
	if base.I32_wrap_i64(V) != 1 {
		goto bN
	}
	if aY == 27 {
		goto T
	}
bN:
	if base.I32_wrap_i64(V) != 1 {
		goto bO
	}
	if aY == 5 {
		goto U
	}
bO:
	if base.I32_wrap_i64(V) != 1 {
		goto g
	}
	if aY == 6 {
		goto V
	}
	goto g
bB:
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ck = base.I32_wrap_i64(es)
	if ck&-129 != 67 {
		goto bP
	}
	if cj&-129 == 67 {
		k2 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = k2
		k3 = *(*int64)(unsafe.Add(a, uint32(ay)))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = k3
		k4 = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(B))) = k4
		k5 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = k5
		fP = Fn2594(m, B+16, B)
		a = m.M
		aZ = fP
		goto B
	}
bP:
	if ck != cj {
		aZ = 0
		goto B
	}
	jf = *(*float64)(unsafe.Add(a, uint32(ay)))
	jg = *(*float64)(unsafe.Add(a, uint32(ac)))
	aZ = base.B2i32(base.I32_trunc_sat_f64_u(jf) == base.I32_trunc_sat_f64_u(jg))
	goto B
bC:
	cl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cm = base.I32_wrap_i64(eu)
	if cm&-129 != 67 {
		goto bQ
	}
	if cl&-129 == 67 {
		k9 = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = k9
		la = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = la
		lb = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(C))) = lb
		lc = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = lc
		fR = Fn2594(m, C+16, C)
		a = m.M
		a0 = fR
		goto C
	}
bQ:
	if cm != cl {
		a0 = 0
		goto C
	}
	jj = *(*float64)(unsafe.Add(a, uint32(az)))
	jk = *(*float64)(unsafe.Add(a, uint32(ad)))
	a0 = base.B2i32(base.I32_trunc_sat_f64_u(jj) == base.I32_trunc_sat_f64_u(jk))
	goto C
bD:
	cn = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	co = base.I32_wrap_i64(ew)
	if co&-129 != 67 {
		goto bR
	}
	if cn&-129 == 67 {
		lg = *(*int64)(unsafe.Add(a, uint32(aA)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = lg
		lh = *(*int64)(unsafe.Add(a, uint32(aA)))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = lh
		li = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(D))) = li
		lj = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = lj
		fT = Fn2594(m, D+16, D)
		a = m.M
		a1 = fT
		goto D
	}
bR:
	if co != cn {
		a1 = 0
		goto D
	}
	jn = *(*float64)(unsafe.Add(a, uint32(aA)))
	jo = *(*float64)(unsafe.Add(a, uint32(ae)))
	a1 = base.B2i32(base.I32_trunc_sat_f64_u(jn) == base.I32_trunc_sat_f64_u(jo))
	goto D
bE:
	cp = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cq = base.I32_wrap_i64(ey)
	if cq&-129 != 67 {
		goto bS
	}
	if cp&-129 == 67 {
		ln = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = ln
		lo = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = lo
		lp = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(E))) = lp
		lq = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = lq
		fV = Fn2594(m, E+16, E)
		a = m.M
		a2 = fV
		goto E
	}
bS:
	if cq != cp {
		a2 = 0
		goto E
	}
	jr = *(*float64)(unsafe.Add(a, uint32(aB)))
	js = *(*float64)(unsafe.Add(a, uint32(af)))
	a2 = base.B2i32(base.I32_trunc_sat_f64_u(jr) == base.I32_trunc_sat_f64_u(js))
	goto E
bF:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cs = base.I32_wrap_i64(eA)
	if cs&-129 != 67 {
		goto bT
	}
	if cr&-129 == 67 {
		lu = *(*int64)(unsafe.Add(a, uint32(aC)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = lu
		lv = *(*int64)(unsafe.Add(a, uint32(aC)))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = lv
		lw = *(*int64)(unsafe.Add(a, uint32(ag)))
		*(*int64)(unsafe.Add(a, uint32(F))) = lw
		lx = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = lx
		fX = Fn2594(m, F+16, F)
		a = m.M
		a3 = fX
		goto F
	}
bT:
	if cs != cr {
		a3 = 0
		goto F
	}
	jv = *(*float64)(unsafe.Add(a, uint32(aC)))
	jw = *(*float64)(unsafe.Add(a, uint32(ag)))
	a3 = base.B2i32(base.I32_trunc_sat_f64_u(jv) == base.I32_trunc_sat_f64_u(jw))
	goto F
bG:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cu = base.I32_wrap_i64(eC)
	if cu&-129 != 67 {
		goto bU
	}
	if ct&-129 == 67 {
		lB = *(*int64)(unsafe.Add(a, uint32(aD)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = lB
		lC = *(*int64)(unsafe.Add(a, uint32(aD)))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = lC
		lD = *(*int64)(unsafe.Add(a, uint32(ah)))
		*(*int64)(unsafe.Add(a, uint32(G))) = lD
		lE = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = lE
		fZ = Fn2594(m, G+16, G)
		a = m.M
		a4 = fZ
		goto G
	}
bU:
	if cu != ct {
		a4 = 0
		goto G
	}
	jz = *(*float64)(unsafe.Add(a, uint32(aD)))
	jA = *(*float64)(unsafe.Add(a, uint32(ah)))
	a4 = base.B2i32(base.I32_trunc_sat_f64_u(jz) == base.I32_trunc_sat_f64_u(jA))
	goto G
bH:
	cv = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cw = base.I32_wrap_i64(eE)
	if cw&-129 != 67 {
		goto bV
	}
	if cv&-129 == 67 {
		lI = *(*int64)(unsafe.Add(a, uint32(aE)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = lI
		lJ = *(*int64)(unsafe.Add(a, uint32(aE)))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = lJ
		lK = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(H))) = lK
		lL = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = lL
		f1 = Fn2594(m, H+16, H)
		a = m.M
		a5 = f1
		goto H
	}
bV:
	if cw != cv {
		a5 = 0
		goto H
	}
	jD = *(*float64)(unsafe.Add(a, uint32(aE)))
	jE = *(*float64)(unsafe.Add(a, uint32(ai)))
	a5 = base.B2i32(base.I32_trunc_sat_f64_u(jD) == base.I32_trunc_sat_f64_u(jE))
	goto H
bI:
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cy = base.I32_wrap_i64(eG)
	if cy&-129 != 67 {
		goto bW
	}
	if cx&-129 == 67 {
		lP = *(*int64)(unsafe.Add(a, uint32(aF)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = lP
		lQ = *(*int64)(unsafe.Add(a, uint32(aF)))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = lQ
		lR = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(I))) = lR
		lS = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = lS
		f3 = Fn2594(m, I+16, I)
		a = m.M
		a6 = f3
		goto I
	}
bW:
	if cy != cx {
		a6 = 0
		goto I
	}
	jH = *(*float64)(unsafe.Add(a, uint32(aF)))
	jI = *(*float64)(unsafe.Add(a, uint32(aj)))
	a6 = base.B2i32(base.I32_trunc_sat_f64_u(jH) == base.I32_trunc_sat_f64_u(jI))
	goto I
bJ:
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cA = base.I32_wrap_i64(eI)
	if cA&-129 != 67 {
		goto bX
	}
	if cz&-129 == 67 {
		lW = *(*int64)(unsafe.Add(a, uint32(aG)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = lW
		lX = *(*int64)(unsafe.Add(a, uint32(aG)))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = lX
		lY = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(J))) = lY
		lZ = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = lZ
		f5 = Fn2594(m, J+16, J)
		a = m.M
		a7 = f5
		goto J
	}
bX:
	if cA != cz {
		a7 = 0
		goto J
	}
	jL = *(*float64)(unsafe.Add(a, uint32(aG)))
	jM = *(*float64)(unsafe.Add(a, uint32(ak)))
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(jL) == base.I32_trunc_sat_f64_u(jM))
	goto J
bK:
	cB = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cC = base.I32_wrap_i64(eK)
	if cC&-129 != 67 {
		goto bY
	}
	if cB&-129 == 67 {
		l8 = *(*int64)(unsafe.Add(a, uint32(aH)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = l8
		l9 = *(*int64)(unsafe.Add(a, uint32(aH)))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = l9
		ma = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(K))) = ma
		mb = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = mb
		f7 = Fn2594(m, K+16, K)
		a = m.M
		a8 = f7
		goto K
	}
bY:
	if cC != cB {
		a8 = 0
		goto K
	}
	jP = *(*float64)(unsafe.Add(a, uint32(aH)))
	jQ = *(*float64)(unsafe.Add(a, uint32(al)))
	a8 = base.B2i32(base.I32_trunc_sat_f64_u(jP) == base.I32_trunc_sat_f64_u(jQ))
	goto K
bL:
	cD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cE = base.I32_wrap_i64(eM)
	if cE&-129 != 67 {
		goto bZ
	}
	if cD&-129 == 67 {
		mf = *(*int64)(unsafe.Add(a, uint32(aI)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = mf
		mg = *(*int64)(unsafe.Add(a, uint32(aI)))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = mg
		mh = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(L))) = mh
		mi = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = mi
		f9 = Fn2594(m, L+16, L)
		a = m.M
		a9 = f9
		goto L
	}
bZ:
	if cE != cD {
		a9 = 0
		goto L
	}
	jT = *(*float64)(unsafe.Add(a, uint32(aI)))
	jU = *(*float64)(unsafe.Add(a, uint32(am)))
	a9 = base.B2i32(base.I32_trunc_sat_f64_u(jT) == base.I32_trunc_sat_f64_u(jU))
	goto L
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mu
	Fn196(m, b+3488, l1, b+344, b+328)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto ap
bz:
	if bl&255 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mq
	gb = Fn2487(m, b+360)
	a = m.M
	if gb != 0 {
		goto ap
	}
	goto A
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mG
	Fn2612(m, b+3440, b+232, 87936, 1151432)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eO
	Fn2612(m, b+3920, b+216, 68920, 1151504)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if gi != 1 {
		goto b0
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = mI
b1:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mL
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	jW = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_add(jW, float64(-1))
	if base.I32_wrap_i64(eP) != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	if bY == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mE
	gf = Fn2487(m, b+248)
	a = m.M
	if gf == 0 {
		goto j
	}
	goto aq
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mK
	Fn989(m, b+3424, b+200)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mP
	Fn1531(m, b+3856, b+184, 68920, b+168, 1151576, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mV
	Fn196(m, b+3392, l1, b+600, b+584)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto an
bu:
	if bm&255 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mR
	gm = Fn2487(m, b+616)
	a = m.M
	if gm != 0 {
		goto an
	}
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	nu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nx
	Fn196(m, b+3952, l1, b+1144, b+1128)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto am
bt:
	if bn&255 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nt
	gL = Fn2487(m, b+1160)
	a = m.M
	if gL != 0 {
		goto am
	}
	goto w
X:
	g6 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[155]))
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = c2
	g7 = *(*int32)(unsafe.Add(a, _consts[157]))
	if c1 < g7 {
		c6 = c2
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	g8 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[155]))
	bq = *(*int32)(unsafe.Add(a, _consts[157]))
	if c3 <= bq {
		c4 = bq
		goto b3
	}
	br = bq
b4:
	if br != 0 {
		goto b5
	}
	aJ = 8
b6:
	if aJ < c3 {
		br = aJ
		goto b4
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = aJ
	c4 = aJ
b3:
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[158]))
	c5 = Fn906(m, ha, c4*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = c5
	if c5 != 0 {
		goto b7
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if bp&255 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	nR = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nS
	g5 = Fn2487(m, b+1016)
	a = m.M
	if g5 == 0 {
		goto Y
	}
	goto X
ar:
	hc = *(*int32)(unsafe.Add(a, _consts[158]))
	c7 = hc + c6*164 + -164
	c8 = b + 2780
	if c8 == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	q = c
	c9 = 0
	s = e
	t = f
	r = d
	n = y
	o = x
	u = g
	goto P
b7:
	hb = *(*int32)(unsafe.Add(a, _consts[155]))
	c6 = hb
	goto ar
b5:
	aJ = br << 1
	goto b6
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	on = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	oq = *(*int64)(unsafe.Add(a, uint32(l3)))
	or = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = or
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = op
	os = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = os
	Fn711(m, b+3184, l1, b+1000, b+984, b+968)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto b
bb:
	da = *(*int32)(unsafe.Add(a, uint32(an)+8))
	db = base.I32_wrap_i64(eW)
	if db&-129 != 67 {
		goto b9
	}
	if da&-129 == 67 {
		nX = *(*int64)(unsafe.Add(a, uint32(aK)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = nX
		nY = *(*int64)(unsafe.Add(a, uint32(aK)))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = nY
		nZ = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(N))) = nZ
		n0 = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = n0
		hf = Fn2594(m, N+16, N)
		a = m.M
		ba = hf
		goto v
	}
b9:
	if db != da {
		ba = 0
		goto v
	}
	ka = *(*float64)(unsafe.Add(a, uint32(aK)))
	kb = *(*float64)(unsafe.Add(a, uint32(an)))
	ba = base.B2i32(base.I32_trunc_sat_f64_u(ka) == base.I32_trunc_sat_f64_u(kb))
	goto v
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n5
	Fn2612(m, b+3824, b+888, 94288, 1184624)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n7
	hi = Fn2593(m, b+872, 97000, 4)
	a = m.M
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	d3 = *(*float64)(unsafe.Add(a, uint32(n)))
	if hi == 0 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b0
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n8
	Fn2612(m, b+3760, b+856, 94816, 1184696)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = r
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = oa
	Fn2612(m, b+3744, b+840, 88272, 1184768)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = oc
	bb = b + 3808
	goto aj
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = d3
	bb = b + 3808
	goto aj
a6:
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	de = base.I32_wrap_i64(e0)
	if de&-129 != 67 {
		goto cb
	}
	if dd&-129 == 67 {
		ov = *(*int64)(unsafe.Add(a, uint32(aL)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = ov
		ow = *(*int64)(unsafe.Add(a, uint32(aL)))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = ow
		ox = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(O))) = ox
		oy = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = oy
		hv = Fn2594(m, O+16, O)
		a = m.M
		aM = hv
		goto u
	}
cb:
	if de != dd {
		aM = 0
		goto u
	}
	kg = *(*float64)(unsafe.Add(a, uint32(aL)))
	kh = *(*float64)(unsafe.Add(a, uint32(ao)))
	aM = base.B2i32(base.I32_trunc_sat_f64_u(kg) == base.I32_trunc_sat_f64_u(kh))
	goto u
a7:
	d4 = float64(0)
	goto a8
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	oB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	ki = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(l2))) = ki
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	oC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = oD
	Fn2612(m, b+3888, b+2520, 72672, 1189736)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b3
	e1 = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e1
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = oF
	aN = b + 2504
	ap = b + 2488
	hy = m.G0
	P = hy - 32
	m.G0 = P
	e2 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if e2 != b3 {
		goto cc
	}
	oG = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	kj = *(*float64)(unsafe.Add(a, uint32(aN)))
	kk = *(*float64)(unsafe.Add(a, uint32(ap)))
	bc = base.B2i32(oG == 1) & base.F64_eq(kj, kk)
M:
	m.G0 = P + 32
	if bc == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	dh = b + 3840
	oL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = oM
	Fn2612(m, dh, b+2472, 88272, 1189808)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	bd = dh
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	e3 = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = e3
	oY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = oZ
	Fn2612(m, b+3824, b+2392, 87856, 1190096)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = o3
	Fn874(m, b+3072, l1, b+2376, b+2360)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = o5
	Fn625(m, b+3920, l1, b+2344)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto b
a9:
	if bs&255 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	oz = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = oA
	hw = Fn2487(m, b+2536)
	a = m.M
	if hw == 0 {
		goto l
	}
	goto ai
cc:
	df = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dg = base.I32_wrap_i64(e2)
	if dg&-129 != 67 {
		goto ce
	}
	if df&-129 == 67 {
		oH = *(*int64)(unsafe.Add(a, uint32(aN)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+24)) = oH
		oI = *(*int64)(unsafe.Add(a, uint32(aN)))
		*(*int64)(unsafe.Add(a, uint32(P)+16)) = oI
		oJ = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(P))) = oJ
		oK = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = oK
		hz = Fn2594(m, P+16, P)
		a = m.M
		bc = hz
		goto M
	}
ce:
	if dg != df {
		bc = 0
		goto M
	}
	kl = *(*float64)(unsafe.Add(a, uint32(aN)))
	km = *(*float64)(unsafe.Add(a, uint32(ap)))
	bc = base.B2i32(base.I32_trunc_sat_f64_u(kl) == base.I32_trunc_sat_f64_u(km))
	goto M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	oN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = oO
	Fn2612(m, b+3840, b+2456, 94288, 1189880)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = oQ
	hC = Fn2593(m, b+2440, 97000, 4)
	a = m.M
	if hC == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	oR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = oS
	Fn2612(m, b+3808, b+2424, 94816, 1189952)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = oU
	Fn2612(m, b+3088, b+2408, 88272, 1190024)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = oV
	kn = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = kn
	bd = b + 3824
	goto as
cf:
	oW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = oX
	bd = b + 3824
	goto as
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = pu
	Fn506(m, b+2992, l1, float64(4), b+1992, b+1976)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto ag
a0:
	if bt&255 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = pq
	hZ = Fn2487(m, b+2008)
	a = m.M
	if hZ != 0 {
		goto ag
	}
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = pG
	Fn196(m, b+2960, l1, b+1864, b+1848)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = pI
	Fn2612(m, b+2944, b+1832, 87856, 1191032)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e8
	Fn2612(m, b+3920, b+1816, 97232, 1191104)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if dt != 33 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = pK
	aq = b + 2928
	h6 = 0
	h7 = m.G0
	l = h7 - 48
	m.G0 = l
	du = *(*int32)(unsafe.Add(a, _consts[64]))
	kt = *(*float64)(unsafe.Add(a, uint32(b+1800)))
	bv = du + base.I32_trunc_sat_f64_u(kt)
	h8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if h8 == h6 {
		goto ch
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if h9 != 0 {
		goto ci
	}
ch:
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = e9
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = e9
f:
	fb = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fb
	pL = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = pL
	dv = base.I32_wrap_i64(fb)
	if dv == 33 {
		goto cj
	}
	if dv != 6 {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4665034322607079424
at:
	m.G0 = l + 48
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pO = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = pP
	ib = Fn2593(m, b+1784, 7560, 8)
	a = m.M
	eb = base.F64_convert_i32_s(ib)
cl:
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = eb
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = pQ
	fc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = fc
	kv = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if base.F64_eq(kv, float64(0)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	pU = *(*int64)(unsafe.Add(a, uint32(l3)))
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = pT
	pW = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = pW
	Fn830(m, b+3888, l1, b+1768, b+1752, b+1736)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto q
aZ:
	if bu&255 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pC
	h2 = Fn2487(m, b+1880)
	a = m.M
	if h2 != 0 {
		goto q
	}
	goto p
cg:
	if dt == 6 {
		goto cm
	}
	ea = float64(0)
cn:
	eb = ea
	goto cl
ci:
	ia = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	W = *(*int64)(unsafe.Add(a, uint32(du+ia)))
	if W == 0 {
		fa = 0
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = fa
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = fa
		goto f
	}
	if !(18444492273895866367 < uint64(W)) {
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = W
		goto f
	}
	if W&4398046511104 != 0 {
		Fn2482(m, l+32, W)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto f
ck:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4665051914793123840
	goto at
cj:
	pM = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = pN
	Fn1283(m, l+32, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 195
	ku = *(*float64)(unsafe.Add(a, uint32(l)+32))
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ku))
	goto at
cm:
	ea = float64(1)
	goto cn
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	qc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = qd
	Fn2612(m, b+3920, b+1544, 87936, 1191680)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	fe = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fe
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ff
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = qf
	aP = b + 1528
	ar = b + 1512
	ii = m.G0
	Q = ii - 32
	m.G0 = Q
	fg = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	if fg != 1 {
		goto co
	}
	qg = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	kw = *(*float64)(unsafe.Add(a, uint32(aP)))
	kx = *(*float64)(unsafe.Add(a, uint32(ar)))
	be = base.B2i32(qg == 1) & base.F64_eq(kw, kx)
N:
	m.G0 = Q + 32
	ik = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+4016)) = uint8(ik)
	if be != 0 {
		goto cp
	}
	bJ = float64(1)
cq:
	*(*float64)(unsafe.Add(a, uint32(c)+4008)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = bJ
	goto m
aW:
	if aO&255 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	qa = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = qb
	ig = Fn2487(m, b+1560)
	a = m.M
	if ig != 0 {
		goto ad
	}
	goto o
co:
	dw = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dx = base.I32_wrap_i64(fg)
	if dx&-129 != 67 {
		goto cr
	}
	if dw&-129 == 67 {
		qh = *(*int64)(unsafe.Add(a, uint32(aP)+8))
		*(*int64)(unsafe.Add(a, uint32(Q)+24)) = qh
		qi = *(*int64)(unsafe.Add(a, uint32(aP)))
		*(*int64)(unsafe.Add(a, uint32(Q)+16)) = qi
		qj = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(Q))) = qj
		qk = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = qk
		ij = Fn2594(m, Q+16, Q)
		a = m.M
		be = ij
		goto N
	}
cr:
	if dx != dw {
		be = 0
		goto N
	}
	ky = *(*float64)(unsafe.Add(a, uint32(aP)))
	kz = *(*float64)(unsafe.Add(a, uint32(ar)))
	be = base.B2i32(base.I32_trunc_sat_f64_u(ky) == base.I32_trunc_sat_f64_u(kz))
	goto N
cp:
	bJ = float64(0)
	goto cq
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	qx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qA
	Fn196(m, b+2816, l1, b+1288, b+1272)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto af
aT:
	if bw&255 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	qv = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qw
	in = Fn2487(m, b+1304)
	a = m.M
	if in != 0 {
		goto af
	}
	goto n
Z:
	iH = *(*int32)(unsafe.Add(a, _consts[158]))
	dK = iH + dJ*164 + -164
	dL = b + 2780
	if dL == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	T = c
	dM = 0
	aR = e
	aS = f
	aw = d
	as = y
	at = x
	aT = g
	goto Q
aJ:
	iG = *(*int32)(unsafe.Add(a, _consts[155]))
	dJ = iG
	goto Z
aH:
	aQ = by << 1
	goto aI
cs:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = aw
	q9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	rc = *(*int64)(unsafe.Add(a, uint32(l3)))
	rd = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rd
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rb
	re = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = re
	Fn711(m, b+3152, l1, b+744, b+728, b+712)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = d
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	bK = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = base.I64_extend_i32_u(bz) & 255
	if 1 < uint32((bz+-1)&255) {
		goto ct
	}
	ej = float64(0)
	bA = base.F64_gt(bK, ej) | base.F64_lt(bK, ej) ^ 1
au:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(bA)
	goto k
aN:
	if bg == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	rh = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ri
	iS = Fn2487(m, b+136)
	a = m.M
	if iS == 0 {
		goto k
	}
	goto aa
ct:
	if bz&255 == 0 {
		bA = 1
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	rj = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rk
	iT = Fn2487(m, b+120)
	a = m.M
	bA = base.B2i32(iT == 0)
	goto au
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	ro = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rp
	Fn2612(m, b+3888, b+88, 87856, 1151720)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	rq = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rr
	Fn2612(m, b+3856, b+72, 91752, 1151792)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	Fn2612(m, b+3824, b+56, 91768, 1151864)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fn
	rs = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rv
	Fn1682(m, b+3904, b+40, b+24, b+8)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto b
aO:
	if b5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4076)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4084)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = d
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rn
	iU = Fn2487(m, b+104)
	a = m.M
	if iU == 0 {
		goto b
	}
	goto ab
aL:
	dN = int32(rw)
	m.G0 = b
	dO = *(*int32)(unsafe.Add(a, uint32(dN+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = b + 2780
	dQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dQ == 0 {
		goto av
	}
	if dP == 0 {
		goto av
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if i0 == dP {
		goto cu
	}
	bC = 0
cv:
	if bC != 0 {
		kE = *(*float64)(unsafe.Add(a, uint32(b)+4088))
		i1 = *(*int32)(unsafe.Add(a, uint32(b)+4084))
		i2 = *(*int32)(unsafe.Add(a, uint32(b)+4080))
		i3 = *(*int32)(unsafe.Add(a, uint32(b)+4076))
		i4 = *(*int32)(unsafe.Add(a, uint32(b)+4072))
		i5 = *(*int32)(unsafe.Add(a, uint32(b)+4068))
		i6 = *(*int32)(unsafe.Add(a, uint32(b)+4064))
		b6 = bC
		aU = i1
		aV = dO
		aW = i3
		aX = i2
		bf = kE
		h = i5
		i = i6
		A = i4
		goto aw
	}
	Fn20(m, bB, dO)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	bC = dQ
	goto cv
}
func Fn2173(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn611(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
